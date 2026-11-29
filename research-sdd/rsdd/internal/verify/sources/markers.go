package sources

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// markerCounts is count_marker for [CERT-doc], [CERT-a] and [CERT-web]: how many block files USE the marker in
// their body. Every block opens with a blockquote LEGEND that defines the markers, so the legend is cut first (the
// positional strip of verify-block.sh); a file whose header has no closing fence is counted whole. A file that
// cannot be read counts for nothing.
func markerCounts(files []mdFile) (doc, a, web int) {
	for _, f := range files {
		if f.err != nil {
			continue
		}
		body := legendStripped(f.data)
		body = bytes.ReplaceAll(body, []byte{0}, nil) // $(...) drops NUL bytes
		if bytes.Contains(body, []byte("[CERT-doc]")) {
			doc++
		}
		if bytes.Contains(body, []byte("[CERT-a]")) {
			a++
		}
		if bytes.Contains(body, []byte("[CERT-web]")) {
			web++
		}
	}
	return doc, a, web
}

// legendStripped is the part of the file the script counts markers in: what follows the fence line when the
// awk scan finds one, the whole file otherwise.
func legendStripped(data []byte) []byte {
	recs := shellx.RecordLines(string(data))
	fence := fenceLine(recs)
	if fence == 0 {
		return data
	}
	return []byte(strings.Join(recs[fence:], "\n"))
}

// fenceLine is the awk program
//
//	/^##[[:space:]]/ {exit}  q && /^---[[:space:]]*$/ {print NR; exit}  /^[[:space:]]*>/ {q=1}
//
// it returns NR of the first bare `---` line after a `>` line and before the first `## ` heading, or 0.
func fenceLine(recs []string) int {
	quoted := false
	for i, l := range recs {
		if isHeading(l) {
			return 0
		}
		if quoted && isFence(l) {
			return i + 1
		}
		if strings.HasPrefix(strings.TrimLeftFunc(l, shellx.IsSpace), ">") {
			quoted = true
		}
	}
	return 0
}

// isHeading is /^##[[:space:]]/.
func isHeading(l string) bool {
	if !strings.HasPrefix(l, "##") {
		return false
	}
	r, _ := utf8.DecodeRuneInString(l[2:])
	return l[2:] != "" && shellx.IsSpace(r)
}

// isFence is /^---[[:space:]]*$/.
func isFence(l string) bool {
	return strings.HasPrefix(l, "---") && strings.TrimFunc(l[3:], shellx.IsSpace) == ""
}
