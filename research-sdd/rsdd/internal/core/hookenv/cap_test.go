package hookenv

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// The cut keeps both ends, the leading part the larger half of an odd room, and counts units, never bytes.
func TestClipCutsTheMiddle(t *testing.T) {
	for _, c := range []struct {
		s    string
		w    int
		want string
	}{
		{"abc", 3, "abc"},       // an exact fit is untouched
		{"abcdef", 6, "abcdef"}, //
		{"abcdef", 5, "ab…ef"},  // an even room is split in two
		{"abcdef", 4, "ab…f"},   // an odd room: the leading part is one wider
		{"abcdef", 3, "a…f"},    //
		{"abcdef", 2, "a…"},     //
		{"abcdef", 1, "…"},      //
		{"abcdef", 0, "…"},      // no room at all still says the line was cut
		{"abcdef", -3, "…"},     //
		{"", -1, "…"},           // an empty line does not fit a negative room, and the cut does not panic
		{"", 0, ""},             //
		{"éééééé", 5, "éé…éé"},  // 2 bytes a rune, 1 unit: the room is counted in units
		{"深深深深深深", 4, "深深…深"},   // 3 bytes a rune
		{"😀😀😀", 6, "😀😀😀"},       // 2 units a rune
		{"😀😀😀", 5, "😀…😀"},       //
		{"😀😀😀", 4, "😀…"},        // the trailing rune needs 2 units and 1 is left
		{"😀😀😀", 3, "…😀"},        // the unit the leading part could not use goes to the trailing part
		{"😀😀😀", 2, "…"},         //
		{"a😀😀😀b", 5, "a…😀b"},    // the leading part stops before a 2-unit rune, the trailing part takes its unit
		{"a😀😀😀b", 4, "a…b"},     // one unit stays unused when a 2-unit rune straddles both cuts
		{"a\xffb\xffc", 4, "a\xff…c"},
		{"\xff\xff\xff\xff", 3, "\xff…\xff"}, // an invalid byte is one unit on its own
	} {
		got := clip(c.s, c.w)
		if got != c.want {
			t.Errorf("clip(%q, %d) = %q, want %q", c.s, c.w, got, c.want)
		}
		if c.w >= 1 && Width(got) > c.w {
			t.Errorf("clip(%q, %d) is %d units wide", c.s, c.w, Width(got))
		}
	}
}

// Whatever the mix of rune widths: at most w units, both ends kept, no rune split, at most one unit of room unused.
func TestClipProperties(t *testing.T) {
	rng := rand.New(rand.NewSource(2775))
	alphabet := []string{"a", "b", " ", "é", "ñ", "深", "😀", "🔧"}
	for i := 0; i < 5000; i++ {
		var b strings.Builder
		astral := false
		for n := rng.Intn(40); n > 0; n-- {
			ch := alphabet[rng.Intn(len(alphabet))]
			astral = astral || len(ch) == 4
			b.WriteString(ch)
		}
		s, w := b.String(), 1+rng.Intn(45)
		got := clip(s, w)
		if Width(s) <= w {
			if got != s {
				t.Fatalf("clip(%q, %d) changed a fitting line: %q", s, w, got)
			}
			continue
		}
		if !utf8.ValidString(got) {
			t.Fatalf("clip(%q, %d) split a rune: %q", s, w, got)
		}
		width := Width(got)
		if width > w || width < w-1 || (!astral && width != w) {
			t.Fatalf("clip(%q, %d) is %d units wide: %q", s, w, width, got)
		}
		lead, trail := leadAndTrail(s, got)
		if lead < 0 {
			t.Fatalf("clip(%q, %d) = %q is not a prefix, the ellipsis and a suffix", s, w, got)
		}
		if lead > w/2 || lead+trail != width-1 || (!astral && lead != w/2) {
			t.Fatalf("clip(%q, %d) = %q keeps %d leading and %d trailing units", s, w, got, lead, trail)
		}
	}
}

// leadAndTrail is the width of the prefix and of the suffix of s that got keeps around its "…", or -1.
func leadAndTrail(s, got string) (int, int) {
	for i := 0; i <= len(got)-len("…"); i++ {
		if strings.HasPrefix(got[i:], "…") && strings.HasPrefix(s, got[:i]) && strings.HasSuffix(s, got[i+len("…"):]) {
			return Width(got[:i]), Width(got[i+len("…"):])
		}
	}
	return -1, -1
}

