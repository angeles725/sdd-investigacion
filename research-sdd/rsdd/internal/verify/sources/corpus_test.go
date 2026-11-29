package sources

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsBlockName(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{
		"x-block1.md": true, "x-bloque1.md": true, "X-BLOCK1.MD": true, "block.md": true, "bloque.md": true, "myblocks.md": true,
		"x-block1.template.md": false, "x.template.md": false, ".template.md": false, "block": false, "block.txt": false, ".md": false,
		"blo.md": false, "x-block1.md.bak": false, "BlOqUe9.Md": true, "x-block.TEMPLATE.md": true, "mdblock": false,
	} {
		if got := isBlockName(in); got != want {
			t.Errorf("isBlockName(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestShallowestPicksFewestSlashesThenTextThenWholeLine(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		paths []string
		want  string
	}{
		{"none", nil, ""},
		{"single", []string{"t/a/x-block1.md"}, "t/a/x-block1.md"},
		{"fewer slashes win", []string{"t/a/b/x-block1.md", "t/z/x-block1.md"}, "t/z/x-block1.md"},
		{"fewer slashes win last", []string{"t/a/b/x-block1.md", "t/c/d/x-block1.md", "t/z/x-block1.md"}, "t/z/x-block1.md"},
		{"fewer slashes win first", []string{"t/z/x-block1.md", "t/a/b/x-block1.md"}, "t/z/x-block1.md"},
		{"tie goes to the smaller text", []string{"t/b/x-block1.md", "t/a/x-block1.md", "t/c/x-block1.md"}, "t/a/x-block1.md"},
		{"upper case sorts before lower", []string{"t/a/x.md", "t/B/x.md"}, "t/B/x.md"},
		{"a newline makes two records and the first is kept", []string{"t/a\nb/x-block1.md", "t/z/x-block1.md"}, "b/x-block1.md"},
		{"an empty record sorts first", []string{"t/a/x-block1.md", "q\n"}, ""},
	} {
		if got := shallowest(c.paths); got != c.want {
			t.Errorf("%s: shallowest = %q, want %q", c.name, got, c.want)
		}
	}
	if compareRecords("a\tb", "a\tc") >= 0 || compareRecords("a\tc", "a\tb") <= 0 || compareRecords("a\tb", "a\tb") != 0 {
		t.Error("equal text up to the first tab falls back to the whole line")
	}
	if firstField("a\tb\tc") != "a" || firstField("abc") != "abc" || firstField("\tx") != "" {
		t.Error("firstField")
	}
	if compareRecords("a\tz", "b") >= 0 || compareRecords("b", "a\tz") <= 0 {
		t.Error("the text up to the first tab decides before the whole line")
	}
	if compareRecords("a/b", "c") <= 0 || compareRecords("c", "a/b") >= 0 {
		t.Error("the slash count decides first")
	}
}

func TestResolveCorpus(t *testing.T) {
	t.Parallel()
	write := func(t *testing.T, root string, names ...string) {
		for _, n := range names {
			p := filepath.Join(root, n)
			must(t, os.MkdirAll(filepath.Dir(p), 0o755))
			must(t, os.WriteFile(p, []byte("x"), 0o644))
		}
	}
	for _, c := range []struct {
		name  string
		files []string
		want  string // relative to the target; "" is the target itself
	}{
		{"root block", []string{"x-block1.md", "sub/y-block1.md"}, ""},
		{"only a template at the root", []string{"x.template.md", "sub/y-block1.md"}, "sub"},
		{"subdir", []string{"corpus/x-block1.md"}, "corpus"},
		{"depth three", []string{"a/b/x-block1.md"}, "a/b"},
		{"four levels are out of reach", []string{"a/b/c/d/x-block1.md"}, ""},
		{"git excluded", []string{".git/x-block1.md"}, ""},
		{"git excluded, sibling found", []string{".git/x-block1.md", "z/y-block1.md"}, "z"},
		{"nothing", []string{"notes.txt"}, ""},
	} {
		root := filepath.Join(t.TempDir(), "t")
		must(t, os.Mkdir(root, 0o755))
		write(t, root, c.files...)
		want := root
		if c.want != "" {
			want = root + "/" + c.want
		}
		if got := resolveCorpus(root); got != want {
			t.Errorf("%s: resolveCorpus = %q, want %q", c.name, got, want)
		}
	}
}
