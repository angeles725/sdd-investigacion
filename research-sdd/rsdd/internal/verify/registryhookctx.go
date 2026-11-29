package verify

import "github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"

// registryHookContext is the additionalContext of a registry check that ran: header and the report, held to the
// hook's declared share (kit issue #2944) unless full: the compact report is cut with a note naming `rsdd verify
// registry`, and --full is the whole report, which is what the note points at. A report at or under the share is
// exactly header, a newline and its compact form. (The could-not-run context is built by the caller.)
func registryHookContext(out string, full bool, u awkChars) string {
	if full {
		return hdrRegistryOK + "\n" + out
	}
	return hookenv.Cap{Limit: hookenv.Share(hookenv.HookRegistry), Pin: registryPinned, Rerun: registryRerun}.
		Context(hdrRegistryOK, compactRegistry(out, u))
}
