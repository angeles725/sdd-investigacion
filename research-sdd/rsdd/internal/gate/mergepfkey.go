package gate

import "strings"

// The key-level readers of pfScanWorkflow. The line reader decodes a job's `name:` only where that is trivial and
// certain; every other form the key could take is "could be anything" (kit issue #2859): the job gets the typed note
// "job name shape of <job>" and the workflow is unknown, so a check it might carry stays required.

// pfBare is the awk strip() without its last step: a trailing ` # comment`, then the surrounding blanks.
func pfBare(v string) string {
	for i := 0; i < len(v); i++ {
		if v[i] != ' ' && v[i] != '\t' {
			continue
		}
		j := i
		for j < len(v) && (v[j] == ' ' || v[j] == '\t') {
			j++
		}
		if j < len(v) && v[j] == '#' {
			v = v[:i]
			break
		}
	}
	return strings.TrimRight(strings.TrimLeft(v, " \t"), " \t")
}

// pfStrip is the awk strip(): pfBare, then one pair of surrounding quotes.
func pfStrip(v string) string {
	v = pfBare(v)
	if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
		v = v[1 : len(v)-1]
	}
	return v
}

// afterColon is awk's sub(/^[^:]*:/, "", s): the text after the first colon, s itself without one.
func afterColon(s string) string {
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return s[i+1:]
	}
	return s
}

// beforeColon is awk's sub(/:.*/, "", s).
func beforeColon(s string) string {
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return s[:i]
	}
	return s
}

// pfJobKey is `line ~ /^[A-Za-z0-9_-]+:/`.
func pfJobKey(line string) bool {
	i := 0
	for i < len(line) {
		c := line[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			i++
			continue
		}
		break
	}
	return i > 0 && i < len(line) && line[i] == ':'
}

// pfJobNote is the typed note of a job whose name the reader cannot decode with certainty.
func pfJobNote(job string) string { return "job name shape of " + job }

// pfKeyKind says what a line of a job's body is to the name reader.
type pfKeyKind int

const (
	pfKeyOther pfKeyKind = iota // a key that is not `name`, or no key at all
	pfKeyName                   // the `name` key: the value text follows
	pfKeyOdd                    // a key GitHub may read as `name` that this reader cannot decode with certainty
)

// pfBodyKey classifies a line at the indent of a job's body. Decoded: `name:` (the prefix the awk reads) and
// `name` + spaces + `:` + a blank or the end of the line. Odd (could be anything): a quoted key spelled name, or
// one with an escape; a complex key `? `; the key in another case (`Name`, `NAME`; the reader does not know if
// GitHub matches keys case-insensitively); a tab before the colon or a colon glued to its value.
func pfBodyKey(line string) (pfKeyKind, string) {
	switch line[0] {
	case '?':
		if len(line) == 1 || line[1] == ' ' || line[1] == '\t' {
			return pfKeyOdd, ""
		}
	case '"', '\'':
		return pfQuotedKey(line)
	}
	if strings.HasPrefix(line, "name:") {
		return pfKeyName, line[5:]
	}
	i := strings.IndexByte(line, ':')
	if i < 0 {
		return pfKeyOther, ""
	}
	key := strings.TrimRight(line[:i], " \t")
	if !strings.EqualFold(key, "name") {
		return pfKeyOther, ""
	}
	rest := line[i+1:]
	if key != "name" || strings.Contains(line[len(key):i], "\t") || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		return pfKeyOdd, ""
	}
	return pfKeyName, rest
}

// pfQuotedKey is pfBodyKey for a line that starts with a quote: a quoted key that is, or may be, `name` is odd.
func pfQuotedKey(line string) (pfKeyKind, string) {
	end := pfQuoteEnd(line)
	if end < 0 || !strings.HasPrefix(strings.TrimLeft(line[end:], " \t"), ":") {
		return pfKeyOther, ""
	}
	inner := line[1 : end-1]
	if strings.Contains(inner, "\\") || strings.EqualFold(strings.TrimSpace(inner), "name") {
		return pfKeyOdd, ""
	}
	return pfKeyOther, ""
}

// pfQuoteEnd is the index just past the quote that closes the quoted scalar s starts with, -1 when the line ends
// first. A double-quoted scalar escapes with a backslash (one at the end of the line continues it), a
// single-quoted one with a doubled quote.
func pfQuoteEnd(s string) int {
	q := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case q == '"' && s[i] == '\\':
			i++
		case q == '\'' && s[i] == q && i+1 < len(s) && s[i+1] == q:
			i++
		case s[i] == q:
			return i + 1
		}
	}
	return -1
}

// pfJobName decodes the value text of a job's name key. A bare `~` or `null` names the job by its id; an empty or
// templated value, `Null`/`NULL`, or a YAML node property or block indicator could be anything (ok is false). A
// quoted "null" is the string.
func pfJobName(id, rv string) (name string, ok bool) {
	if b := pfBare(rv); b == "~" || b == "null" {
		return id, true
	} else if strings.EqualFold(b, "null") {
		return "", false // Null and NULL are nulls in the YAML core schema; whether GitHub reads them so is unknown
	}
	v := pfStrip(rv)
	if v == "" || strings.Contains(v, "${{") || strings.ContainsAny(v[:1], ">|&*!") {
		return "", false
	}
	return v, true
}
