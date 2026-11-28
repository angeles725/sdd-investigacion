package flakehunt

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// The fixture world of this package's tests: one case directory <W> holding a kit checkout (repo/, fake suites under
// repo/s), a PATH made only of symlinks (bin/) so a tool can be taken away, an optional gh stub (gbin/), the caller's
// working directory (cwd/) and a private HOME. The legacy script and the Go command each run in their own world built
// the same way, so every file they write can be compared.

// tools are linked into every world's PATH (when the host has them).
var tools = []string{"bash", "env", "timeout", "nproc", "node", "date", "mkdir", "rm", "rmdir", "grep", "dirname", "basename",
	"readlink", "cat", "sleep", "sed", "sort", "mktemp", "ps", "wc", "tr", "head", "awk", "seq", "touch", "kill", "ls"}

type world struct {
	t                               *testing.T
	dir, repo, bin, gbin, cwd, home string
	seq                             int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	root, err := os.MkdirTemp("/tmp", "fh")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	if root, err = filepath.EvalSymlinks(root); err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, dir: root, repo: root + "/repo", bin: root + "/bin", gbin: root + "/gbin", cwd: root + "/cwd", home: root + "/home"}
	for _, d := range []string{w.repo + "/s", w.bin, w.gbin, w.cwd, w.home} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tool := range tools {
		if p, err := exec.LookPath(tool); err == nil {
			_ = os.Symlink(p, w.bin+"/"+tool)
		}
	}
	w.stubTimeout()
	return w
}

// stubTimeout is timeout(1) for the tests: the busy loop of a load worker (`timeout N bash -c 'while :; do :; done'
// TAG`) becomes a bounded sleep that burns no CPU and never outlives 20 s, whatever bound the command asked for, and its
// command line is recorded in <W>/timeout.log; every other call (the bound of a suite) runs the real timeout. A test
// that leaks a worker, or a mutant that starts thousands of them, therefore leaks sleeping processes that vanish by
// themselves, never busy loops. The worker keeps the command line the pattern `^bash -c .*TAG$` looks for.
func (w *world) stubTimeout() {
	real, err := exec.LookPath("timeout")
	if err != nil {
		return
	}
	w.replaceTool("timeout", `#!/usr/bin/env bash
if [ "${2:-}" = bash ] && [ "${3:-}" = -c ] && [ "${4:-}" = "while :; do :; done" ]; then
  echo "timeout $*" >>"`+w.dir+`/timeout.log"
  d="$1"; case "$d" in ''|*[!0-9]*) d=20 ;; esac
  [ "$((10#$d))" -le 20 ] || d=20
  exec bash -c "sleep $((10#$d)); :" "$5"
fi
exec `+real+` "$@"
`)
}

// out is a fresh output directory name below the world (not created).
func (w *world) out() string { w.seq++; return w.dir + "/out" + string(rune('0'+w.seq)) }

func (w *world) write(rel, body string, mode os.FileMode) {
	w.t.Helper()
	p := filepath.Join(w.dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		w.t.Fatal(err)
	}
}

// fake writes the fake suite repo/s/<name>.
func (w *world) fake(name, body string) {
	w.write("repo/s/"+name, "#!/usr/bin/env bash\n"+body+"\n", 0o755)
}

// drop takes tools away from the world's PATH.
func (w *world) drop(names ...string) {
	for _, n := range names {
		if err := os.Remove(w.bin + "/" + n); err != nil && !os.IsNotExist(err) {
			w.t.Fatal(err)
		}
	}
}

// replaceTool swaps a PATH tool for a script (the symlink is removed first: writing through it would overwrite the
// real tool).
func (w *world) replaceTool(name, script string) {
	w.t.Helper()
	w.drop(name)
	w.write("bin/"+name, script, 0o755)
}

// standard is the shell suite's mkstandard: stable, flaky (odd runs), broken and skip.
func (w *world) standard() {
	w.fake("stable.test.sh", "printf '== s ==\\n  PASS  a\\n== 1 passed · 0 failed ==\\n'; exit 0")
	w.fake("flaky.test.sh", "if [ $((FLAKE_HUNT_RUN % 2)) -eq 1 ]; then echo '  FAIL  odd run broke'; exit 1; fi; echo '  PASS  ok'; echo '== 1 passed · 0 failed =='")
	w.fake("broken.test.sh", "echo '  FAIL  always'; exit 1")
	w.fake("skip.test.sh", "echo 'SKIP: tool absent'; exit 0")
}

