package shellx

import (
	"reflect"
	"testing"
)

func TestBlankAndSpaceClassesAreTheGlibcUTF8Ones(t *testing.T) {
	blank := []rune{'\t', ' ', 0x1680, 0x2000, 0x2003, 0x2006, 0x2008, 0x200a, 0x205f, 0x3000}
	notBlank := []rune{'\n', '\r', 0xa0, 0x2007, 0x202f, 0x200b, 'a', 0x85, 0x2028}
	for _, r := range blank {
		if !IsBlank(r) || !IsSpace(r) {
			t.Errorf("U+%04X must be blank and space", r)
		}
	}
	for _, r := range notBlank {
		if IsBlank(r) {
			t.Errorf("U+%04X is not blank", r)
		}
	}
	for _, r := range []rune{'\n', '\v', '\f', '\r', 0x2028, 0x2029} {
		if !IsSpace(r) {
			t.Errorf("U+%04X must be space", r)
		}
	}
	for _, r := range []rune{0xa0, 0x2007, 0x202f, 0x85, 'x', 0} {
		if IsSpace(r) {
			t.Errorf("U+%04X is not space", r)
		}
	}
}

func TestTrimBlanksKeepsInnerBlanks(t *testing.T) {
	for in, want := range map[string]string{
		"  a b \t": "a b", "　x ": "x", " x": " x", "": "", " \t ": "", "a\nb": "a\nb", "\na": "\na",
	} {
		if got := TrimBlanks(in); got != want {
			t.Errorf("TrimBlanks(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRemoveBlanksAndRemoveBytes(t *testing.T) {
	if got := RemoveBlanks("`a b　\tc`", "`"); got != "abc" {
		t.Errorf("RemoveBlanks = %q", got)
	}
	if got := RemoveBlanks("a b", ""); got != "a b" {
		t.Errorf("a no-break space is not a blank: %q", got)
	}
	// tr works on bytes: an ideographic space survives, a backtick, space and tab do not.
	if got := RemoveBytes("`a b\t　c`", "` \t"); got != "ab　c" {
		t.Errorf("RemoveBytes = %q", got)
	}
	if got := RemoveBytes("plain", "` \t"); got != "plain" {
		t.Errorf("RemoveBytes without a hit = %q", got)
	}
}

func TestReadLoopLinesDropTheUnterminatedLastLineAndNULs(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"", nil}, {"a", nil}, {"a\n", []string{"a"}}, {"a\nb", []string{"a"}}, {"\n", []string{""}},
		{"a\n\nb\n", []string{"a", "", "b"}}, {"a\x00b\nc\nlast", []string{"ab", "c"}}, {"x\r\ny\n", []string{"x\r", "y"}},
		// bash read drops every NUL wherever it sits, silently, also as the first byte of a line (bash 5.2.21:
		// printf '\0abc\n\0\nx\0\n\0\0y\0z\nlast\0' through `while IFS= read -r line` runs the body for abc, "", x, yz).
		{"\x00abc\n", []string{"abc"}}, {"\x00\n", []string{""}}, {"a\n\x00b\n", []string{"a", "b"}},
		{"\x00abc\n\x00\nx\x00\n\x00\x00y\x00z\nlast\x00", []string{"abc", "", "x", "yz"}},
	} {
		if got := ReadLoopLines([]byte(c.in)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ReadLoopLines(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
