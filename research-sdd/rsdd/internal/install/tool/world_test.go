//go:build unix

package tool

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/execfile"
)

// A world is one hermetic installation sandbox: a private PATH (<root>/bin) holding ONLY stubs and symlinks to the
// coreutils the frozen script runs by name, a private HOME, a private TMPDIR, a toolbelt directory that holds the
// script copy (so INSTALLED-TOOLS.md lands inside the world) and a working directory. Package managers, downloaders
// and installers (apt-get, brew, curl, git, pipx, sudo, ...) are stubs that append their argv, cwd and (when asked)
// stdin to calls.log and exit with a chosen code: nothing here installs anything, calls sudo, reaches the network or
// touches the real HOME, /usr or /tmp. The same scenario setup is applied to two worlds (one per side), so a side
// effect of one side can never be mistaken for the other's.
type world struct {
	t                             *testing.T
	root, bin, home, tb, tmp, cwd string
	env                           map[string]string
	unset                         map[string]bool
	calls                         string
	scriptPath                    string
	brewPython, usrPython         string
}

// coreutils the frozen script runs by name (dirname for its own directory, date for the ledger, sed and sort for
// --list, mktemp/mkdir/mv/rm in the jar recipes). Both sides get them, so a case never differs by PATH content.
var scriptCoreutils = []string{"dirname", "date", "sed", "sort", "mktemp", "mkdir", "mv", "rm"}

func newWorld(t *testing.T) *world {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, root: root, bin: root + "/bin", home: root + "/home", tb: root + "/tb", tmp: root + "/tmp", cwd: root + "/cwd",
		env: map[string]string{}, unset: map[string]bool{}, calls: root + "/calls.log"}
	for _, d := range []string{w.bin, w.home, w.tb, w.tmp, w.cwd} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	w.scriptPath = w.tb + "/install-tool.sh"
	w.brewPython = w.root + "/home/linuxbrew/.linuxbrew/bin/python3"
	w.usrPython = w.root + "/usr/bin/python3"
	if err := os.WriteFile(w.calls, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range scriptCoreutils {
		w.link(c)
	}
	return w
}

// link puts the host's real coreutil name on the private PATH.
func (w *world) link(name string) {
	w.t.Helper()
	p, err := exec.LookPath(name)
	if err != nil {
		w.t.Fatalf("the differential needs %s on the host PATH: %v", name, err)
	}
	if err := os.Symlink(p, w.bin+"/"+name); err != nil && !os.IsExist(err) {
		w.t.Fatal(err)
	}
}

func (w *world) put(path, content string, mode os.FileMode) string {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := execfile.WriteFile(path, []byte(content), mode); err != nil { // a stub the tests exec: under the fork lock (ETXTBSY)
		w.t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		w.t.Fatal(err)
	}
	return path
}

// stubAt plants an executable POSIX-sh stub at path. It logs "CALL <label> cwd=<pwd>" and one "[arg]" line per
// argument, runs body, then exits code. sh, not bash: the replay of a scenario needs no bash.
func (w *world) stubAt(path, label string, code int, body string) string {
	script := fmt.Sprintf("#!/bin/sh\n{\n  printf 'CALL %%s cwd=%%s\\n' '%s' \"$PWD\"\n  for a in \"$@\"; do printf '  [%%s]\\n' \"$a\"; done\n} >> '%s'\n%s\nexit %d\n",
		label, w.calls, body, code)
	return w.put(path, script, 0o755)
}

// stub is a stub on the private PATH named name.
func (w *world) stub(name string, code int, body ...string) string {
	return w.stubAt(w.bin+"/"+name, name, code, strings.Join(body, "\n"))
}

// stubs plants several quiet stubs that all exit 0.
func (w *world) stubs(names ...string) {
	for _, n := range names {
		w.stub(n, 0)
	}
}

// Stub bodies the recipes' fixtures need (sh builtins only).
const (
	// writeDest materialises a download: the argument after -o or -O is written.
	writeDest = `prev=""; for a in "$@"; do if [ "$prev" = -o ] || [ "$prev" = -O ]; then printf 'FIXTURE-JAR\n' > "$a"; break; fi; prev="$a"; done`
	// logStdin records the single stdin line of a checker (sha256sum -c --status -) and drains stdin.
	logStdin = `IFS= read -r l; printf '  stdin[%s]\n' "$l" >> '%CALLS%'; while IFS= read -r _x; do :; done`
	// asSudo runs the command after the sudo options, as sudo does.
	asSudo = `if [ "$1" = -n ] && [ "$2" = true ]; then exit %CHECK%; fi; exec "$@"`
)

// checker is a sha256sum stub that records its stdin line.
func (w *world) checker(code int) {
	w.stub("sha256sum", code, strings.ReplaceAll(logStdin, "%CALLS%", w.calls))
}

