package budget

// mixed.go: what the SessionStart hooks hand the model when some of them fail (kit issue #2756).
//
// Claude Code runs every SessionStart hook as its own process and nobody trims their sum. A kit hook that cannot
// run still prints a context, cut to hookenv.FailureCap, in place of its normal one. The report therefore names
// four populations per source:
//
//   - normal total: every hook at its measured size (the `aggregate` lines);
//   - all-fail: every hook at the cap;
//   - one-fail worst: one hook at the cap and the others at their measured size, for the hook that costs the most;
//   - mixed (the headline figure): any subset failing, so each hook counts max(measured size, cap). A failing hook
//     costs the cap only when its normal context is smaller.
//
// All but all-fail are READINGS built from measured normal sizes, not bounds: a normal context has no maximum. The
// cap is the kit's own; a hook that does not go through it is still counted at it. Nothing here cuts a context:
// the one cap helper lives in core/hookenv, and this file only reads its constant.

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// piBound is the cap the pi extension puts on its whole injected string (MAX_INJECT_CHARS in
// install/pi/research-sdd-hooks.ts; TestPiBoundIsTheExtensionsCap reads it from there).
const piBound = 7900

const mixedNote = "mixed counts every hook at max(measured normal, %d-char could-not-run cap), any subset failing; " +
	"one-fail has one hook at the cap and the others normal; readings of measured normal contexts, not bounds"

// reading is one hook of one session source: its measured normal context, or deg when it could not be measured.
type reading struct {
	name  string
	chars int
	deg   bool
}

// hookName is the label of a hook in the mixed lines: the basename of the first word of its command that names a
// .sh script (else of its first word), without ".sh" and without quotes.
func hookName(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return ""
	}
	word := f[0]
	for _, w := range f {
		if strings.HasSuffix(strings.Trim(w, `"'`), ".sh") {
			word = w
			break
		}
	}
	return strings.TrimSuffix(filepath.Base(strings.Trim(word, `"'`)), ".sh")
}

// mixedSource is the mixed worst case of one source.
type mixedSource struct {
	line    string // the `mixed[<src>]:` line
	total   int    // any subset failing
	oneFail int    // one hook failing, the costliest one
}

// mixedOf computes the figures of one source from its hooks (at least one). A degraded hook has no measured size:
// it is counted at the cap in every figure and the line is marked partial, never printed as if complete.
func mixedOf(src string, rs []reading) mixedSource {
	const limit = hookenv.FailureCap
	m := mixedSource{}
	normal, ndeg := 0, 0
	// What one failing hook adds to the source: cap - size for a measured hook (negative when its normal context is
	// over the cap), nothing for a degraded one, which already counts the cap. The costliest hook, the first on a tie.
	worst, who := 0, ""
	var big, capped []string
	for i, r := range rs {
		adds := 0
		switch {
		case r.deg:
			ndeg++
			m.total += limit
			capped = append(capped, r.name+" (not measured)")
		case r.chars >= limit:
			m.total += r.chars
			big = append(big, fmt.Sprintf("%s %d", r.name, r.chars))
		default:
			m.total += limit
			capped = append(capped, r.name)
		}
		if !r.deg {
			normal += r.chars
			adds = limit - r.chars
		}
		if i == 0 || adds > worst {
			worst, who = adds, r.name
		}
	}
	m.oneFail = normal + ndeg*limit + worst
	partial := ""
	if ndeg > 0 {
		partial = fmt.Sprintf(" (partial: %d degraded, counted at the cap)", ndeg)
	}
	m.line = fmt.Sprintf("mixed[%s]: %d chars (budget < %d) mixed-verdict=%s (normal total %d, all-fail %d x %d = %d, one-fail worst %d with %s failing) — normal: %s; cap %d: %s%s",
		src, m.total, sessionCap, mixedVerdict(m.total), normal, len(rs), limit, len(rs)*limit, m.oneFail, who,
		orNone(big), limit, orNone(capped), partial)
	return m
}

// mixedWorst keeps the worst source of each figure, the first one on a tie (as the `aggregate:` line does).
type mixedWorst struct {
	total, oneFail       int
	totalSrc, oneFailSrc string
}

func newMixedWorst() *mixedWorst { return &mixedWorst{total: -1, oneFail: -1} }

func (w *mixedWorst) add(src string, m mixedSource) {
	if m.total > w.total {
		w.total, w.totalSrc = m.total, src
	}
	if m.oneFail > w.oneFail {
		w.oneFail, w.oneFailSrc = m.oneFail, src
	}
}

// line is the `mixed:` line over all sources: both figures with their verdicts, and what they are.
func (w *mixedWorst) line(ndeg int) string {
	partial := ""
	if ndeg > 0 {
		partial = fmt.Sprintf(" (partial: %d degraded)", ndeg)
	}
	return fmt.Sprintf("mixed: %d chars (budget < %d) mixed-verdict=%s%s worst-source=%s; one-fail worst %d chars one-fail-verdict=%s worst-source=%s — "+mixedNote,
		w.total, sessionCap, mixedVerdict(w.total), partial, w.totalSrc, w.oneFail, mixedVerdict(w.oneFail), w.oneFailSrc, hookenv.FailureCap)
}

// piMixedLine is what the pi harness says about the mixed case.
func piMixedLine() string {
	return fmt.Sprintf("mixed: not computed for pi (the extension caps its whole injected string at %d characters itself)", piBound)
}

// mixedVerdict is the budget verdict in words the parsers of the normal total never match: verify registry looks
// for `OVER BUDGET` and for lines starting with `aggregate: `.
func mixedVerdict(total int) string {
	if total >= sessionCap {
		return "OVER"
	}
	return "OK"
}

func orNone(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}
