package parity

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/observed"
)

// The recordings (testdata/recorded) are the legacy script's answer to every case of allCases(), written by the
// differential test (VERIFYPARITY_UPDATE=1, needs bash). TestReplay needs no bash, so it also runs where the
// differential does not (a build without bash, gremlins' -tags nodiff): the port is checked against the same recorded
// behaviour either way.

// recordDir is absolute and computed at init, while the working directory is still the package directory: a relative
// case changes into its box.
var recordDir, recordDirErr = filepath.Abs(filepath.Join("testdata", "recorded"))

func recordPath(name string) string {
	if recordDirErr != nil {
		panic(recordDirErr)
	}
	return filepath.Join(recordDir, strings.ReplaceAll(name, "/", "__")+".txt")
}

// encodeRun is the recording format: three lines, rc then the two streams as Go-quoted strings.
func encodeRun(r observed.Run) string {
	return fmt.Sprintf("rc=%d\nstdout=%s\nstderr=%s\n", r.RC, strconv.Quote(r.Stdout), strconv.Quote(r.Stderr))
}

func decodeRun(b []byte) (observed.Run, error) {
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "rc=") || !strings.HasPrefix(lines[1], "stdout=") || !strings.HasPrefix(lines[2], "stderr=") {
		return observed.Run{}, fmt.Errorf("malformed recording")
	}
	rc, err := strconv.Atoi(strings.TrimPrefix(lines[0], "rc="))
	if err != nil {
		return observed.Run{}, err
	}
	out, err := strconv.Unquote(strings.TrimPrefix(lines[1], "stdout="))
	if err != nil {
		return observed.Run{}, err
	}
	er, err := strconv.Unquote(strings.TrimPrefix(lines[2], "stderr="))
	if err != nil {
		return observed.Run{}, err
	}
	return observed.New(out, er, rc), nil
}

func readRecording(t *testing.T, name string) observed.Run {
	t.Helper()
	b, err := os.ReadFile(recordPath(name))
	if err != nil {
		t.Fatalf("no recording for case %q (run the differential with VERIFYPARITY_UPDATE=1): %v", name, err)
	}
	r, err := decodeRun(b)
	if err != nil {
		t.Fatalf("recording of %q: %v", name, err)
	}
	return r
}

// runReplay runs every case selected by sequential through the Go command and compares it with its recording.
func runReplay(t *testing.T, sequential bool) {
	n := 0
	for _, c := range allCases() {
		if c.seq() != sequential {
			continue
		}
		n++
		t.Run(c.name, func(t *testing.T) {
			if !sequential {
				t.Parallel()
			}
			c.skipRoot(t)
			root := mkBox(t, c)
			observed.Same(t, c.name, readRecording(t, c.name), c.goRun(t, root))
		})
	}
	if n == 0 {
		t.Fatal("no cases selected")
	}
}

func TestReplay(t *testing.T)           { runReplay(t, false) }
func TestReplaySequential(t *testing.T) { runReplay(t, true) }

// Every case has exactly one recording and every recording has a case: a renamed or dropped case cannot leave a
// stale file behind, and a new one cannot run unrecorded.
func TestRecordingsMatchCases(t *testing.T) {
	t.Parallel()
	want := map[string]bool{}
	for _, c := range allCases() {
		p := filepath.Base(recordPath(c.name))
		if want[p] {
			t.Errorf("two cases share the recording %s", p)
		}
		want[p] = true
	}
	ents, err := os.ReadDir(recordDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if !want[e.Name()] {
			t.Errorf("recording %s has no case", e.Name())
		}
		delete(want, e.Name())
	}
	for p := range want {
		t.Errorf("case without a recording: %s", p)
	}
}
