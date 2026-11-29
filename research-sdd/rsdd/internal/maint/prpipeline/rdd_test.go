package prpipeline

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// Kit issue #2870: a START the native review refused for its size (rdd-start exit 16) is its own pipeline state, exit
// 26, so a caller can tell "re-slice the PR" from every other start error. The rdd-start lines above it name the
// provider's code and message; the pipeline passes them through unchanged.
func TestStartSizeRefusalIsItsOwnState(t *testing.T) {
	w := kitworld.New(t)
	happy(w)
	start := "kit-rdd-start: rdd-too-large: lens_context_budget_exceeded: too big\nkit-rdd-start: hint: smaller slices\n"
	_ = os.WriteFile(w.Dir+"/start.txt", []byte(start), 0o644)
	r := goRun(t, w, []string{"--state-dir", w.Dir + "/st", "--no-gate", w.Wt, "7", "b"}, "STUB_START_RC=16", "STUB_START_OUT="+w.Dir+"/start.txt")
	want := start + "kit-pr-pipeline: rdd-too-large: #7: the native review refused the candidate for its size (kit-rdd-start.sh exited 16); " +
		"deliver it as smaller slices, a retry of the same candidate cannot succeed\n"
	if r.rc != 26 || !strings.HasSuffix(r.out, want) || r.err != "" {
		t.Fatalf("%+v\nwant suffix %q", r, want)
	}
	if strings.Contains(r.out, "rdd-start-error") {
		t.Errorf("a size refusal must not read as rdd-start-error: %q", r.out)
	}
	for _, never := range []string{"RDDDRIVE", "gh pr checks", "merge-gate.sh"} {
		if count(w.Calls(), never) != 0 {
			t.Errorf("%q ran after a size refusal: %q", never, w.Calls())
		}
	}
}

// Every other start exit stays rdd-start-error (14): the size state is exit 16 of rdd-start and nothing else.
func TestOtherStartErrorsStayRDDStartError(t *testing.T) {
	for _, rc := range []string{"1", "7", "14", "17", "26"} {
		w := kitworld.New(t)
		happy(w)
		r := goRun(t, w, []string{"--state-dir", w.Dir + "/st", "--no-gate", w.Wt, "7", "b"}, "STUB_START_RC="+rc)
		want := "kit-pr-pipeline: rdd-start-error: #7: kit-rdd-start.sh exited " + rc + "\n"
		if r.rc != 14 || !strings.HasSuffix(r.out, want) || count(w.Calls(), "RDDDRIVE") != 0 {
			t.Errorf("start rc %s: %+v", rc, r)
		}
	}
}

func TestHelpNamesTheSizeRefusalState(t *testing.T) {
	var row string
	for _, l := range strings.Split(help, "\n") {
		if strings.HasPrefix(l, "#   rdd-too-large ") {
			row = l
		}
	}
	if f := strings.Fields(row); len(f) < 4 || f[2] != "26" || !strings.Contains(row, "smaller slices") {
		t.Errorf("help has no `rdd-too-large 26` row naming the remedy: %q", row)
	}
	if !strings.Contains(help, "#   rdd-start-error     14   the review could not be started\n") {
		t.Errorf("the rdd-start-error row changed: the legacy help has it byte for byte")
	}
}
