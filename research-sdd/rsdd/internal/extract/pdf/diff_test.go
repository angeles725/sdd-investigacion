//go:build unix && !nodiff

package pdf

import (
	"encoding/json"
	"flag"
	"os"
	"sync"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// updateGolden rewrites testdata/replay/scenarios.json from the frozen legacy script:
//
//	go test ./internal/extract/pdf -run TestDifferential -update-golden
var updateGolden = flag.Bool("update-golden", false, "rewrite testdata/replay/scenarios.json from the legacy script")

// TestDifferential runs every scenario twice, in two worlds with the same files and the same PATH of stubs: the
// frozen legacy extract-pdf.sh (testdata/legacy) in one and the Go command in the other. Exit status, stdout,
// stderr and everything written (working directory, TMPDIR, the tools' call log, with modes) must be equal byte
// for byte. A missing bash fails the test: a skipped differential proves nothing.
func TestDifferential(t *testing.T) {
	stage := kitworld.Stage(t, "testdata/legacy", "extract-pdf.sh")
	var mu sync.Mutex
	golden := map[string]goldenCase{}
	t.Run("scenarios", func(t *testing.T) {
		for _, sc := range scenarios() {
			t.Run(sc.name, func(t *testing.T) {
				t.Parallel()
				if !settle(t, sc) {
					return
				}
				wl, args := sc.prepare(t)
				l := kitworld.RunBash(t, wl.work, wl.environ(), stage+"/extract-pdf.sh", args...)
				lc := sc.caseOf(wl, ran{out: wl.norm(l.Out), err: wl.norm(l.Err), rc: l.RC, tree: wl.snapshot()})
				wg, gargs := sc.prepare(t)
				gc := sc.caseOf(wg, wg.goRun(gargs))
				if lc != gc {
					t.Errorf("legacy and Go differ\n--- legacy\nrc=%d\nstdout=%q\nstderr=%q\ntree:\n%s\n--- go\nrc=%d\nstdout=%q\nstderr=%q\ntree:\n%s",
						lc.RC, lc.Out, lc.Err, lc.Tree, gc.RC, gc.Out, gc.Err, gc.Tree)
				}
				mu.Lock()
				golden[sc.name] = lc
				mu.Unlock()
			})
		}
	})
	if *updateGolden {
		b, err := json.MarshalIndent(golden, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(replayFile, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
