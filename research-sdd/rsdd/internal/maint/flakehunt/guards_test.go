package flakehunt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Teeth that moved with the SUT (go-port.md section 4.9 rule 1). tests/kit-flake-hunt.test.sh used to prove its cases with
// 35 single-edit mutants of the bash body; a shim has no body to mutate, so each guard those mutants edited is pinned
// here, by the scenario (a name of the differential test and its goldens) or the Test function that goes red when the
// guard is removed. Every one of the 35 mutants was re-made on the Go source by hand and turned
// `go test -tags nodiff ./internal/maint/flakehunt` red (34 by a failing test, "suite-timeout-unbounded" by a hang that
// the test timeout ends). The table is checked below: a name that no longer exists fails, so a renamed test cannot
// leave a guard unpinned.
var movedTeeth = []struct {
	mutant   string
	pinnedBy []string
}{
	{"broken-never-reported", []string{"classify", "broken-only"}},
	{"flaky-exit-code", []string{"single-flaky"}},
	{"broken-exit-zero", []string{"broken-only"}},
	{"load-pids-untracked", []string{"TestNoWorkerSurvivesAnyWayOut", "TestSignalStopsTheSuiteAndTheLoad"}},
	{"expiry-unchecked", []string{"load-expired-before-the-next-suite", "load-expired-in-the-second-run"}},
	{"exit-trap-removed", []string{"TestNoWorkerSurvivesAnyWayOut"}},
	{"cleanup-kills-nothing", []string{"TestSignalStopsTheSuiteAndTheLoad", "TestNoWorkerSurvivesAnyWayOut"}},
	{"timeout-status-lost", []string{"timeout", "timeout-trapped-term-still-timeout"}},
	{"suite-timeout-unbounded", []string{"timeout", "TestSuiteIgnoringTermIsKilledAfterTheGrace"}},
	{"skip-not-detected", []string{"classify", "skip-mixed-with-pass-is-stable", "skip-line-anywhere"}},
	{"prove-teeth-dropped", []string{"prove-teeth-on"}},
	{"results-not-written", []string{"classify", "summary-forms"}},
	{"last-line-dropped", []string{"suites-file-edges", "run-all-list-no-final-newline-and-blank-lines"}},
	{"load-unbounded", []string{"load-worker-dies-at-load-timeout", "load-worker-command-line-explicit-timeout"}},
	{"load-timeout-constant", []string{"load-worker-command-line-default-timeout", "TestDefaultLoadBound"}},
	{"empty-list-passes", []string{"suite-list-empty", "only-empty-suite-names", "run-all-lists-nothing"}},
	{"nproc-not-probed", []string{"tool-missing-nproc"}},
	{"out-in-repo-allowed", []string{"out-refused-repo-root", "out-refused-dot-from-inside-the-repo", "out-refused-through-a-symlink-into-the-repo"}},
	{"out-nonempty-allowed", []string{"out-existing-nonempty-is-refused", "out-existing-with-only-a-dotfile-is-refused"}},
	{"summary-not-required", []string{"summary-forms", "TestLogFactsAndVerdict"}},
	{"nothing-measured-passes", []string{"nothing-measured-all-skipped"}},
	{"tmpdir-not-cleaned", []string{"suite-environment"}},
	{"tmpdir-shared", []string{"suite-environment"}},
	{"mjs-not-under-node", []string{"mjs-runs-under-node-without-prove-teeth", "TestCommandLine"}},
	{"node-probe-dropped", []string{"mjs-without-node-is-degraded"}},
	{"tier-note-dropped", []string{"tier-core-rejected-falls-back-with-note"}},
	{"dry-mode-applies", []string{"issues-dry-create", "issues-dry-comment-on-existing"}},
	{"dedupe-ignored", []string{"issues-dry-comment-on-existing", "TestFindExisting"}},
	{"prefix-match-loosened", []string{"issues-dry-near-miss-titles-do-not-dedupe", "TestFindExisting"}},
	{"gh-wrong-cwd", []string{"issues-dry-gh-runs-in-the-repo"}},
	{"broken-not-filed", []string{"issues-apply-broken-is-filed", "issues-dry-flaky-and-broken-in-suite-order"}},
	{"tokens-not-unset", []string{"suite-environment", "issues-apply-gh-gets-the-token-suites-do-not"}},
	{"evidence-not-in-body", []string{"issues-evidence-url-in-the-body"}},
	{"evidence-url-unchecked", []string{"invalid-evidence-not-http", "invalid-evidence-whitespace", "invalid-evidence-tab"}},
	{"failed-search-files-anyway", []string{"issues-apply-search-fails-files-nothing"}},
}

// The load generator's own safety (kit issue #2270, the incident of 2026-11-28: a mutation run turned the worker loop's
// bound into an endless loop and left hundreds of busy loops behind a killed test binary). Each guard and the test that
// pins it; none of these mutants may be run against a bound-less loop without the stub timeout of the test world.
var loadSafety = []struct {
	guard    string
	pinnedBy []string
}{
	{"--load above the cap is refused before anything starts", []string{"TestLoadAboveTheCapIsRefused", "TestLoadCapBoundary"}},
	{"the worker loop stops at the cap whatever the plan says", []string{"TestLoadStartNeverExceedsTheCap"}},
	{"every exit path stops the workers (normal, degraded, interrupt, panic)", []string{"TestNoWorkerSurvivesAnyWayOut", "TestNoWorkerSurvivesAPanic", "TestSignalStopsTheSuiteAndTheLoad"}},
	{"a worker dies with its parent even when the parent is killed without cleanup", []string{"TestWorkerDiesWithItsParent"}},
}

func TestMovedTeethArePinnedByRealTests(t *testing.T) {
	t.Parallel()
	known := map[string]bool{}
	for _, sc := range allScenarios() {
		known[sc.name] = true
	}
	var src strings.Builder
	files, _ := filepath.Glob("*_test.go")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src.Write(b)
	}
	for _, g := range loadSafety {
		for _, name := range g.pinnedBy {
			if !strings.Contains(src.String(), "func "+name+"(") {
				t.Errorf("%s: pinned by %q, which is not a Test function", g.guard, name)
			}
		}
	}
	if len(movedTeeth) != 35 {
		t.Errorf("the old suite had 35 mutants, this table pins %d", len(movedTeeth))
	}
	for _, g := range movedTeeth {
		for _, name := range g.pinnedBy {
			if !known[name] && !strings.Contains(src.String(), "func "+name+"(") {
				t.Errorf("%s: pinned by %q, which is neither a scenario nor a Test function", g.mutant, name)
			}
		}
	}
}
