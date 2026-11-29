package sweep

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// The success path of every sweep hook goes through hookenv.Cap at the hook's declared share (kit issue #2944), so
// the SessionStart mixed worst case is a bound and not a reading.

const (
	absentLine  = "INFO: 15 target(s) not traversed (absent-input) — corpus directory not found; see INFO lines above."
	absentShown = "INFO: 15 target(s) not traversed (absent-input) — corpus directory not found; run --full to list them."
)

func wide(tag string, w int) string { return tag + strings.Repeat("x", w-len(tag)) }

// shareHook is one hook as the tests see it: the context of a raw run of its sweep, and what a cut one keeps.
type shareHook struct {
	name, header, rerun string
	hook                hookenv.Hook
	ctx                 func(out string, full bool) string
	over                string   // a raw run whose normal context is wider than the share
	keep                []string // lines of the normal context that survive a cut whole: the typed states
	first               string   // the start of the line the cut keeps first
}

func shareHooks() []shareHook {
	var retros, audits strings.Builder
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&retros, "PENDING  /t/%s\n         target: /t  ·  ~4 proposed deltas  ·  %s\n", wide(fmt.Sprintf("r%d-", i), 230), wide("age: ", 200))
		fmt.Fprintf(&audits, "PENDING  /t/%s\n         target: /t  ·  ~4 audited claims  ·  %s\n", wide(fmt.Sprintf("a%d-", i), 230), wide("age: ", 200))
	}
	retros.WriteString("\n… and 3 more — run sweep-retros.sh --full\nSummary: 8 pending / 40 retros across targets.\n" + absentLine + "\n")
	audits.WriteString("\nSummary: 5 pending / 9 audits across targets.\n" + absentLine + "\nINFO: corpus exists, no audits found (empty-input): /a\n")
	var bt strings.Builder
	bt.WriteString("Summary: 26 tagged breakthrough(s) across corpora · 6 unindexed · 0 drifted · 0 skipped-unreadable.\n" + absentLine + "\n")
	for i := 0; i < 6; i++ {
		fmt.Fprintf(&bt, "WARN: unindexed breakthrough — tagged block not in BREAKTHROUGHS.md: /c/%s/f%d-block1.md:7\n", wide("d", 300), i)
	}
	bt.WriteString("INFO: corpus exists, no block files (empty-input): /e\n")
	var tools strings.Builder
	tools.WriteString("Summary: 478 tool(s) across 23 target(s) · 55 recorded (retro) · 80 recorded (ledger) · 343 unrecorded.\n")
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&tools, "WARN: %s\n", wide(fmt.Sprintf("tool-%02d-", i), 120))
	}
	tools.WriteString(absentLine + "\n")
	return []shareHook{
		{"retros", hookHeader, retrosRerun, hookenv.HookRetros, func(o string, f bool) string { return hookContext(o, 0, f) },
			retros.String(), []string{"Summary: 8 pending / 40 retros across targets.", absentShown}, "PENDING  /t/r0-"},
		{"audits", auditsHookHeader, auditsRerun, hookenv.HookAudits, func(o string, f bool) string { return auditsHookContext(o, 0, f) },
			audits.String(), []string{"Summary: 5 pending / 9 audits across targets.", absentShown, "INFO: 1 corpus(es) empty-input — run --full to list them"}, "PENDING  /t/a0-"},
		{"breakthroughs", btHookHeader, btRerun, hookenv.HookBreakthroughs, func(o string, f bool) string { return breakthroughsHookContext(o, 0, f) },
			bt.String(), []string{"Summary: 26 tagged breakthrough(s) across corpora · 6 unindexed · 0 drifted · 0 skipped-unreadable.",
				"INFO: 1 corpus(es) empty-input — run --full to list them"}, "Summary: 26 tagged"},
		{"tools", toolsHookUnrecorded, toolsRerun, hookenv.HookTools, func(o string, _ bool) string { c, _ := toolsHookContext(o, 0); return c },
			tools.String(), []string{"Summary: 478 tool(s) across 23 target(s) · 55 recorded (retro) · 80 recorded (ledger) · 343 unrecorded.", absentLine, toolsHookBreakdown}, "Summary: 478 tool(s)"},
	}
}

