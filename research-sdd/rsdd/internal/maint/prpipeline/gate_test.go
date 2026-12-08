package prpipeline

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitgate"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// The gate lock is taken in process, so the bash suite's `flock` shim cases live here: a held lock is the real thing.
func TestGateLockTimeoutIsNotAGateFailure(t *testing.T) {
	w := kitworld.New(t)
	happy(w)
	if err := os.MkdirAll(w.Dir+"/st", 0o755); err != nil {
		t.Fatal(err)
	}
	held, err := os.OpenFile(w.Dir+"/st/gate.lock", os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if !kitmaint.Flock(held, 0, time.Sleep) {
		t.Fatal("cannot hold the lock")
	}
	r := goRun(t, w, []string{"--state-dir", w.Dir + "/st", "--gate-cmd", `echo GATE-RAN >> "$SHIM_STATE/calls.log"`, w.Wt, "7", "b"}, "KIT_GATE_LOCK_TIMEOUT=0")
	if r.rc != 22 || !strings.HasSuffix(r.out, "kit-pr-pipeline: gate-lock-timeout: #7: another gate holds the lock; re-run when it finishes\n") {
		t.Errorf("%+v", r)
	}
	if strings.Contains(w.Calls(), "GATE-RAN") || strings.Contains(w.Calls(), "gh pr checks") {
		t.Errorf("neither the gate nor CI may run: %q", w.Calls())
	}
}

func TestBadLockTimeoutKnobIsAGateUsageError(t *testing.T) {
	w := kitworld.New(t)
	happy(w)
	r := goRun(t, w, []string{"--state-dir", w.Dir + "/st", w.Wt, "7", "b"}, "KIT_GATE_LOCK_TIMEOUT=x")
	if r.rc != 2 || !strings.HasSuffix(r.out, "kit-pr-pipeline: usage: #7: kit-gate.sh rejected its arguments\n") || strings.Contains(w.Calls(), "gh pr checks") {
		t.Errorf("%+v", r)
	}
}

// The pipeline waiting for gate.lock says who holds it on stderr, at once and then every minute, and its gate-lock-timeout
// names the holder (kit issue #2869); the typed line of the pipeline itself stays what it was.
func TestGateLockWaitNamesTheHolder(t *testing.T) {
	w := kitworld.New(t)
	happy(w)
	st := w.Dir + "/st"
	if err := os.MkdirAll(st, 0o755); err != nil {
		t.Fatal(err)
	}
	held, err := os.OpenFile(st+"/gate.lock", os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if !kitmaint.Flock(held, 0, time.Sleep) {
		t.Fatal("cannot hold the lock")
	}
	start, _ := proc.Identity(os.Getpid())
	if err := kitgate.PutOwner(st, kitgate.Owner{Pid: os.Getpid(), Start: start, Label: "pr9", Cmd: "run-all", Since: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	r := goRun(t, w, []string{"--state-dir", st, "--gate-cmd", "true", w.Wt, "7", "b"}, "KIT_GATE_LOCK_TIMEOUT=70")
	who := "held by pid " + strconv.Itoa(os.Getpid()) + ", label pr9, age "
	if r.rc != 22 || !strings.HasSuffix(r.out, "kit-pr-pipeline: gate-lock-timeout: #7: another gate holds the lock; re-run when it finishes\n") ||
		!strings.Contains(r.out, "kit-gate: gate-lock-timeout: could not take "+st+"/gate.lock within 70s: "+who) {
		t.Errorf("%+v", r)
	}
	notes := strings.Split(strings.TrimSuffix(r.err, "\n"), "\n")
	if len(notes) != 2 || !strings.HasPrefix(notes[0], "kit-gate: waiting for "+st+"/gate.lock (waited 0s of 70s): "+who) ||
		!strings.HasPrefix(notes[1], "kit-gate: waiting for "+st+"/gate.lock (waited 1m0s of 70s): "+who) {
		t.Errorf("stderr = %q", r.err)
	}
}
