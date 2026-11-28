package flakehunt

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// quote is bash's `printf %q`: the text as one shell word. An empty string is ”, a string with a control character
// (or, outside a UTF-8 locale, any byte >= 0x80) is ANSI-C quoted $'...', anything else is backslash-escaped except
// the characters bash leaves bare. utf8 says whether the locale reads multibyte characters, as bash does.
func quote(s string, utf8Locale bool) string {
	if s == "" {
		return "''"
	}
	if needsANSI(s, utf8Locale) {
		return ansiC(s, utf8Locale)
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		// A printable multibyte character of a UTF-8 locale is left bare, as are the characters bash never escapes
		// (`#` and `~` only past the first character, `~` also not after `=` or `:`).
		if c >= 0x80 || bare(c) || c == '#' && i > 0 || c == '~' && i > 0 && s[i-1] != '=' && s[i-1] != ':' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('\\')
		b.WriteByte(c)
	}
	return b.String()
}

// bare are the characters bash never escapes.
func bare(c byte) bool {
	return letterOrDigit(c) || strings.IndexByte("%+-./:=@_", c) >= 0
}

// letterOrDigit is [A-Za-z0-9] in the C locale.
func letterOrDigit(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// needsANSI is a control character, DEL, or a byte the locale cannot print.
func needsANSI(s string, utf8Locale bool) bool {
	for i := 0; i < len(s); {
		c := s[i]
		if c < 0x20 || c == 0x7f {
			return true
		}
		if c < 0x80 {
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if !utf8Locale || r == utf8.RuneError && n <= 1 || unicode.IsControl(r) {
			return true
		}
		i += n
	}
	return false
}

// ansiC is the $'...' form: C escapes where bash has them, an octal escape for every other unprintable byte.
func ansiC(s string, utf8Locale bool) string {
	var b strings.Builder
	b.WriteString("$'")
	for i := 0; i < len(s); {
		c := s[i]
		if c >= 0x80 && utf8Locale {
			if r, n := utf8.DecodeRuneInString(s[i:]); !(r == utf8.RuneError && n <= 1) && !unicode.IsControl(r) {
				b.WriteString(s[i : i+n])
				i += n
				continue
			}
		}
		i++
		if esc, ok := ansiEscapes[c]; ok {
			b.WriteString(esc)
		} else if c < 0x20 || c >= 0x7f {
			fmt.Fprintf(&b, `\%03o`, c)
		} else {
			b.WriteByte(c)
		}
	}
	b.WriteString("'")
	return b.String()
}

var ansiEscapes = map[byte]string{'\a': `\a`, '\b': `\b`, 0x1b: `\E`, '\f': `\f`, '\n': `\n`, '\r': `\r`, '\t': `\t`, '\v': `\v`, '\'': `\'`, '\\': `\\`}

// utf8Locale is whether the locale (LC_ALL, else LC_CTYPE, else LANG) names a UTF-8 charset.
func utf8Locale(get func(string) string) bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := get(k); v != "" {
			v = strings.ToLower(v)
			return strings.Contains(v, "utf-8") || strings.Contains(v, "utf8")
		}
	}
	return false
}
