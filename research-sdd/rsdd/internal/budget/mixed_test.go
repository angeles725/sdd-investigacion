package budget

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitroot"
)

// Unit tests of the mixed worst case (kit issue #2756). The arithmetic is written against the cap's value: a cap
// that changes turns these red, and the figures are then derived again by hand.
func TestMixedTestsAssumeTheCap(t *testing.T) {
	if hookenv.FailureCap != 800 {
		t.Fatalf("hookenv.FailureCap is %d: the figures in mixed*_test.go and in the goldens assume 800", hookenv.FailureCap)
	}
}

func TestHookName(t *testing.T) {
	for cmd, want := range map[string]string{
		`"$CLAUDE_PROJECT_DIR/research-sdd/toolbelt/sweep-retros-hook.sh"`: "sweep-retros-hook",
		`bash /x/y/foo.sh --flag`:               "foo",
		`[ -x '/a/guard.sh' ] && /a/guard.sh`:   "guard",
		`env A=b /opt/one.sh /opt/two.sh`:       "one",
		`echo hi`:                               "echo",
		`/usr/bin/printf x`:                     "printf",
		`  `:                                    "",
		``:                                      "",
		"cat >/dev/null \n printf hello":        "cat",
		`"$CLAUDE_PROJECT_DIR/.claude/hooks/a"`: "a",
	} {
		if got := hookName(cmd); got != want {
			t.Errorf("hookName(%q) = %q, want %q", cmd, got, want)
		}
	}
}

// mixed is the SUM over hooks of max(normal, cap); one-fail is the normal total with the costliest single hook at
// the cap. The small hook first, in the middle, last, and alone.
func TestMixedFigures(t *testing.T) {
	big1, small, big2 := reading{"big1", 2000, false}, reading{"small", 100, false}, reading{"big2", 1500, false}
	for pos, rs := range map[string][]reading{"first": {small, big1, big2}, "middle": {big1, small, big2}, "last": {big1, big2, small}} {
		m := mixedOf("startup", rs)
		if m.total != 2000+800+1500 || m.oneFail != 3600-100+800 {
			t.Errorf("%s: mixed %d (want 4300), one-fail %d (want 4300)", pos, m.total, m.oneFail)
		}
		want := "mixed[startup]: 4300 chars (budget < 8000) mixed-verdict=OK (normal total 3600, all-fail 3 x 800 = 2400, one-fail worst 4300 with small failing) — normal: big1 2000, big2 1500; cap 800: small"
		if m.line != want {
			t.Errorf("%s:\n got %q\nwant %q", pos, m.line, want)
		}
	}
	for _, c := range []struct {
		what       string
		rs         []reading
		total, one int
		tail       string
	}{
		{"one hook under the cap", []reading{{"a", 5, false}}, 800, 800, "one-fail worst 800 with a failing) — normal: none; cap 800: a"},
		{"one hook one under the cap", []reading{{"a", 799, false}}, 800, 800, "one-fail worst 800 with a failing) — normal: none; cap 800: a"},
		{"exactly at the cap counts as normal", []reading{{"a", 800, false}}, 800, 800, "one-fail worst 800 with a failing) — normal: a 800; cap 800: none"},
		{"over the cap: failing makes it smaller", []reading{{"a", 801, false}}, 801, 800, "one-fail worst 800 with a failing) — normal: a 801; cap 800: none"},
		{"two under the cap: the smaller one costs more", []reading{{"a", 300, false}, {"b", 100, false}}, 1600, 1100, "one-fail worst 1100 with b failing) — normal: none; cap 800: a, b"},
		{"a tie names the first hook", []reading{{"a", 100, false}, {"b", 100, false}}, 1600, 900, "one-fail worst 900 with a failing) — normal: none; cap 800: a, b"},
		{"every hook over the cap: the smallest loses the least", []reading{{"a", 3000, false}, {"b", 2000, false}, {"c", 3000, false}}, 8000, 6800, "one-fail worst 6800 with b failing) — normal: a 3000, b 2000, c 3000; cap 800: none"},
		{"a silent hook costs the whole cap", []reading{{"big", 7000, false}, {"silent", 0, false}}, 7800, 7800, "one-fail worst 7800 with silent failing) — normal: big 7000; cap 800: silent"},
	} {
		m := mixedOf("fork", c.rs)
		if m.total != c.total || m.oneFail != c.one || !strings.HasSuffix(m.line, c.tail) {
			t.Errorf("%s: mixed %d (want %d), one-fail %d (want %d)\nline %q\nwant suffix %q", c.what, m.total, c.total, m.oneFail, c.one, m.line, c.tail)
		}
	}
}

