package pdf

import (
	"io"
	"runtime"
	"strconv"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/probe"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// The bounds of every child process. The legacy script had none: a hung pdfinfo or a stuck OCR held the run for
// ever. A probe is a few seconds of work; an engine can legitimately OCR a book for hours.
const (
	DefaultProbeTimeout  = time.Duration(300_000_000_000)    // 5 minutes
	DefaultEngineTimeout = time.Duration(14_400_000_000_000) // 4 hours
	// MaxCapture bounds what one child may print (stdout and stderr jointly); reaching it stops the child.
	MaxCapture = 512 << 20
)

// Environment variables that move the bounds, in whole seconds.
const (
	EnvProbeTimeout  = "EXTRACT_PDF_PROBE_TIMEOUT"
	EnvEngineTimeout = "EXTRACT_PDF_ENGINE_TIMEOUT"
)

// Deps is everything Execute needs from the world, so a test can run the command in process.
type Deps struct {
	Out, Err io.Writer
	// Env reads one variable of the caller's environment; Environ is the whole of it (KEY=VALUE) and is what
	// children get. Cwd is the working directory relative paths and children use.
	Env     func(string) string
	Environ []string
	Cwd     string
	// TmpDir is where temporary files and directories are made ($TMPDIR, else /tmp, as mktemp does).
	TmpDir string
	// Look is `command -v`; IsExec is `[ -x path ]`.
	Look   func(name string) (string, error)
	IsExec func(path string) bool
	// Exec runs one bounded child (nil: proc.Run).
	Exec func(proc.Spec) (proc.Result, error)
	// ProbeTimeout bounds pdfinfo, pdffonts and the text probe; EngineTimeout every extraction tool.
	ProbeTimeout, EngineTimeout time.Duration
	// Procs is how many OCR pages run at once (nproc).
	Procs int
}

// ProductionDeps builds the Deps of the real command from the process Stdio.
func ProductionDeps(s cli.Stdio) Deps {
	environ := s.Environment()
	if environ == nil { // a Stdio without an environment (a test): the children still need a PATH
		environ = []string{"PATH=" + s.Env("PATH")}
	}
	pr := probe.New(environ, s.Cwd)
	tmp := s.Env("TMPDIR")
	if tmp == "" {
		tmp = "/tmp"
	}
	return Deps{
		Out: s.Out, Err: s.Err, Env: s.Env, Environ: environ, Cwd: s.Cwd, TmpDir: tmp,
		Look: pr.LookPath, IsExec: pr.IsExec,
		ProbeTimeout:  seconds(s.Env(EnvProbeTimeout), DefaultProbeTimeout),
		EngineTimeout: seconds(s.Env(EnvEngineTimeout), DefaultEngineTimeout),
		Procs:         runtime.NumCPU(),
	}
}

// seconds is a positive whole number of seconds, or def.
func seconds(v string, def time.Duration) time.Duration {
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return time.Duration(n) * time.Second
}
