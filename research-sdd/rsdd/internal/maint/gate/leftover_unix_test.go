//go:build unix

package gate

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// The gate command never outlives `rsdd maint gate` (kit issue #2869): a member it left running holds gate.lock through
// its inherited fd 3, so it is stopped when the command ends, whatever the command's rc.
func TestGateLeavesNothingRunningAfterItEnds(t *testing.T) {
	for _, tail := range []string{"", "; exit 7"} {
		w := kitworld.New(t)
		headRule(w)
		pidFile := w.Dir + "/member"
		r := goRun(w, []string{"--state-dir", w.Dir + "/st", "--cmd", `sleep 300 & echo $! > ` + pidFile + tail, w.Wt, "lbl"})
		if (tail == "") != (r.rc == 0) {
			t.Errorf("tail %q: %+v", tail, r)
		}
		var pid int
		for end := time.Now().Add(10 * time.Second); pid == 0 && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if b, err := os.ReadFile(pidFile); err == nil && strings.HasSuffix(string(b), "\n") {
				pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
			}
		}
		if pid <= 1 {
			t.Fatalf("tail %q: the member never recorded its pid", tail)
		}
		start, _ := proc.Identity(pid)
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			if s, ok := proc.Identity(pid); !ok || s != start {
				break
			}
			if time.Now().After(end) {
				_ = syscall.Kill(pid, syscall.SIGKILL) // the stub this test started, recorded by pid and start time
				t.Errorf("tail %q: the member (pid %d) survived the gate", tail, pid)
				break
			}
		}
	}
}
