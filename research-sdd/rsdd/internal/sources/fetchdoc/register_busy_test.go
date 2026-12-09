//go:build unix

package fetchdoc

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/srcregistry"
)

// While another writer holds the registry lock past the wait, the row is not written, the run says BUSY (a typed
// state, not a generic write error), exits 1 and removes the file it installed: nothing is left half-registered.
func TestBusyRegistryIsTypedAndRemovesTheInstalledFile(t *testing.T) {
	for _, m := range regModes() {
		t.Run(m.name, func(t *testing.T) {
			w := newWorld(t, curlWget...)
			w.deps = func(d *Deps) {
				d.Append = func(sdir, row string) error {
					holder, err := os.Open(sdir)
					if err != nil {
						t.Fatal(err)
					}
					defer holder.Close()
					if err := kitmaint.FlockWait(holder, 0, nil); err != nil {
						t.Fatal(err)
					}
					return srcregistry.AppendWait(sdir, row, 0) // a second writer, with no patience
				}
			}
			got := w.goRun(m.args(w)...)
			if got.rc != exitFailure || !strings.Contains(got.err, "fetch-doc: BUSY: SOURCES.md is locked by another writer") || !strings.Contains(got.err, "removed again") {
				t.Errorf("rc=%d err=%q", got.rc, got.err)
			}
			if fs := filesIn(got.tree); len(fs) != 0 {
				t.Errorf("the busy run left files behind: %v", fs)
			}
		})
	}
}