// sudo is a stub whose `-n true` probe exits probe and which otherwise runs the named command (itself a stub).
func (w *world) sudo(probe int) {
	w.stub("sudo", 0, strings.ReplaceAll(asSudo, "%CHECK%", fmt.Sprint(probe)))
}

func (w *world) setenv(k, v string) { w.env[k] = v; delete(w.unset, k) }
func (w *world) unsetenv(k string)  { delete(w.env, k); w.unset[k] = true }

// environ is the whole environment of the script and of the children: nothing is inherited from the test process.
func (w *world) environ() []string {
	e := map[string]string{"PATH": w.bin, "HOME": w.home, "TMPDIR": w.tmp, "LC_ALL": "C", "RESEARCH_SDD_TOOL_HOME": w.home + "/tools"}
	for k, v := range w.env {
		e[k] = v
	}
	for k := range w.unset {
		delete(e, k)
	}
	keys := make([]string, 0, len(e))
	for k := range e {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+e[k])
	}
	return out
}

// outcome is everything observable about one run.
type outcome struct {
	Out, Err string
	RC       int
	Calls    string
	Files    string
}

func (w *world) outcome(out, errs string, rc int) outcome {
	calls, err := os.ReadFile(w.calls)
	if err != nil {
		w.t.Fatal(err)
	}
	return outcome{w.norm(out), w.norm(errs), rc, w.norm(string(calls)), w.norm(w.snapshot())}
}

var (
	dateRE = func() *regexp.Regexp { return regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ`) }
	tmpRE  = func() *regexp.Regexp { return regexp.MustCompile(`tmp\.[A-Za-z0-9]+`) }
)

// norm replaces what legitimately differs between two runs: the world root, the ledger timestamp and the random
// part of a mktemp name.
func (w *world) norm(s string) string {
	s = strings.ReplaceAll(s, w.root, "<ROOT>")
	s = dateRE().ReplaceAllString(s, "<DATE>")
	return tmpRE().ReplaceAllString(s, "tmp.<T>")
}

// snapshot lists every file the run left in the world (not the stubs, not the call log, not the script copy):
// kind, mode, path and content, so a written file, its permissions and a leaked temp file are all compared.
func (w *world) snapshot() string {
	var lines []string
	err := filepath.Walk(w.root, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(w.root, p)
		switch {
		case rel == ".", rel == "bin", strings.HasPrefix(rel, "bin/"), rel == "calls.log", rel == "tb/install-tool.sh":
			if fi.IsDir() && rel == "bin" {
				return filepath.SkipDir
			}
			return nil
		case fi.Mode()&os.ModeSymlink != 0:
			dst, _ := os.Readlink(p)
			lines = append(lines, "L "+rel+" -> "+dst)
		case fi.IsDir():
			lines = append(lines, fmt.Sprintf("D %04o %s", fi.Mode().Perm(), rel))
		default:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			lines = append(lines, fmt.Sprintf("F %04o %s %q", fi.Mode().Perm(), rel, b))
		}
		return nil
	})
	if err != nil {
		w.t.Fatal(err)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// golang runs the Go command the way the shim does (--prog first), in-process, against the world.
func (w *world) golang(args ...string) outcome {
	w.t.Helper()
	var out, errs bytes.Buffer
	environ := w.environ()
	env := map[string]string{}
	for _, kv := range environ {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	s := cli.Stdio{In: strings.NewReader(""), Out: &out, Err: &errs, Env: func(k string) string { return env[k] },
		Environ: func() []string { return environ }, Clock: func() time.Time { return time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC) }, Cwd: w.cwd}
	rc := run(append([]string{"--prog", w.scriptPath}, args...), s, options{brewPython: w.brewPython, usrPython: w.usrPython})
	return w.outcome(out.String(), errs.String(), rc)
}

// checkerSeq is a sha256sum stub whose n-th call exits codes[n-1] (the last code repeats); it records stdin like checker.
func (w *world) checkerSeq(codes ...int) {
	cnt := w.bin + "/.sha-count"
	var cases strings.Builder
	for i, c := range codes {
		fmt.Fprintf(&cases, "%d) rc=%d;; ", i+1, c)
	}
	fmt.Fprintf(&cases, "*) rc=%d;;", codes[len(codes)-1])
	body := fmt.Sprintf("c=0; [ -f '%s' ] && read -r c < '%s'; c=$((c+1)); echo $c > '%s'; case $c in %s esac\n%s\nexit $rc",
		cnt, cnt, cnt, cases.String(), strings.ReplaceAll(logStdin, "%CALLS%", w.calls))
	w.stub("sha256sum", 0, body)
}
