package pdf

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// Every child is bounded: a timeout and an output cap, both ending the child's whole process group by its
// recorded id (core/proc). The legacy script had neither, so none of this has a legacy side.

var hangEnv = []string{"STUB_HANG_MARKER={root}/hang.marker", "STUB_HANG_PIDFILE={root}/hang.pid", "STUB_LOCK={root}/lock"}

func hungPid(t *testing.T, w *world) int {
	t.Helper()
	if _, err := os.Stat(w.root + "/hang.marker"); err != nil {
		t.Fatalf("the stub never started: %v", err)
	}
	b, err := os.ReadFile(w.root + "/hang.pid")
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

func TestAProbeThatHangsIsKilledWithItsGroupAndTheRunContinues(t *testing.T) {
	t.Parallel()
	w := newWorld(t, scenario{stubs: []string{"pdfinfo-hang"}, env: hangEnv})
	w.extraEnv = append(w.extraEnv, expandAll(hangEnv, w)...)
	start := time.Now()
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) { d.ProbeTimeout = 2 * time.Second })
	if r.rc != 0 || r.err != "extract-pdf: pdfinfo timed out after 2s and was killed\n" || !strings.Contains(r.out, "  pages      : all/\n") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, r.out)
	}
	if time.Since(start) > 10*time.Second {
		t.Errorf("the run took %s: the bound did not stop the child", time.Since(start))
	}
	if pid := hungPid(t, w); !waitGone(pid, 5*time.Second) {
		t.Errorf("the grandchild %d of the hung probe survived: only the stub was stopped", pid)
	}
}

func TestAnEngineThatHangsIsKilledAndTheChainGoesOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t, scenario{probe: "empty", stubs: []string{"marker-hang", "docling"}, env: hangEnv})
	w.extraEnv = append(w.extraEnv, expandAll(hangEnv, w)...)
	r := w.goRun([]string{"-f", "--premium", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) { d.EngineTimeout = 2 * time.Second })
	if r.rc != 0 || r.err != "extract-pdf: marker_single timed out after 2s and was killed\n" || !strings.Contains(r.out, "method     : docling") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, r.out)
	}
	if pid := hungPid(t, w); !waitGone(pid, 5*time.Second) {
		t.Errorf("the grandchild %d of the hung engine survived", pid)
	}
	if strings.Contains("\n"+r.tree, "\ntmp/") {
		t.Errorf("a stopped engine left its temporary directory: %s", r.tree)
	}
}

func TestAHungOcrPageLosesOnlyItsOwnText(t *testing.T) {
	t.Parallel()
	w := newWorld(t, scenario{stubs: []string{"pdftoppm3", "tesseract-hang2"}, env: hangEnv})
	w.extraEnv = append(w.extraEnv, expandAll(hangEnv, w)...)
	r := w.goRun([]string{"--engine", "tesseract", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) { d.EngineTimeout = 2 * time.Second })
	b, _ := os.ReadFile(w.work + "/o.md")
	if r.rc != 0 || r.err != "extract-pdf: tesseract timed out after 2s and was killed\n" ||
		!strings.Contains(string(b), "TEXT of pg-1.pgm") || strings.Contains(string(b), "pg-2") || !strings.Contains(string(b), "TEXT of pg-3.pgm") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, b)
	}
	if pid := hungPid(t, w); !waitGone(pid, 5*time.Second) {
		t.Errorf("the grandchild %d of the hung page survived", pid)
	}
}

func TestTheOcrPagesRunAtMostProcsAtATime(t *testing.T) {
	t.Parallel()
	run := func(procs int) (string, string) {
		w := newWorld(t, scenario{stubs: []string{"pdfinfo-12", "pdftoppm12", "tesseract-slow"}, env: hangEnv})
		w.extraEnv = append(w.extraEnv, expandAll(hangEnv, w)...)
		r := w.goRun([]string{"--engine", "tesseract", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) { d.Procs = procs })
		b, _ := os.ReadFile(w.work + "/o.md")
		return r.tree, string(b)
	}
	for _, procs := range []int{1, 0, -3} { // a count below one is one
		tree, md := run(procs)
		if strings.Contains(tree, "OVERLAP") || strings.Count(md, "<!-- ===== p.") != 12 {
			t.Errorf("procs=%d: pages overlapped or were lost (%d anchors)\n%s", procs, strings.Count(md, "<!-- ===== p."), tree)
		}
	}
	if tree, _ := run(4); !strings.Contains(tree, "OVERLAP") {
		t.Error("with four at a time no two pages ran together: the pages are not read in parallel")
	}
}

func execResult(res proc.Result, err error) func(proc.Spec) (proc.Result, error) {
	return func(proc.Spec) (proc.Result, error) { return res, err }
}

func TestAChildThatPrintsPastTheCapIsReportedAndCountsAsAbsent(t *testing.T) {
	w := newWorld(t, scenario{})
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) {
		d.Exec = execResult(proc.Result{Reason: proc.ReasonOutputCap, Stdout: []byte("Pages: 9\n")}, nil)
	})
	want := "extract-pdf: pdfinfo printed more than 536870912 bytes and was killed\n"
	if r.rc != 0 || !strings.HasPrefix(r.err, want) || !strings.Contains(r.out, "pages      : all/\n") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, r.out)
	}
}

