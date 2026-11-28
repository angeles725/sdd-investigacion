//go:build unix

package tool

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Recorded replay: every scenario was run once against the frozen script (go test -run TestRecordLegacy
// -update-recorded, which needs bash) and the normalised outcome is kept under testdata/recorded. This test replays
// the Go command against those records WITHOUT bash, so a build that cannot run the oracle (the `nodiff` teeth
// build, a host without bash) still compares the port with what the script did. The differential test also checks
// each record against the live script, so a record cannot go stale unnoticed.

var updateRecorded = flag.Bool("update-recorded", false, "re-record testdata/recorded from the frozen legacy script (needs bash)")

const recordedDir = "testdata/recorded"

type recorded struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Exit   int    `json:"exit"`
	Calls  string `json:"calls"`
	Files  string `json:"files"`
}

func (r recorded) outcome() outcome {
	return outcome{Out: r.Stdout, Err: r.Stderr, RC: r.Exit, Calls: r.Calls, Files: r.Files}
}

func recordPath(name string) string { return filepath.Join(recordedDir, name+".json") }

// diffOutcomes lists every field on which two outcomes differ (loose: stderr is a declared divergence).
func diffOutcomes(name string, l, g outcome, loose string) []string {
	var bad []string
	cmp := func(field, a, b string) {
		if a != b {
			bad = append(bad, name+": "+field+" differs\n"+firstDiff(a, b))
		}
	}
	cmp("stdout", l.Out, g.Out)
	if loose == "" {
		cmp("stderr", l.Err, g.Err)
	}
	cmp("calls", l.Calls, g.Calls)
	cmp("files", l.Files, g.Files)
	if l.RC != g.RC {
		bad = append(bad, name+": exit legacy "+strconv.Itoa(l.RC)+", rsdd "+strconv.Itoa(g.RC))
	}
	return bad
}

func readRecorded(t *testing.T, name string) recorded {
	t.Helper()
	b, err := os.ReadFile(recordPath(name))
	if err != nil {
		t.Fatalf("no recording for scenario %s (an absent oracle proves nothing; run -update-recorded): %v", name, err)
	}
	var r recorded
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("recording %s: %v", name, err)
	}
	return r
}

func TestReplayRecorded(t *testing.T) {
	for _, sc := range allScenarios() {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			want := readRecorded(t, sc.name).outcome()
			got := sc.run(t, (*world).golang)
			sc.checkExpectations(t, "rsdd", got)
			for _, p := range diffOutcomes(sc.name, want, got, sc.loose) {
				t.Error(p)
			}
		})
	}
}

func writeRecorded(t *testing.T, name string, o outcome) {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(recorded{Stdout: o.Out, Stderr: o.Err, Exit: o.RC, Calls: o.Calls, Files: o.Files}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(recordedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recordPath(name), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
