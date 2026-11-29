package cdphysical

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/fsview"
)

// tree writes the files (a name ending in "/" is a directory) under a fresh directory and returns its view.
func tree(t *testing.T, files ...string) (fsview.View, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	for _, f := range files {
		p := filepath.Join(dir, f)
		if strings.HasSuffix(f, "/") {
			must(t, os.MkdirAll(p, 0o755))
			continue
		}
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, nil, 0o644))
	}
	return fsview.View{Cwd: dir}, dir
}

func TestDiscoverIsBytewiseSortedAndDeduplicated(t *testing.T) {
	t.Parallel()
	v, d := tree(t, "z.sh", "B.sh", "a.sh", "a/b.sh", "é.sh", "A/c.sh")
	want := []string{d + "/A/c.sh", d + "/B.sh", d + "/a.sh", d + "/a/b.sh", d + "/z.sh", d + "/é.sh"}
	if got := discoverFiles(v, []string{d}, false); !reflect.DeepEqual(got, want) {
		t.Errorf("one dir: %q\nwant %q", got, want)
	}
	if got := discoverFiles(v, []string{d, d + "/a", d}, false); !reflect.DeepEqual(got, want) {
		t.Errorf("a dir given twice and one below it: %q\nwant %q", got, want)
	}
}

func TestDiscoverMatchesOnlyRegularFilesNamedDotSh(t *testing.T) {
	t.Parallel()
	v, d := tree(t, ".sh", "x.SH", "x.sh.bak", "x.shx", "sh", "y.sh", "dir.sh/z.sh", "real/r.sh")
	must(t, os.Symlink(d+"/real/r.sh", d+"/lnk.sh"))
	must(t, os.Symlink(d+"/real", d+"/lnkdir"))
	must(t, os.Symlink(d+"/nope", d+"/dangling.sh"))
	want := []string{d + "/.sh", d + "/dir.sh/z.sh", d + "/real/r.sh", d + "/y.sh"}
	if got := discoverFiles(v, []string{d}, false); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestDiscoverPrintsPathsAsFindDoes(t *testing.T) {
	t.Parallel()
	v, d := tree(t, "box/a.sh", "box/s/b.sh")
	for _, c := range []struct {
		arg  string
		want []string
	}{
		{d + "/box", []string{d + "/box/a.sh", d + "/box/s/b.sh"}},
		{d + "/box/", []string{d + "/box/a.sh", d + "/box/s/b.sh"}},
		{d + "/box//", []string{d + "/box//a.sh", d + "/box//s/b.sh"}},
		{"box", []string{"box/a.sh", "box/s/b.sh"}},
		{"box/", []string{"box/a.sh", "box/s/b.sh"}},
		{".", []string{"./box/a.sh", "./box/s/b.sh"}},
		{"./", []string{"./box/a.sh", "./box/s/b.sh"}},
		{"box/s/..", []string{"box/s/../a.sh", "box/s/../s/b.sh"}},
	} {
		if got := discoverFiles(v, []string{c.arg}, false); !reflect.DeepEqual(got, c.want) {
			t.Errorf("find %q: %q, want %q", c.arg, got, c.want)
		}
	}
}

func TestDiscoverSplitsNamesAtNewlines(t *testing.T) {
	t.Parallel()
	v, d := tree(t, "a\nb.sh", "c.sh")
	want := []string{d + "/a", d + "/c.sh", "b.sh"}
	if got := discoverFiles(v, []string{d}, false); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q (each printed line is a file for the loop that reads them)", got, want)
	}
}

func TestDiscoverDefaultScopePrunesSuitesUnderTests(t *testing.T) {
	t.Parallel()
	v, d := tree(t, "tests/a.test.sh", "tests/a/b/c.test.sh", "tests/lib/l.sh", "tests/r.sh", "x.test.sh", "mytests/y.test.sh", "tests.test.sh", "tests/t.test.shx")
	want := []string{d + "/mytests/y.test.sh", d + "/tests.test.sh", d + "/tests/lib/l.sh", d + "/tests/r.sh", d + "/x.test.sh"}
	if got := discoverFiles(v, []string{d}, true); !reflect.DeepEqual(got, want) {
		t.Errorf("default scope: %q\nwant %q", got, want)
	}
	if got := discoverFiles(v, []string{d}, false); len(got) != 7 {
		t.Errorf("an explicit scope scans every .sh file: %q", got)
	}
	// The scan directory itself lies under a directory named tests: every suite below it is pruned.
	v2, d2 := tree(t, "tests/kit/s.test.sh", "tests/kit/n.sh")
	if got, w := discoverFiles(v2, []string{d2 + "/tests/kit"}, true), []string{d2 + "/tests/kit/n.sh"}; !reflect.DeepEqual(got, w) {
		t.Errorf("kit under tests/: %q, want %q", got, w)
	}
}

func TestDiscoverDoesNotEnterASymlinkedScanDirectory(t *testing.T) {
	t.Parallel()
	v, d := tree(t, "real/a.sh")
	must(t, os.Symlink(d+"/real", d+"/lnk"))
	if got := discoverFiles(v, []string{d + "/lnk"}, false); got != nil {
		t.Errorf("find does not enter a symlink given as a starting point: %q", got)
	}
	if got, w := discoverFiles(v, []string{d + "/lnk/"}, false), []string{d + "/lnk/a.sh"}; !reflect.DeepEqual(got, w) {
		t.Errorf("a trailing slash resolves the link: %q, want %q", got, w)
	}
}

func TestDiscoverSkipsWhatIsNotADirectory(t *testing.T) {
	t.Parallel()
	v, d := tree(t, "f.sh")
	if got := discoverFiles(v, []string{d + "/f.sh", d + "/nope", ""}, false); got != nil {
		t.Errorf("a file, a missing path and an empty argument list nothing: %q", got)
	}
}

func TestDiscoverUnreadableDirectoryIsSkippedSilently(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode 000 directory is still readable")
	}
	v, d := tree(t, "a.sh", "sub/b.sh", "ok/c.sh")
	lock(t, d+"/sub")
	want := []string{d + "/a.sh", d + "/ok/c.sh"}
	if got := discoverFiles(v, []string{d}, false); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A directory whose name starts with a dash is scanned as named (divergence 2: the script passed it to find, which
// read it as an option or the start of an expression and listed nothing).
func TestDiscoverScansDirectoriesNamedLikeOptions(t *testing.T) {
	t.Parallel()
	v, _ := tree(t, "-x/a.sh", "!/b.sh", "(/c.sh")
	for _, name := range []string{"-x", "!", "("} {
		got := discoverFiles(v, []string{name}, false)
		if len(got) != 1 || !strings.HasPrefix(got[0], name+"/") {
			t.Errorf("directory %q: %q", name, got)
		}
	}
}
