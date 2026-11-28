package pdf

import (
	"bytes"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// The text-layer probe: the page count (pdfinfo), the number of fonts (pdffonts) and a sample of the text
// (pdftotext, pages 1-5). A PDF has a text layer when it has fonts and more than minChars non-space characters in
// the sample. A tool that is absent, fails or is stopped answers nothing, which counts as zero.

// minChars is the sample size above which a PDF counts as having text.
const minChars = 100

// pagesTotal is `pdfinfo IN | awk '/^Pages:/{print $2}'` through `$(...)`: the second field of every "Pages:"
// line, one per line, trailing newlines removed. Several Pages lines make a multi-line value, as in the script.
func (j *job) pagesTotal(in string) string {
	var vals []string
	for _, line := range shellx.RecordLines(string(j.probeRun("pdfinfo", in).stdout)) {
		if !strings.HasPrefix(line, "Pages:") {
			continue
		}
		f := strings.FieldsFunc(line, isIFS)
		v := ""
		if len(f) > 1 {
			v = f[1]
		}
		vals = append(vals, v)
	}
	return strings.TrimRight(strings.Join(vals, "\n"), "\n")
}

// fontCount is `pdffonts IN | tail -n +3 | wc -l`: the newlines after the two header lines (a last font line
// with no newline is not counted). Without pdffonts it is 0.
func (j *job) fontCount(in string) int {
	if !j.have("pdffonts") {
		return 0
	}
	return countAfterHeader(j.probeRun("pdffonts", in).stdout)
}

func countAfterHeader(out []byte) int {
	for skip := 0; skip < 2; skip++ {
		i := bytes.IndexByte(out, '\n')
		if i < 0 {
			return 0
		}
		out = out[i+1:]
	}
	return bytes.Count(out, []byte("\n"))
}

// sample is `pdftotext -f 1 -l 5 IN -`. It is not checked with `command -v`: a missing tool is an empty sample.
func (j *job) sample(in string) []byte {
	return j.probeRun("pdftotext", "-f", "1", "-l", "5", in, "-").stdout
}

// nonSpace is `tr -d '[:space:]' | wc -c`: the bytes that are not space, tab, newline, VT, FF or CR.
func nonSpace(b []byte) int {
	n := 0
	for _, c := range b {
		if !strings.ContainsRune(" \t\n\v\f\r", rune(c)) {
			n++
		}
	}
	return n
}

// asciiAlnum is `tr -cd 'A-Za-z0-9' | wc -c`.
func asciiAlnum(b []byte) int {
	n := 0
	for _, c := range b {
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			n++
		}
	}
	return n
}

// probeLayer sets fonts, chars, hasText and mojibake. The mojibake guard: a text layer that has fonts and
// characters but no ASCII letter or digit is a broken ToUnicode map (UTF-8 read as Latin-1), so it is treated as
// scanned and re-rendered. An explicit --engine bypasses the guard. The guard assumes a Latin-script corpus: a
// valid CJK or Cyrillic layer has no ASCII letters either and is misrouted to Tier 2 (the fleet is English and
// Spanish).
func (j *job) probeLayer(in string) {
	j.fonts = j.fontCount(in)
	s := j.sample(in)
	j.chars = nonSpace(s)
	j.hasText = j.fonts > 0 && j.chars > minChars
	if j.hasText && j.o.engine == "" && asciiAlnum(s) == 0 {
		j.mojibake = true
		j.hasText = false
	}
}
