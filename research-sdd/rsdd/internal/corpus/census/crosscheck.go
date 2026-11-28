package census

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// The audit cross-check (kit #965): every starred type must be named in the state file's '## Gap-backlog' or
// '## Dismissed file types'. WARN-only: the verdict is one typed line and the exit code never changes.

const (
	dismissedHeading = "Dismissed file types"
	backlogHeading   = "Gap-backlog"
	notRunLine       = "Audit cross-check: not run (pass --state <RESEARCH-STATE.md> to cross-check starred types against the backlog and Dismissed file types)"
)

// crossCheck prints the verdict for the state file at stateAbs (named as the caller wrote it in statePath).
func (l loc) crossCheck(out io.Writer, statePath, stateAbs string, stars []string) {
	if statePath == "" {
		fmt.Fprintln(out, notRunLine)
		return
	}
	st, err := os.Stat(stateAbs)
	if err != nil {
		fmt.Fprintf(out, "Audit cross-check: DEGRADED — state file absent (%s); starred types were NOT cross-checked\n", statePath)
		return
	}
	var src []byte
	if st.Mode().IsRegular() {
		src, err = os.ReadFile(stateAbs)
	}
	if !st.Mode().IsRegular() || err != nil {
		fmt.Fprintf(out, "Audit cross-check: DEGRADED — state file not readable (%s; a directory or no read permission); starred types were NOT cross-checked\n", statePath)
		return
	}
	stripped, unterminated := l.stripped(string(src))
	live := asLines(l.headings(asLines(stripped)))
	claims := l.sections(live, backlogHeading, dismissedHeading)
	dismissed := l.sections(live, dismissedHeading)
	hasBacklog, hasDismissed := l.has(live, backlogHeading), l.has(live, dismissedHeading)
	const unterminatedNote = "   note: state has an unterminated HTML comment ('<!--' with no '-->'); every line after it was ignored"
	switch {
	case !hasBacklog && !hasDismissed:
		fmt.Fprintf(out, "Audit cross-check: DEGRADED — state has neither a '## Gap-backlog' nor a '## Dismissed file types' section outside comments and fenced blocks (%s); no claim could be read\n", statePath)
		if unterminated {
			fmt.Fprintln(out, unterminatedNote)
		}
		return
	case len(stars) == 0:
		fmt.Fprintln(out, "Audit cross-check: NO-STARRED — no type met the thresholds; nothing to cross-check")
		return
	case l.inherited(dismissed):
		fmt.Fprintf(out, "Audit cross-check: INHERITED — Dismissed file types declares a census inherited from the parent corpus; %d starred type(s) not cross-checked here\n", len(stars))
		return
	}
	types := append(l.spanClaims(claims), l.headClaims(dismissed)...)
	var holes strings.Builder
	n := 0
	for _, ext := range stars {
		if ext == noExt {
			if l.mentions(claims, noExt) {
				continue
			}
			holes.WriteString(" " + noExt)
		} else {
			if l.proseClaims(claims, ext) || l.claimedExactly(types, ext) {
				continue
			}
			holes.WriteString(" ." + ext)
		}
		n++
	}
	if n > 0 {
		fmt.Fprintf(out, "Audit cross-check: WARNING: %d of %d starred type(s) named in neither Gap-backlog nor Dismissed file types:%s\n", n, len(stars), holes.String())
		fmt.Fprintln(out, "   (literal-name match only: a gap that encompasses a type without naming it must be confirmed by hand)")
	} else {
		fmt.Fprintf(out, "Audit cross-check: OK — all %d starred type(s) are named in Gap-backlog or Dismissed file types (by literal name; a type named in a gap that does not cover it still reads OK)\n", len(stars))
	}
	if !hasDismissed {
		fmt.Fprintln(out, "   note: state has no '## Dismissed file types' section")
	}
	if unterminated {
		fmt.Fprintln(out, unterminatedNote+", so a claim there was NOT read")
	}
}

// inherited is `grep -qiE '^[[:space:]]*-[[:space:]]*none[[:space:]]+(—|--)[[:space:]]+census inherited'` over the
// Dismissed section: the declaration that a scoped corpus inherits its census from the parent.
func (l loc) inherited(dismissed []string) bool {
	for _, line := range dismissed {
		rs := l.runes(l.lower(line))
		i := skipSpace(l, rs, 0)
		if i >= len(rs) || rs[i] != '-' {
			continue
		}
		i = skipSpace(l, rs, i+1)
		if !hasPrefixRunes(rs[i:], l.runes("none")) {
			continue
		}
		i += 4
		j := skipSpace(l, rs, i)
		if j == i {
			continue
		}
		var dash int
		switch tail := l.text(rs[j:]); {
		case strings.HasPrefix(tail, "—"):
			dash = len(l.runes("—"))
		case strings.HasPrefix(tail, "--"):
			dash = 2
		default:
			continue
		}
		k := skipSpace(l, rs, j+dash)
		if k > j+dash && hasPrefixRunes(rs[k:], l.runes("census inherited")) {
			return true
		}
	}
	return false
}

func skipSpace(l loc, rs []rune, i int) int {
	for i < len(rs) && l.isSpace(rs[i]) {
		i++
	}
	return i
}

func hasPrefixRunes(rs, prefix []rune) bool {
	return len(rs) >= len(prefix) && equalRunes(rs[:len(prefix)], prefix)
}
