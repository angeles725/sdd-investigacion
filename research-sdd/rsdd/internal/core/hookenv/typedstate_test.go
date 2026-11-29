package hookenv

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// The typed-state tokens a failure line of the toolbelt ends with (kit issue #2775): the three input states in their
// parentheses, and a degraded reason.
var typedStates = []string{"(absent-input)", "(empty-input)", "(unreadable-input)", "degraded: jq not found on PATH"}

const (
	errLead = "verify-tool-catalog: ERROR — cannot find "
	errFile = "/INSTALLED-TOOLS.md "
)

// deepPath is an absolute path of exactly n characters built from seg.
func deepPath(seg string, n int) string {
	r := []rune(strings.Repeat("/"+seg, n))
	return string(r[:n])
}

// soundText fails when s is not valid UTF-8 or carries the replacement character a split rune decodes to.
func soundText(t *testing.T, s string) {
	t.Helper()
	if !utf8.ValidString(s) || strings.ContainsRune(s, utf8.RuneError) {
		t.Fatalf("a rune was split: %q", s)
	}
}

// A lone error line longer than the cap keeps both its start and the typed state it ends with, at every path length
// around the cut and for ASCII and multibyte paths; the cap still holds and the note says one line was clipped.
func TestFailureContextLoneLineKeepsItsTypedState(t *testing.T) {
	for _, state := range typedStates {
		for _, seg := range []string{"deep", "añoñé", "深い"} {
			cuts := 0
			for _, n := range []int{520, 521, 600, 700, 1500, 5000} {
				out := errLead + deepPath(seg, n) + errFile + state
				got := FailureContext(hdr, out, rerun)
				soundText(t, got)
				if w := Width(got); w > FailureCap {
					t.Fatalf("%s, %q path of %d: width %d > cap %d", state, seg, n, w, FailureCap)
				}
				if Width(hdr+"\n"+out) <= FailureCap {
					if got != hdr+"\n"+out {
						t.Fatalf("%s, %q path of %d: a fitting line changed", state, seg, n)
					}
					continue
				}
				cuts++
				parts := strings.Split(got, "\n")
				if len(parts) != 3 || parts[0] != hdr || parts[2] != cutNote(0, 1, rerun) {
					t.Fatalf("%s, %q path of %d: not header, the clipped line and the note of one clipped line:\n%s", state, seg, n, got)
				}
				if !strings.HasSuffix(parts[1], errFile+state) {
					t.Errorf("%s, %q path of %d: the typed state was cut away: …%q", state, seg, n, tailOf(parts[1], 40))
				}
				if !strings.HasPrefix(parts[1], errLead+"/"+seg) {
					t.Errorf("%s, %q path of %d: the start of the line was cut away: %q…", state, seg, n, parts[1][:40])
				}
			}
			if cuts < 3 {
				t.Fatalf("%s, %q: only %d of the path lengths were cut: the case proves too little", state, seg, cuts)
			}
		}
	}
}

// tailOf is the last n runes of s.
func tailOf(s string, n int) string {
	r := []rune(s)
	return string(r[max(len(r)-n, 0):])
}

// The first line of several, clipped to leave the last line its room, also keeps the typed state it ends with.
func TestFailureContextClippedFirstLineKeepsItsTypedState(t *testing.T) {
	for _, state := range typedStates {
		first := errLead + deepPath("deep", 900) + errFile + state
		out := first + "\n" + strings.Repeat("a line in between\n", 50) + "usage: rsdd verify tool-catalog [<toolbelt-dir>]"
		parts := strings.Split(FailureContext(hdr, out, rerun), "\n")
		if len(parts) < 4 || !strings.HasPrefix(parts[1], errLead+"/deep") || !strings.HasSuffix(parts[1], errFile+state) {
			t.Errorf("%s: the clipped first line lost an end: %q", state, parts[1])
		}
		if last := parts[len(parts)-1]; last != "usage: rsdd verify tool-catalog [<toolbelt-dir>]" {
			t.Errorf("%s: the last line is %q", state, last)
		}
	}
}

// The last line, clipped to what the first line left, keeps how it starts (the tool and a "degraded:" state are
// printed there) as well as how it ends.
func TestFailureContextClippedLastLineKeepsBothEnds(t *testing.T) {
	last := "sweep-retros: degraded: " + strings.Repeat("b", 900) + " error: real cause"
	out := "start\n" + last
	parts := strings.Split(FailureContext(hdr, out, rerun), "\n")
	if len(parts) != 4 || parts[1] != "start" || parts[2] != cutNote(0, 1, rerun) {
		t.Fatalf("not header, first line, note and the clipped last line: %q", parts)
	}
	if !strings.HasPrefix(parts[3], "sweep-retros: degraded: bbb") || !strings.HasSuffix(parts[3], "bbb error: real cause") {
		t.Errorf("the clipped last line lost an end: %q", parts[3])
	}
}
