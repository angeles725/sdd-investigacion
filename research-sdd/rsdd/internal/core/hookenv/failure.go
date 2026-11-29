package hookenv

// FailureCap bounds the WHOLE additionalContext of a SessionStart hook that could not run (kit issue #2631): the
// header, the kept output lines and the note together. Every registered hook can fail at once (a broken rsdd binary
// fails all of them), so the cap is derived from the budget for that ALL-FAIL state, not chosen. It bounds that state
// only: in a mixed state (some hooks failing, the others printing their normal contexts) the total also depends on
// the hooks that ran. A hook that also holds a normal context to this cap (Cap, kit issue #2773: the tool-catalog
// drift report) is bounded in every state; the others are not (measured as kit issue #2756).
//
//   - claude runs each hook as its own process and nobody trims the sum: N hooks x FailureCap must stay under the
//     8,000-character budget (openspec/specs/kit-session-cost/spec.md).
//   - pi joins the hooks itself (install/pi/research-sdd-hooks.ts, collectStartup) and cuts every hook's text to a
//     head-kept slice when their total passes 7,500 minus its header and a 300 margin, which would drop exactly the
//     tail this cap keeps. FailureCap stays below the largest value that never triggers that cut.
//
// TestFailureCapFitsEveryConsumer derives both bounds from the registered hooks in .claude/settings.json and the pi
// extension's own constants, so a ninth hook or a smaller pi budget turns it red instead of silently overflowing.
const FailureCap = 800

// Width is the size a consumer sees: UTF-16 code units, which is what pi measures (JavaScript .length) and never less
// than the characters claude counts. An invalid byte counts as one unit, as the U+FFFD jq writes in its place.
func Width(s string) int {
	n := 0
	for _, r := range s {
		n += units(r)
	}
	return n
}

// units is the UTF-16 width of r: 2 above the Basic Multilingual Plane (a surrogate pair), else 1.
func units(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

// FailureContext is the additionalContext of a hook that could not run: header, a newline and out, exactly as the
// hooks built it before (byte-identical) whenever that fits in FailureCap, and otherwise cut as Cap.Context cuts it,
// with the last line of out (the error is usually last) always shown. rerun is the command that prints the whole
// output.
func FailureContext(header, out, rerun string) string {
	return Cap{Limit: FailureCap, Rerun: rerun}.Context(header, out)
}
