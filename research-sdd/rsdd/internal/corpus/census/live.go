package census

import (
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// The live text of a state file: the file minus HTML comments and fenced blocks, with every heading in the
// column-0 form. These are the first two awk programs of the script, and the shell's command substitution between
// them (it strips trailing newlines, and the here-string that feeds the next stage adds one back).

// asLines is what `$(...)` followed by `<<<"$v"` makes of a list of output lines: trailing empty lines are
// dropped, and what is left (nothing at all included) is read back as lines.
func asLines(out []string) []string {
	n := len(out)
	for n > 0 && out[n-1] == "" {
		n--
	}
	if n == 0 {
		return []string{""}
	}
	return out[:n]
}

// stripped removes comments and fences. A '<!--' inside a backtick span of the same line is prose, an unpaired
// backtick is not a span, and a fence line and the lines it fences stay as blank lines so the lines around them
// never become adjacent. unterminated reports a comment still open at the end of the file.
func (l loc) stripped(src string) (lines []string, unterminated bool) {
	inComment, fenced := false, false
	for _, line := range shellx.RecordLines(src) {
		var out strings.Builder
		for len(line) > 0 {
			if inComment {
				i := strings.Index(line, "-->")
				if i < 0 {
					line = ""
				} else {
					line, inComment = line[i+3:], false
				}
				continue
			}
			open, tick := strings.Index(line, "<!--"), strings.IndexByte(line, '`')
			switch {
			case tick >= 0 && (open < 0 || tick < open):
				if c := strings.IndexByte(line[tick+1:], '`'); c < 0 {
					out.WriteString(line[:tick+1])
					line = line[tick+1:]
				} else {
					out.WriteString(line[:tick+1+c+1])
					line = line[tick+1+c+1:]
				}
			case open < 0:
				out.WriteString(line)
				line = ""
			default:
				out.WriteString(line[:open])
				line, inComment = line[open+4:], true
			}
		}
		text := out.String()
		if l.isFence(text) {
			fenced = !fenced
			lines = append(lines, "")
			continue
		}
		if fenced {
			text = ""
		}
		lines = append(lines, text)
	}
	return lines, inComment
}

// isFence is /^[[:space:]]*(```|~~~)/.
func (l loc) isFence(s string) bool {
	rs := l.trimSpaceLeft(l.runes(s))
	t := l.text(rs)
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

// sections is the lines of the '##' sections whose heading names one of names (a prefix test, case-sensitive): a
// level-1 or level-2 heading ends one, '###' and deeper stay inside.
func (l loc) sections(lines []string, names ...string) []string {
	var out []string
	in := false
	for _, s := range lines {
		if l.levelOneOrTwo(s) {
			in = l.named(s, names)
		}
		if in {
			out = append(out, s)
		}
	}
	return asLines(out)
}

// levelOneOrTwo is /^#[[:space:]]/ || /^##[[:space:]]/: one or two hashes, then a blank.
func (l loc) levelOneOrTwo(s string) bool {
	rest, ok := strings.CutPrefix(s, "#")
	if !ok {
		return false
	}
	rs := l.runes(strings.TrimPrefix(rest, "#"))
	return len(rs) > 0 && l.isSpace(rs[0])
}

// named is /^##[[:space:]]+(name|name...)/ on a heading line.
func (l loc) named(s string, names []string) bool {
	rest, ok := strings.CutPrefix(s, "##")
	if !ok {
		return false
	}
	rs := l.runes(rest)
	i := 0
	for i < len(rs) && l.isSpace(rs[i]) {
		i++
	}
	if i == 0 {
		return false
	}
	tail := l.text(rs[i:])
	for _, n := range names {
		if strings.HasPrefix(tail, n) {
			return true
		}
	}
	return false
}

// has is `grep -qE '^##[[:space:]]+<name>'` over the lines.
func (l loc) has(lines []string, name string) bool {
	for _, s := range lines {
		if l.named(s, []string{name}) {
			return true
		}
	}
	return false
}
