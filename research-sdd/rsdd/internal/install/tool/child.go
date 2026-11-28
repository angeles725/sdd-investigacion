package tool

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// Bounds of a child: an installer may compile for a long time (blutter builds a Dart VM, about 20 minutes), a probe
// must not. RSDD_INSTALL_TOOL_TIMEOUT (seconds) replaces both. The output of a child is discarded or forwarded, so a
// joint cap only stops a runaway one.
const (
	installLimit = 2 * time.Hour
	quickLimit   = time.Minute
	maxOutput    = 32 << 20
)

// timeoutVar is the environment variable that overrides both bounds.
const timeoutVar = "RSDD_INSTALL_TOOL_TIMEOUT"

type limits struct{ install, quick time.Duration }

// parseLimits reads RSDD_INSTALL_TOOL_TIMEOUT: a positive decimal number of seconds. Anything else is reported once
// and the defaults stay.
func (t *tool) parseLimits() limits {
	l := limits{install: installLimit, quick: quickLimit}
	v := t.env.get(timeoutVar)
	if v == "" {
		return l
	}
	if n, ok := shellx.Decimal(v); ok && n > 0 && n <= 1<<31 {
		d := time.Duration(n) * time.Second
		return limits{install: d, quick: d}
	}
	fmt.Fprintf(t.s.Err, "%s: notice: %s must be a positive number of seconds, got '%s'; using %ds\n", t.prog, timeoutVar, v, int(installLimit/time.Second))
	return l
}

// runner starts one child under a bound. proc.Run is the real one; a test may replace it.
type runner interface {
	Run(spec proc.Spec) (proc.Result, error)
	// RunStdin is Run with the child's standard input fed from stdin.
	RunStdin(spec proc.Spec, stdin string) (proc.Result, error)
}

type procRunner struct{}

func (procRunner) Run(spec proc.Spec) (proc.Result, error) { return proc.Run(spec) }

// child is how a finished child looks to the script: its status as `$?` saw it, its two streams, and whether it
// could not be found (bash prints `command not found` for that when stderr was not redirected).
type child struct {
	rc       int
	out, err []byte
	notFound bool
}

// exec runs argv in the working directory with the run's environment, as the script's `cmd args` did, except that
// the child is bounded (quick selects the probe bound) and reads /dev/null.
func (t *tool) exec(quick bool, stdin *string, argv ...string) child {
	spec := proc.Spec{Argv: argv, Dir: t.s.Cwd, Env: t.env.environ, Timeout: t.limits.install, MaxBytes: maxOutput}
	if quick {
		spec.Timeout = t.limits.quick
	}
	var (
		res proc.Result
		err error
	)
	if stdin != nil {
		path, lerr := t.prober.LookPath(argv[0]) // RunStdin starts a path; the PATH search is the shell's `command -v`
		if lerr != nil {
			return child{rc: 127, notFound: true}
		}
		spec.Argv = append([]string{path}, argv[1:]...)
		res, err = t.run.RunStdin(spec, *stdin)
	} else {
		res, err = t.run.Run(spec)
	}
	return t.finish(argv[0], spec.Timeout, res, err)
}

// finish maps a proc result to the shell's view of the child.
func (t *tool) finish(name string, bound time.Duration, res proc.Result, err error) child {
	var spawn *proc.SpawnError
	if errors.As(err, &spawn) {
		if errors.Is(spawn.Err, exec.ErrNotFound) || errors.Is(spawn.Err, fs.ErrNotExist) {
			return child{rc: 127, notFound: true}
		}
		return child{rc: 126}
	}
	if err != nil {
		fmt.Fprintf(t.s.Err, "%s: %s: %v\n", t.prog, name, err)
		return child{rc: 1}
	}
	if res.Reason != "" {
		fmt.Fprintf(t.s.Err, "%s: %s stopped (%s after %s)\n", t.prog, name, res.Reason, bound)
		return child{rc: 124, out: res.Stdout, err: res.Stderr}
	}
	if res.ReturnCode < 0 { // killed by signal N: the shell's 128+N
		return child{rc: 128 - res.ReturnCode, out: res.Stdout, err: res.Stderr}
	}
	return child{rc: res.ReturnCode, out: res.Stdout, err: res.Stderr}
}

// quiet is `cmd args >/dev/null 2>&1`: only the status is kept.
func (t *tool) quiet(argv ...string) int { return t.exec(false, nil, argv...).rc }

// probeQuiet is quiet under the probe bound.
func (t *tool) probeQuiet(argv ...string) int { return t.exec(true, nil, argv...).rc }

// forwarded is a command whose output the script did not redirect: both streams reach the caller's.
func (t *tool) forwarded(argv ...string) child {
	c := t.exec(false, nil, argv...)
	_, _ = t.s.Out.Write(c.out)
	_, _ = t.s.Err.Write(c.err)
	return c
}
