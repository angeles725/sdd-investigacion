package flakehunt

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// suiteEnv is the environment a suite sees: the hunt's, minus the CI token (it is for gh only: a suite under test
// must not see or leak it), with its own TMPDIR and the run and suite names.
func suiteEnv(env []string, tmp string, run int64, suite string) []string {
	var out []string
	for _, kv := range env {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "GH_TOKEN", "GITHUB_TOKEN", "TMPDIR", "FLAKE_HUNT_RUN", "FLAKE_HUNT_SUITE":
		default:
			out = append(out, kv)
		}
	}
	return append(out, "TMPDIR="+tmp, "FLAKE_HUNT_RUN="+strconv.FormatInt(run, 10), "FLAKE_HUNT_SUITE="+suite)
}

// command is the suite's command line: node for *.test.mjs (never --prove-teeth, as in run-all.sh), bash otherwise.
func (p *plan) command(suite, path string) []string {
	if strings.HasSuffix(suite, ".test.mjs") {
		return []string{p.tools["node"], path}
	}
	argv := []string{p.tools["bash"], path}
	if p.o.prove {
		argv = append(argv, "--prove-teeth")
	}
	return argv
}

// maxBoundSeconds is the most seconds a bound can hold before it is as good as none.
const maxBoundSeconds = int64(time.Duration(1<<62) / time.Second)

// bound is the suite bound as a duration (a bound beyond what a Duration holds is as good as none).
func bound(seconds int64) time.Duration {
	if seconds > maxBoundSeconds {
		return time.Duration(1 << 62)
	}
	return time.Duration(seconds) * time.Second
}

// execSuite runs argv in the repo with stdout and stderr in one log, as the leader of a new process group, bounded by
// limit. The bound and an interrupt stop the whole group (TERM, then KILL after grace), never by name.
func execSuite(argv, env []string, dir, log string, limit time.Duration, sig <-chan os.Signal, grace time.Duration) suiteRun {
	f, err := os.OpenFile(log, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return suiteRun{rc: 1}
	}
	defer f.Close()
	cmd := &exec.Cmd{Path: argv[0], Args: argv, Dir: dir, Env: env, Stdout: f, Stderr: f}
	ownGroup(cmd, false)
	if err := cmd.Start(); err != nil {
		return suiteRun{rc: 127}
	}
	w := &worker{pid: cmd.Process.Pid, leader: cmd.Process, done: make(chan struct{})}
	w.grp.record(w.pid)
	go func() { _ = cmd.Wait(); close(w.done) }()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	var r suiteRun
	select {
	case <-w.done:
	case <-timer.C:
		r.timedOut = true
		stopGroups([]*worker{w}, grace)
	case s := <-sig:
		r.interrupted = s
		stopGroups([]*worker{w}, grace)
	}
	w.reap(grace)
	r.rc = exitCode(cmd.ProcessState)
	if r.timedOut {
		r.rc = timeoutRC
	}
	return r
}

// exitCode is the shell's $?: the exit status, or 128 plus the signal that killed the process.
func exitCode(ps *os.ProcessState) int {
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal())
	}
	return ps.ExitCode()
}
