package sources

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// dataRows is LEVEL 2's `grep -E '^\| ' SOURCES.md | grep -vcE '^\| *File|^\|[-:| ]+$'`: the lines that start with a
// pipe and a space, minus the header and the separator rows.
//
// GNU grep refuses to print from a "binary" file: a NUL byte anywhere keeps the first grep from printing any line,
// and a matching line that is not valid UTF-8 is not printed (the message goes to stderr, which the script discards)
// while the lines around it are. The count that results is what the script reported, so this keeps both rules (NUL:
// whole file, for files within grep's first 96 KiB buffer, which is every SOURCES.md seen).
func dataRows(data []byte) int {
	if bytes.IndexByte(data, 0) >= 0 {
		return 0
	}
	n := 0
	for _, l := range shellx.RecordLines(string(data)) {
		if !strings.HasPrefix(l, "| ") {
			continue
		}
		if !utf8.ValidString(l) {
			continue
		}
		if !isHeaderRow(l) && !isSeparatorRow(l) {
			n++
		}
	}
	return n
}

// isHeaderRow is ^\| *File (spaces only, no tab).
func isHeaderRow(l string) bool { return strings.HasPrefix(strings.TrimLeft(l[1:], " "), "File") }

// isSeparatorRow is ^\|[-:| ]+$.
func isSeparatorRow(l string) bool {
	rest := l[1:]
	return rest != "" && strings.Trim(rest, "-:| ") == ""
}

// isSepCell is awk's $2 ~ /^[- :]+$/.
func isSepCell(c string) bool { return c != "" && strings.Trim(c, "- :") == "" }

// schemaWarnings is the MALFORMED-ROW pre-check awk: table blocks are runs of lines that start with "|"; the first
// non-separator row of a block is its header, and a header with a sha256 cell is the registry. A registry header
// with other than 6 columns draws ONE schema WARN and its rows are not checked; with 6, a row whose column count
// differs draws a per-row WARN. Both are findings, never a failure.
func schemaWarnings(records []string) []string {
	var out []string
	var inBlock, hasSha, skipRows bool
	var blockNF int
	for i, line := range records {
		if !strings.HasPrefix(line, "|") {
			inBlock = false
			continue
		}
		f := rowFields(line)
		if isSepCell(cellAt(f, 2)) {
			continue
		}
		nf := len(f)
		if !inBlock {
			inBlock, blockNF, hasSha, skipRows = true, nf, false, false
			for _, c := range f {
				if strings.ToLower(shellx.RemoveBlanks(c, "`")) == "sha256" {
					hasSha = true
					break
				}
			}
			if hasSha && nf != 8 {
				out = append(out, fmt.Sprintf("   WARN: SOURCES.md registry header has %d columns (expected 6 per template); schema non-conforming (data rows not individually checked)", nf-2))
				skipRows = true
			}
			continue
		}
		if !skipRows && hasSha && nf != blockNF {
			out = append(out, fmt.Sprintf("   WARN: SOURCES.md line %d — malformed row (got %d columns, expected 6); sha256/Blocks cells untrustworthy — fix the registry", i+1, nf-2))
		}
	}
	return out
}
