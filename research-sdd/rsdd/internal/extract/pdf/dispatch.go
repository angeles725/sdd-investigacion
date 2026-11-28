package pdf

// tier is one extraction route: its method label and the function that tries it. A route returns 0 when it
// worked, 3 when its tool is absent, anything else when it failed.
type tier struct {
	method string
	run    func(src, out string) int
}

// try is the script's `run`: the route exited 0 AND left a non-empty output. Stdout of a route is ignored (the
// libraries print progress noise there).
func (j *job) try(t tier) bool {
	return t.run(j.in, j.out) == 0 && j.nonEmpty(j.out)
}

// routes of the tiers, by method label.
func (j *job) route(method string) tier {
	return map[string]tier{
		"pymupdf":   {"pymupdf", func(s, o string) int { return j.tier1PyMuPDF(s, o, "pymupdf") }},
		"pdftotext": {"pdftotext", func(s, o string) int { return j.tier1Pdftotext(s, o, "pdftotext") }},
		"ocrmypdf":  {"ocrmypdf+pymupdf", j.tier2OCRmyPDF},
		"marker":    {"marker", j.tier2Marker},
		"docling":   {"docling", j.tier2Docling},
		"tesseract": {"tesseract", j.tier2Tesseract},
	}[method]
}

// dispatch picks the route and returns the method that produced the output, "" when none did. An explicit
// engine runs alone (an unknown name is reported by the caller before this is reached). Without one, a text layer
// goes to Tier 1 (pymupdf, then pdftotext) and a scan to Tier 2 (marker then docling with --premium, then
// ocrmypdf, then tesseract). The first route that works ends the chain.
func (j *job) dispatch() string {
	for _, name := range j.chain() {
		if t := j.route(name); j.try(t) {
			return t.method
		}
		if j.fatal {
			return ""
		}
	}
	return ""
}

// knownEngines are the names --engine accepts.
var knownEngines = map[string]bool{"pymupdf": true, "pdftotext": true, "ocrmypdf": true, "marker": true, "docling": true, "tesseract": true}

// chain is the routes to try, in order.
func (j *job) chain() []string {
	if j.o.engine != "" {
		return []string{j.o.engine}
	}
	if j.hasText {
		return []string{"pymupdf", "pdftotext"}
	}
	if j.o.premium {
		return []string{"marker", "docling", "ocrmypdf", "tesseract"}
	}
	return []string{"ocrmypdf", "tesseract"}
}
