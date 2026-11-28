package census

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// loc is the character model of the run: the legacy script's awk, grep and bash read their locale from LC_ALL,
// LC_CTYPE and LANG. In a UTF-8 locale a character is a code point (width, tolower, [[:alnum:]], [[:space:]]); in
// the C locale it is a byte and only ASCII has a class or a case.
type loc struct{ utf8 bool }

// localeOf reads the locale the way the C library does: LC_ALL beats LC_CTYPE beats LANG, the first non-empty one
// decides, and a name that mentions UTF-8 selects code points.
func localeOf(env func(string) string) loc {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := env(k); v != "" {
			v = strings.ToLower(v)
			return loc{utf8: strings.Contains(v, "utf-8") || strings.Contains(v, "utf8")}
		}
	}
	return loc{}
}

// invalidBase marks a byte that is not valid UTF-8 as a lone surrogate, which no decoded character can be.
const invalidBase = 0xDC00

// isInvalid is a marker of such a byte (the bytes 0x80 to 0xFF; the ASCII ones are never invalid).
func isInvalid(r rune) bool { return r >= invalidBase+0x80 && r <= invalidBase+0xFF }

// runes is s as characters: code points, or bytes in the C locale. A byte of an invalid UTF-8 sequence is one
// character of its own that belongs to no class.
func (l loc) runes(s string) []rune {
	out := make([]rune, 0, len(s))
	if !l.utf8 {
		for i := 0; i < len(s); i++ {
			out = append(out, rune(s[i]))
		}
		return out
	}
	for i := 0; i < len(s); {
		r, w := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && w == 1 {
			r = invalidBase + rune(s[i])
		}
		out = append(out, r)
		i += w
	}
	return out
}

// text is runes back to bytes: the exact inverse of runes.
func (l loc) text(rs []rune) string {
	var sb strings.Builder
	for _, r := range rs {
		switch {
		case !l.utf8:
			sb.WriteByte(byte(r))
		case isInvalid(r):
			sb.WriteByte(byte(r)) // the marker keeps the byte in its low eight bits
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// width is length() of awk and ${#v} of bash.
func (l loc) width(s string) int {
	if !l.utf8 {
		return len(s)
	}
	n := 0
	for i := 0; i < len(s); n++ {
		_, w := utf8.DecodeRuneInString(s[i:])
		i += w
	}
	return n
}

// isSpace is [[:space:]]: the ASCII blanks everywhere, and in UTF-8 the spaces of glibc's locale (which leaves out
// the no-break spaces U+00A0, U+2007 and U+202F and the control U+0085).
func (l loc) isSpace(r rune) bool {
	switch {
	case strings.ContainsRune(shellx.WsClass, r):
		return true
	case !l.utf8:
		return false
	}
	switch {
	case r == 0x1680, r >= 0x2000 && r <= 0x2006, r >= 0x2008 && r <= 0x200A, r == 0x2028, r == 0x2029, r == 0x205F, r == 0x3000:
		return true
	}
	return false
}

// isAlnum is [[:alnum:]]: ASCII letters and digits, and in UTF-8 any letter or decimal digit.
func (l loc) isAlnum(r rune) bool {
	switch {
	case r < 0x80:
		return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	case !l.utf8, isInvalid(r):
		return false
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isWord is [[:alnum:]_].
func (l loc) isWord(r rune) bool { return r == '_' || l.isAlnum(r) }

// lowerRune is tolower() of awk: ASCII in the C locale, the simple case mapping in UTF-8.
func (l loc) lowerRune(r rune) rune {
	switch {
	case r < 0x80:
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	case !l.utf8, isInvalid(r):
		return r
	}
	return unicode.ToLower(r)
}

// lower is tolower() over a string.
func (l loc) lower(s string) string {
	rs := l.runes(s)
	for i, r := range rs {
		rs[i] = l.lowerRune(r)
	}
	return l.text(rs)
}

// trimSpaceLeft and trimSpaceRight remove [[:space:]] characters from one end.
func (l loc) trimSpaceLeft(rs []rune) []rune {
	for len(rs) > 0 && l.isSpace(rs[0]) {
		rs = rs[1:]
	}
	return rs
}

func (l loc) trimSpaceRight(rs []rune) []rune {
	for len(rs) > 0 && l.isSpace(rs[len(rs)-1]) {
		rs = rs[:len(rs)-1]
	}
	return rs
}

// blank is the awk default field separator: space and tab (a record holds no newline).
func blank(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }
