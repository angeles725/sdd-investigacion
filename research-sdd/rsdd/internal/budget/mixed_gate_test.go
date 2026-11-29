package budget

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitroot"
)

// The gate of kit issue #2756 on the kit's own SessionStart hooks. It is calibrated on a FROZEN, dated reading of
// each hook's normal context (normalFixture), never on a live run: the live reading is taken by hand with
// `rsdd budget session <repo root>` and this file is replaced when it moves.
const normalFixture = "testdata/session-normal-2026-11-29.txt"

// The figures of that reading, by hand. Normal total 5889 = 2162 + 672 + 594 + 1155 + 447 + 308 + 326 + 225.
const (
	// One hook failing: the smallest normal context (verify-skill-drift-hook, 225) costs the most.
	frozenOneFail = 5889 - 225 + 800
	// Any subset failing: the two hooks over the cap print normally and the six others fail.
	frozenAnySubset = 2162 + 1155 + 6*800
)

// readFixture returns the fixture's hooks in file order and their sizes.
func readFixture(t *testing.T, path string) (names []string, chars map[string]int) {
	t.Helper()
	chars = map[string]int{}
	for _, l := range lines(readFile(t, path)) {
		if l = strings.TrimSpace(l); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		fs := strings.Fields(l)
		n, err := strconv.Atoi(fs[len(fs)-1])
		if _, dup := chars[fs[0]]; len(fs) != 2 || err != nil || n < 0 || dup {
			t.Fatalf("%s: bad line %q (want one '<hook> <chars>' per hook)", path, l)
		}
		names, chars[fs[0]] = append(names, fs[0]), n
	}
	return names, chars
}

// registered returns, per source, the SessionStart hooks the repo's own .claude/settings.json registers, selected
// by the command's own code. That file is the one live input of the gate; it sits beside research-sdd.
func registered(t *testing.T) map[string][]string {
	t.Helper()
	doc, ok := parseSettings([]byte(readFile(t, filepath.Join(filepath.Dir(kitroot.Dir(t)), ".claude", "settings.json"))))
	if !ok {
		t.Fatal("the repo's .claude/settings.json is not a JSON object")
	}
	out := map[string][]string{}
	for _, src := range sources {
		stream, err := selectHooks(doc, src)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range splitRecords(stream) {
			out[src] = append(out[src], hookName(r.cmd))
		}
	}
	return out
}

// drift names the registered hooks with no reading (unmeasured) and the readings of hooks not registered (stale).
func drift(fixture, reg []string) (unmeasured, stale []string) {
	for _, r := range reg {
		if !slices.Contains(fixture, r) {
			unmeasured = append(unmeasured, r)
		}
	}
	for _, f := range fixture {
		if !slices.Contains(reg, f) {
			stale = append(stale, f)
		}
	}
	return unmeasured, stale
}

func TestDriftBothDirections(t *testing.T) {
	for _, c := range []struct {
		what                         string
		fixture, reg, unmeas, staled []string
	}{
		{"equal sets", []string{"a", "b", "c"}, []string{"c", "a", "b"}, nil, nil},
		{"one hook each side", []string{"a"}, []string{"a"}, nil, nil},
		{"registered without a reading: first", []string{"b", "c"}, []string{"new", "b", "c"}, []string{"new"}, nil},
		{"registered without a reading: middle", []string{"b", "c"}, []string{"b", "new", "c"}, []string{"new"}, nil},
		{"registered without a reading: last", []string{"b", "c"}, []string{"b", "c", "new"}, []string{"new"}, nil},
		{"a reading of a hook no longer registered: first", []string{"gone", "b", "c"}, []string{"b", "c"}, nil, []string{"gone"}},
		{"a reading of a hook no longer registered: last", []string{"b", "c", "gone"}, []string{"b", "c"}, nil, []string{"gone"}},
		{"both at once", []string{"gone"}, []string{"new"}, []string{"new"}, []string{"gone"}},
	} {
		if u, s := drift(c.fixture, c.reg); !slices.Equal(u, c.unmeas) || !slices.Equal(s, c.staled) {
			t.Errorf("%s: unmeasured %v (want %v), stale %v (want %v)", c.what, u, c.unmeas, s, c.staled)
		}
	}
}

func TestMixedGateOnFrozenFixture(t *testing.T) {
	names, chars := readFixture(t, normalFixture)
	reg := registered(t)
	worst := newMixedWorst()
	var all []string
	for _, src := range sources {
		var rs []reading
		for _, n := range reg[src] {
			rs = append(rs, reading{name: n, chars: chars[n]})
			if !slices.Contains(all, n) {
				all = append(all, n)
			}
		}
		if len(rs) > 0 {
			worst.add(src, mixedOf(src, rs))
		}
	}
	if len(names) == 0 || len(all) == 0 {
		t.Fatalf("zero coverage: %d hooks in the fixture, %d registered (a gate that counted nothing proves nothing)", len(names), len(all))
	}
	// 1. The reading names exactly the registered hooks: a hook added later has no figure until it is measured.
	if unmeasured, stale := drift(names, all); len(unmeasured)+len(stale) > 0 {
		t.Fatalf("%s and .claude/settings.json disagree: registered without a reading %v, readings of hooks not registered %v (measure again and re-date the fixture)",
			normalFixture, unmeasured, stale)
	}
	// 2. One hook failing, the others normal: under the budget.
	if worst.oneFail >= sessionCap || worst.oneFail != frozenOneFail {
		t.Errorf("one-fail worst case is %d (source %s): it must be under the %d budget, and %d on this reading",
			worst.oneFail, worst.oneFailSrc, sessionCap, frozenOneFail)
	}
	// 3. Any subset failing: OVER the budget on this reading, 117 over the limit. That is named debt, owned by the per-hook share
	//    on the normal path (item 3 of kit issue #2756, which needs the hook-context cap of core/hookenv). The figure
	//    is pinned so the debt can neither grow nor be paid silently.
	switch {
	case worst.total < sessionCap:
		t.Errorf("stale debt: the any-subset mixed worst case is %d, under the %d budget. Delete this debt branch and assert `worst.total < sessionCap`",
			worst.total, sessionCap)
	case worst.total != frozenAnySubset:
		t.Errorf("the any-subset mixed worst case moved from the pinned debt %d to %d (source %s) without its figures being derived again",
			frozenAnySubset, worst.total, worst.totalSrc)
	default:
		t.Logf("named debt (kit issue #2756, item 3): any-subset mixed worst case %d, %d over the %d limit; one-fail %d; %d hooks",
			worst.total, worst.total-sessionCap, sessionCap, worst.oneFail, len(all))
	}
}
