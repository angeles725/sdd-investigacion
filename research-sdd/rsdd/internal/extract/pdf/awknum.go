package pdf

import (
	"math"
	"strconv"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// The first page anchor of the pdftotext tier is awk's `printf "%d", p` of `-v p=<first page>`, and every later
// one is `p++`: awk numbers, not integers. A value awk cannot read as a number is 0, a value it reads partly
// (`7x`, `1.5`) counts by its numeric prefix, and the counter keeps its fraction.

// awkNumber is awk's string-to-number conversion: blanks, a sign, digits with an optional fraction and exponent;
// anything after that is ignored, no digits is 0. (Hex is not read, as in gawk.)
func awkNumber(s string) float64 {
	s = strings.TrimLeft(s, " \t\n")
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0
	}
	end := i
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			end = j
		}
	}
	f, err := strconv.ParseFloat(s[:end], 64)
	if err != nil && !math.IsInf(f, 0) {
		return 0
	}
	return f
}

// awkInt is `printf "%d"` of a number: truncation toward zero, and the whole digits of a value past the integer
// range.
func awkInt(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "0"
	}
	if math.Abs(f) < 1<<63 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(math.Trunc(f), 'f', 0, 64)
}

// anchorPages is the awk program of the pdftotext tier over pdftotext's output: a first anchor for page `first`
// before anything, then every form feed (pdftotext ends each page with one) starts the next page. Each record
// (line) is written as it came, a form feed splitting it, and every record is followed by a newline.
func anchorPages(text, first string) string {
	var b strings.Builder
	p := awkNumber(first)
	anchor := func() { b.WriteString("\n\n<!-- ===== p." + awkInt(p) + " ===== -->\n\n") }
	b.WriteString("\n<!-- ===== p." + awkInt(p) + " ===== -->\n\n")
	for _, rec := range shellx.RecordLines(text) {
		parts := strings.Split(rec, "\f")
		b.WriteString(parts[0])
		for _, part := range parts[1:] {
			p++
			anchor()
			b.WriteString(part)
		}
		b.WriteString("\n")
	}
	return b.String()
}
