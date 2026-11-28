package pdf

// engineScenarios force every extraction engine, with its tool present, absent and failing.
func engineScenarios() []scenario {
	return []scenario{
		// pymupdf
		{name: "engine-pymupdf", stubs: []string{"python"}, args: eng("pymupdf")},
		{name: "engine-pymupdf-without-python", args: eng("pymupdf")},
		{name: "engine-pymupdf-import-failure", stubs: []string{"python-fail3"}, args: eng("pymupdf")},
		{name: "engine-pymupdf-writes-nothing", stubs: []string{"python-nofile"}, args: eng("pymupdf")},
		{name: "engine-pymupdf-partial-output-and-failure", stubs: []string{"python-partial"}, args: eng("pymupdf")},
		// pdftotext
		{name: "engine-pdftotext", args: eng("pdftotext")},
		{name: "engine-pdftotext-without-the-tool-still-writes-the-header", probe: "none", args: eng("pdftotext")},
		{name: "engine-pdftotext-text-layer-flags-in-the-report", args: eng("pdftotext")},
		{name: "engine-pdftotext-report-for-a-scanned-probe", probe: "empty", args: eng("pdftotext")},
		// ocrmypdf
		{name: "engine-ocrmypdf", stubs: []string{"ocrmypdf", "python"}, args: eng("ocrmypdf")},
		{name: "engine-ocrmypdf-not-installed", args: eng("ocrmypdf")},
		{name: "engine-ocrmypdf-fails", stubs: []string{"ocrmypdf-fail", "python"}, args: eng("ocrmypdf")},
		{name: "engine-ocrmypdf-without-python", stubs: []string{"ocrmypdf"}, args: eng("ocrmypdf")},
		{name: "engine-ocrmypdf-lang", stubs: []string{"ocrmypdf", "python"}, args: eng("ocrmypdf", "--lang", "fra")},
		// marker
		{name: "engine-marker", stubs: []string{"marker"}, args: eng("marker")},
		{name: "engine-marker-quiet", stubs: []string{"marker"}, args: eng("marker", "-q")},
		{name: "engine-marker-not-installed", args: eng("marker")},
		{name: "engine-marker-from-the-venv", stubs: []string{"marker", "marker-venv"}, args: eng("marker")},
		{name: "engine-marker-writes-no-markdown", stubs: []string{"marker-nomd"}, args: eng("marker")},
		{name: "engine-marker-writes-an-empty-markdown-keeps-the-header", stubs: []string{"marker-emptymd"}, args: eng("marker")},
		{name: "engine-marker-fails", stubs: []string{"marker-fail"}, args: eng("marker")},
		{name: "engine-marker-markdown-with-spaces", stubs: []string{"marker-spaces"}, args: eng("marker")},
		// docling
		{name: "engine-docling", stubs: []string{"docling"}, args: eng("docling")},
		{name: "engine-docling-not-installed", args: eng("docling")},
		{name: "engine-docling-writes-no-markdown", stubs: []string{"docling-nomd"}, args: eng("docling")},
		{name: "engine-docling-fails", stubs: []string{"docling-fail"}, args: eng("docling")},
		// tesseract
		{name: "engine-tesseract-three-pages", stubs: []string{"pdftoppm3", "tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-one-page", stubs: []string{"pdftoppm1", "tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-twelve-pages-in-order", stubs: []string{"pdfinfo-12", "pdftoppm12", "tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-page-without-a-trailing-newline", stubs: []string{"pdftoppm3", "tesseract-nonl"}, args: eng("tesseract")},
		{name: "engine-tesseract-one-page-fails-the-others-stay", stubs: []string{"pdftoppm3", "tesseract-fail2"}, args: eng("tesseract")},
		{name: "engine-tesseract-writes-no-text-keeps-the-header", stubs: []string{"pdftoppm3", "tesseract-none"}, args: eng("tesseract")},
		{name: "engine-tesseract-pdftoppm-fails", stubs: []string{"pdftoppm-fail", "tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-pdftoppm-writes-no-pages", stubs: []string{"pdftoppm-none", "tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-without-tesseract", stubs: []string{"pdftoppm3"}, args: eng("tesseract")},
		{name: "engine-tesseract-without-pdftoppm", stubs: []string{"tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-lang-and-defaults-in-the-calls", stubs: []string{"pdftoppm3", "tesseract"}, args: eng("tesseract", "--lang", "eng")},
		{name: "engine-tesseract-pages-unknown-leave-the-last-page-empty", stubs: []string{"pdfinfo-empty", "pdftoppm3", "tesseract"}, args: eng("tesseract")},
		{name: "engine-tesseract-quiet", stubs: []string{"pdftoppm3", "tesseract"}, args: eng("tesseract", "-q")},
		{name: "engine-tesseract-input-with-spaces", stubs: []string{"pdftoppm3", "tesseract"}, setup: existing("work/in/my paper.pdf", "%PDF spaced\n"),
			args: A("--engine", "tesseract", "-f", "-o", "{work}/o.md", "in/my paper.pdf")},
	}
}
