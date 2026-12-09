package gate

import (
	"regexp"
	"strings"
)

// awkVar is what `awk -v chk=<s>` makes of s: the escape sequences \\ \" \/ \a \b \f \n \r \t \v are processed.
func awkVar(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case 'v':
			b.WriteByte(11)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// lines is `<<<"$s"`: the lines of s.
func lines(s string) []string { return strings.Split(s, "\n") }

// pfAnyLine reports whether some line of files fully matches re.
func pfAnyLine(re *regexp.Regexp, files string) bool {
	for _, l := range lines(files) {
		if re.MatchString(l) {
			return true
		}
	}
	return false
}
