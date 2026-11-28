package flakehunt

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

const goldenFile = "testdata/golden/scenarios.json"

// goldenCase is what the frozen legacy script did in one scenario (the world directory is <W>).
type goldenCase struct {
	Out   string            `json:"out"`
	Err   string            `json:"err"`
	RC    int               `json:"rc"`
	Files map[string]string `json:"files"`
}

// TestGoldenReplay replays every differential scenario against the frozen oracle's recorded answers, so the checks
// also run where there is no bash oracle (the mutation run, -tags nodiff). A scenario with no golden is a failure:
// the replay must never pass because it compared nothing.
func TestGoldenReplay(t *testing.T) {
	b, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	golden := map[string]goldenCase{}
	if err := json.Unmarshal(b, &golden); err != nil {
		t.Fatal(err)
	}
	scs := allScenarios()
	if len(golden) != len(scs) {
		t.Fatalf("%d goldens for %d scenarios: regenerate with -update-golden", len(golden), len(scs))
	}
	for _, sc := range scs {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			want, ok := golden[sc.name]
			if !ok {
				t.Fatalf("no golden for %s", sc.name)
			}
			w := newWorld(t)
			sc.build(w)
			got := w.goRun(sc.cwdIn(w), w.env(sc.gh, sc.env), sc.args(w))
			if got.rc != want.RC || got.out != want.Out || got.err != want.Err {
				t.Errorf("rc %d out %q err %q\nwant rc %d out %q err %q", got.rc, got.out, got.err, want.RC, want.Out, want.Err)
			}
			if !reflect.DeepEqual(got.snap, want.Files) {
				t.Errorf("written files differ from the oracle's\n%s", mapDiff(want.Files, got.snap))
			}
		})
	}
}

// mapDiff names the paths whose presence or content differs, oracle first.
func mapDiff(want, got map[string]string) string {
	out := ""
	for _, p := range sorted(want) {
		if g, ok := got[p]; !ok || g != want[p] {
			out += "  " + p + ": want `" + want[p] + "` got `" + g + "` (present: " + map[bool]string{true: "yes", false: "no"}[ok] + ")\n"
		}
	}
	for _, p := range sorted(got) {
		if _, ok := want[p]; !ok {
			out += "  " + p + ": unexpected file `" + got[p] + "`\n"
		}
	}
	return out
}
