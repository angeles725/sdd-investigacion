//go:build unix

package kitgate

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// hold takes gate.lock in e's state dir for the rest of the test, as another gate process would.
func hold(t *testing.T, e *env) {
	t.Helper()
	if err := os.MkdirAll(e.state, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(e.state, "gate.lock"), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	if !kitmaint.Flock(f, 0, time.Sleep) {
		t.Fatal("cannot hold the lock")
	}
}

// selfRecord is the record of this very process, taken at base-5s.
func selfRecord(base time.Time) Owner {
	start, _ := proc.Identity(os.Getpid())
	return Owner{Pid: os.Getpid(), Start: start, Label: "pr7", Cmd: "bash run-all.sh -j 4 --prove-teeth", Since: base.Add(-5 * time.Second).Unix()}
}

// clocked makes the run's clock and sleeping one fake: a sleep costs nothing and moves the clock.
func clocked(e *env, base time.Time) {
	var slept time.Duration
	e.runner.Now = func() time.Time { return base.Add(slept) }
	e.runner.Sleep = func(d time.Duration) { slept += d }
}

func TestOwnerRecordIsWrittenWhileHeldAndRemovedAfter(t *testing.T) {
	for name, tail := range map[string]string{"pass": "", "fail": "; exit 7"} {
		e := newEnv(t)
		var live bytes.Buffer
		seen := filepath.Join(e.root, "seen")
		cmd := `cp ` + OwnerFile(e.state) + ` ` + seen + tail
		o := e.opts(cmd)
		o.Live = &live
		before := time.Now().Add(-time.Second)
		Run(o)
		var rec Owner
		b, err := os.ReadFile(seen)
		if err != nil || json.Unmarshal(b, &rec) != nil {
			t.Fatalf("%s: the gate command saw no owner record: %v %q", name, err, b)
		}
		start, _ := proc.Identity(os.Getpid())
		if rec.Pid != os.Getpid() || rec.Start != start || start == 0 || rec.Label != "lbl" || rec.Cmd != cmd || rec.Since < before.Unix() || rec.Since > time.Now().Unix() {
			t.Errorf("%s: record = %+v (want pid %d start %d label lbl cmd %q)", name, rec, os.Getpid(), start, cmd)
		}
		if _, err := os.Stat(OwnerFile(e.state)); err == nil {
			t.Errorf("%s: release must remove the owner record", name)
		}
		left, _ := filepath.Glob(filepath.Join(e.state, "*"))
		for i := range left {
			left[i] = filepath.Base(left[i])
		}
		if strings.Join(left, " ") != "gate-lbl.log gate.lock" {
			t.Errorf("%s: state dir holds %v, want only the log and the lock", name, left)
		}
		if live.Len() != 0 {
			t.Errorf("%s: a free lock says nothing while waiting: %q", name, live.String())
		}
	}
}

func TestALosingWaiterLeavesTheHoldersRecordAlone(t *testing.T) {
	e := newEnv(t)
	hold(t, e)
	if err := PutOwner(e.state, selfRecord(time.Now())); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(OwnerFile(e.state))
	o := e.opts("true")
	o.LockTimeout = "0"
	if res := Run(o); res.Code != ExitLockTimeout {
		t.Fatalf("res=%+v", res)
	}
	if got, _ := os.ReadFile(OwnerFile(e.state)); string(got) != string(want) {
		t.Errorf("the record of the holder changed: %q -> %q", want, got)
	}
}

func TestWaitingNamesTheHolderAtOnceThenEveryMinute(t *testing.T) {
	base := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	e := newEnv(t)
	clocked(e, base)
	hold(t, e)
	if err := PutOwner(e.state, selfRecord(base)); err != nil {
		t.Fatal(err)
	}
	var live bytes.Buffer
	o := e.opts("echo SHOULD-NOT-RUN > " + filepath.Join(e.root, "ran"))
	o.LockTimeout, o.Live = "130", &live
	res := Run(o)
	who := "held by pid " + itoa(os.Getpid()) + ", label pr7, age "
	cmd := ", command: bash run-all.sh -j 4 --prove-teeth"
	lock := filepath.Join(e.state, "gate.lock")
	want := "kit-gate: waiting for " + e.state + "/gate.lock (waited 0s of 130s): " + who + "5s" + cmd + "\n" +
		"kit-gate: waiting for " + e.state + "/gate.lock (waited 1m0s of 130s): " + who + "1m5s" + cmd + "\n" +
		"kit-gate: waiting for " + e.state + "/gate.lock (waited 2m0s of 130s): " + who + "2m5s" + cmd + "\n"
	if live.String() != want {
		t.Errorf("notes:\n%s\nwant:\n%s", live.String(), want)
	}
	wantOut := "kit-gate: gate-lock-timeout: could not take " + lock + " within 130s: " + who + "2m15s" + cmd + "\n"
	if res.Code != ExitLockTimeout || e.out.String() != wantOut {
		t.Errorf("res=%+v out=%q, want %q (the timeout names the holder)", res, e.out.String(), wantOut)
	}
	if _, err := os.Stat(filepath.Join(e.root, "ran")); err == nil {
		t.Error("the gate must not run without the lock")
	}
}

// Without Live nothing is said while waiting (the merge train), and the timeout line is the only output.
func TestNoLiveWriterMeansNoNotes(t *testing.T) {
	base := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	e := newEnv(t)
	clocked(e, base)
	hold(t, e)
	if err := PutOwner(e.state, selfRecord(base)); err != nil {
		t.Fatal(err)
	}
	o := e.opts("true")
	o.LockTimeout = "70"
	Run(o)
	if got := strings.Count(e.out.String(), "\n"); got != 1 || !strings.Contains(e.out.String(), "gate-lock-timeout: could not take") {
		t.Errorf("out = %q", e.out.String())
	}
}

// A record is believed only while its process is alive and is still the one that wrote it.
func TestAStaleOrMissingRecordIsNamedAsSuch(t *testing.T) {
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	live := selfRecord(time.Now())
	reused := live
	reused.Start++
	dead := live
	dead.Pid = gone.Process.Pid
	dead.Start = 1
	zero := live
	zero.Pid = 0
	for name, c := range map[string]struct {
		put  func(state string) error
		want string
	}{
		"dead pid":            {func(s string) error { return PutOwner(s, dead) }, "holder unknown (stale record)"},
		"reused pid":          {func(s string) error { return PutOwner(s, reused) }, "holder unknown (stale record)"},
		"no pid":              {func(s string) error { return PutOwner(s, zero) }, "holder unknown (stale record)"},
		"corrupt":             {func(s string) error { return os.WriteFile(OwnerFile(s), []byte("{not json"), 0o644) }, "holder unknown (stale record)"},
		"empty":               {func(s string) error { return os.WriteFile(OwnerFile(s), nil, 0o644) }, "holder unknown (stale record)"},
		"no record":           {func(string) error { return nil }, "holder unknown (no owner record)"},
		"live, no start time": {func(s string) error { r := live; r.Start = 0; return PutOwner(s, r) }, "held by pid "},
	} {
		e := newEnv(t)
		clocked(e, time.Now())
		hold(t, e)
		if err := c.put(e.state); err != nil {
			t.Fatal(err)
		}
		var live bytes.Buffer
		o := e.opts("true")
		o.LockTimeout, o.Live = "1", &live
		Run(o)
		note := "(waited 0s of 1s): " + c.want
		if !strings.Contains(live.String(), note) || strings.Count(live.String(), "\n") != 1 {
			t.Errorf("%s: note %q, want it to contain %q", name, live.String(), note)
		}
		timeout := "within 1s: " + c.want
		if name == "no record" {
			timeout = "within 1s\n" // a lock held with no record at all keeps its old line, byte for byte
		}
		if !strings.Contains(e.out.String(), timeout) {
			t.Errorf("%s: out %q, want it to contain %q", name, e.out.String(), timeout)
		}
	}
}

// The command is shown on one line and cut, so a record cannot spread over the log.
func TestHolderCommandIsOneBoundedLine(t *testing.T) {
	state := t.TempDir()
	rec := selfRecord(time.Now())
	rec.Cmd = "echo a\n\necho " + strings.Repeat("x", 500)
	rec.Label = "pr\n7"
	if err := PutOwner(state, rec); err != nil {
		t.Fatal(err)
	}
	desc, ok := holder(state, time.Now())
	if !ok || strings.Contains(desc, "\n") || !strings.Contains(desc, "label pr 7, ") || !strings.HasSuffix(desc, "...") || len(desc) > 400 {
		t.Errorf("desc = %q", desc)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// PutOwner reports a record it could not put in place and leaves nothing behind.
func TestPutOwnerReportsAFailedRename(t *testing.T) {
	state := t.TempDir()
	if err := os.MkdirAll(filepath.Join(state, ownerName, "occupied"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := PutOwner(state, selfRecord(time.Now())); err == nil {
		t.Error("a record that cannot replace the directory in its place must be an error")
	}
	left, _ := filepath.Glob(filepath.Join(state, "*.tmp"))
	if len(left) != 0 {
		t.Errorf("the temporary file stays behind: %v", left)
	}
}

// The first note is at the first sleep, the next only once a whole noteEvery has been waited, however large the steps.
func TestNotesComeAtTheFirstSleepAndEveryWholeMinute(t *testing.T) {
	var live bytes.Buffer
	e := newEnv(t)
	var slept time.Duration
	e.runner.Sleep = func(d time.Duration) { slept += d }
	o := e.opts("true")
	o.Live = &live
	wait := o.waitNotes(e.state, "999")
	for range 5 {
		wait(30 * time.Second) // waited: 0, 30s, 60s, 90s, 120s
	}
	got := strings.Count(live.String(), "\n")
	if got != 3 || !strings.Contains(live.String(), "(waited 1m0s of 999s)") || strings.Contains(live.String(), "(waited 30s of") || slept != 150*time.Second {
		t.Errorf("notes = %q (want one at 0s, 1m0s, 2m0s), slept %s", live.String(), slept)
	}
}
