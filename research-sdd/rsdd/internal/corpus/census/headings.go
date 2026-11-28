package census

import "strings"

// The heading grammar of the live text (kit #2007): ATX headings indented 0-3 spaces, setext headings, empty '#'
// lines. The second awk program of the script.

// indent is the 0-3 leading spaces of /^ ? ? ?/: the text after them, or false when a fourth space follows (the
// patterns that use it continue with a character that is not a space).
func indent(s string) (string, bool) {
	k := 0
	for k < len(s) && s[k] == ' ' {
		k++
	}
	if k > 3 {
		return "", false
	}
	return s[k:], true
}

// atx is /^ ? ? ?##?([[:space:]]|$)/: one or two hashes, indented at most three spaces, then a blank or the end.
func (l loc) atx(s string) bool {
	rest, ok := indent(s)
	if !ok {
		return false
	}
	h := 0
	for h < len(rest) && rest[h] == '#' {
		h++
	}
	if h < 1 || h > 2 {
		return false
	}
	return l.blankOrEnd(rest[h:])
}

// blankOrEnd is /^([[:space:]]|$)/.
func (l loc) blankOrEnd(s string) bool {
	if s == "" {
		return true
	}
	rs := l.runes(s)
	return l.isSpace(rs[0])
}

// underline is /^ ? ? ?(=+|-+)[[:space:]]*$/: a run of one kind of rule character and nothing but blanks.
func (l loc) underline(s string) bool {
	rest, ok := indent(s)
	if !ok || rest == "" || (rest[0] != '=' && rest[0] != '-') {
		return false
	}
	i := 0
	for i < len(rest) && rest[i] == rest[0] {
		i++
	}
	for _, r := range l.runes(rest[i:]) {
		if !l.isSpace(r) {
			return false
		}
	}
	return true
}

// blankLine is /^[[:space:]]*$/.
func (l loc) blankLine(s string) bool {
	for _, r := range l.runes(s) {
		if !l.isSpace(r) {
			return false
		}
	}
	return true
}

// otherBlock is a line that starts another CommonMark block, so it cannot be a setext title: a list item, a block
// quote or a table row.
func (l loc) otherBlock(s string) bool {
	rest, ok := indent(s)
	if !ok || rest == "" {
		return false
	}
	switch rest[0] {
	case '>', '|':
		return true
	case '-', '*', '+':
		return l.blankOrEnd(rest[1:])
	}
	d := 0
	for d < len(rest) && rest[d] >= '0' && rest[d] <= '9' {
		d++
	}
	return d > 0 && d < len(rest) && (rest[d] == '.' || rest[d] == ')') && l.blankOrEnd(rest[d+1:])
}

// headings rewrites every ATX heading indented 1-3 spaces and every setext heading to its column-0 '# ' / '## '
// form and drops the setext underline (kit #2007). A heading's title is the single line above its underline.
func (l loc) headings(in []string) []string {
	lines := append([]string(nil), in...)
	heading := make([]bool, len(lines))
	dropped := make([]bool, len(lines))
	for n, s := range lines {
		if l.atx(s) {
			s = strings.TrimLeft(s, " ")
			if s == "#" || s == "##" {
				s += " "
			}
			lines[n], heading[n] = s, true
			continue
		}
		if n > 0 && l.underline(s) && !l.blankLine(lines[n-1]) && !heading[n-1] && !dropped[n-1] && !l.otherBlock(lines[n-1]) {
			title := l.text(l.trimSpaceRight(l.trimSpaceLeft(l.runes(lines[n-1]))))
			mark := "## "
			if rest, _ := indent(s); strings.HasPrefix(rest, "=") {
				mark = "# "
			}
			lines[n-1], heading[n-1], dropped[n] = mark+title, true, true
		}
	}
	var out []string
	for n, s := range lines {
		if !dropped[n] {
			out = append(out, s)
		}
	}
	return out
}
