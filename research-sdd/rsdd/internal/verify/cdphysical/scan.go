package cdphysical

import "strings"

// A finding of the line scan: the 1-based line and a reason, one of the three below.
const (
	reasonUnclassifiable = "unclassifiable"
	reasonOK             = "ok"
	reasonClimb          = "climbing derivation lacks cd -P"
)

type finding struct {
	line   int
	reason string
}

// scanLines is _lint_scan_file over the lines of one file (the caller drops what `read` would drop): for each line
// holding `cd` and `pwd`, an unclassifiable finding when the quote context did not balance, then one finding per
// `[local|export|...] VAR="$(cd ... && pwd)"` statement whose derivation is script-location-rooted and climbs
// (reasonOK when every climb carries its own -P, reasonClimb at the first that does not). A statement that is
// rooted taints its VAR for the later lines of the file, climbing or not.
func scanLines(lines []string) []finding {
	var out []finding
	tainted := map[string]struct{}{}
	for n, line := range lines {
		if !strings.Contains(line, "cd") || !strings.Contains(line, "pwd") {
			continue
		}
		stmts := splitCommands(stmtMode, line)
		if stmts.open {
			out = append(out, finding{n + 1, reasonUnclassifiable})
		}
		for _, code := range stmts.parts {
			if f, ok := scanStatement(code, tainted); ok && f != "" {
				out = append(out, finding{n + 1, f})
			}
		}
	}
	return out
}

// scanStatement judges one statement; ok is false when it is not a rooted derivation (nothing is tainted), and the
// returned reason is "" for a rooted derivation that does not climb.
func scanStatement(code string, tainted map[string]struct{}) (reason string, ok bool) {
	if !strings.Contains(code, "cd") || !strings.Contains(code, "pwd") {
		return "", false
	}
	m := assignRE().FindStringSubmatch(code)
	if m == nil || !hasCD(code) {
		return "", false
	}
	if !isRooted(code) && !refersToAny(code, tainted) {
		return "", false
	}
	reason = climbReason(code)
	tainted[m[6]] = struct{}{}
	return reason, true
}

func refersToAny(code string, tainted map[string]struct{}) bool {
	for name := range tainted {
		if refersTo(code, name) {
			return true
		}
	}
	return false
}

// climbReason checks EVERY climbing command of the statement (a later bare `cd ..` after a compliant `cd -P` climb
// is still flagged): a command climbs when its unmasked text holds `..`; it is compliant when its own masked text
// carries `cd -P`. The first non-compliant climb wins, else reasonOK when one climb was seen, else "".
func climbReason(code string) string {
	segs := splitCommands(segMode, code)
	seen := false
	for i, seg := range segs.parts {
		if !strings.Contains(segs.raw[i], "..") || !hasCD(seg) {
			continue
		}
		if !hasCDP(seg) {
			return reasonClimb
		}
		seen = true
	}
	if seen {
		return reasonOK
	}
	return ""
}
