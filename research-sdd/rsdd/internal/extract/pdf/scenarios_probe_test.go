package pdf

// probeScenarios are the text-layer probe (fonts and sampled characters), the page count and the front matter
// the real Python program writes. A text layer is "fonts > 0 and more than 100 non-space characters".
func probeScenarios() []scenario {
	text := []string{"python"} // the text-layer route needs the venv python to reach Tier 1
	return []scenario{
		// fonts: the lines of pdffonts after its two header lines, counted by newlines
		{name: "fonts-two-listed", stubs: text, args: auto()},
		{name: "fonts-one-listed", stubs: append([]string{"pdffonts-one"}, text...), args: auto()},
		{name: "fonts-header-only-is-no-text-layer", stubs: []string{"pdffonts-header", "ocrmypdf", "python"}, args: auto()},
		{name: "fonts-short-output-is-no-text-layer", stubs: []string{"pdffonts-short", "ocrmypdf", "python"}, args: auto()},
		{name: "fonts-last-line-without-a-newline-is-not-counted", stubs: []string{"pdffonts-noeol", "ocrmypdf", "python"}, args: auto()},
		{name: "fonts-tool-fails", stubs: []string{"pdffonts-none", "ocrmypdf", "python"}, args: auto()},
		{name: "fonts-tool-absent-counts-zero", without: []string{"bin/pdffonts"}, stubs: []string{"ocrmypdf", "python"}, args: auto()},
		// characters: the sample is pdftotext pages 1-5, whitespace removed
		{name: "chars-exactly-100-is-not-a-text-layer", probe: "n100", stubs: []string{"ocrmypdf", "python"}, args: auto()},
		{name: "chars-101-is-a-text-layer", probe: "n101", stubs: text, args: auto()},
		{name: "chars-whitespace-only", probe: "spaces", stubs: []string{"ocrmypdf", "python"}, args: auto()},
		{name: "chars-all-kinds-of-whitespace-are-removed", probe: "ws101", stubs: []string{"ocrmypdf", "python"}, args: auto()},
		{name: "chars-digits-only-are-a-text-layer", probe: "digits", stubs: text, args: auto()},
		{name: "chars-empty-sample", probe: "empty", stubs: []string{"ocrmypdf", "python"}, args: auto()},
		{name: "chars-probe-tool-absent", probe: "none", stubs: []string{"ocrmypdf", "python"}, args: auto()},
		// no-match: pdfinfo answers, but no line is a "Pages:" line
		{name: "pages-two-lines-of-pages", stubs: []string{"pdfinfo-multi"}, args: eng("pdftotext")},
		{name: "pages-first-line", stubs: []string{"pdfinfo-first"}, args: eng("pdftotext")},
		{name: "pages-last-line", stubs: []string{"pdfinfo-last"}, args: eng("pdftotext")},
		{name: "pages-line-without-a-value", stubs: []string{"pdfinfo-novalue"}, args: eng("pdftotext")},
		{name: "pages-glued-to-the-label-and-an-extra-word", stubs: []string{"pdfinfo-glued"}, args: eng("pdftotext")},
		{name: "pages-no-matching-line", stubs: []string{"pdfinfo-nomatch"}, args: eng("pdftotext")},
		{name: "pages-pdfinfo-prints-nothing", stubs: []string{"pdfinfo-empty"}, args: eng("pdftotext")},
		{name: "pages-multi-line-in-the-front-matter-of-marker", stubs: []string{"pdfinfo-multi", "marker"}, args: eng("marker")},
		{name: "pages-multi-line-in-the-report", stubs: []string{"pdfinfo-multi", "python"}, args: auto()},
		// the real interpreter runs the embedded program against stand-ins of fitz and pymupdf4llm
		{name: "real-python-all-pages", needs: []string{"python3"}, setup: realPython, args: eng("pymupdf")},
		{name: "real-python-page-range", needs: []string{"python3"}, setup: realPython, args: eng("pymupdf", "-p", "2-3")},
		{name: "real-python-one-page", needs: []string{"python3"}, setup: realPython, args: eng("pymupdf", "-p", "5")},
		{name: "real-python-open-ended-range-means-all", needs: []string{"python3"}, setup: realPython, args: eng("pymupdf", "-p", "3-")},
		{name: "real-python-bad-range-fails-the-tier", needs: []string{"python3"}, setup: realPython, args: eng("pymupdf", "-p", "a-b")},
		{name: "real-python-import-failure", needs: []string{"python3"}, setup: realPythonNoModules, args: eng("pymupdf")},
		{name: "real-python-auto-route-writes-the-text-layer-front-matter", needs: []string{"python3"}, setup: realPython, args: auto()},
		{name: "real-python-ocr-route-names-the-ocr-method", needs: []string{"python3"}, probe: "empty", stubs: []string{"ocrmypdf"}, setup: realPython, args: auto()},
	}
}
