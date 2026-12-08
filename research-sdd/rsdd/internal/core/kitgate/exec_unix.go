//go:build unix

package kitgate

import (
	"os/exec"
	"syscall"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// gateGroup is the process group of the gate command, signalled only through core/proc's guard (never a group that is
// not the recorded one, the caller's own, or <= 1).
type gateGroup struct {
	g   proc.Group
	pid int
}

// prepare makes the command lead its own group and, on Linux, dies with this process (proc.BindToParent).
func (x *gateGroup) prepare(c *exec.Cmd) {
	proc.SetNewGroup(c)
	proc.BindToParent(c)
}

// started records the group right after Start, before anything can signal it.
func (x *gateGroup) started(pid int) {
	x.pid = pid
	x.g.Record(pid)
}

// signal sends TERM (KILL when kill) to the group; a group already gone is not an error.
func (x *gateGroup) signal(kill bool) {
	sig := syscall.SIGTERM
	if kill {
		sig = syscall.SIGKILL
	}
	_ = x.g.Signal(x.pid, sig) // the guard refuses a pid that never started (<= 1), so nothing else is signalled
}

// stop is TERM, grace, KILL, grace on whatever is left of the group; it costs nothing when the group is already gone.
func (x *gateGroup) stop(grace time.Duration) {
	_ = proc.StopGroup(&x.g, x.pid, grace)
}
