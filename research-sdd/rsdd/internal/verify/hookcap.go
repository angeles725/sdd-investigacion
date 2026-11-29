package verify

import "github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"

// The command each verify SessionStart hook names in a capped context: its own non-hook command, whose output is the
// whole of what the hook cut (kit issue #2631). TestVerifyHookRerunCommandsExist checks each against Commands.
const (
	registryRerun   = "rsdd verify registry"
	kitCleanRerun   = "rsdd verify kit-clean"
	skillDriftRerun = "rsdd verify skill-drift"
)

// The lines at the end of a hook's normal context that hookenv.Cap keeps (clipped when it must, never dropped) when
// the context is over the hook's declared share (hookenv.Share, kit issue #2944), besides the first non-blank line:
const (
	registryPinned   = 3 // the WARN count, the per-row INFO count and the pointer to the whole report
	kitCleanPinned   = 4 // the working-tree line, the sync line, the verdict and the exit line
	skillDriftPinned = 3 // the last lines of the drift check and of the surfaced install --verify findings
)

// capIf is the additionalContext of header and out: capped by hookenv.FailureContext when the check could not run,
// else held to the share of h, so a finding is reported whole unless it is wider than the hook's share (kit issue
// #2944): a context at or under the share is exactly header, a newline and out.
func capIf(h hookenv.Hook, pin int, couldNotRun bool, header, out, rerun string) string {
	if couldNotRun {
		return hookenv.FailureContext(header, out, rerun)
	}
	return hookenv.Cap{Limit: hookenv.Share(h), Pin: pin, Rerun: rerun}.Context(header, out)
}
