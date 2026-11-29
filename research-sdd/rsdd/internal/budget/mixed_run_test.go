package budget

import (
	"strings"
	"testing"
)

// The mixed lines of a real, sandboxed run, read raw: no helper strips them here (kit issue #2756).
func TestMixedLinesOnRun(t *testing.T) {
	needBwrap(t)
	sb := newSbx(t)
	// "mixed" fixture: hooks of 500, 10500, 500 and 5 characters. Any subset failing: 800 + 10500 + 800 + 800.
	// One hook failing: the 5-character one costs the most, 11505 - 5 + 800.
	o := sb.golangRaw(sb.environ(), sb.target("mixed"))
	for _, re := range []string{
		`^mixed\[startup\]: 12900 chars \(budget < 8000\) mixed-verdict=OVER \(normal total 11505, all-fail 4 x 800 = 3200, one-fail worst 12300 with writer failing\) — normal: plain10500 10500; cap 800: plain500, json500, writer$`,
		`^mixed: 12900 chars \(budget < 8000\) mixed-verdict=OVER worst-source=startup; one-fail worst 12300 chars one-fail-verdict=OVER worst-source=startup — `,
	} {
		if !has(o.stdout, re) {
			t.Errorf("no line /%s/ in\n%s", re, o.stdout)
		}
	}
	// Under budget when every hook prints normally, over it when hooks fail: the case the normal total cannot show.
	s := sb.golangRaw(sb.environ(), sb.target("mixedover"))
	for _, re := range []string{
		`^aggregate: 7300 chars \(budget < 8000\) OK worst-source=startup$`,
		`^mixed\[startup\]: 8600 chars \(budget < 8000\) mixed-verdict=OVER \(normal total 7300, all-fail 3 x 800 = 2400, one-fail worst 8100 with silent failing\) — normal: big7000 7000; cap 800: small300, silent$`,
		`^mixed: 8600 chars \(budget < 8000\) mixed-verdict=OVER worst-source=startup; one-fail worst 8100 chars one-fail-verdict=OVER worst-source=startup — `,
	} {
		if !has(s.stdout, re) {
			t.Errorf("no line /%s/ in\n%s", re, s.stdout)
		}
	}
	// A degraded hook has no measured size: it is counted at the cap and both lines say the figure is partial.
	d := sb.golangRaw(sb.environ("RSDD_BUDGET_HOOK_TIMEOUT=1"), sb.target("degraded"))
	if !has(d.stdout, `^mixed\[startup\]: 3200 chars .*\(partial: 3 degraded, counted at the cap\)$`) || !has(d.stdout, `^mixed: 3200 chars \(budget < 8000\) mixed-verdict=OK \(partial: 3 degraded\) worst-source=startup; `) {
		t.Errorf("degraded run: partial mixed lines missing in\n%s", d.stdout)
	}
	// No hook ran: no mixed line at all, as there is no aggregate line.
	if e := sb.golangRaw(sb.environ(), sb.target("empty")); has(e.stdout, `^mixed`) {
		t.Errorf("a run that measured nothing prints no mixed line:\n%s", e.stdout)
	}
}

// pi: the extension caps the whole injected string itself, so nothing is computed, and the report says so.
func TestMixedLineOnPiRun(t *testing.T) {
	needNodeTS(t)
	sb := newSbx(t)
	p := sb.golangRaw(sb.piEnv(), "--harness", "pi", sb.target("pi-card"))
	if !has(p.stdout, `^mixed: not computed for pi \(the extension caps its whole injected string at 7900 characters itself\)$`) || has(p.stdout, `^mixed\[`) {
		t.Errorf("pi run: want the one bounded-by-the-extension line and no per-source line in\n%s", p.stdout)
	}
}

// The pi line follows the pi report under --harness pi and --harness both, once, also when pi could not be measured
// (no node on PATH here, so this runs everywhere); the default harness says nothing about pi.
func TestMixedLinePerHarness(t *testing.T) {
	sb := newSbx(t)
	env := sb.environ("PATH=" + sb.mkbin("bin-nonode", "node"))
	for harness, want := range map[string]int{"pi": 1, "both": 1, "claude": 0} {
		o := sb.golangRaw(env, "--harness", harness, sb.target("empty"))
		ls := lines(o.stdout)
		if n := strings.Count(o.stdout, piMixedLine()+"\n"); n != want || (want == 1 && ls[len(ls)-1] != piMixedLine()) || o.rc != 0 {
			t.Errorf("--harness %s: the pi mixed line appears %d time(s), want %d, as the last line:\n%s", harness, n, want, o.stdout)
		}
		if harness != "claude" && !has(o.stdout, `^pi: DEGRADED — node unavailable$`) {
			t.Errorf("--harness %s: this case expects pi to be unmeasured (no node):\n%s", harness, o.stdout)
		}
	}
}
