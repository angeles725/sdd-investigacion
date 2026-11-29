package shellx

import "strings"

// The [[:blank:]] and [[:space:]] classes of a glibc UTF-8 locale (gawk, bash patterns, grep). They are wider than
// the C-locale WsClass: they hold the Unicode spaces (U+2003 and friends) and leave out the no-break ones (U+00A0,
// U+2007, U+202F). `tr` is NOT in this family: it works on bytes, so tr -d '[:blank:]' removes only space and tab.

// IsBlank is [[:blank:]]: tab, space and the Unicode horizontal spaces.
func IsBlank(r rune) bool {
	switch {
	case r == '\t' || r == ' ' || r == 0x1680 || r == 0x205f || r == 0x3000:
		return true
	case r >= 0x2000 && r <= 0x200a:
		return r != 0x2007
	}
	return false
}

// IsSpace is [[:space:]]: IsBlank plus the line and paragraph breaks.
func IsSpace(r rune) bool {
	return IsBlank(r) || (r >= '\n' && r <= '\r') || r == 0x2028 || r == 0x2029
}

// TrimBlanks removes the leading and trailing [[:blank:]] runs, the bash pair
// ${v#"${v%%[![:blank:]]*}"} and ${v%"${v##*[![:blank:]]}"}.
func TrimBlanks(s string) string { return strings.TrimFunc(s, IsBlank) }

// RemoveBlanks is gsub(/[<drop>[:blank:]]/, "", s): every blank rune and every rune of drop is deleted.
func RemoveBlanks(s, drop string) string {
	return strings.Map(func(r rune) rune {
		if IsBlank(r) || strings.ContainsRune(drop, r) {
			return -1
		}
		return r
	}, s)
}

// RemoveBytes is tr -d '<set>' on bytes: every byte of set is deleted (a multibyte character is never matched).
func RemoveBytes(s, set string) string {
	if !strings.ContainsAny(s, set) {
		return s
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(set, s[i]) < 0 {
			b = append(b, s[i])
		}
	}
	return string(b)
}
