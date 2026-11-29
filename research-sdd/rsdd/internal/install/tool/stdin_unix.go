//go:build unix

package tool

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// RunStdin is proc.Run with a stdin, which core/proc does not offer: the same new process group recorded right after
// Start, the same bound, the same TERM then KILL of that recorded group only. spec.Argv[0] is already a path (the
// caller resolved it). When core/proc.Spec grows a Stdin this file goes away.
func (procRunner) RunStdin(spec proc.Spec, stdin string) (proc.Result, error) {
	var out, errb bytes.Buffer
	cmd := exec.Command(spec.Argv[0], spec.Argv[1:]...)
	cmd.Dir, cmd.Env, cmd.Stdin = spec.Dir, spec.Env, strings.NewReader(stdin)
	cmd.Stdout, cmd.Stderr = &capped{b: &out, max: spec.MaxBytes}, &capped{b: &errb, max: spec.MaxBytes}
	cmd.WaitDelay = proc.DefaultGrace // a descendant that kept a pipe open cannot hold Wait forever
	proc.SetNewGroup(cmd)
	if err := cmd.Start(); err != nil {
		return proc.Result{}, &proc.SpawnError{Path: spec.Argv[0], Err: err}
	}
	var g proc.Group
	g.Record(cmd.Process.Pid)
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	res := proc.Result{}
	var stopErr error
	timer := time.NewTimer(spec.Timeout)
	defer timer.Stop()
	select {
	case <-exited:
	case <-timer.C:
		res.Reason = proc.ReasonTimeout
		stopErr = stopGroup(&g, cmd.Process.Pid, exited)
		_ = cmd.Process.Kill() // the leader only; after a clean stop it is gone and this is a no-op
		<-exited
	}
	res.Stdout, res.Stderr = out.Bytes(), errb.Bytes()
	res.ReturnCode = cmd.ProcessState.ExitCode()
	if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		res.ReturnCode = -int(ws.Signal())
	}
	return res, stopErr
}

// stopGroup is TERM, a grace, KILL, a grace, against the group recorded at Start and nothing else.
func stopGroup(g *proc.Group, pid int, exited <-chan struct{}) error {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGKILL} {
		if err := g.Signal(pid, sig); err != nil {
			if errors.Is(err, proc.ErrGroupGone) {
				return nil
			}
			return err
		}
		select {
		case <-exited:
			return nil
		case <-time.After(proc.DefaultGrace):
		}
	}
	return nil
}

// capped keeps the first max bytes and drops the rest, never failing the child's writes.
type capped struct {
	b   *bytes.Buffer
	max int
}

func (c *capped) Write(p []byte) (int, error) {
	c.b.Write(p[:min(len(p), max(c.max-c.b.Len(), 0))])
	return len(p), nil
}
