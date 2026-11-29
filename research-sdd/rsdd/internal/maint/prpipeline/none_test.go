package prpipeline

import (
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

const noneLine = "Impacted: NONE — the diff reaches no suite of --tier core (base origin/main, merge-base abc1234): go-test-only — every changed path (1) is a Go test-only path; selected outside the tier: none; 0 suites ran: nothing passed and nothing failed"

// run-all's typed "the impacted selection reaches no toolbelt suite" (exit 3 and its line) is a pass of the local
// gate: the pipeline says so and goes on to CI and the merge, with a plain --gate-cmd (kit issue #2918).
func TestImpactedNoneGateGoesOnToCIAndMerge(t *testing.T) {
	w := kitworld.New(t)
	happy(w)
	r := goRun(t, w, []string{"--consent", "granted", "--state-dir", w.Dir + "/st", "--gate-cmd", `echo GATE-RAN >> "$SHIM_STATE/calls.log"; echo "` + noneLine + `" >&2; exit 3`, w.Wt, "7", "b"})
	if r.rc != 0 || !strings.Contains(r.out, "kit-gate: gate rc=3 log="+w.Dir+"/st/gate-pr7.log\nkit-gate: impacted-none: gate rc=3 is run-all's typed answer, counted as a pass of the local toolbelt gate (0 suites ran): the diff reaches no suite of --tier core") ||
		!strings.Contains(r.out, "kit-pr-pipeline: merged") || strings.Contains(r.out, "gate-failed") {
		t.Fatalf("%+v", r)
	}
	if calls := w.Calls(); !strings.Contains(calls, "GATE-RAN\ngh pr checks 7") || count(calls, "merge-gate.sh") != 1 {
		t.Errorf("the gate runs, then CI and the merge: %q", calls)
	}
}

// Any other exit 3 (a degraded tool) and run-all's EMPTY (1) and DEGRADED (2) still stop the pipeline before CI.
func TestOtherGateExitsStillFailThePipeline(t *testing.T) {
	for _, cmd := range []string{
		`echo "degraded: rsdd-unavailable"; exit 3`,
		`echo "` + noneLine + `"; echo "DEGRADED: later"; exit 3`,
		`echo "Impacted: EMPTY — nothing ran, so this is not a pass"; exit 1`,
		`echo "Impacted: DEGRADED — suite-impact.sh exited 2; nothing ran"; exit 2`,
	} {
		w := kitworld.New(t)
		happy(w)
		r := goRun(t, w, []string{"--consent", "granted", "--state-dir", w.Dir + "/st", "--gate-cmd", cmd, w.Wt, "7", "b"})
		if r.rc != 16 || !strings.HasSuffix(r.out, "kit-pr-pipeline: gate-failed: #7: the gate exited non-zero (kit-gate rc=16); CI and merge were not attempted\n") ||
			strings.Contains(r.out, "impacted-none") || strings.Contains(w.Calls(), "gh pr checks") || strings.Contains(w.Calls(), "merge-gate.sh") {
			t.Errorf("%s: %+v calls=%q", cmd, r, w.Calls())
		}
	}
}
