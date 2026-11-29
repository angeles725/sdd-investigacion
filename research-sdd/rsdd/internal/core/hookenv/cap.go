package hookenv

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Cap is the one cut a hook context goes through to stay inside its share of the SessionStart budget (kit issues
// #2631, #2773, #2775). It measures what the consumer receives: Width units of the decoded text, never bytes.
type Cap struct {
	Limit int    // the widest WHOLE context (header, kept lines and note), in Width units
	Pin   int    // lines at the end of the body that always show, the last non-blank one included; below 1 it is 1
	Rerun string // the command the note names: its output is the whole of what was cut
}

// Context is header, a newline and body, byte for byte, whenever that is at most Limit wide. Otherwise it is, one
// per line:
//
//   - the header;
//   - the first non-blank line of body (a typed reason is often printed first), clipped only as far as the pinned
//     lines need, and never below half the room;
//   - a note with the exact number of lines dropped and lines clipped, naming the command that prints the whole
//     output (Rerun): a cut is never silent;
//   - the pinned lines (the Pin lines that end at the last non-blank one), each clipped to what is left, the last
//     one first, and before them as many whole lines as still fit (the error is usually last).
//
// A clipped line keeps both its ends (clip), so the typed state a line ends with survives the cut. Blank lines before
// the first and after the last non-blank line are counted as dropped. A trailing newline of body ends its last line;
// it is not a line of its own. A header too wide to leave room for the note is itself clipped to Limit.
func (c Cap) Context(header, body string) string {
	whole := header + "\n" + body
	if Width(whole) <= c.Limit {
		return whole
	}
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	first, last := -1, 0 // the first and the last non-blank lines; both the first line when all are blank
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
	}
	first = max(first, 0)
	// The note is reserved at the widest counts it can carry, so the exact note always fits.
	room := c.Limit - Width(header) - Width(cutNote(len(lines), len(lines), c.Rerun)) - 2
	if room < 2 {
		return clip(header, c.Limit)
	}
	pinned := max(first, last-max(c.Pin, 1)) // every line after this one is pinned
	need := 0
	for _, l := range lines[pinned+1 : last+1] {
		need += Width(l) + 1
	}
	head := clip(lines[first], room-min(need, room/2)) // the pinned lines get what they need, at most half the room
	room -= Width(head)
	cut := 0
	if head != lines[first] {
		cut++
	}
	var tail []string
	for i := last; i > first; i-- {
		l := lines[i]
		if i > pinned {
			l = clip(l, room-1)
		}
		if Width(l)+1 > room {
			break
		}
		if l != lines[i] {
			cut++
		}
		tail = append([]string{l}, tail...)
		room -= Width(l) + 1
	}
	kept := []string{header, head, cutNote(len(lines)-1-len(tail), cut, c.Rerun)}
	return strings.Join(append(kept, tail...), "\n")
}

func cutNote(dropped, cut int, rerun string) string {
	return fmt.Sprintf("… %d line(s) dropped, %d line(s) clipped to fit the SessionStart budget — run `%s` for the full output",
		dropped, cut, rerun)
}

// clip returns s when it is at most w units wide. Otherwise it cuts the MIDDLE of s: its leading runes, "…" and its
// trailing runes, w units at most. The leading part gets half the room (the larger half when it is odd) and the
// trailing part the rest, including a unit the leading part could not use. Both ends of a line carry what a reader
// needs: it starts with the tool and often a "degraded:" state, and it ends with the cause or with a typed state such
// as "(absent-input)" (kit issue #2775: a cut that kept only the start dropped that state). A rune is never split, and
// an invalid byte is one unit on its own, as in Width. A w below 1 still yields the "…".
//
// Neither loop needs an end test: s is wider than w, so each runs out of room before it runs out of runes.
func clip(s string, w int) string {
	if Width(s) <= w {
		return s
	}
	room := max(w-1, 0) // the "…" is one unit
	i, lead := 0, 0
	for {
		r, n := utf8.DecodeRuneInString(s[i:])
		if lead+units(r) > room-room/2 {
			break
		}
		lead += units(r)
		i += n
	}
	j, trail := len(s), 0
	for {
		r, n := utf8.DecodeLastRuneInString(s[:j])
		if lead+trail+units(r) > room {
			break
		}
		trail += units(r)
		j -= n
	}
	return s[:i] + "…" + s[j:]
}
