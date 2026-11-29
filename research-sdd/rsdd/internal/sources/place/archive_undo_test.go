package place

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/srcregistry"
)

// tree lists every file under dir with its content, so a test can compare the whole tree before and after a failure.
func tree(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		lines = append(lines, strings.TrimPrefix(p, dir)+"="+string(b))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

var errBoom = errors.New("boom")

// seededReplace is a --replace fixture: datasheets/a.pdf holds OLD and is registered, a download holds NEW.
func seededReplace(t *testing.T) (x *fx, dest, part, oldSHA string) {
	t.Helper()
	x = newFx(t, true)
	dest = x.sub + "/a.pdf"
	part = dest + ".fetchdoc-part.1"
	write(t, dest, "OLD")
	write(t, part, "NEW")
	oldSHA = srcregistry.SHA256Hex([]byte("OLD"))
	register(t, x, "datasheets/a.pdf", oldSHA)
	return x, dest, part, oldSHA
}

func failRetarget(string, string, string, string) (int, error) { return 0, errBoom }

// A failed row update must not leave the old bytes under a name no row points to: the rename is undone.
func TestArchiveUndoesTheRenameWhenTheRetargetFails(t *testing.T) {
	x, dest, part, _ := seededReplace(t)
	x.p.Retarget = failRetarget
	before := tree(t, x.sdir)
	if same, code := x.p.Install(part, dest); same || code != ExitFailure {
		t.Fatalf("same=%v code=%d", same, code)
	}
	if got := tree(t, x.sdir); got != before {
		t.Errorf("the tree changed after a failed archive:\nbefore:\n%s\nafter:\n%s", before, got)
	}
	for _, s := range []string{"fetch-doc: could not update SOURCES.md: boom\n", "archive step was undone", "nothing was replaced"} {
		if !strings.Contains(x.err.String(), s) {
			t.Errorf("stderr lacks %q: %q", s, x.err.String())
		}
	}
}

// When the undo fails too, the message names the exact command that restores the tree, and running it does.
func TestArchiveNamesTheRepairWhenTheUndoFails(t *testing.T) {
	x, dest, part, oldSHA := seededReplace(t)
	x.p.Retarget = failRetarget
	calls := 0
	x.p.Rename = func(o, n string) error {
		if calls++; calls > 1 {
			return errBoom
		}
		return os.Rename(o, n)
	}
	mdBefore := read(t, x.sdir+"/SOURCES.md")
	if _, code := x.p.Install(part, dest); code != ExitFailure {
		t.Fatalf("code=%d", code)
	}
	vpath := x.sub + "/a." + oldSHA[:12] + ".pdf"
	if exists(dest) || read(t, vpath) != "OLD" {
		t.Fatalf("the old bytes must be where the repair says: dest exists=%v versioned=%q", exists(dest), read(t, vpath))
	}
	if read(t, x.sdir+"/SOURCES.md") != mdBefore {
		t.Error("SOURCES.md changed although its update failed")
	}
	repair := "mv -- " + ShellQuote(vpath) + " " + ShellQuote(dest)
	if !strings.Contains(x.err.String(), repair) || !strings.Contains(x.err.String(), "could not update SOURCES.md: boom") {
		t.Fatalf("the message must name the repair %q: %q", repair, x.err.String())
	}
	if err := os.Rename(vpath, dest); err != nil { // what the repair command does
		t.Fatal(err)
	}
	if ok, _ := srcregistry.Has(x.sdir, "datasheets/a.pdf", oldSHA); !ok || read(t, dest) != "OLD" {
		t.Error("after the repair the registry and the tree must agree again")
	}
}

// The versioned name already holds the same old bytes (A->B->A->B): a failed row update must keep dest in place.
func TestArchiveKeepsDestWhenTheVersionedCopyExistsAndTheRetargetFails(t *testing.T) {
	x, dest, part, oldSHA := seededReplace(t)
	write(t, x.sub+"/a."+oldSHA[:12]+".pdf", "OLD")
	x.p.Retarget = failRetarget
	before := tree(t, x.sdir)
	if _, code := x.p.Install(part, dest); code != ExitFailure {
		t.Fatalf("code=%d", code)
	}
	if got := tree(t, x.sdir); got != before {
		t.Errorf("the tree changed after a failed archive:\nbefore:\n%s\nafter:\n%s", before, got)
	}
}

// PRESERVE: a rename that fails keeps the current bytes and leaves SOURCES.md alone, as before.
func TestArchiveRenameFailureChangesNothing(t *testing.T) {
	x, dest, part, _ := seededReplace(t)
	x.p.Rename = func(string, string) error { return errBoom }
	before := tree(t, x.sdir)
	if _, code := x.p.Install(part, dest); code != ExitFailure {
		t.Fatalf("code=%d", code)
	}
	if got := tree(t, x.sdir); got != before || !strings.Contains(x.err.String(), "could not archive the old bytes of") {
		t.Errorf("tree changed or message lost: %q\n%s", x.err.String(), got)
	}
}
