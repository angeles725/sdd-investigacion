package census

import "strings"

// The leading list of a text, read the way the script's _parse_list read it: the first half of the two claim forms.

const bad = "!" // an item that is not a type token, or a separator not followed by one

// list is the leading list of a text: items ("!" where one was invalid), the separator that preceded each valid
// item, what follows the list, and whether the list ends the text (end of line, a dash, a colon).
type list struct {
	items []string
	seps  []string
	rest  string
	term  bool
}

// parseList splits 'a, b/c & d' at its leading tokens. Token delimiters are blanks and , / & : and an em dash (set
// apart first); a token ends at its first delimiter, loses trailing * ` ~, and must be a type token. A token that
// is not one, or a separator with no token after it, ends the list as an invalid item.
func (l loc) parseList(text string) list {
	rs := l.runes(strings.ReplaceAll(text, "—", " — "))
	var out list
	sep := ""
	for {
		for len(rs) > 0 && (l.isSpace(rs[0]) || strings.ContainsRune("*`~", rs[0])) {
			rs = rs[1:]
		}
		k := 0
		for k < len(rs) && !l.isSpace(rs[k]) && !strings.ContainsRune(",/\\&:", rs[k]) {
			k++
		}
		if k == 0 {
			if sep != "" {
				out.items = append(out.items, bad)
			}
			break
		}
		item := rs[:k]
		rs = rs[k:]
		// The first character of a candidate is never one of these (they were trimmed above), so this stops in time.
		for strings.ContainsRune("*`~", item[len(item)-1]) {
			item = item[:len(item)-1]
		}
		if !l.typeToken(item) {
			out.items = append(out.items, bad)
			break
		}
		out.items = append(out.items, l.text(item))
		out.seps = append(out.seps, sep)
		sep = ""
		rs = l.trimSpaceLeft(rs)
		if len(rs) > 0 && strings.ContainsRune(",/&", rs[0]) {
			sep, rs = string(rs[0]), rs[1:]
			continue
		}
		break
	}
	out.rest = l.text(l.trimSpaceLeft(rs))
	out.term = out.rest == "" || out.rest == "-" || strings.HasPrefix(out.rest, "—") || strings.HasPrefix(out.rest, ":") ||
		strings.HasPrefix(out.rest, "--") || strings.HasPrefix(out.rest, "- ")
	return out
}

// typeToken is ^(\.[[:alnum:]_]+(\.[[:alnum:]_]+)*|[[:alnum:]_]+)$: a dotted chain (.tar.gz) or one plain word.
func (l loc) typeToken(item []rune) bool {
	if len(item) == 0 {
		return false
	}
	parts := [][]rune{item}
	if item[0] == '.' {
		parts = nil
		start := 1
		for i := 1; i <= len(item); i++ {
			if i == len(item) || item[i] == '.' {
				parts = append(parts, item[start:i])
				start = i + 1
			}
		}
	}
	for _, p := range parts {
		if len(p) == 0 {
			return false
		}
		for _, r := range p {
			if !l.isWord(r) {
				return false
			}
		}
	}
	return true
}
