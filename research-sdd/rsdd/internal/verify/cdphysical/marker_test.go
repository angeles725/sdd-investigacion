package cdphysical

import "testing"

func TestAllowReason(t *testing.T) {
	t.Parallel()
	const m = "# LINT-CD-PHYSICAL-OK:"
	for _, c := range []struct {
		name  string
		lines []string
		n     int
		want  string
		ok    bool
	}{
		{"same line", []string{"x " + m + " why"}, 1, "why", true},
		{"the previous line", []string{m + " why", "x"}, 2, "why", true},
		{"the same line wins over the previous", []string{m + " prev", "x " + m + " same"}, 2, "same", true},
		{"an empty same-line marker does not fall back to the previous line", []string{m + " prev", "x " + m}, 2, "", false},
		{"two lines before is too far", []string{m + " far", "y", "x"}, 3, "", false},
		{"the next line is not read", []string{"x", m + " next"}, 1, "", false},
		{"line one has no previous line", []string{"x"}, 1, "", false},
		{"spaces after the colon are cut", []string{"x " + m + "     why  "}, 1, "why  ", true},
		{"only spaces is no reason", []string{"x " + m + "    "}, 1, "", false},
		{"a tab is a reason", []string{"x " + m + "\t"}, 1, "\t", true},
		{"a carriage return is a reason", []string{"x " + m + "\r"}, 1, "\r", true},
		{"no space after the hash", []string{"x #LINT-CD-PHYSICAL-OK:why"}, 1, "why", true},
		{"many spaces after the hash", []string{"x #     LINT-CD-PHYSICAL-OK: why"}, 1, "why", true},
		{"the leftmost marker is read to the end of the line", []string{"x " + m + " a " + m + " b"}, 1, "a " + m + " b", true},
		{"a colon in the reason is kept", []string{"x " + m + " a: b"}, 1, "a: b", true},
		{"a space before the colon is no marker", []string{"x # LINT-CD-PHYSICAL-OK : why"}, 1, "", false},
		{"no hash is no marker", []string{"x LINT-CD-PHYSICAL-OK: why"}, 1, "", false},
		{"lower case is no marker", []string{"x # lint-cd-physical-ok: why"}, 1, "", false},
		{"invalid UTF-8 in the reason is kept", []string{"x " + m + " caf\xff\xfe ok"}, 1, "caf\xff\xfe ok", true},
		{"a tab between the hash and the token is no marker", []string{"x #\tLINT-CD-PHYSICAL-OK: why"}, 1, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, ok := allowReason(c.lines, c.n)
			if got != c.want || ok != c.ok {
				t.Errorf("allowReason(%q, %d) = %q, %v; want %q, %v", c.lines, c.n, got, ok, c.want, c.ok)
			}
		})
	}
}

func TestReadLines(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, in string
		want     []string
	}{
		{"empty", "", nil}, {"only newlines", "\n\n", []string{"", ""}}, {"terminated lines", "a\nb\n", []string{"a", "b"}},
		{"the last fragment without a newline is not a line", "a\nb", []string{"a"}}, {"a single unterminated line", "a", nil},
		{"NUL bytes are dropped", "a\x00b\n\x00\n", []string{"ab", ""}}, {"a CR stays", "a\r\n", []string{"a\r"}},
		{"a line ending in an incomplete UTF-8 sequence is a line of its own", "a\xc3\nb\n", []string{"a\xc3", "b"}},
	} {
		got := readLines([]byte(c.in))
		if len(got) != len(c.want) {
			t.Errorf("%s: readLines(%q) = %q, want %q", c.name, c.in, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: readLines(%q) = %q, want %q", c.name, c.in, got, c.want)
			}
		}
	}
}
