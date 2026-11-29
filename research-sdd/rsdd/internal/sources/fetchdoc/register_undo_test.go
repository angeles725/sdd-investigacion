package fetchdoc

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/srcregistry"
)

var errBoom = errors.New("boom")

// regMode is one way to install a file: the command line, where the file lands and its stage stubs.
type regMode struct {
	name string
	args func(*world) []string
	rel  string // the installed file, relative to the target directory
}

func regModes() []regMode {
	return []regMode{
		{"doc", doc("http://h/a.pdf"), "sources/datasheets/a.pdf"},
		{"web", func(w *world) []string { return []string{"web", "http://h/page", w.dir} }, "sources/web-snapshots/h_page.md"},
	}
}

// filesIn lists the files (not the directories) of a snapshot.
func filesIn(tree string) []string {
	var out []string
	for _, l := range strings.Split(tree, "\n") {
		if strings.Contains(l, "\t") {
			out = append(out, l)
		}
	}
	return out
}

// A registry that cannot be written must not leave an installed file without its row: the run removes the file it
// installed, so the next run is not refused with exit 4 for a file nobody registered.
func TestRegistryWriteFailureRemovesTheFileThisRunInstalled(t *testing.T) {
	for _, m := range regModes() {
		t.Run(m.name, func(t *testing.T) {
			w := newWorld(t, curlWget...)
			md := w.path("sources/SOURCES.md")
			if err := os.MkdirAll(md, 0o755); err != nil { // a directory in its place: reading it fails, root or not
				t.Fatal(err)
			}
			got := w.goRun(m.args(w)...)
			if got.rc != exitFailure || !strings.Contains(got.err, "cannot update SOURCES.md") || !strings.Contains(got.err, "removed again") {
				t.Errorf("rc=%d err=%q", got.rc, got.err)
			}
			if fs := filesIn(got.tree); len(fs) != 0 {
				t.Errorf("the failed run left files behind: %v", fs)
			}
			if err := os.Remove(md); err != nil {
				t.Fatal(err)
			}
			if again := w.goRun(m.args(w)...); again.rc != 0 {
				t.Errorf("the next run must succeed, got rc=%d err=%q", again.rc, again.err)
			}
		})
	}
}

// A file that is not the one this run installed (another run replaced it) is never removed: the message names it
// and the exact command that drops it.
func TestRegistryWriteFailureKeepsAFileWhoseBytesChanged(t *testing.T) {
	for _, m := range regModes() {
		t.Run(m.name, func(t *testing.T) {
			w := newWorld(t, curlWget...)
			dest := w.path(m.rel)
			w.deps = func(d *Deps) {
				d.Append = func(string, string) error {
					if err := os.WriteFile(dest, []byte("SOMEONE ELSE\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					return errBoom
				}
			}
			got := w.goRun(m.args(w)...)
			if b, _ := os.ReadFile(dest); got.rc != exitFailure || string(b) != "SOMEONE ELSE\n" {
				t.Errorf("rc=%d file=%q: a file with other bytes must stay", got.rc, b)
			}
			for _, s := range []string{"cannot update SOURCES.md: boom", "left in place", "rm -- '" + dest + "'"} {
				if !strings.Contains(got.err, s) {
					t.Errorf("stderr lacks %q: %q", s, got.err)
				}
			}
		})
	}
}

// When the installed file cannot be removed the message names the exact repair, and the file is untouched.
func TestRegistryWriteFailureNamesTheRepairWhenTheRemovalFails(t *testing.T) {
	for _, m := range regModes() {
		t.Run(m.name, func(t *testing.T) {
			w := newWorld(t, curlWget...)
			dest := w.path(m.rel)
			w.deps = func(d *Deps) {
				d.Append = func(string, string) error { return errBoom }
				d.Remove = func(string) error { return errBoom }
			}
			got := w.goRun(m.args(w)...)
			if !exists(dest) || got.rc != exitFailure {
				t.Errorf("rc=%d exists=%v: nothing was removed", got.rc, exists(dest))
			}
			for _, s := range []string{"cannot update SOURCES.md: boom", "could not be removed: boom", "repair: rm -- '" + dest + "'"} {
				if !strings.Contains(got.err, s) {
					t.Errorf("stderr lacks %q: %q", s, got.err)
				}
			}
		})
	}
}

// With --replace the old bytes were archived and their row retargeted before the new file was installed. A failed
// row for the new file removes only the new file: the old bytes stay registered under their versioned name.
func TestRegistryWriteFailureAfterReplaceKeepsTheArchivedBytesRegistered(t *testing.T) {
	w := newWorld(t, curlWget...)
	w.setEnv("STUB_BODY=NEW")
	seeded("datasheets/a.pdf", "OLD\n")(w)
	w.deps = func(d *Deps) { d.Append = func(string, string) error { return errBoom } }
	got := w.goRun(withFlag("--replace", doc("http://h/a.pdf"))(w)...)
	old := srcregistry.SHA256Hex([]byte("OLD\n"))
	versioned := "datasheets/a." + old[:12] + ".pdf"
	md, _ := os.ReadFile(w.path("sources/SOURCES.md"))
	if got.rc != exitFailure || exists(w.path("sources/datasheets/a.pdf")) {
		t.Errorf("rc=%d err=%q: the new file must be gone", got.rc, got.err)
	}
	if b, _ := os.ReadFile(w.path("sources/" + versioned)); string(b) != "OLD\n" || !srcregistry.HasRow(md, versioned, old) || srcregistry.HasRow(md, "datasheets/a.pdf", "") {
		t.Errorf("the old bytes must stay registered under %s: %q\n%s", versioned, b, md)
	}
}

// What stands at the path after the failed write decides what the undo does: a symlink (not a regular file, so not
// what this run installed) stays and is named; a file another run already removed needs nothing.
func TestRegistryWriteFailureWhenThePathIsNoLongerOurFile(t *testing.T) {
	for _, m := range regModes() {
		for _, c := range []struct {
			name, want string
			swap       func(dest string) error
		}{
			{"symlink", "left in place", func(dest string) error {
				if err := os.Remove(dest); err != nil {
					return err
				}
				return os.Symlink("/nonexistent/elsewhere", dest)
			}},
			{"gone", "is already gone", os.Remove},
		} {
			t.Run(m.name+"/"+c.name, func(t *testing.T) {
				w := newWorld(t, curlWget...)
				dest := w.path(m.rel)
				w.deps = func(d *Deps) {
					d.Append = func(string, string) error {
						if err := c.swap(dest); err != nil {
							t.Fatal(err)
						}
						return errBoom
					}
				}
				got := w.goRun(m.args(w)...)
				_, lerr := os.Lstat(dest)
				if got.rc != exitFailure || !strings.Contains(got.err, c.want) || (c.name == "symlink") != (lerr == nil) {
					t.Errorf("rc=%d lstat=%v err=%q: want %q", got.rc, lerr, got.err, c.want)
				}
			})
		}
	}
}
