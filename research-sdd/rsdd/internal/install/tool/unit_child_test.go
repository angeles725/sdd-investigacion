//go:build unix

package tool

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// Guards of the process bound: every child gets a timeout, a joint output cap, the run's environment and the working
// directory, and a child that outlives its bound is stopped as a whole group and counts as failed.

func okRunner() *fakeRunner {
	return &fakeRunner{answer: func(proc.Spec) (proc.Result, error) { return proc.Result{}, nil }}
}

func TestEverySpecCarriesItsBound(t *testing.T) {
	dir := t.TempDir()
	env := map[string]string{"PATH": "/p", "HOME": dir, "RESEARCH_SDD_TOOL_HOME": dir + "/th", "TMPDIR": dir}
	s, _, _ := stdio(t, env, dir)
	f := okRunner()
	// jadx without brew goes through sudo: the `sudo -n true` probe is quick, the install is not
	if rc := newTool(s, options{runner: f}, progName, false).sudoN("apt-get", "install"); rc != 0 {
		t.Fatalf("sudoN = %d", rc)
	}
	if len(f.specs) != 2 || f.specs[0].Timeout != time.Minute || f.specs[1].Timeout != 2*time.Hour {
		t.Fatalf("bounds = %v", f.specs)
	}
	for _, sp := range f.specs {
		if sp.MaxBytes != maxOutput || sp.Dir != dir || len(sp.Env) != len(env) || sp.Grace != 0 {
			t.Errorf("spec %+v lacks the cap, the cwd or the environment", sp)
		}
	}
	// the override replaces both bounds
	env[timeoutVar] = "7"
	s, _, _ = stdio(t, env, dir)
	f = okRunner()
	newTool(s, options{runner: f}, progName, false).sudoN("apt-get")
	if f.specs[0].Timeout != 7*time.Second || f.specs[1].Timeout != 7*time.Second {
		t.Errorf("override bounds = %v %v", f.specs[0].Timeout, f.specs[1].Timeout)
	}
}

func TestTimeoutOverrideValues(t *testing.T) {
	for v, want := range map[string]struct {
		install time.Duration
		notice  bool
	}{
		"": {installLimit, false}, "1": {time.Second, false}, "0045": {45 * time.Second, false},
		"0": {installLimit, true}, "-3": {installLimit, true}, "1.5": {installLimit, true}, "soon": {installLimit, true}, " 5": {installLimit, true},
		"99999999999999999999": {installLimit, true}, "2147483648": {2147483648 * time.Second, false}, "2147483649": {installLimit, true},
		"7200": {2 * time.Hour, false},
	} {
		s, _, errs := stdio(t, map[string]string{timeoutVar: v}, "/w")
		got := newTool(s, options{}, progName, false).limits
		if got.install != want.install || (want.notice != strings.Contains(errs.String(), "notice")) {
			t.Errorf("%q: install bound %v notice %q, want %v notice=%v", v, got.install, errs.String(), want.install, want.notice)
		}
		if v != "" && !want.notice && got.quick != got.install {
			t.Errorf("%q: the override must replace the quick bound too", v)
		}
	}
}

func TestChildStatusMapping(t *testing.T) {
	s, _, errs := stdio(t, map[string]string{}, "/w")
	tl := newTool(s, options{}, "p", false)
	cases := []struct {
		name   string
		res    proc.Result
		err    error
		rc     int
		nf     bool
		stderr string
	}{
		{"exit", proc.Result{ReturnCode: 7}, nil, 7, false, ""},
		{"signal", proc.Result{ReturnCode: -9}, nil, 137, false, ""},
		{"timeout", proc.Result{Reason: proc.ReasonTimeout}, nil, 124, false, "p: x stopped (timeout after 2m0s)\n"},
		{"cap", proc.Result{Reason: proc.ReasonOutputCap}, nil, 124, false, "p: x stopped (output-cap after 2m0s)\n"},
		{"missing", proc.Result{}, &proc.SpawnError{Path: "x", Err: os.ErrNotExist}, 127, true, ""},
		{"not executable", proc.Result{}, &proc.SpawnError{Path: "x", Err: os.ErrPermission}, 126, false, ""},
		{"refused stop", proc.Result{}, proc.ErrInvalidSpec, 1, false, "p: x: proc: invalid spec\n"},
	}
	for _, c := range cases {
		errs.Reset()
		got := tl.finish("x", 2*time.Minute, c.res, c.err)
		if got.rc != c.rc || got.notFound != c.nf || errs.String() != c.stderr {
			t.Errorf("%s: rc %d notFound %v stderr %q, want %d %v %q", c.name, got.rc, got.notFound, errs.String(), c.rc, c.nf, c.stderr)
		}
	}
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// pidOf waits for the stub to write its grandchild's pid.
func pidOf(t *testing.T, path string) int {
	t.Helper()
	for i := 0; i < 200; i++ {
		if b, err := os.ReadFile(path); err == nil && strings.HasSuffix(string(b), "\n") {
			n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
			return n
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the stub never recorded its grandchild")
	return 0
}

func waitDead(t *testing.T, pid int) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if !alive(pid) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("process %d survived the stop of its group", pid)
}

// The stub sleeps and leaves a sleeping grandchild; the bound must stop the leader AND the grandchild, and the step
// must count as failed (exit 4, a failed row), never hang.
func TestAnInstallerThatOutlivesItsBoundIsStoppedAsAGroup(t *testing.T) {
	forkMu.Lock()
	w := newWorld(t)
	w.link("sleep")
	pidFile := w.root + "/grandchild.pid"
	w.stub("brew", 0, "sleep 60 & echo $! > '"+pidFile+".tmp'; mv '"+pidFile+".tmp' '"+pidFile+"'; wait")
	w.setenv(timeoutVar, "1")
	forkMu.Unlock()
	forkMu.RLock()
	defer forkMu.RUnlock()
	start := time.Now()
	got := w.golang("yara")
	if got.RC != 4 || !strings.Contains(got.Err, "brew stopped (timeout after 1s)") || !strings.Contains(got.Files, "| yara | `brew yara` | failed |") {
		t.Errorf("rc %d stderr %q files %q", got.RC, got.Err, got.Files)
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("the run took %v: the bound did not stop the installer", d)
	}
	waitDead(t, pidOf(t, pidFile))
}

// sha256sum is the one child that reads a stdin, run by RunStdin: it has the same bound and the same group stop.
func TestAChecksumThatHangsIsStoppedAsAGroup(t *testing.T) {
	forkMu.Lock()
	w := newWorld(t)
	w.link("sleep")
	pidFile := w.root + "/grandchild.pid"
	w.stub("curl", 0, writeDest)
	w.stub("sha256sum", 0, "sleep 60 & echo $! > '"+pidFile+".tmp'; mv '"+pidFile+".tmp' '"+pidFile+"'; wait")
	w.setenv(timeoutVar, "1")
	forkMu.Unlock()
	forkMu.RLock()
	defer forkMu.RUnlock()
	got := w.golang("cfr")
	if got.RC != 4 || !strings.Contains(got.Err, "sha256sum stopped (timeout after 1s)") || !strings.Contains(got.Files, "sha256 mismatch") {
		t.Errorf("rc %d stderr %q", got.RC, got.Err)
	}
	waitDead(t, pidOf(t, pidFile))
	if strings.Contains(got.Files, "F 0600 tmp/tmp.") || strings.Contains(got.Files, "cfr.jar") {
		t.Errorf("a temp file leaked or the jar was installed: %q", got.Files)
	}
}
