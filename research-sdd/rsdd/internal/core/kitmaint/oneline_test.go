package kitmaint

import (
	"strings"
	"testing"
)

func TestOneLine(t *testing.T) {
	for _, c := range []struct {
		name, in string
		max      int
		want     string
	}{
		{"plain text is kept", "review this change as smaller candidates", 80, "review this change as smaller candidates"},
		{"empty", "", 10, ""},
		{"line breaks and tabs become spaces", "one\ntwo\r\nthree\tfour", 80, "one two  three four"},
		{"inner spaces are not collapsed", "a  b", 80, "a  b"},
		{"outer whitespace is trimmed", " \n a b \t\n", 80, "a b"},
		{"control characters are dropped, first middle and last", "\x1b[31mred\x00mid\x7fend\x07", 80, "[31mredmidend"},
		{"a lone control character", "\x1b", 80, ""},
		{"other non-printing runes are dropped", "a\u200bb\u202ec\ufeff", 80, "abc"},
		{"a no-break space is a space", "a\u00a0b", 80, "a b"},
		{"exactly max is not cut", "abcde", 5, "abcde"},
		{"one over max is cut and marked", "abcdef", 5, "abcde..."},
		{"the cut counts characters, not bytes", "ééééé", 3, "ééé..."},
		{"the cut applies after cleaning", "\x00\x00abcd\n", 4, "abcd"},
		{"invalid UTF-8 is dropped", "a\xffb", 80, "ab"},
	} {
		if got := OneLine(c.in, c.max); got != c.want {
			t.Errorf("%s: OneLine(%q, %d) = %q, want %q", c.name, c.in, c.max, got, c.want)
		}
	}
	if got := OneLine(strings.Repeat("x", 1000), 400); len(got) != 403 {
		t.Errorf("a long line is bounded: %d bytes", len(got))
	}
}
