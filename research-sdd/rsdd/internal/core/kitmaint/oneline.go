package kitmaint

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// OneLine is s as one printable line: every white-space character (a line break or a tab too) becomes a space, any
// other character that does not print (a control or format character, invalid UTF-8) is dropped, the ends are trimmed,
// and a text longer than max characters is cut there and marked "...". It is how free text from another tool is shown
// inside a typed line.
func OneLine(s string, max int) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			b.WriteByte(' ')
		} else if r != utf8.RuneError && unicode.IsPrint(r) {
			b.WriteRune(r)
		}
	}
	out := []rune(strings.TrimSpace(b.String()))
	if len(out) <= max {
		return string(out)
	}
	return string(out[:max]) + "..."
}
