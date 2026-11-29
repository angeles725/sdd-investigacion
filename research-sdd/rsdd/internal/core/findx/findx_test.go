package findx

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func tree(t *testing.T, files ...string) string {
	t.Helper()
	d := t.TempDir()
	for _, f := range files {
		p := filepath.Join(d, f)
		if f[len(f)-1] == '/' {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func paths(start string, depth int) []string {
	var out []string
	Walk(start, depth, func(e Entry) { out = append(out, e.Path) })
	sort.Strings(out)
	return out
}

func TestJoinKeepsTheStartPointSpelling(t *testing.T) {
	for _, c := range []struct{ parent, name, want string }{
		{"a", "x", "a/x"}, {"a/", "x", "a/x"}, {"a//", "x", "a//x"}, {"/", "x", "/x"}, {"", "x", "/x"},
	} {
		if got := Join(c.parent, c.name); got != c.want {
			t.Errorf("Join(%q, %q) = %q, want %q", c.parent, c.name, got, c.want)
		}
	}
}

func TestWalkDepthLimitsAndStartPoint(t *testing.T) {
	d := tree(t, "a", "s/b", "s/t/c", "s/t/u/d")
	for _, c := range []struct {
		depth int
		want  []string
	}{
		{0, []string{d}},
		{1, []string{d, d + "/a", d + "/s"}},
		{2, []string{d, d + "/a", d + "/s", d + "/s/b", d + "/s/t"}},
		{NoLimit, []string{d, d + "/a", d + "/s", d + "/s/b", d + "/s/t", d + "/s/t/c", d + "/s/t/u", d + "/s/t/u/d"}},
	} {
		if got := paths(d, c.depth); !reflect.DeepEqual(got, c.want) {
			t.Errorf("depth %d: got %v, want %v", c.depth, got, c.want)
		}
	}
}

func TestWalkVisitsAnEntryBeforeItsChildrenInDirectoryOrder(t *testing.T) {
	d := tree(t, "p/q", "p/r", "z", "m")
	var got []string
	Walk(d, NoLimit, func(e Entry) { got = append(got, e.Path) })
	f, err := os.Open(d)
	if err != nil {
		t.Fatal(err)
	}
	top, _ := f.Readdirnames(-1)
	f.Close()
	var want []string
	want = append(want, d)
	for _, n := range top {
		want = append(want, d+"/"+n)
		if n == "p" {
			g, _ := os.Open(d + "/p")
			kids, _ := g.Readdirnames(-1)
			g.Close()
			for _, k := range kids {
				want = append(want, d+"/p/"+k)
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("order differs from readdir:\n got %v\nwant %v", got, want)
	}
}

func TestWalkNeverEntersASymlinkStartPointUnlessItEndsInASlash(t *testing.T) {
	d := tree(t, "real/sub/f")
	if err := os.Symlink("real", d+"/lnk"); err != nil {
		t.Fatal(err)
	}
	if got := paths(d+"/lnk", NoLimit); !reflect.DeepEqual(got, []string{d + "/lnk"}) {
		t.Errorf("a symlink start point was entered: %v", got)
	}
	want := []string{d + "/lnk/", d + "/lnk/sub", d + "/lnk/sub/f"}
	if got := paths(d+"/lnk/", NoLimit); !reflect.DeepEqual(got, want) {
		t.Errorf("trailing slash: got %v, want %v", got, want)
	}
}

func TestWalkDoesNotFollowSymlinksBelowTheStart(t *testing.T) {
	d := tree(t, "real/f", "top/")
	if err := os.Symlink("../real", d+"/top/lnk"); err != nil {
		t.Fatal(err)
	}
	var modes []os.FileMode
	var got []string
	Walk(d+"/top", NoLimit, func(e Entry) { got = append(got, e.Path); modes = append(modes, e.Mode) })
	if !reflect.DeepEqual(got, []string{d + "/top", d + "/top/lnk"}) || modes[1]&os.ModeSymlink == 0 {
		t.Errorf("got %v %v", got, modes)
	}
}

func TestWalkSkipsAMissingStartAndAnUnreadableDirectory(t *testing.T) {
	d := tree(t, "ok/f", "locked/g")
	if got := paths(d+"/missing", NoLimit); len(got) != 0 {
		t.Errorf("a missing start yielded %v", got)
	}
	if os.Geteuid() == 0 {
		return
	}
	if err := os.Chmod(d+"/locked", 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(d+"/locked", 0o755) })
	want := []string{d, d + "/locked", d + "/ok", d + "/ok/f"}
	if got := paths(d, NoLimit); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFilesKeepsRegularFilesOnlyAndTheStartPointItself(t *testing.T) {
	d := tree(t, "a.md", "dir/b.md", "dir/c.txt")
	if err := os.Symlink("a.md", d+"/ln.md"); err != nil {
		t.Fatal(err)
	}
	got := Files(d, NoLimit, func(e Entry) bool { return NameSuffix(e.Name, ".MD", true) })
	sort.Strings(got)
	if want := []string{d + "/a.md", d + "/dir/b.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Files(d+"/a.md", 0, nil); !reflect.DeepEqual(got, []string{d + "/a.md"}) {
		t.Errorf("a file start point must be listed: %v", got)
	}
	if got := Files(d, 0, nil); len(got) != 0 {
		t.Errorf("a directory is not a file: %v", got)
	}
}

func TestStartPointNameIsItsBasename(t *testing.T) {
	for in, want := range map[string]string{"a/b": "b", "a/b/": "b", "a//": "a", "/": "/", "x": "x"} {
		if got := baseOf(in); got != want {
			t.Errorf("baseOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNameGlob(t *testing.T) {
	for _, c := range []struct {
		name, mid, tail string
		fold, want      bool
	}{
		{"x-block1.md", "block", ".md", true, true},
		{"X-BLOCK1.MD", "block", ".md", true, true},
		{"X-BLOCK1.MD", "block", ".md", false, false},
		{"block.md", "block", ".md", true, true},
		{".md", "block", ".md", true, false},
		{"block", "block", ".md", true, false},
		{"b.mdblock", "block", ".md", true, false},
		{"my.template.md", "", ".template.md", false, true},
		{".template.md", "", ".template.md", false, true},
		{"x-block7.md", "", "block7.md", true, true},
		{"x-block17.md", "", "block7.md", true, false},
	} {
		if got := NameGlob(c.name, c.mid, c.tail, c.fold); got != c.want {
			t.Errorf("NameGlob(%q, %q, %q, fold=%v) = %v, want %v", c.name, c.mid, c.tail, c.fold, got, c.want)
		}
	}
	if !NameSuffix("A.PDF", ".pdf", true) || NameSuffix("A.PDF", ".pdf", false) {
		t.Error("NameSuffix fold handling")
	}
}

// `LC_ALL=C find -iname` folds exactly A-Z onto a-z, on the name and on the pattern: 'a' and 'A' both match the
// files A and a, 'z' and 'Z' both match Z and z, 'ba' matches BA, 'xz' matches xZ. The bytes next to that range
// are not letters and never fold: '`' does not match the file @ nor '@' the file `, '{' does not match [ nor
// '\[' the file {, 'b`' does not match B@ and 'b{' does not match B[. (GNU find 4.9.0; -name 'a' matches a only.)
func TestNameSuffixFoldsExactlyTheRangeAToZ(t *testing.T) {
	for _, c := range []struct {
		name, tail string
		want       bool
	}{
		// The range ends, as the only letter: the first byte that needs folding.
		{"A", "a", true}, {"Z", "z", true}, {"a", "A", true}, {"z", "Z", true},
		// As a later letter, after a lower-case one and after another upper-case one.
		{"xA", "xa", true}, {"xZ", "xz", true}, {"BA", "ba", true}, {"BZ", "bz", true},
		// One byte below A and one above Z, alone and after a letter that does fold.
		{"@", "`", false}, {"`", "@", false}, {"[", "{", false}, {"{", "[", false},
		{"B@", "b`", false}, {"B[", "b{", false},
	} {
		if got := NameSuffix(c.name, c.tail, true); got != c.want {
			t.Errorf("NameSuffix(%q, %q, fold) = %v, want %v", c.name, c.tail, got, c.want)
		}
	}
	if NameSuffix("A", "a", false) || NameSuffix("z", "Z", false) {
		t.Error("-name must not fold A or Z")
	}
}
