package census

import (
	"strings"
	"testing"
)

// TestRandomStatesReachEveryVerdict keeps the generated state files honest: the seeded sweep must reach each typed
// verdict and each note of the cross-check, or the differential over it proves less than it appears to.
func TestRandomStatesReachEveryVerdict(t *testing.T) {
	want := []string{
		"Audit cross-check: OK", "Audit cross-check: WARNING", "Audit cross-check: NO-STARRED", "Audit cross-check: INHERITED",
		"Audit cross-check: DEGRADED — state has neither", "note: state has an unterminated HTML comment", "note: state has no '## Dismissed file types'",
	}
	seen := map[string]int{}
	var cases []ccase
	for i := 0; i < defaultRandomStates; i++ {
		cases = append(cases, randomStateCase(i))
	}
	for i := 0; i < defaultRandomChars; i++ {
		cases = append(cases, randomCharState(i))
	}
	for _, c := range cases {
		w := newWorld(t, c)
		r := w.runGo(locUTF8, w.resolve(c.args))
		for _, v := range want {
			if strings.Contains(r.Stdout, v) {
				seen[v]++
			}
		}
	}
	for _, v := range want {
		if seen[v] == 0 {
			t.Errorf("no generated state file reaches %q", v)
		}
	}
	t.Logf("verdicts over %d generated states: %v", len(cases), seen)
}
