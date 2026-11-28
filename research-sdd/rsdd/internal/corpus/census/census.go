// Package census is `rsdd corpus census <target-path>`: the port of toolbelt/census-target.sh (kit issue #2270), the
// file-type histogram of BOOTSTRAP step a2 (METHODOLOGY section 6).
//
// It walks every regular file under the target, skipping what the path-test `*/.git/*` skips, and prints one row
// per lower-cased extension (`(no ext)` for a dotfile or a name that does not end in `.<text>`) with its file count and
// aggregate megabytes, largest count first. A type with at least --threshold-count files (default 5) or at least
// --threshold-mb megabytes (default 1) is starred: it must be CLAIMED by a gap of the backlog or DISMISSED in
// RESEARCH-STATE. Paths the walk could not enter are counted and reported on stdout, never dropped.
//
// With --state <RESEARCH-STATE.md> the starred types are cross-checked against the state file's '## Gap-backlog' and
// '## Dismissed file types' sections and one typed `Audit cross-check:` line says OK, WARNING (naming the types),
// NO-STARRED, INHERITED, DEGRADED (state absent or unreadable, or neither section present) or `not run`. The
// match is a literal type name written in a deliberate form (see claims.go and match.go); HTML comments and
// fenced blocks claim nothing; an unterminated comment is disclosed. The audit is WARN-only.
//
// Exit: 0 ok (an information tool: the audit obligation is on the researcher) - 2 bad arguments or a target that
// is not a directory. There is no operational failure: what cannot be read is part of the report.
//
// Byte-identical to the script on stdout, stderr and the exit code, in the C locale and in a UTF-8 one (the locale
// comes from LC_ALL, LC_CTYPE and LANG, as it did for awk, grep, bash and sort), over every flag, usage error and
// input state. The shell pipeline (find, awk, sort, sed, grep, wc, mktemp) is computed in one process and one walk.
//
// Kept on purpose, because the script did it and a byte-identical port cannot change it (each is pinned by a
// replay case and is a candidate for its own fix):
//   - a file whose name holds a newline is several records of the find stream, so it adds one `(no ext)` file per
//     extra line and the text after the newline is read as `<size> <path>`;
//   - a start path that is a symlink to a directory is not entered (find without -L), so it reports an empty tree;
//   - an empty tree prints no row, with no line that says it is empty;
//   - rows of the same count are ordered by their text in reverse byte order, whatever the locale's collation.
//
// Declared divergences (pinned by divergence_test.go):
//   - `--threshold-count` or `--threshold-mb` as the LAST argument, with no value, looped forever in the script
//     (`shift 2` failed and nothing was consumed); it is a usage error, exit 2;
//   - `--threshold-mb` is read as a whole bash-arithmetic integer (decimal, 0-octal, 0x-hex, base#n). The script ran
//     the text through the shell: a name or operator was evaluated, and anything else (`1.5`, `08`) failed with a shell
//     error and left the threshold empty, so every type was starred. Those are a usage error, exit 2;
//   - there is no scratch file, so the `could not verify (no temp file)` note cannot happen, and a failing mktemp
//     cannot break the run;
//   - a backslash sequence in --threshold-count (awk -v processes escapes) is read literally;
//   - a locale other than C and UTF-8 code points (en_US collation for rows of equal count, non-ASCII classes the
//     locale defines differently from Unicode) is read as one of those two.
package census

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/fsview"
)

// Summary is the one-line help of the registry entry.
const Summary = "file-type histogram over ALL files of a research target, starred types to be claimed or dismissed (BOOTSTRAP a2); --state cross-checks them"

// Run is `rsdd corpus census`, the command behind the shim toolbelt/census-target.sh.
func Run(args []string, s cli.Stdio) int {
	p := parseArgs(args, s.Err)
	if p.done {
		return p.exit
	}
	fs := fsview.View{Cwd: s.Cwd}
	if p.target == "" || !fs.IsDir(p.target) {
		fmt.Fprintln(s.Err, usage)
		return cli.ExitUsage
	}
	mb, ok := bashInt(p.mbText)
	if !ok {
		fmt.Fprintf(s.Err, "census-target: --threshold-mb needs an integer (decimal, 0-octal, 0x-hex or base#n), got: %s\n", p.mbText)
		return cli.ExitUsage
	}
	l := localeOf(s.Env)
	var out bytes.Buffer
	report(&out, l, p, mb*1048576, fs)
	_, _ = s.Out.Write(out.Bytes())
	return cli.ExitOK
}

// report writes the whole census; mbBytes is THRESH_MB * 1048576 in the shell's wrapping 64-bit arithmetic.
func report(out *bytes.Buffer, l loc, p parsed, mbBytes int64, fs fsview.View) {
	fmt.Fprintf(out, "== File-type census: %s ==\n", p.target)
	fmt.Fprintf(out, "   Threshold: >= %s files OR >= %s MB aggregate → starred (*)\n", p.countText, p.mbText)
	out.WriteString("   Starred types must be CLAIMED by a backlog gap OR DISMISSED with a reason.\n\n")
	out.WriteString("  Extension            Files     Size MB  Flag\n")
	out.WriteString("  ---------            -----     -------  ----\n")

	h := newHistogram(l)
	w := &walker{emit: h.file}
	w.run(p.target, fs.At(p.target))
	var stars []string
	for _, r := range h.rows(awkNum(p.countText), float64(mbBytes)) {
		out.WriteString("  " + r.text + "\n")
		if r.starred {
			if ext, ok := starredType(r.text); ok {
				stars = append(stars, ext)
			}
		}
	}
	if w.denied > 0 {
		fmt.Fprintf(out, "WARNING: %d path(s) could not be traversed (permission denied); counts above may undercount the corpus.\n", w.denied)
	}
	out.WriteString("\n== Audit obligation for starred types (*) ==\n" +
		"   Each starred type must appear in one of:\n" +
		"   1. A pending or covered gap in RESEARCH-STATE '## Gap-backlog' that explicitly\n" +
		"      names or encompasses this file type.\n" +
		"   2. RESEARCH-STATE '## Dismissed file types' section:\n" +
		"      - .<ext> — <N> files · <M> MB — dismissed: <reason>\n" +
		"   A starred type in neither is an unclosed audit hole.\n\n")
	l.crossCheck(out, p.state, fs.At(p.state), stars)
}

// starredType is the awk of the script that reads the extension back out of a printed row: the fields before the
// trailing count, size and flag, joined by single spaces. A row whose extension is all blanks has too few fields
// and is not listed.
func starredType(text string) (string, bool) {
	f := strings.FieldsFunc(text, func(r rune) bool { return blank(r) })
	if len(f) < 4 || f[len(f)-1] != "*" {
		return "", false
	}
	return strings.Join(f[:len(f)-3], " "), true
}
