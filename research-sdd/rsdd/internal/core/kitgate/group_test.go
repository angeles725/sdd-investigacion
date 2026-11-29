//go:build unix

package kitgate

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// who is a process this test recorded: its pid and the start time that tells it from a later process with the same pid.
type who struct {
	pid   int
	start uint64
}

// readPid waits for a stub child to write its pid (one line) to path; 0 when it never does.
func readPid(path string) int {
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if b, err := os.ReadFile(path); err == nil && strings.HasSuffix(string(b), "\n") {
			pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
			return pid
		}
	}
	return 0
}

// recorded remembers who the pid a stub child wrote to path is. Every process this file starts is found, checked and
// (if the test failed) killed through this record, never by name.
func recorded(t *testing.T, path string) who {
	t.Helper()
	pid := readPid(path)
	if pid <= 1 {
		t.Fatalf("%s never held a pid", path)
	}
	start, _ := proc.Identity(pid)
	w := who{pid, start}
	t.Cleanup(func() {
		if w.alive() {
			_ = syscall.Kill(w.pid, syscall.SIGKILL) // a stub this test started, identified by pid AND start time
		}
	})
	return w
}

func (w who) alive() bool {
	start, ok := proc.Identity(w.pid)
	return ok && start == w.start
}

// gone waits for the process to end (a killed orphan stays a zombie until init reaps it).
func (w who) gone(t *testing.T, what string) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); w.alive(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Errorf("%s (pid %d) survived", what, w.pid)
			return
		}
	}
}

// A member the gate command left running holds the lock (it inherits fd 3), so the gate stops it when the command ends,
// whether the command passed or failed.
func TestGateStopsWhatTheCommandLeftRunning(t *testing.T) {
	for name, tail := range map[string]string{"pass": "", "fail": "; exit 7"} {
		e := newEnv(t)
		member := filepath.Join(e.root, "member")
		o := e.opts(`sleep 300 & echo $! > ` + member + `; echo passed` + tail)
		o.StopLeftovers = true
		res := Run(o)
		if res.Interrupted || (name == "fail") != (res.Code == ExitGateFailed) {
			t.Errorf("%s: res=%+v", name, res)
		}
		recorded(t, member).gone(t, name+": the leftover member")
	}
}

// Without StopLeftovers (the merge train) a leftover member keeps the lock, as it always did: it is what the train's
// tests hold the lock with. The test stops the member itself.
func TestLeftoverKeepsTheLockWithoutStopLeftovers(t *testing.T) {
	e := newEnv(t)
	member := filepath.Join(e.root, "member")
	if res := Run(e.opts(`sleep 300 & echo $! > ` + member)); res.Code != ExitPassed {
		t.Fatalf("res=%+v", res)
	}
	m := recorded(t, member)
	if !m.alive() {
		t.Fatalf("the leftover (pid %d) was stopped although StopLeftovers is off", m.pid)
	}
	lock, err := os.OpenFile(filepath.Join(e.state, "gate.lock"), os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if kitmaint.Flock(lock, 0, time.Sleep) {
		t.Error("the leftover must still hold gate.lock (fd 3 is inherited)")
	}
	_ = syscall.Kill(m.pid, syscall.SIGKILL)
	m.gone(t, "the leftover this test killed")
}

// A member that ignores TERM is KILLed once killGrace has run out; the direct child goes with it.
func TestSignalKillsAMemberThatIgnoresTerm(t *testing.T) {
	defer func(g time.Duration) { killGrace = g }(killGrace)
	killGrace = 300 * time.Millisecond
	e := newEnv(t)
	direct, member := filepath.Join(e.root, "direct"), filepath.Join(e.root, "member")
	sig := make(chan os.Signal, 1)
	o := e.opts(`trap '' TERM; echo $$ > ` + direct + `; sleep 300 & echo $! > ` + member + `; wait`)
	o.Sig, o.StopLeftovers = sig, true
	go func() { readPid(member); sig <- syscall.SIGTERM }()
	res := Run(o)
	if !res.Interrupted || res.Code != ExitGateFailed || res.GateRC != 128+int(syscall.SIGKILL) {
		t.Errorf("res=%+v, want the TERM-proof gate KILLed (rc 137)", res)
	}
	recorded(t, direct).gone(t, "the direct child")
	recorded(t, member).gone(t, "the member")
}

// The pipeline process itself is killed with SIGKILL (a job runner stopping its tree): it runs no cleanup, so the
// kernel must stop the direct gate child. The driver is this test binary running TestDriverHelper.
func TestDriverHelper(t *testing.T) {
	root := os.Getenv("KITGATE_DRIVER_ROOT")
	if root == "" {
		t.Skip("helper of TestKilledDriverTakesItsGateChildWithIt")
	}
	r := &kitmaint.Runner{Env: []string{"PATH=/usr/bin:/bin"}, Cwd: root, Now: time.Now, Err: io.Discard,
		Getenv: func(string) string { return "" }, Sleep: time.Sleep}
	Run(Opts{Out: io.Discard, R: r, Wt: filepath.Join(root, "wt"), Label: "lbl", State: filepath.Join(root, "state"),
		StopLeftovers: true, Cmd: `echo $$ > ` + filepath.Join(root, "direct") + `; sleep 300 & echo $! > ` + filepath.Join(root, "member") + `; wait`})
}

func TestKilledDriverTakesItsGateChildWithIt(t *testing.T) {
	e := newEnv(t)
	var errBuf bytes.Buffer
	drv := exec.Command(os.Args[0], "-test.run=^TestDriverHelper$", "-test.count=1")
	drv.Env = append(os.Environ(), "KITGATE_DRIVER_ROOT="+e.root)
	drv.Stdout, drv.Stderr = &errBuf, &errBuf
	if err := drv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = drv.Process.Kill(); _ = drv.Wait() })
	direct := recorded(t, filepath.Join(e.root, "direct"))
	member := recorded(t, filepath.Join(e.root, "member"))
	if !direct.alive() || !member.alive() {
		t.Fatalf("the gate is not running: direct=%v member=%v driver output %q", direct.alive(), member.alive(), errBuf.String())
	}
	if err := drv.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = drv.Wait()
	direct.gone(t, "the direct gate child of a SIGKILLed driver")
	// Only the direct child is bound to its parent: the member is what a SIGKILL cannot reach (documented in
	// proc.BindToParent), so this test cleans it up itself instead of asserting it survives.
	_ = syscall.Kill(member.pid, syscall.SIGKILL)
	member.gone(t, "the member this test killed")
}