// A degraded hook has no measured normal size: it counts the cap in every figure, its own failure adds nothing,
// and the line is marked partial, never printed as if complete (CLAUDE.md section 7).
func TestMixedPartialWhenDegraded(t *testing.T) {
	for _, c := range []struct {
		what       string
		rs         []reading
		total, one int
		tail       string
	}{
		{"degraded last, the measured hook over the cap", []reading{{"a", 2000, false}, {"b", 0, true}}, 2800, 2800,
			"(normal total 2000, all-fail 2 x 800 = 1600, one-fail worst 2800 with b failing) — normal: a 2000; cap 800: b (not measured) (partial: 1 degraded, counted at the cap)"},
		{"degraded first, the measured hook under the cap", []reading{{"b", 0, true}, {"a", 100, false}}, 1600, 1600,
			"(normal total 100, all-fail 2 x 800 = 1600, one-fail worst 1600 with a failing) — normal: none; cap 800: b (not measured), a (partial: 1 degraded, counted at the cap)"},
		{"every hook degraded", []reading{{"a", 0, true}, {"b", 0, true}}, 1600, 1600,
			"(normal total 0, all-fail 2 x 800 = 1600, one-fail worst 1600 with a failing) — normal: none; cap 800: a (not measured), b (not measured) (partial: 2 degraded, counted at the cap)"},
	} {
		m := mixedOf("startup", c.rs)
		if m.total != c.total || m.oneFail != c.one || !strings.HasSuffix(m.line, c.tail) {
			t.Errorf("%s: mixed %d (want %d), one-fail %d (want %d)\nline %q\nwant suffix %q", c.what, m.total, c.total, m.oneFail, c.one, m.line, c.tail)
		}
	}
	if l := mixedOf("startup", []reading{{"a", 2000, false}}).line; strings.Contains(l, "partial") || strings.Contains(l, "not measured") {
		t.Errorf("a fully measured source is not partial: %q", l)
	}
}

func TestMixedVerdictBoundary(t *testing.T) {
	if mixedVerdict(7999) != "OK" || mixedVerdict(8000) != "OVER" || mixedVerdict(8001) != "OVER" {
		t.Error("the budget is < 8000: 7,999 is OK, 8,000 is OVER")
	}
	under := mixedOf("resume", []reading{{"a", 7199, false}, {"b", 0, false}})
	at := mixedOf("resume", []reading{{"a", 7200, false}, {"b", 0, false}})
	if !strings.HasPrefix(under.line, "mixed[resume]: 7999 chars (budget < 8000) mixed-verdict=OK (") || !strings.HasPrefix(at.line, "mixed[resume]: 8000 chars (budget < 8000) mixed-verdict=OVER (") {
		t.Errorf("verdict on the line:\n%q\n%q", under.line, at.line)
	}
}

// The overall line keeps the worst source of each figure on its own, the first source on a tie, and its words never
// match the parsers of the normal total (verify registry: lines starting `aggregate: `, the text `OVER BUDGET`).
func TestMixedOverallLine(t *testing.T) {
	const note = " — mixed counts every hook at max(measured normal, 800-char could-not-run cap), any subset failing; one-fail has one hook at the cap and the others normal; readings of measured normal contexts, not bounds"
	w := newMixedWorst()
	w.add("startup", mixedSource{total: 7999, oneFail: 6000})
	w.add("resume", mixedSource{total: 8117, oneFail: 6464})
	w.add("clear", mixedSource{total: 8117, oneFail: 8000})
	w.add("fork", mixedSource{total: 100, oneFail: 8000})
	if got, want := w.line(0), "mixed: 8117 chars (budget < 8000) mixed-verdict=OVER worst-source=resume; one-fail worst 8000 chars one-fail-verdict=OVER worst-source=clear"+note; got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	one := newMixedWorst()
	one.add("compact", mixedSource{total: 0, oneFail: 0})
	if got, want := one.line(2), "mixed: 0 chars (budget < 8000) mixed-verdict=OK (partial: 2 degraded) worst-source=compact; one-fail worst 0 chars one-fail-verdict=OK worst-source=compact"+note; got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	over := mixedOf("resume", []reading{{"h", 9000, false}})
	for _, l := range []string{over.line, w.line(0), w.line(3), piMixedLine()} {
		if strings.HasPrefix(l, "aggregate") || strings.Contains(l, "OVER BUDGET") || !strings.HasPrefix(l, "mixed") {
			t.Errorf("a mixed line must start with `mixed` and never read as a normal-total line: %q", l)
		}
	}
}

// The pi line quotes the extension's own cap: the constant here is read back from the extension's source.
func TestPiBoundIsTheExtensionsCap(t *testing.T) {
	src := readFile(t, kitroot.Path(t, "install", "pi", "research-sdd-hooks.ts"))
	m := regexp.MustCompile(`(?m)^const MAX_INJECT_CHARS = ([0-9]+);`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("research-sdd-hooks.ts no longer declares MAX_INJECT_CHARS: the pi line of the budget report quotes it")
	}
	if n, _ := strconv.Atoi(m[1]); n != piBound {
		t.Errorf("piBound is %d, the extension's MAX_INJECT_CHARS is %s", piBound, m[1])
	}
	if got, want := piMixedLine(), "mixed: not computed for pi (the extension caps its whole injected string at "+m[1]+" characters itself)"; got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}
