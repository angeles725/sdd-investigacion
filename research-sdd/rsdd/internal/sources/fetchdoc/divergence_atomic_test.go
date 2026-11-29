package fetchdoc

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/srcregistry"
)

// allDivergences is the intended differences of divergence_test.go plus the all-or-nothing ones of issue #2750.
func allDivergences() []divergence { return append(divergences(), atomicDivergences()...) }

// readOnlySources makes the sources directory unwritable for the run (SOURCES.md cannot be replaced there; the
// sub-directories stay writable), restoring it when the test ends. The case needs a non-root user.
func readOnlySources(w *world) {
	if os.Geteuid() == 0 {
		w.t.Skip("a permission case needs a non-root user")
	}
	dir := w.path("sources")
	if err := os.Chmod(dir, 0o555); err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
}

func atomicDivergences() []divergence {
	return []divergence{
		{name: "replace-registry-failure-undoes-the-archive", stubs: curlWget, env: []string{"STUB_BODY=NEW"},
			setup: func(w *world) { seeded("datasheets/a.pdf", "OLD\n")(w); readOnlySources(w) },
			args:  withFlag("--replace", doc("http://h/a.pdf")),
			check: func(t *testing.T, w *world, got ran) {
				old := srcregistry.SHA256Hex([]byte("OLD\n"))[:12]
				if got.rc != 1 || !strings.Contains(got.err, "could not update SOURCES.md") || !strings.Contains(got.err, "the archive step was undone") {
					t.Errorf("rc=%d err=%q", got.rc, got.err)
				}
				if b, _ := os.ReadFile(w.path("sources/datasheets/a.pdf")); string(b) != "OLD\n" || fileNamed(t, w, "a."+old+".pdf") {
					t.Errorf("the old bytes must still be at their registered path, with no versioned copy: %q", b)
				}
			},
			legacy: func(t *testing.T, w *world, got ran) {
				old := srcregistry.SHA256Hex([]byte("OLD\n"))[:12]
				md, _ := os.ReadFile(w.path("sources/SOURCES.md"))
				if got.rc != 1 || !strings.Contains(got.err, "SOURCES.md': Permission denied") || fileNamed(t, w, "a.pdf") || !fileNamed(t, w, "a."+old+".pdf") ||
					!srcregistry.HasRow(md, "datasheets/a.pdf", "") {
					t.Errorf("the legacy script left the old bytes archived while SOURCES.md still lists a.pdf: rc=%d err=%q", got.rc, got.err)
				}
			}},
		{name: "registry-write-failure-removes-the-installed-file", stubs: curlWget,
			setup: func(w *world) { _ = os.MkdirAll(w.path("sources/SOURCES.md"), 0o755) },
			args:  doc("http://h/a.pdf"),
			check: func(t *testing.T, w *world, got ran) {
				if got.rc != 1 || !strings.Contains(got.err, "cannot update SOURCES.md") || !strings.Contains(got.err, "removed again") || fileNamed(t, w, "a.pdf") {
					t.Errorf("rc=%d err=%q: the installed file must be removed with the failed row", got.rc, got.err)
				}
			},
			legacy: func(t *testing.T, w *world, got ran) {
				if got.rc != 1 || !strings.Contains(got.err, "SOURCES.md: Is a directory") || !fileNamed(t, w, "a.pdf") {
					t.Errorf("the legacy script left the installed file without a row: rc=%d err=%q", got.rc, got.err)
				}
			}},
	}
}
