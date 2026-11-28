package pdf

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func orStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// report prints the success output: the output path alone with -q, else the method, the probe's findings and a
// SOURCES.md-ready row.
func (j *job) report(method string) {
	if j.o.quiet {
		fmt.Fprintln(j.d.Out, j.out)
		return
	}
	rel := textLayer
	if strings.Contains(method, "ocr") || method == "marker" || method == "docling" || method == "tesseract" {
		rel = "ocr-lossy (verify numbers/quotes)"
	}
	sha12 := j.sha[:min(12, len(j.sha))]
	fmt.Fprintf(j.d.Out, "extract-pdf: OK\n  method     : %s  [%s]\n  text_layer : %s  (fonts=%d, sample_chars=%d)\n"+
		"  pages      : %s/%s\n  output     : %s\n  SOURCES.md : | %s | PDF | local | %s… | method:%s |\n",
		method, rel, j.layerWord(), j.fonts, j.chars, orStr(j.o.rng, "all"), j.pages, j.out, shellx.BaseName(j.in), sha12, method)
}

// layerWord is the text_layer line: what the probe concluded.
func (j *job) layerWord() string {
	if j.hasText {
		return "yes"
	}
	if j.mojibake {
		return "mojibake (garbled — re-render)"
	}
	return "no (scanned)"
}
