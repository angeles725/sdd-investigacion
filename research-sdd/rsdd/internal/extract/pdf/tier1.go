package pdf

import (
	_ "embed" // the embedded pymupdf program
	"os"
	"strings"
)

// pymupdfSource is the Python program the script fed to the venv's interpreter on stdin (the body of its
// `<<'PY'` heredoc): it reads src, out, method, sha, pages_total and the page range from argv, converts with
// pymupdf4llm and writes the Markdown with its front matter. The port passes it as `python -c PROGRAM ARGS...`
// (stdin is /dev/null for every child); sys.argv[1:] is the same either way.
//
//go:embed embed/pymupdf.py
var pymupdfSource string

// tier1PyMuPDF is Tier 1: the text layer through pymupdf4llm (tables and page anchors), written by the program
// itself. 3 when there is no venv python; otherwise the interpreter's own status (3 is also its import failure).
func (j *job) tier1PyMuPDF(src, out, method string) int {
	if j.t.vpy == "" {
		return 3
	}
	c := j.engineRun(j.t.vpy, "-c", pymupdfSource, src, out, method, j.sha, j.pages, j.pf, j.pl)
	if !c.succeeded() {
		if c.ok {
			return c.rc
		}
		return 1
	}
	return 0
}

// tier1Pdftotext is the Tier 1 fallback: pdftotext WITH page breaks (never -nopgbrk, which destroys the page
// mapping), split on its form feeds so every page is anchored. The header is written first and the page text
// appended, so the run always leaves a non-empty file: a pdftotext that is absent or fails yields the header and
// the first anchor only, and the tier still succeeds (the script behaved so; the method label says pdftotext).
func (j *job) tier1Pdftotext(src, out, method string) int {
	if f, ok := j.create(out); ok {
		_, _ = f.WriteString(j.frontMatter(src, method, textLayer))
		_ = f.Close()
	}
	argv := []string{"pdftotext", "-layout"}
	if j.pf != "" { // the script built "-f PF -l PL" as one unquoted word list: blanks inside split it
		argv = append(argv, strings.FieldsFunc("-f "+j.pf+" -l "+j.pl, isIFS)...)
	}
	text := string(j.engineRun(append(argv, src, "-")...).stdout)
	first := j.pf
	if first == "" {
		first = "1"
	}
	if f, ok := j.appendTo(out); ok {
		_, _ = f.WriteString(anchorPages(text, first))
		_ = f.Close()
	}
	return j.okIfNonEmpty(out)
}

// removeAll is `rm -rf`: best effort, its failure never changes a result.
func removeAll(path string) { _ = os.RemoveAll(path) }
