//go:build linux

package flakehunt

import (
	"os/exec"
	"syscall"
)

// diesWithParent asks the kernel to send the worker TERM when this process dies, however it dies (a SIGKILL, a test
// binary stopped by its timeout, a mutation run): a busy loop must never outlive the hunt that started it. timeout(1)
// forwards the TERM to its busy loop. The bash tool had no such protection: its EXIT trap does not run on SIGKILL.
func diesWithParent(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGTERM
}