// A context over the hook's share is cut by hookenv.Cap to the share and keeps the typed states and the command
// that prints the whole output; --full is never cut (it is what the note points at).
func TestSweepHooksCutTheirNormalContextToTheShare(t *testing.T) {
	for _, h := range shareHooks() {
		t.Run(h.name, func(t *testing.T) {
			share := hookenv.Share(h.hook)
			over := strings.TrimRight(h.over, "\n") // the caller trims the run
			if h.name != "tools" {                  // the census hook has no --full: its whole report is `rsdd sweep tools`
				whole := h.ctx(over, true)
				if hookenv.Width(whole) <= share {
					t.Fatalf("the oversize run is %d wide, not over the share %d", hookenv.Width(whole), share)
				}
				if whole != h.header+"\n"+over {
					t.Errorf("--full is not the whole report, byte for byte")
				}
			}
			got := h.ctx(over, false)
			if w := hookenv.Width(got); w > share {
				t.Errorf("width %d > share %d", w, share)
			}
			lines := strings.Split(got, "\n")
			if lines[0] != h.header || !strings.HasPrefix(lines[1], h.first) {
				t.Errorf("not header and first line:\n%s", got)
			}
			if !strings.Contains(got, "line(s) dropped") || !strings.Contains(got, "`"+h.rerun+"`") {
				t.Errorf("no note naming %q:\n%s", h.rerun, got)
			}
			if h.name == "breakthroughs" { // the one long line: it keeps its count at the start and its remedy at the end
				if !strings.Contains(got, "\nWARN: 6 unindexed breakthrough(s) not in BREAKTHROUGHS.md: d") || !strings.Contains(got, "run --full for all\n") {
					t.Errorf("the collapsed WARN lost its count or its end:\n%s", got)
				}
			}
			for _, k := range h.keep {
				if !strings.Contains(got+"\n", k+"\n") {
					t.Errorf("the typed line %q was cut:\n%s", k, got)
				}
			}
		})
	}
}

// A context that fills the share exactly is the uncapped one, byte for byte; one unit more and it is cut.
func TestSweepHookShareBoundaryIsExact(t *testing.T) {
	for _, h := range shareHooks() {
		t.Run(h.name, func(t *testing.T) {
			share := hookenv.Share(h.hook)
			fill := func(w int) string { // a raw run whose context is w wide: a header, the Summary and one filler line
				sum := "Summary: 1 pending / 1 retros across targets."
				switch h.name {
				case "audits":
					sum = "Summary: 1 pending / 1 audits across targets."
				case "breakthroughs":
					sum = "Summary: 1 tagged breakthrough(s) across corpora · 0 unindexed · 0 drifted · 0 skipped-unreadable."
				case "tools":
					sum = "Summary: 5 tool(s) across 3 target(s) · 2 recorded (retro) · 1 recorded (ledger) · 2 unrecorded."
				}
				out := sum + "\n"
				if h.name == "tools" {
					out += "WARN: "
				} else {
					out += "INFO: "
				}
				base := hookenv.Width(h.ctx(out, false))
				return out + strings.Repeat("y", w-base)
			}
			if got := h.ctx(fill(share), false); hookenv.Width(got) != share || strings.Contains(got, "line(s) dropped") {
				t.Errorf("a context of exactly the share was cut (width %d):\n%s", hookenv.Width(got), got)
			}
			if got := h.ctx(fill(share+1), false); hookenv.Width(got) > share || !strings.Contains(got, "line(s) dropped") && !strings.Contains(got, "line(s) clipped") {
				t.Errorf("a context one unit over the share was not cut (width %d):\n%s", hookenv.Width(got), got)
			}
		})
	}
}
