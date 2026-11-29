//go:build linux

package proc

import (
	"os/exec"
	"syscall"
)

// BindToParent makes the kernel SIGKILL cmd's process when its parent dies (PR_SET_PDEATHSIG), so the child cannot
// outlive a parent that was itself killed with SIGKILL and so never ran any cleanup. Call it before Start; it keeps
// whatever else SysProcAttr already holds (SetNewGroup's Setpgid).
//
// What it does not cover:
//   - it reaches the direct child only: a grandchild keeps running (stopping the group is the job of StopGroup, which a
//     killed parent never runs), and one that left the group (setsid, setpgid) escapes StopGroup too;
//   - the "parent" is the OS THREAD that forked the child, not the process: the caller must stay on that thread for the
//     child's whole life (runtime.LockOSThread around Start and Wait), or the Go runtime may retire the thread and the
//     kernel then kills a child whose parent is alive (golang/go#27505);
//   - a set-user-id / set-group-id program loses the signal, and the signal is cleared by exec of such a binary.
func BindToParent(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
}
