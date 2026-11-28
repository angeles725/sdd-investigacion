package pdf

import (
	"errors"
	"fmt"
	"syscall"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// child is what one external tool did: its stdout, and whether it ran to an exit at all (ok is false for a tool
// that could not be started, ran out of time or printed past the capture bound). A tool that exits non-zero has
// ok=true and rc != 0.
type child struct {
	stdout []byte
	rc     int
	ok     bool
}

// run starts argv as the leader of its own process group under a timeout and an output bound, in the caller's
// working directory and environment. Stdin is /dev/null; what the tool prints on stderr is dropped, as the script
// sent it to /dev/null. A tool that is stopped is reported on stderr (the script would have hung); the group is
// signalled only through core/proc, by its recorded process id.
func (j *job) run(argv []string, limit time.Duration) child {
	exec := j.d.Exec
	if exec == nil {
		exec = proc.Run
	}
	res, err := exec(proc.Spec{Argv: argv, Dir: j.d.Cwd, Env: j.d.Environ, Timeout: limit, MaxBytes: MaxCapture})
	var spawn *proc.SpawnError
	tool := shellx.BaseName(argv[0])
	if errors.As(err, &spawn) {
		return child{}
	}
	if err != nil {
		j.notef("%s could not be stopped cleanly: %v", tool, err)
		return child{}
	}
	if res.Reason == proc.ReasonTimeout {
		j.notef("%s timed out after %s and was killed", tool, limit)
		return child{}
	}
	if res.Reason == proc.ReasonOutputCap {
		j.notef("%s printed more than %d bytes and was killed", tool, MaxCapture)
		return child{}
	}
	return child{stdout: res.Stdout, rc: res.ReturnCode, ok: true}
}

// probeRun is run under the probe bound.
func (j *job) probeRun(argv ...string) child { return j.run(argv, j.d.ProbeTimeout) }

// engineRun is run under the extraction bound.
func (j *job) engineRun(argv ...string) child { return j.run(argv, j.d.EngineTimeout) }

// succeeded is the script's `run`: the tool exited 0.
func (c child) succeeded() bool { return c.ok && c.rc == 0 }

// notef writes one line to stderr; OCR pages report from several goroutines.
func (j *job) notef(format string, a ...any) {
	j.mu.Lock()
	defer j.mu.Unlock()
	fmt.Fprintf(j.d.Err, "extract-pdf: "+format+"\n", a...)
}

// errText is the C library's text of an error, as the GNU tools print it ("Permission denied").
func errText(err error) string {
	var en syscall.Errno
	if errors.As(err, &en) {
		s := en.Error()
		if s != "" {
			return string(s[0]&^0x20) + s[1:]
		}
	}
	return err.Error()
}

// rawf writes to stderr without the command's prefix (the messages of mkdir and rm are theirs).
func (j *job) rawf(format string, a ...any) {
	j.mu.Lock()
	defer j.mu.Unlock()
	fmt.Fprintf(j.d.Err, format, a...)
}
