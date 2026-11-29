//go:build unix

package gate

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitgate"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// A gate waiting for gate.lock says who holds it on stderr (stdout is buffered by rsdd until the command returns, so a
// note there would come too late to explain a wait) at once and then every minute, and the timeout names the holder
// (kit issue #2869). The holder is a second gate run in this process, with a sleeping stub as its command; the waiter
// never starts a command (its lock timeout ends it) and its sleeping is a fake that costs no time.
func TestWaitingGateNamesTheHolderOnStderrAndInTheTimeout(t *testing.T) {
	w := kitworld.New(t)
	headRule(w)
	st := w.Dir + "/st"
	pidFile := w.Dir + "/member"
	sig := make(chan os.Signal, 1)
	holderOut := make(chan result, 1)
	t.Cleanup(func() {
		select {
		case sig <- syscall.SIGTERM:
		default:
		}
	})
	go func() {
		s, o, e := w.Stdio(w.Wt)
		rc := run([]string{"--state-dir", st, "--cmd", `sleep 300 & echo $! > ` + pidFile + `; wait`, w.Wt, "holderlbl"}, s,
			deps{sleep: time.Sleep, notify: func() (<-chan os.Signal, func()) { return sig, func() {} }})
		holderOut <- result{o.String(), e.String(), rc}
	}()
	var member int
	for end := time.Now().Add(10 * time.Second); member == 0 && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if b, err := os.ReadFile(pidFile); err == nil && strings.HasSuffix(string(b), "\n") {
			member, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		}
	}
	if member <= 1 {
		sig <- syscall.SIGTERM
		t.Fatal("the holder never started its command")
	}
	mStart, _ := proc.Identity(member)
	defer func() {
		if s, ok := proc.Identity(member); ok && s == mStart {
			_ = syscall.Kill(member, syscall.SIGKILL) // the stub this test started
		}
	}()

	s, o, e := w.Stdio(w.Wt)
	rc := run([]string{"--state-dir", st, "--lock-timeout", "130", "--cmd", "echo SHOULD-NOT-RUN", w.Wt, "waiterlbl"}, s,
		deps{sleep: func(time.Duration) {}})
	holder := "held by pid " + strconv.Itoa(os.Getpid()) + `, label holderlbl, age [0-9hms]+, command: sleep 300 & echo \$! > ` + regexp.QuoteMeta(pidFile) + `; wait`
	lines := strings.Split(strings.TrimSuffix(e.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("stderr = %q, want a note at 0s, 1m0s and 2m0s", e.String())
	}
	for i, at := range []string{"0s", "1m0s", "2m0s"} {
		want := "^kit-gate: waiting for " + regexp.QuoteMeta(st) + `/gate\.lock \(waited ` + at + ` of 130s\): ` + holder + "$"
		if !regexp.MustCompile(want).MatchString(lines[i]) {
			t.Errorf("note %d = %q, want %s", i, lines[i], want)
		}
	}
	wantOut := "^kit-gate: gate-lock-timeout: could not take " + regexp.QuoteMeta(st) + `/gate\.lock within 130s: ` + holder + "\n$"
	if rc != 22 || !regexp.MustCompile(wantOut).MatchString(o.String()) {
		t.Errorf("rc=%d out=%q, want %s", rc, o.String(), wantOut)
	}

	// the holder is stopped through its signal source; releasing the lock removes the record
	sig <- syscall.SIGTERM
	select {
	case h := <-holderOut:
		if h.rc != 16 {
			t.Errorf("holder: %+v", h)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the holder did not end")
	}
	if _, err := os.Stat(kitgate.OwnerFile(st)); err == nil {
		t.Error("the owner record outlives the gate that wrote it")
	}
}
