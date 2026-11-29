//go:build unix

package kitmaint

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Flock is `flock -w SECONDS fd`: an exclusive lock on f, polled every 50 ms for at most SECONDS seconds (0 tries
// once). It reports whether the lock was taken.
func Flock(f *os.File, seconds int, sleep func(time.Duration)) bool {
	return FlockWait(f, seconds, sleep) == nil
}

// FlockWait is Flock that says why it gave up: nil when the lock was taken, ErrLockHeld when it stayed held for
// the whole wait, otherwise the system error of the lock call (so a caller can tell "busy" from "cannot lock").
func FlockWait(f *os.File, seconds int, sleep func(time.Duration)) error {
	const step = 50 * time.Millisecond
	for waited := time.Duration(0); ; waited += step {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return nil
		}
		if !retryable(err) {
			return err
		}
		if waited >= time.Duration(seconds)*time.Second {
			return ErrLockHeld
		}
		sleep(step)
	}
}

// ProcAttr puts the command in its own process group so a signal reaches whatever it started.
func ProcAttr(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// SignalGroup sends TERM (KILL when kill) to the command's process group.
func SignalGroup(c *exec.Cmd, kill bool) {
	sig := syscall.SIGTERM
	if kill {
		sig = syscall.SIGKILL
	}
	if c.Process != nil {
		_ = syscall.Kill(-c.Process.Pid, sig)
	}
}

// retryable is a non-blocking flock that failed only because the lock is held (or the call was interrupted): the
// poll goes on. Any other error ends it.
func retryable(err error) bool { return err == syscall.EWOULDBLOCK || err == syscall.EINTR }

// ExitCode is the shell's code for a finished child: the status, or 128+N for signal N.
func ExitCode(ps *os.ProcessState) int {
	if ps == nil {
		return 127
	}
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal())
	}
	return ps.ExitCode()
}
