package sources

import (
	"bytes"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// Text primitives of the shell and awk the script ran on, kept in one place so every level reads cells and names
// the same way.

// masked is the stand-in the script puts for an escaped pipe while it splits a row (GFM: `\|` is a literal pipe).
const masked = "\x01"

// maskPipes replaces each `\|`, left to right, by masked (bash ${v//\\\|/$'\001'} and awk gsub(/\\\|/, "\001")).
func maskPipes(s string) string { return strings.ReplaceAll(s, `\|`, masked) }

// unmask gives the masked pipes back as plain pipes.
func unmask(s string) string { return strings.ReplaceAll(s, masked, "|") }

// cellAt is field i (1-based) of a row split on "|": "" past the end, as `read` leaves a missing variable.
func cellAt(fields []string, i int) string {
	if i < 1 || i > len(fields) {
		return ""
	}
	return fields[i-1]
}

// baseCmd is $(basename "$p"): trailing newlines are cut by the command substitution, and GNU basename takes an
// argument that starts with "-" (and is more than "-") for an option, fails, and prints nothing.
func baseCmd(p string) string {
	if len(p) > 1 && p[0] == '-' {
		return ""
	}
	return strings.TrimRight(shellx.BaseName(p), "\n")
}

// takenForOption is true for a pattern grep reads as options (it starts with "-" and is more than "-"): the call
// fails with exit 2 and the script reads that as "not found". (A name whose first option letter takes an argument,
// such as -e.pdf, would be a valid pattern for grep; no such file name is known, and it is not reproduced.)
func takenForOption(pat string) bool { return len(pat) > 1 && pat[0] == '-' }

// grepQF is `grep -qF "$pat" file` on the file's content. A newline in the pattern separates several patterns, and
// an empty one matches every line, so it matches any file that has at least one byte.
func grepQF(content []byte, pat string) bool {
	if takenForOption(pat) {
		return false
	}
	if !strings.Contains(pat, "\n") {
		return hasLine(content, pat)
	}
	for _, p := range strings.Split(pat, "\n") {
		if hasLine(content, p) {
			return true
		}
	}
	return false
}

func hasLine(content []byte, p string) bool {
	if p == "" {
		return len(content) > 0
	}
	return bytes.Contains(content, []byte(p))
}

// grepQxF is `grep -qxF "$pat" <<< "$text"` over the lines of text: whole-line matches only. The herestring adds a
// newline, so empty text is one empty line.
func grepQxF(lines []string, pat string) bool {
	if takenForOption(pat) {
		return false
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	for _, p := range strings.Split(pat, "\n") {
		for _, l := range lines {
			if l == p {
				return true
			}
		}
	}
	return false
}

// mapfileLines is `mapfile -t` over a listing printed one path per line: a path with a newline in it splits.
func mapfileLines(paths []string) []string {
	if len(paths) == 0 {
		return nil
	}
	return strings.Split(strings.Join(paths, "\n"), "\n")
}

// pipeCount is the number of "|" in s (the `${#pipes}` of the guards).
func pipeCount(s string) int { return strings.Count(s, "|") }

// isHexString is ^[0-9a-f]+$ (ASCII, case as given).
func isHexString(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
