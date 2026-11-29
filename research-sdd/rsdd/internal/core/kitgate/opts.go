package kitgate

import (
	"io"
	"os"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// Opts is one gate run. Cmd (when set) wins over Serial; LockTimeout is the raw text of --lock-timeout /
// KIT_GATE_LOCK_TIMEOUT ("" is the default 14400 seconds).
type Opts struct {
	Out         io.Writer
	R           *kitmaint.Runner
	Wt, Label   string
	State       string
	Cmd         string
	Serial      bool
	LockTimeout string
	// Probe runs after the worktree is known to exist (kit_probe_deps flock git): false ends the run with the
	// degraded exit, the probe having printed its own line.
	Probe func() bool
	// SilentNoBash leaves out the `kit-gate: degraded: missing runtime dependency: bash` line (exit 3 either way): the
	// merge train never probed for bash and never printed one.
	SilentNoBash bool
	// OverflowTriesOnce reads a lock timeout too long for an int as 0 seconds (one try), as the merge train always
	// did; by default such a timeout waits as long as a lock can be waited for (see lockSeconds).
	OverflowTriesOnce bool
	// StopLeftovers stops, when the gate command ends, whatever it left running in its process group (TERM, then KILL),
	// so nothing outlives the gate while holding gate.lock through its inherited fd 3 (kit issue #2869). `rsdd maint
	// gate` and the pipeline set it. The merge train does not yet: its tests use a leftover as the way to hold the lock.
	StopLeftovers bool
	// Live gets the notes that must be seen while the command runs, before it returns: who holds gate.lock, at the start
	// of a wait and then every minute (kit issue #2869). Out is buffered by rsdd until the command returns, so a caller
	// passes stderr. nil: no notes (the merge train).
	Live io.Writer
	// Sig delivers INT/TERM: the first one is forwarded to the gate's process group (nil: never).
	Sig <-chan os.Signal
}

// Result is the typed exit code plus the gate command's own rc (for ExitGateFailed, and ImpactedNoneRC beside a
// non-empty None) and whether a signal ended the run, in which case the bash tool died with no `gate rc=` line and no
// summary. None is the reason of run-all's `Impacted: NONE` answer, which is a pass: Code is then ExitPassed.
type Result struct {
	Code, GateRC int
	Interrupted  bool
	None         string
}
