package pdf

import "strings"

// rangeScenarios are the -p page-range forms: the pdftotext flags are built by unquoted word splitting, the
// anchors by awk, the OCR numbering by bash arithmetic, and pymupdf gets the two halves verbatim.
func rangeScenarios() []scenario {
	var out []scenario
	// pdftotext tier: "-f P -l Q" by word splitting, first anchor from awk's printf %d
	for _, r := range []string{"2", "2-4", "3-", "-3", "1-2-3", "a-b", "1 2", "05-07", "1.5-3", "  4", "+2-3", "3-1", "0", "1e2-5", "7x-9"} {
		out = append(out, scenario{name: "range-pdftotext-" + slug(r), args: eng("pdftotext", "-p", r)})
	}
	for _, l := range []string{"one", "noeol", "empty", "ffonly", "ffmid", "blank", "unicode"} {
		out = append(out, scenario{name: "layout-" + l + "-anchors-pages-by-form-feed", layout: l, args: eng("pdftotext")})
	}
	out = append(out, scenario{name: "layout-pages-with-a-start-page", layout: "pages3", args: eng("pdftotext", "-p", "10-12")})
	// pymupdf: the two halves are passed verbatim ("" when absent)
	for _, r := range []string{"2", "2-4", "3-", "-3", "1-2-3", "a-b", "05-07"} {
		out = append(out, scenario{name: "range-pymupdf-" + slug(r), stubs: []string{"python"}, args: eng("pymupdf", "-p", r)})
	}
	out = append(out, scenario{name: "range-no-range-is-all-pages", stubs: []string{"python"}, args: eng("pymupdf")})
	// tesseract: pdftoppm gets the quoted halves, the page numbers come from bash arithmetic
	for _, r := range []string{"2-3", "2", "3-", "-3", "05-07", "0x10-0x12", "+3-4", " 3-4", "010-12", "1-2-3"} {
		out = append(out, scenario{name: "range-tesseract-" + slug(r), stubs: []string{"pdftoppm3", "tesseract"}, args: eng("tesseract", "-p", r)})
	}
	// the arithmetic failure abandons the dispatch after the first page; the script leaks its temporary directory
	for _, r := range []string{"abc-4", "1 2", "1.5-2", "08-9", "0x-3", "1+1-3"} {
		out = append(out, scenario{name: "range-tesseract-arithmetic-failure-" + slug(r), leaksTmp: true, stubs: []string{"pdftoppm3", "tesseract"}, args: eng("tesseract", "-p", r)})
	}
	out = append(out, scenario{name: "range-tesseract-arithmetic-failure-single-page", leaksTmp: true, stubs: []string{"pdftoppm1", "tesseract"}, args: eng("tesseract", "-p", "abc")})
	out = append(out, scenario{name: "range-tesseract-premium-chain-ends-in-the-failure", leaksTmp: true, probe: "empty", stubs: []string{"pdftoppm3", "tesseract"}, args: auto("-p", "x-3")})
	return out
}

// slug makes a scenario name out of a range.
func slug(s string) string {
	r := strings.NewReplacer(" ", "_sp_", "-", "_to_", ".", "_dot_", "+", "_plus_")
	if s == "" {
		return "empty"
	}
	return r.Replace(s)
}
