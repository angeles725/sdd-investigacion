//go:build unix

package flakehunt

import (
	"os/exec"
	"syscall"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// pgroup is the process group of one started child, recorded right after Start (core/proc's guard refuses to signal
// anything else: never a group <= 1, never the caller's own, never one that is not the child's).
type pgroup struct{ g proc.Group }

// ownGroup makes cmd the leader of a new process group, so a signal to the group reaches its descendants too. A
// worker also dies with this process (see diesWithParent).
func ownGroup(cmd *exec.Cmd, worker bool) {
	proc.SetNewGroup(cmd)
	if worker {
		diesWithParent(cmd)
	}
}

func (p *pgroup) record(pid int) { p.g.Record(pid) }

// stop sends TERM (or KILL) to the recorded group of pid; a refusal or a group already gone is not an error here.
func (p *pgroup) stop(pid int, hard bool) {
	sig := syscall.SIGTERM
	if hard {
		sig = syscall.SIGKILL
	}
	_ = p.g.Signal(pid, sig)
}

// groupAlive reports whether the group led by pid still has a member.
func groupAlive(pid int) bool { return proc.GroupAlive(pid) }
