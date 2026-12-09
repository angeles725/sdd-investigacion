package gate

import "strings"

// Shapes 8 and 9 of kit issue #2859: a scalar that runs over several lines. The line reader decides what a line is
// from its indent and its first characters, so a continuation line of a quoted scalar (a column-0 line, a tab-led
// line, a fake `name:` line) is read as structure. The reader decodes nothing here: a quoted scalar that does not
// end on the line it starts on, and a line that starts with a tab, make the workflow unknown. A block scalar
// (`|`, `>`) needs no refusal because its content is always indented deeper than its key; the reader only skips
// that content so that the quote check never reads shell text as YAML.

// pfNoteOutside is the typed note for such a line outside any job (before the jobs, or in another section).
const pfNoteOutside = "multi-line scalar or tab-led line outside a job"

// pfScalarWhy is the note of a line pfOpenQuote or a leading tab refused. jobLine says the line is at the indent of
// the job ids (or is the first line under jobs:).
func pfScalarWhy(sec, cur string, ind int, jobLine bool, line string) string {
	switch {
	case sec != "jobs" || (ind == 0 && line[0] != '\t'):
		return pfNoteOutside
	case jobLine && pfJobKey(line):
		return pfJobNote(beforeColon(line))
	case cur != "":
		return pfJobNote(cur)
	}
	return pfNoteOutside
}

// pfKeyColon is the index of the colon that ends a plain key in s: the first colon followed by a blank or the end
// of the line. -1 when there is none before a comment.
func pfKeyColon(s string) int {
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '#' && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t'):
			return -1
		case s[i] == ':' && (i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t'):
			return i
		}
	}
	return -1
}

// pfNodeProps drops the anchors and tags (`&a`, `!!str`) a node starts with.
func pfNodeProps(s string) string {
	for {
		s = strings.TrimLeft(s, " \t")
		if s == "" || (s[0] != '&' && s[0] != '!') {
			return s
		}
		i := strings.IndexAny(s, " \t")
		if i < 0 {
			return ""
		}
		s = s[i:]
	}
}

// pfOpenQuote reports whether the line starts a quoted scalar that it does not end: a quote at the start of a node
// (after `- `, `? `, `key:`, a quoted key's colon, or in a flow collection after `[`, `{`, `,` or `:`).
func pfOpenQuote(line string) bool {
	s, afterKey := line, false
	for {
		s = strings.TrimLeft(s, " \t")
		switch {
		case s == "":
			return false
		case strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "? ") || strings.HasPrefix(s, ": "):
			s, afterKey = s[2:], false
		case s[0] == '&' || s[0] == '!':
			s = pfNodeProps(s)
		case s[0] == '"' || s[0] == '\'':
			end := pfQuoteEnd(s)
			if end < 0 {
				return true
			}
			rest := strings.TrimLeft(s[end:], " \t")
			if !strings.HasPrefix(rest, ":") || (len(rest) > 1 && rest[1] != ' ' && rest[1] != '\t') {
				return false
			}
			s, afterKey = rest[1:], true
		case s[0] == '[' || s[0] == '{':
			return pfFlowOpenQuote(s)
		case afterKey:
			return false
		default:
			i := pfKeyColon(s)
			if i < 0 {
				return false
			}
			s, afterKey = s[i+1:], true
		}
	}
}

// pfFlowOpenQuote is pfOpenQuote for the text of a flow collection.
func pfFlowOpenQuote(s string) bool {
	prev := byte(0)
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case (c == '"' || c == '\'') && strings.IndexByte("\x00[{,:", prev) >= 0:
			end := pfQuoteEnd(s[i:])
			if end < 0 {
				return true
			}
			i += end - 1
			prev = c
		case c == '#' && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t'):
			return false
		case c != ' ' && c != '\t':
			prev = c
		}
	}
	return false
}

// pfBlockOwner reports whether the line starts a block scalar (`key: |`, `- key: >-`, `- |`) and, if so, the column
// of the key that owns it (of the dash for `- |`): every following line indented deeper is its content.
func pfBlockOwner(line string, ind int) (int, bool) {
	s, col, dash := line, ind, -1
	for strings.HasPrefix(s, "- ") {
		rest := strings.TrimLeft(s[1:], " ")
		dash, col, s = col, col+len(s)-len(rest), rest
	}
	if dash >= 0 && pfBlockHeader(s) {
		return dash, true
	}
	if s == "" || s[0] == '"' || s[0] == '\'' || s[0] == '[' || s[0] == '{' {
		return 0, false
	}
	if i := pfKeyColon(s); i >= 0 && pfBlockHeader(s[i+1:]) {
		return col, true
	}
	return 0, false
}

// pfBlockHeader reports whether v (after anchors and tags, comment and blanks) is a block scalar header: `|` or `>`
// with an optional chomping sign and indentation digit.
func pfBlockHeader(v string) bool {
	v = pfBare(pfNodeProps(v))
	return v != "" && (v[0] == '|' || v[0] == '>') && len(v) <= 3 && strings.Trim(v[1:], "+-0123456789") == ""
}

// pfIndent is the number of leading spaces of raw, and whether the line is blank or a comment (once spaces and tabs
// are skipped), which the reader never looks at.
func pfIndent(raw string) (ind int, skip bool) {
	for ind < len(raw) && raw[ind] == ' ' {
		ind++
	}
	j := ind
	for j < len(raw) && (raw[j] == ' ' || raw[j] == '\t') {
		j++
	}
	return ind, j == len(raw) || raw[j] == '#'
}

// pfLineFlags says in one pass whether the line has a quote (a quoted scalar may start on it) and a `|` or `>`
// (a block scalar may start on it); the checks behind them run only then.
func pfLineFlags(line string) (quote, block bool) {
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"', '\'':
			quote = true
		case '|', '>':
			block = true
		}
	}
	return quote, block
}

// pfNextLine cuts the first line off rest without splitting the whole text: the line, what follows it, and whether a
// line break was cut (false for the last line).
func pfNextLine(rest string) (line, tail string, more bool) {
	if i := strings.IndexByte(rest, '\n'); i >= 0 {
		return rest[:i], rest[i+1:], true
	}
	return rest, "", false
}
