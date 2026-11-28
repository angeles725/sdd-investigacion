package pdf

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const replayFile = "testdata/replay/scenarios.json"

// goldenCase is what the frozen legacy script produced for one scenario (paths are <R>, mktemp names tmp.<X>).
type goldenCase struct {
	Out  string `json:"out"`
	Err  string `json:"err"`
	RC   int    `json:"rc"`
	Tree string `json:"tree"`
}

// settle drops what a scenario declares out of scope (the temporary directory the script leaks) and reports
// whether the scenario can run on this host. A skip names its reason: it is a typed message, never silence.
func settle(t *testing.T, sc scenario) bool {
	t.Helper()
	for _, n := range sc.needs {
		if _, err := exec.LookPath(n); err != nil {
			t.Skipf("SKIP: %s needs %s on the host (not found): the scenario was not run", sc.name, n)
			return false
		}
	}
	if sc.skipRoot && os.Geteuid() == 0 {
		t.Skipf("SKIP: %s means nothing to root (permission bits are ignored): the scenario was not run", sc.name)
		return false
	}
	return true
}

func (sc scenario) caseOf(w *world, r ran) goldenCase {
	tree := r.tree
	if sc.leaksTmp {
		var keep []string
		for _, l := range strings.Split(tree, "\n") {
			if !strings.HasPrefix(l, "tmp/tmp.") {
				keep = append(keep, l)
			}
		}
		tree = strings.Join(keep, "\n")
	}
	return goldenCase{Out: r.out, Err: r.err, RC: r.rc, Tree: tree}
}

// prepare builds the world of a scenario, applies its setup and returns its arguments.
func (sc scenario) prepare(t *testing.T) (*world, []string) {
	t.Helper()
	w := newWorld(t, sc)
	if sc.setup != nil {
		sc.setup(w)
	}
	args := []string(nil)
	if sc.args != nil {
		args = sc.args(w)
	}
	return w, args
}

// TestGoldenReplay replays every differential scenario against the answers the frozen script gave, so the checks
// also run where there is no bash oracle (the mutation run, -tags nodiff). A scenario with no recorded answer is a
// failure: the replay must never pass because it compared nothing.
func TestGoldenReplay(t *testing.T) {
	b, err := os.ReadFile(replayFile)
	if err != nil {
		t.Fatal(err)
	}
	golden := map[string]goldenCase{}
	if err := json.Unmarshal(b, &golden); err != nil {
		t.Fatal(err)
	}
	scs := scenarios()
	if len(golden) != len(scs) {
		t.Fatalf("%d recorded answers for %d scenarios: regenerate with -update-golden", len(golden), len(scs))
	}
	for _, sc := range scs {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			want, ok := golden[sc.name]
			if !ok {
				t.Fatalf("no recorded answer for %s", sc.name)
			}
			if !settle(t, sc) {
				return
			}
			w, args := sc.prepare(t)
			if got := sc.caseOf(w, w.goRun(args)); got != want {
				t.Errorf("rc %d out %q err %q tree\n%s\nwant rc %d out %q err %q tree\n%s", got.RC, got.Out, got.Err, got.Tree, want.RC, want.Out, want.Err, want.Tree)
			}
		})
	}
}
