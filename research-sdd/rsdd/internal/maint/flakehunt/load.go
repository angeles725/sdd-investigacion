package flakehunt

import (
	"os"
	"os/exec"
	"time"
)

// worker is one busy loop: `timeout <load-timeout> bash -c 'while :; do :; done' kit-flake-hunt-load:<out>` in its own
// process group. It is stopped by that recorded group, never by name.
type worker struct {
	pid    int
	leader *os.Process // the recorded child itself: the last resort when the group guard refused to signal
	grp    pgroup
	done   chan struct{}
}

// loader is the synthetic CPU load of a hunt.
type loader struct{ workers []*worker }

// startLoad starts n workers. A worker that cannot be started is a dead worker (the bash backgrounded a command that
// failed): the hunt reads it as expired load before its first suite, never as an unloaded run.
//
// The count is bounded twice: prepare refuses a --load above maxLoad, and this loop stops at maxLoad whatever the
// plan says (a mutation run once turned its own bound into an endless loop that started hundreds of busy loops).
func startLoad(p *plan, env []string, cwd string) *loader {
	l := &loader{}
	tag := "kit-flake-hunt-load:" + p.out
	for i := int64(0); i < p.loadN; i++ {
		if len(l.workers) >= maxLoad {
			break
		}
		w := &worker{done: make(chan struct{})}
		l.workers = append(l.workers, w)
		cmd := &exec.Cmd{Path: p.tools["timeout"], Dir: cwd, Env: env,
			Args: []string{"timeout", p.loadTimeout, "bash", "-c", "while :; do :; done", tag}}
		ownGroup(cmd, true)
		if err := cmd.Start(); err != nil {
			close(w.done)
			continue
		}
		w.pid, w.leader = cmd.Process.Pid, cmd.Process
		w.grp.record(w.pid)
		go func() { _ = cmd.Wait(); close(w.done) }()
	}
	return l
}

// alive is `load_alive`: every worker is still running (a finished timeout is reaped, so it is gone).
func (l *loader) alive() bool {
	for _, w := range l.workers {
		select {
		case <-w.done:
			return false
		default:
		}
	}
	return true
}

// stop ends every worker: TERM to each recorded group, up to grace for the groups to empty, then KILL.
func (l *loader) stop(grace time.Duration) {
	var groups []*worker
	for _, w := range l.workers {
		if w.pid > 1 {
			groups = append(groups, w)
		}
	}
	stopGroups(groups, grace)
	for _, w := range groups {
		w.reap(grace)
	}
}

// reap waits for the worker's leader to be gone. A leader still there after the stop (the guard refused to signal its
// group) is killed through its own process handle, so a hunt never waits forever on a child it started.
func (w *worker) reap(grace time.Duration) {
	select {
	case <-w.done:
	case <-time.After(grace):
		_ = w.leader.Kill()
		<-w.done
	}
}

// stopGroups sends TERM to each group and, if a group is still alive after grace, KILL. Every signal goes through
// core/proc's guard (a recorded group of the child, never the caller's own, never <= 1).
func stopGroups(ws []*worker, grace time.Duration) {
	for _, hard := range []bool{false, true} {
		for _, w := range ws {
			w.grp.stop(w.pid, hard)
		}
		waitEmpty(ws, grace)
	}
}

// waitEmpty polls until no group has a member left or grace runs out.
func waitEmpty(ws []*worker, grace time.Duration) {
	expired := time.After(grace)
	for {
		alive := false
		for _, w := range ws {
			alive = alive || groupAlive(w.pid)
		}
		if !alive {
			return
		}
		select {
		case <-expired:
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
}