// ghStub installs the gh stub (the shell suite's mkgh): it logs its arguments, directory and token, and is driven by
// the files gh-existing (the `issue list` answer), gh-fail (the search fails) and gh-create-fail (the create fails).
func (w *world) ghStub() {
	w.write("gbin/gh", `#!/usr/bin/env bash
printf '%s|' "$@" >>"`+w.dir+`/gh.log"; echo >>"`+w.dir+`/gh.log"; pwd >>"`+w.dir+`/gh.cwd"
printf '%s\n' "${GH_TOKEN-unset}" >>"`+w.dir+`/gh.tok"
case "$1 $2" in
  "issue list") [ -f "`+w.dir+`/gh-fail" ] && exit 1; [ -f "`+w.dir+`/gh-existing" ] && cat "`+w.dir+`/gh-existing"; exit 0 ;;
  "issue create") [ -f "`+w.dir+`/gh-create-fail" ] && { echo "gh: boom" >&2; exit 1; }; echo "https://example.invalid/issues/1"; exit 0 ;;
  "issue comment") echo "commented"; exit 0 ;;
esac
exit 0
`, 0o755)
}

// env is the child environment of a run: PATH of symlinks (gh stub first when asked), a private HOME, the C locale.
func (w *world) env(gh bool, extra []string) []string {
	path := w.bin
	if gh {
		path = w.gbin + ":" + w.bin
	}
	env := []string{"PATH=" + path, "HOME=" + w.home, "LC_ALL=C"}
	for _, e := range extra {
		env = append(env, strings.NewReplacer("@W@", w.dir, "@R@", w.repo).Replace(e))
	}
	return env
}

var stamp = regexp.MustCompile(`[0-9]{8}T[0-9]{6}-[0-9]+`)

// norm makes two worlds comparable: the world directory and the default output directory's timestamp-pid name.
func (w *world) norm(s string) string {
	return stamp.ReplaceAllString(strings.ReplaceAll(s, w.dir, "<W>"), "<TS>")
}

// snapshot is every file below the world (except the PATH directories), as path -> normalised content; a directory is
// "path/" -> "" and a symlink "path" -> "-> target".
func (w *world) snapshot() map[string]string {
	w.t.Helper()
	snap := map[string]string{}
	err := filepath.WalkDir(w.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(w.dir, p)
		if rel == "." || rel == "bin" || rel == "gbin" {
			if rel != "." {
				return fs.SkipDir
			}
			return nil
		}
		switch {
		case d.IsDir():
			snap[w.norm(rel)+"/"] = ""
		case d.Type()&fs.ModeSymlink != 0:
			l, _ := os.Readlink(p)
			snap[w.norm(rel)] = "-> " + w.norm(l)
		default:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			snap[w.norm(rel)] = w.norm(string(b))
		}
		return nil
	})
	if err != nil {
		w.t.Fatal(err)
	}
	return snap
}

// ran is one finished run.
type ran struct {
	out, err string
	rc       int
	snap     map[string]string
}

// stdio builds the Stdio of a Go run in this world.
func (w *world) stdio(cwd string, env []string) (cli.Stdio, *bytes.Buffer, *bytes.Buffer) {
	get := func(k string) string {
		v := ""
		for _, kv := range env {
			if s, ok := strings.CutPrefix(kv, k+"="); ok {
				v = s
			}
		}
		return v
	}
	var o, e bytes.Buffer
	real, _ := cli.OSStdio() // the one place the process clock comes from
	return cli.Stdio{In: strings.NewReader(""), Out: &o, Err: &e, Env: get, Environ: func() []string { return env },
		Clock: real.Clock, Cwd: cwd}, &o, &e
}

// goRun runs the Go command in the world.
func (w *world) goRun(cwd string, env, args []string) ran {
	w.t.Helper()
	s, o, e := w.stdio(cwd, env)
	done := make(chan int, 1)
	go func() { done <- Run(args, s) }()
	select {
	case rc := <-done:
		return ran{w.norm(o.String()), w.norm(e.String()), rc, w.snapshot()}
	case <-time.After(2 * time.Minute):
		w.t.Fatalf("the Go command did not return within 2 minutes (args %v)", args)
		return ran{}
	}
}

// sorted is the keys of a snapshot, for readable diffs.
func sorted(m map[string]string) []string {
	var k []string
	for p := range m {
		k = append(k, p)
	}
	sort.Strings(k)
	return k
}
