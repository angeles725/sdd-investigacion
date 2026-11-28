package sources

import (
	"reflect"
	"testing"
)

func TestMaskPipesAndCellAt(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{`a\|b`: "a\x01b", `a\\|b`: "a\\\x01b", `\|\|`: "\x01\x01", `a|b`: "a|b", ``: ""} {
		if got := maskPipes(in); got != want {
			t.Errorf("maskPipes(%q) = %q, want %q", in, got, want)
		}
	}
	if got := unmask("a\x01b|c"); got != "a|b|c" {
		t.Errorf("unmask = %q", got)
	}
	f := []string{"x", "a", "b"}
	for i, want := range map[int]string{0: "", 1: "x", 2: "a", 3: "b", 4: "", -1: ""} {
		if got := cellAt(f, i); got != want {
			t.Errorf("cellAt(%d) = %q, want %q", i, got, want)
		}
	}
}

func TestBaseCmdIsBasenameWithItsShellQuirks(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"a/b.pdf": "b.pdf", "b.pdf": "b.pdf", "a/b/": "b", "x\n": "x", "x/y\n\n": "y", "-": "-", "-x.pdf": "", "--": "", "a/-x": "-x", "/": "/",
	} {
		if got := baseCmd(in); got != want {
			t.Errorf("baseCmd(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGrepQF(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		content, pat string
		want         bool
	}{
		{"alpha beta\n", "beta", true},
		{"alpha beta\n", "gamma", false},
		{"alpha\nbeta\n", "alpha\ngamma", true}, // a newline separates patterns: either one matches
		{"alpha\n", "gamma\nalpha", true},
		{"alpha\n", "gamma\ndelta", false},
		{"x", "", true}, // the empty pattern matches every line of a non-empty file
		{"", "", false}, // and no line of an empty one
		{"x\n", "a\n\nb", true},
		{"", "a", false},
		{"a-b\n", "-b", false}, // taken for an option: grep fails, the script reads "not found"
		{"-b\n", "-b", false},
		{"a - b\n", "-", true},
		{"a\x00b\n", "ab", false},
	} {
		if got := grepQF([]byte(c.content), c.pat); got != c.want {
			t.Errorf("grepQF(%q, %q) = %v, want %v", c.content, c.pat, got, c.want)
		}
	}
}

func TestGrepQxF(t *testing.T) {
	t.Parallel()
	lines := []string{"web-snapshots/a.md", "web-snapshots/b.md"}
	for _, c := range []struct {
		lines []string
		pat   string
		want  bool
	}{
		{lines, "web-snapshots/a.md", true}, {lines, "web-snapshots/b.md", true}, {lines, "web-snapshots/a", false},
		{lines, "a.md", false}, {lines, "x\nweb-snapshots/b.md", true}, {lines, "x\ny", false},
		{nil, "", true}, // an empty list is the one empty line the herestring adds
		{nil, "a", false}, {[]string{"a"}, "", false}, {[]string{""}, "", true}, {lines, "-web", false},
	} {
		if got := grepQxF(c.lines, c.pat); got != c.want {
			t.Errorf("grepQxF(%v, %q) = %v, want %v", c.lines, c.pat, got, c.want)
		}
	}
}

func TestSmallTextHelpers(t *testing.T) {
	t.Parallel()
	if got := mapfileLines([]string{"a", "b\nc", "d\n"}); !reflect.DeepEqual(got, []string{"a", "b", "c", "d", ""}) {
		t.Errorf("mapfileLines = %q", got)
	}
	if got := mapfileLines(nil); got != nil {
		t.Errorf("mapfileLines(nil) = %q", got)
	}
	if pipeCount("a|b||") != 3 || pipeCount("") != 0 {
		t.Error("pipeCount")
	}
	for in, want := range map[string]bool{"": false, "abc012": true, "ABC": false, "g": false, "09af": true, "0 9": false, "é": false} {
		if got := isHexString(in); got != want {
			t.Errorf("isHexString(%q) = %v", in, got)
		}
	}
}
