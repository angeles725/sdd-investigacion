package flakehunt

import "fmt"

// Classifications of a suite that failed.
const (
	kindFlaky  = "flaky"
	kindBroken = "broken"
)

// tally is the report: how many suites are flaky, broken, stable and skipped, and the suites to file issues for.
type tally struct {
	flaky, broken, stable, skipped int
	issues                         []string
	kind                           map[string]string
}

// report prints one line per suite that failed at least once, in suite order, then the totals and the results path.
// A suite that failed in every run is a defect, not a flake (with one run a failure cannot be told from a flake and
// reads as broken).
func (h *hunter) report() tally {
	t := tally{kind: map[string]string{}}
	for _, s := range h.p.suites {
		f := int64(h.fails[s])
		if f == 0 {
			if int64(h.skips[s]) == h.p.runs {
				t.skipped++
			} else {
				t.stable++
			}
			continue
		}
		t.issues = append(t.issues, s)
		if f == h.p.runs {
			t.broken++
			t.kind[s] = kindBroken
			fmt.Fprintf(h.s.Out, "broken: %s failed %d/%s — %s\n", s, f, h.p.o.runs, h.first[s])
			continue
		}
		t.flaky++
		t.kind[s] = kindFlaky
		fmt.Fprintf(h.s.Out, "flaky: %s failed %d/%s — %s\n", s, f, h.p.o.runs, h.first[s])
	}
	fmt.Fprintf(h.s.Out, "Flake hunt: runs=%s suites=%d load=%s flaky=%d broken=%d stable=%d skipped=%d\n",
		h.p.o.runs, len(h.p.suites), h.p.load, t.flaky, t.broken, t.stable, t.skipped)
	fmt.Fprintf(h.s.Out, "Results: %s/results.tsv\n", h.p.out)
	return t
}
