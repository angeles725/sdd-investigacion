// Package kitgate is toolbelt/maint/kit-gate.sh in process (kit issue #2212, Go port): ONE serial full gate under a
// flock on <state>/gate.lock, its output in <state>/gate-<label>.log, the summary lines echoed. `rsdd maint gate` and
// the merge train (`rsdd gate merge-train`) both run it.
package kitgate

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// Tool is the prefix of every line kit-gate prints.
const Tool = "kit-gate"

// The gate commands kit-gate runs with `bash -c` inside the worktree.
const (
	DefaultCmd = "bash research-sdd/toolbelt/tests/run-all.sh -j 4 --prove-teeth"
	SerialCmd  = "bash research-sdd/toolbelt/tests/run-all.sh --prove-teeth"
)

// Typed exit states of kit-gate.
const (
	ExitPassed      = 0
	ExitUsage       = 2
	ExitDegraded    = 3
	ExitGateFailed  = 16
	ExitLockTimeout = 22
)

// The one non-zero exit of a gate command that is not a failure (kit issue #2918): `run-all.sh --impacted <ref>` exits
// ImpactedNoneRC when the diff reaches no suite of its tier, after printing ONE line that starts with
// impactedNonePrefix and ends with impactedNoneSuffix, before any suite runs. tests/run-all.sh owns the words
// (SENTINEL-IMPACTED-NONE); TestRunAllPrintsTheLineTheGateReads pins them to these.
const (
	ImpactedNoneRC     = 3
	impactedNonePrefix = "Impacted: NONE — "
	impactedNoneSuffix = "; 0 suites ran: nothing passed and nothing failed"
)

func (o *Opts) say(format string, a ...any) {
	fmt.Fprintf(o.Out, "%s: %s\n", Tool, fmt.Sprintf(format, a...))
}

func usage(o *Opts, format string, a ...any) Result {
	o.say("usage: "+format, a...)
	return Result{Code: ExitUsage}
}

// Run is kit-gate.sh from the lock-timeout check on; the caller has already validated its own arguments.
func Run(o Opts) Result {
	lockTimeout := o.LockTimeout
	if lockTimeout == "" {
		lockTimeout = DefaultLockTimeout
	}
	if !ValidLockTimeout(lockTimeout) {
		return usage(&o, MsgBadLockTimeout)
	}
	cmd := o.Cmd
	switch {
	case cmd != "":
	case o.Serial:
		cmd = SerialCmd
	default:
		cmd = DefaultCmd
	}
	cwd := o.R.Cwd
	if !kitmaint.IsDir(kitmaint.Abs(cwd, o.Wt)) {
		return usage(&o, "worktree is not a directory: %s", o.Wt)
	}
	if o.Probe != nil && !o.Probe() {
		return Result{Code: ExitDegraded}
	}
	wtPhys, err := kitmaint.ResolveDir(cwd, o.Wt)
	if err != nil {
		return usage(&o, "cannot resolve the worktree")
	}
	state, err := kitmaint.PhysPath(cwd, o.State)
	if err != nil {
		return usage(&o, "cannot resolve --state-dir %s", o.State)
	}
	if kitmaint.Inside(state, wtPhys) {
		return usage(&o, "--state-dir %s is inside the worktree; state never lives in the repo", state)
	}
	if err := os.MkdirAll(state, 0o777); err != nil {
		return usage(&o, "cannot create state dir %s", state)
	}
	lock, err := os.OpenFile(state+"/gate.lock", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return usage(&o, "cannot open the gate lock")
	}
	defer lock.Close()
	if !kitmaint.Flock(lock, lockSeconds(lockTimeout, o.OverflowTriesOnce), o.waitNotes(state, lockTimeout)) {
		// a lock held with no owner record at all (a gate older than the record) keeps the line it always had
		who := ""
		if desc, ok := holder(state, o.now()); ok {
			who = ": " + desc
		}
		o.say("gate-lock-timeout: could not take %s/gate.lock within %ss%s", state, lockTimeout, who)
		return Result{Code: ExitLockTimeout}
	}
	defer takeOwnership(&o, state, cmd)() // runs before the lock is released (defers run last in, first out)
	return runLocked(&o, cmd, wtPhys, state, lock)
}

// runLocked runs the gate command with the lock held and writes the log and the echoed summary.
func runLocked(o *Opts, cmd, wtPhys, state string, lock *os.File) Result {
	log := state + "/gate-" + o.Label + ".log"
	short := strings.TrimRight(o.R.Git(wtPhys, "rev-parse", "--short", "HEAD").Out, "\n")
	if err := os.WriteFile(log, []byte("head "+short+"\n"), 0o666); err != nil {
		return usage(o, "cannot write %s", log)
	}
	rc, interrupted, fail := execGate(o, cmd, wtPhys, log, lock)
	if fail != 0 {
		return Result{Code: fail}
	}
	if interrupted {
		return Result{Code: ExitGateFailed, GateRC: rc, Interrupted: true}
	}
	none := ""
	if data, err := os.ReadFile(log); err == nil {
		none = impactedNone(rc, string(data))
	}
	appendLine(log, fmt.Sprintf("gate rc=%d\n", rc))
	writeSummary(o.Out, log)
	o.say("gate rc=%d log=%s", rc, log)
	if none != "" {
		appendLine(log, fmt.Sprintf("gate verdict=impacted-none (rc %d counted as a pass, 0 suites ran): %s\n", rc, none))
		o.say("impacted-none: gate rc=%d is run-all's typed answer, counted as a pass of the local toolbelt gate (0 suites ran): %s", rc, none)
		return Result{Code: ExitPassed, GateRC: rc, None: none}
	}
	if rc != 0 {
		return Result{Code: ExitGateFailed, GateRC: rc}
	}
	return Result{Code: ExitPassed}
}

// impactedNone returns the reason of run-all's `Impacted: NONE` answer, "" when the gate did not give it. The answer
// is the exit code AND the words together: the command exited ImpactedNoneRC and the LAST line it wrote, ended by a
// newline, is the typed line. Exit 3 is `degraded` almost everywhere in the kit, so a tool that exits 3 for another
// reason (its last line differs), the typed line followed by other output, and the line beside any other exit code
// are all a failed gate. gateLog is the log before the `gate rc=` line: the `head <sha>` line, then the output.
func impactedNone(rc int, gateLog string) string {
	if rc != ImpactedNoneRC {
		return ""
	}
	body, ended := strings.CutSuffix(gateLog, "\n")
	if !ended {
		return ""
	}
	last := body[strings.LastIndexByte(body, '\n')+1:]
	reason, ok := strings.CutPrefix(last, impactedNonePrefix)
	if !ok {
		return ""
	}
	if reason, ok = strings.CutSuffix(reason, impactedNoneSuffix); !ok {
		return ""
	}
	return reason
}

func appendLine(path, line string) {
	if f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0); err == nil {
		_, _ = f.WriteString(line)
		f.Close()
	}
}
