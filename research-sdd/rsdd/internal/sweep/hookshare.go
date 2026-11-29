package sweep

// Every sweep hook holds its normal context to its declared share of the SessionStart budget (hookenv.Share, hookenv.Cap,
// kit issue #2944): a context at or under the share is printed byte for byte, one over it is cut with a note naming
// the command that prints the whole output (the rerun const of each hook), and --full is never cut. The could-not-run
// contexts keep hookenv.FailureCap.
//
// The lines at the end of a hook's normal context that hookenv.Cap keeps (clipped when it must, never dropped) when
// the context is over the hook's declared share (hookenv.Share, kit issue #2944). The first non-blank line is kept
// as well, and as many whole lines before the pinned ones as still fit. Each count is what the sweep prints last, so
// the typed states and the pointer that name what was cut survive:
const (
	retrosPinned = 5 // "… and N more", the Summary line, the absent-input line, the advice and the Wiring line
	auditsPinned = 6 // the Summary line, the absent-input line, the three advice lines and the empty-input line
	btPinned     = 3 // the absent-input line, the collapsed unindexed WARN and the empty-input / no-match line
	toolsPinned  = 3 // the last WARN, the not-traversed line and the pointer to the per-target breakdown
)