// A width in bytes would cut this: it is under the limit in units and more than twice over it in bytes.
func TestCapCountsUnitsNotBytes(t *testing.T) {
	c := Cap{Limit: 300, Rerun: rerun}
	body := strings.Repeat("ñ", 146) + "\n" + strings.Repeat("深", 146) // 2 and 3 bytes a rune
	if got := c.Context("header", body); got != "header\n"+body || Width(got) != c.Limit || len(got) <= 2*c.Limit {
		t.Fatalf("a context of %d units (%d bytes) was cut at %d: %q", Width("header\n"+body), len(got), c.Limit, got)
	}
	got := c.Context("header", body+"深")
	if Width(got) > c.Limit || !strings.Contains(got, "\n"+cutNote(0, 2, rerun)+"\n") || !utf8.ValidString(got) {
		t.Fatalf("one unit over the limit: width %d, %q", Width(got), got)
	}
}

const capHdr = "drift:"

// pinCap leaves the body exactly room units once the header and the widest note of n lines are taken.
func pinCap(pin, n, room int) Cap {
	return Cap{Limit: Width(capHdr) + Width(cutNote(n, n, rerun)) + 2 + room, Pin: pin, Rerun: rerun}
}

// The pinned lines always show: the first line gives up what they need, and lines between are dropped and counted.
func TestCapPinnedLinesAlwaysShow(t *testing.T) {
	summary, pointer := line("Summary:", 30), line("Run", 20)
	body := []string{line("WARN", 400), line("mid1-", 40), line("mid2-", 40), summary, pointer}
	got := strings.Split(pinCap(2, 5, 200).Context(capHdr, strings.Join(body, "\n")), "\n")
	// room 200: the pinned lines need 31 + 21, the first line gets the other 148, nothing else fits
	want := []string{capHdr, clip(body[0], 148), cutNote(2, 1, rerun), summary, pointer}
	if strings.Join(got, "\n") != strings.Join(want, "\n") || Width(got[1]) != 148 {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	// with one line pinned the first line keeps the room the Summary took, and the Summary is dropped
	got = strings.Split(pinCap(1, 5, 200).Context(capHdr, strings.Join(body, "\n")), "\n")
	if want := []string{capHdr, clip(body[0], 179), cutNote(3, 1, rerun), pointer}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("Pin 1: got %q\nwant %q", got, want)
	}
	// a Pin below 1 is 1, and a Pin beyond the body pins every line after the first
	for pin, as := range map[int]int{0: 1, -4: 1, 4: 4, 5: 4, 99: 4} {
		a := pinCap(pin, 5, 200).Context(capHdr, strings.Join(body, "\n"))
		if b := pinCap(as, 5, 200).Context(capHdr, strings.Join(body, "\n")); a != b {
			t.Errorf("Pin %d is not Pin %d:\n%s\n---\n%s", pin, as, a, b)
		}
	}
}

// Pinned lines wider than half the room leave the first line that half, and are clipped to the rest, the last first.
func TestCapPinnedLinesShareHalfTheRoom(t *testing.T) {
	first, summary, pointer := line("WARN", 400), line("Summary:", 90), line("Run", 70)
	body := first + "\n" + line("mid-", 40) + "\n" + summary + "\n" + pointer
	got := strings.Split(pinCap(2, 4, 200).Context(capHdr, body), "\n")
	// room 200: 100 for the first line; the pointer whole (71 with its newline), the Summary clipped to the last 28
	want := []string{capHdr, clip(first, 100), cutNote(1, 2, rerun), clip(summary, 28), pointer}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	// a pinned line that is left no room at all is dropped and counted, not shown as a bare ellipsis
	body = first + "\n" + summary + "\n" + line("Run", 400)
	got = strings.Split(pinCap(2, 3, 200).Context(capHdr, body), "\n")
	if want := []string{capHdr, clip(first, 100), cutNote(1, 2, rerun), clip(line("Run", 400), 99)}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("no room left: got %q\nwant %q", got, want)
	}
}

// A blank pinned line is kept as it is when one unit is left for it, and dropped when none is.
func TestCapPinnedBlankLine(t *testing.T) {
	body := line("WARN", 400) + "\n\n" + line("Run", 20)
	got := pinCap(2, 3, 200).Context(capHdr, body)
	if want := capHdr + "\n" + clip(line("WARN", 400), 178) + "\n" + cutNote(0, 1, rerun) + "\n\n" + line("Run", 20); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