func TestAChildThatCannotBeStoppedIsReportedAndCountsAsAbsent(t *testing.T) {
	w := newWorld(t, scenario{})
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) {
		d.Exec = execResult(proc.Result{}, errors.New("group refused"))
	})
	if !strings.HasPrefix(r.err, "extract-pdf: pdfinfo could not be stopped cleanly: group refused\n") || !strings.Contains(r.out, "pages      : all/\n") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, r.out)
	}
}

func TestAChildThatCannotBeStartedIsSilentLikeTheScriptsHiddenStderr(t *testing.T) {
	w := newWorld(t, scenario{})
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) {
		d.Exec = execResult(proc.Result{}, &proc.SpawnError{Path: "pdfinfo", Err: os.ErrNotExist})
	})
	if r.err != "" || !strings.Contains(r.out, "pages      : all/\n") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, r.out)
	}
}

// TestEveryChildIsBoundedAndStartedWhereTheScriptStartedIt pins the spec of each child through the Exec seam: the
// probes get the probe bound, the extraction tools the engine bound, all run in the caller's directory with the
// caller's environment and the output cap, and the python program travels as `-c`.
func TestEveryChildIsBoundedAndStartedWhereTheScriptStartedIt(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"python"}})
	var specs []proc.Spec
	answers := map[string]string{
		"pdfinfo":  "Pages: 3\n",
		"pdffonts": "h\n-\nf1\nf2\n",
		"pdftotext": "The quick brown fox jumps over the lazy dog. The quick brown fox jumps over the lazy dog. " +
			"The quick brown fox jumps over the lazy dog.\n",
	}
	probeLimit, engineLimit := 11*time.Second, 22*time.Second
	w.goRun([]string{"-f", "-o", "rel/o.md", "-p", "2-3", "in/a.pdf"}, func(d *Deps) {
		d.ProbeTimeout, d.EngineTimeout = probeLimit, engineLimit
		d.Exec = func(s proc.Spec) (proc.Result, error) {
			specs = append(specs, s)
			base := s.Argv[0][strings.LastIndex(s.Argv[0], "/")+1:]
			return proc.Result{Stdout: []byte(answers[base])}, nil
		}
	})
	if len(specs) < 4 {
		t.Fatalf("%d children: %+v", len(specs), specs)
	}
	for _, s := range specs {
		if s.Dir != w.work || s.MaxBytes != MaxCapture || strings.Join(s.Env, "\x00") != strings.Join(w.environ(), "\x00") {
			t.Errorf("%v: dir=%q max=%d env=%v", s.Argv[:1], s.Dir, s.MaxBytes, s.Env)
		}
	}
	for i, probe := range [][]string{{"pdfinfo", w.work + "/in/a.pdf"}, {"pdffonts", w.work + "/in/a.pdf"}, {"pdftotext", "-f", "1", "-l", "5", w.work + "/in/a.pdf", "-"}} {
		if got := specs[i]; strings.Join(got.Argv, " ") != strings.Join(probe, " ") || got.Timeout != probeLimit {
			t.Errorf("probe %d: %v timeout %s", i, got.Argv, got.Timeout)
		}
	}
	py := specs[3]
	venv := w.root + "/" + defaultVenv + "/bin/python"
	want := []string{venv, "-c", pymupdfSource, w.work + "/in/a.pdf", "rel/o.md", "pymupdf", "9fb8fcd25face14fc79a09d3be691917a16e1b61910a4945a1bd9dd740d7f12f", "3", "2", "3"}
	if strings.Join(py.Argv, "\x00") != strings.Join(want, "\x00") || py.Timeout != engineLimit {
		t.Errorf("python: %v timeout %s", py.Argv[:2], py.Timeout)
	}
}

func TestTheBoundsComeFromTheEnvironmentInWholeSeconds(t *testing.T) {
	env := func(kv map[string]string) cli.Stdio {
		return cli.Stdio{Env: func(k string) string { return kv[k] }, Cwd: "/w"}
	}
	d := ProductionDeps(env(map[string]string{EnvProbeTimeout: "7", EnvEngineTimeout: "9", "TMPDIR": "/scratch", "PATH": "/p"}))
	if d.ProbeTimeout != 7*time.Second || d.EngineTimeout != 9*time.Second || d.TmpDir != "/scratch" || d.Cwd != "/w" || d.Procs < 1 {
		t.Errorf("%+v", d)
	}
	if got := strings.Join(d.Environ, ","); got != "PATH=/p" {
		t.Errorf("a Stdio without an environment must still hand its children a PATH, got %q", got)
	}
	for _, bad := range []string{"", "0", "-5", "abc", "1.5", "9999999999999999999999"} {
		d := ProductionDeps(env(map[string]string{EnvProbeTimeout: bad, EnvEngineTimeout: bad}))
		if d.ProbeTimeout != DefaultProbeTimeout || d.EngineTimeout != DefaultEngineTimeout || d.TmpDir != "/tmp" {
			t.Errorf("%q: %+v", bad, d)
		}
	}
}
