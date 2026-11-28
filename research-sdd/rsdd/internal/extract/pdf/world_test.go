package pdf

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/probe"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/execfile"
)

// systemTools are the real programs the frozen script and the stubs need on their PATH. The extraction tools
// (pdfinfo, pdftotext, ocrmypdf, ...) are NOT here: a scenario chooses which of them, as stubs, exist.
var systemTools = []string{"bash", "sh", "env", "mktemp", "awk", "sed", "cut", "basename", "dirname", "rm", "mv", "ln", "cat",
	"grep", "sha256sum", "mkdir", "sort", "tr", "head", "tail", "sleep", "cp", "kill", "wc", "touch", "chmod", "ls",
	"readlink", "find", "xargs", "nproc", "rmdir"}

// defaultVenv is where the script looks for its Python environment under $HOME.
const defaultVenv = ".local/share/research-sdd-tools/venv"

// world is one hermetic run: a private PATH of system tools and chosen stubs, a private TMPDIR, a working
// directory with one input PDF, and a stub log.
type world struct {
	t                         *testing.T
	root, bin, tmp, work, log string
	venv                      string // directory of the venv, relative to root
	extraEnv                  []string
}

func newWorld(t *testing.T, sc scenario) *world {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, root: root, bin: root + "/bin", tmp: root + "/tmp", work: root + "/work", log: root + "/stub.log", venv: defaultVenv}
	if sc.venv != "" {
		w.venv = sc.venv
		w.extraEnv = append(w.extraEnv, "RESEARCH_SDD_VENV="+root+"/"+sc.venv)
	}
	for _, d := range []string{w.bin, w.tmp, w.work + "/in"} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range systemTools {
		p, err := exec.LookPath(n)
		if err != nil {
			t.Fatalf("the host has no %s: the differential cannot run without it (%v)", n, err)
		}
		if err := os.Symlink(p, w.bin+"/"+n); err != nil {
			t.Fatal(err)
		}
	}
	w.write("stub.log", "")
	w.write("work/in/a.pdf", "%PDF-1.4 stub a\n")
	chosen := map[string]stubDef{}
	for _, n := range append(append([]string(nil), baseStubs...), sc.stubs...) {
		d, ok := stubs[n]
		if !ok {
			t.Fatalf("unknown stub %q", n)
		}
		chosen[d.path] = d
	}
	if sc.probe != "none" {
		d := pdftotextStub(orDefault(sc.probe, "good"), orDefault(sc.layout, "pages3"))
		chosen[d.path] = d
	}
	for _, p := range sc.without {
		delete(chosen, p)
	}
	for _, d := range chosen {
		path := d.path
		if rest, ok := strings.CutPrefix(path, "venv/"); ok {
			path = w.venv + "/" + rest
		}
		execfile.Write(t, root+"/"+path, d.script)
	}
	w.extraEnv = append(w.extraEnv, expandAll(sc.env, w)...)
	return w
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func expandAll(in []string, w *world) []string {
	var out []string
	for _, s := range in {
		out = append(out, w.sub(s))
	}
	return out
}

// sub expands {root} and {work} in a scenario string.
func (w *world) sub(s string) string {
	return strings.NewReplacer("{root}", w.root, "{work}", w.work).Replace(s)
}

// environ is the child environment of this world.
func (w *world) environ() []string {
	return append([]string{"PATH=" + w.bin, "HOME=" + w.root, "TMPDIR=" + w.tmp, "LC_ALL=C", "STUB_LOG=" + w.log}, w.extraEnv...)
}

// write creates a file under the root (parents included).
func (w *world) write(rel, body string) {
	w.t.Helper()
	p := w.root + "/" + rel
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

// ran is the observable result of one run.
type ran struct {
	out, err string
	rc       int
	tree     string
}

// goRun runs the Go command in process in w.
func (w *world) goRun(args []string, adjust ...func(*Deps)) ran {
	w.t.Helper()
	var out, errb bytes.Buffer
	environ := w.environ()
	env := map[string]string{}
	for _, kv := range environ {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	pr := probe.New(environ, w.work)
	d := Deps{
		Out: &out, Err: &errb, Env: func(k string) string { return env[k] }, Environ: environ, Cwd: w.work, TmpDir: w.tmp,
		Look: pr.LookPath, IsExec: pr.IsExec, ProbeTimeout: DefaultProbeTimeout, EngineTimeout: DefaultEngineTimeout, Procs: 4,
	}
	for _, f := range adjust {
		f(&d)
	}
	rc := Execute(args, d)
	return ran{out: w.norm(out.String()), err: w.norm(errb.String()), rc: rc, tree: w.snapshot()}
}

// tmpName is a mktemp name: the characters differ per run.
var tmpName = regexp.MustCompile(`tmp\.[A-Za-z0-9]+`)

// norm makes a result comparable across worlds: the world's root and the temporary names are replaced.
func (w *world) norm(s string) string {
	s = strings.ReplaceAll(s, w.root, "<R>")
	return tmpName.ReplaceAllString(s, "tmp.<X>")
}

// snapshot lists everything the run may have written: the working directory, TMPDIR and the stub log (its lines
// sorted, because OCR pages run in parallel), with modes and contents.
func (w *world) snapshot() string {
	var lines []string
	for _, base := range []string{w.work, w.tmp} {
		_ = filepath.Walk(base, func(p string, fi os.FileInfo, err error) error {
			if err != nil || p == base {
				return nil
			}
			rel := strings.TrimPrefix(p, w.root+"/")
			switch {
			case fi.Mode()&os.ModeSymlink != 0:
				tgt, _ := os.Readlink(p)
				lines = append(lines, rel+"\t-> "+tgt)
			case fi.IsDir():
				lines = append(lines, rel+"/\t"+fi.Mode().Perm().String())
			default:
				b, _ := os.ReadFile(p)
				lines = append(lines, rel+"\t"+fi.Mode().Perm().String()+"\t"+strings.ReplaceAll(string(b), "\n", "\\n"))
			}
			return nil
		})
	}
	b, _ := os.ReadFile(w.log)
	logLines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	sort.Strings(logLines)
	for _, l := range logLines {
		lines = append(lines, "LOG\t"+l)
	}
	sort.Strings(lines)
	return w.norm(strings.Join(lines, "\n"))
}

// alive reports whether a process still exists (signal 0).
func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// waitGone polls until the process is gone or the limit passes.
func waitGone(pid int, limit time.Duration) bool {
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		if !alive(pid) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return !alive(pid)
}

func withoutHome(env []string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "HOME=") {
			out = append(out, kv)
		}
	}
	return out
}
