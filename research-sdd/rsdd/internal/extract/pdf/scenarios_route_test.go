package pdf

import "os"

// routeScenarios are the automatic tier selection: a text layer goes to Tier 1 (pymupdf, then the pdftotext
// fallback), a scanned PDF to Tier 2 (premium marker/docling, then ocrmypdf, then pdftoppm + tesseract).
func routeScenarios() []scenario {
	scan := "empty" // a probe with no text: the scanned route
	return []scenario{
		// Tier 1
		{name: "text-layer-pymupdf", stubs: []string{"python"}, args: auto()},
		{name: "text-layer-pymupdf-quiet", stubs: []string{"python"}, args: auto("-q")},
		{name: "text-layer-pymupdf-with-a-range", stubs: []string{"python"}, args: auto("-p", "2-3")},
		{name: "text-layer-no-venv-python-falls-back-to-pdftotext", args: auto()},
		{name: "text-layer-python-import-failure-falls-back-to-pdftotext", stubs: []string{"python-fail3"}, args: auto()},
		{name: "text-layer-python-partial-output-is-replaced-by-pdftotext", stubs: []string{"python-partial"}, args: auto()},
		{name: "text-layer-python-writes-nothing-falls-back", stubs: []string{"python-nofile"}, args: auto()},
		{name: "text-layer-python-writes-an-empty-file-falls-back", stubs: []string{"python-empty"}, args: auto()},
		{name: "text-layer-pdftotext-failing-still-writes-the-header", stubs: []string{"python-fail3"}, layout: "fail", args: auto()},
		{name: "text-layer-venv-from-the-environment", venv: "altvenv", stubs: []string{"python"}, args: auto()},
		{name: "text-layer-venv-python-not-executable-is-ignored", venv: "altvenv", stubs: []string{"python"}, setup: func(w *world) {
			if err := os.Chmod(w.root+"/altvenv/bin/python", 0o644); err != nil {
				w.t.Fatal(err)
			}
		}, args: auto()},
		{name: "text-layer-premium-flag-changes-nothing", stubs: []string{"python", "marker"}, args: auto("--premium")},
		// Tier 2 default: ocrmypdf, then tesseract
		{name: "scanned-nothing-installed-fails", probe: scan, args: auto()},
		{name: "scanned-ocrmypdf-then-pymupdf", probe: scan, stubs: []string{"ocrmypdf", "python"}, args: auto()},
		{name: "scanned-ocrmypdf-then-pymupdf-quiet", probe: scan, stubs: []string{"ocrmypdf", "python"}, args: auto("-q")},
		{name: "scanned-ocrmypdf-without-the-venv-python-falls-to-tesseract", probe: scan, stubs: []string{"ocrmypdf", "pdftoppm3", "tesseract"}, args: auto()},
		{name: "scanned-ocrmypdf-without-the-venv-python-and-no-tesseract-fails", probe: scan, stubs: []string{"ocrmypdf"}, args: auto()},
		{name: "scanned-ocrmypdf-fails-falls-to-tesseract", probe: scan, stubs: []string{"ocrmypdf-fail", "python", "pdftoppm3", "tesseract"}, args: auto()},
		{name: "scanned-ocrmypdf-then-python-failure-falls-to-tesseract", probe: scan, stubs: []string{"ocrmypdf", "python-fail3", "pdftoppm3", "tesseract"}, args: auto()},
		{name: "scanned-venv-ocrmypdf-is-preferred-over-the-path-one", probe: scan, stubs: []string{"ocrmypdf", "ocrmypdf-venv", "python"}, args: auto()},
		{name: "scanned-lang-reaches-ocrmypdf", probe: scan, stubs: []string{"ocrmypdf", "python"}, args: auto("--lang", "deu+eng")},
		{name: "scanned-tesseract-only", probe: scan, stubs: []string{"pdftoppm3", "tesseract"}, args: auto()},
		{name: "scanned-tesseract-needs-both-tools-pdftoppm-missing", probe: scan, stubs: []string{"tesseract"}, args: auto()},
		{name: "scanned-tesseract-needs-both-tools-tesseract-missing", probe: scan, stubs: []string{"pdftoppm3"}, args: auto()},
		// Tier 2 premium
		{name: "premium-marker-first", probe: scan, stubs: []string{"marker", "docling", "ocrmypdf", "python"}, args: auto("--premium")},
		{name: "premium-marker-from-the-venv", probe: scan, stubs: []string{"marker", "marker-venv"}, args: auto("--premium")},
		{name: "premium-marker-fails-docling-follows", probe: scan, stubs: []string{"marker-fail", "docling"}, args: auto("--premium")},
		{name: "premium-marker-writes-no-markdown-docling-follows", probe: scan, stubs: []string{"marker-nomd", "docling"}, args: auto("--premium")},
		{name: "premium-marker-absent-docling-runs", probe: scan, stubs: []string{"docling"}, args: auto("--premium")},
		{name: "premium-both-fail-ocrmypdf-follows", probe: scan, stubs: []string{"marker-fail", "docling-fail", "ocrmypdf", "python"}, args: auto("--premium")},
		{name: "premium-all-fail-tesseract-follows", probe: scan, stubs: []string{"marker-fail", "docling-fail", "pdftoppm3", "tesseract"}, args: auto("--premium")},
		{name: "premium-nothing-works", probe: scan, stubs: []string{"marker-fail", "docling-fail"}, args: auto("--premium")},
		{name: "no-premium-flag-ignores-marker", probe: scan, stubs: []string{"marker", "docling"}, args: auto()},
		// mojibake guard: a text layer with no ASCII letter or digit is treated as scanned
		{name: "mojibake-goes-to-tier-2", probe: "moji", stubs: []string{"python", "ocrmypdf"}, args: auto()},
		{name: "mojibake-reports-the-garbled-layer", probe: "moji", stubs: []string{"ocrmypdf", "python"}, args: auto()},
		{name: "mojibake-nothing-to-rerender-with-fails", probe: "moji", stubs: []string{"python"}, args: auto()},
		{name: "mojibake-punctuation-only-counts", probe: "punct", stubs: []string{"pdftoppm3", "tesseract"}, args: auto()},
		{name: "one-ascii-letter-saves-the-text-layer", probe: "latin1a", stubs: []string{"python"}, args: auto()},
		{name: "mojibake-guard-bypassed-by-an-engine", probe: "moji", args: eng("pdftotext")},
		{name: "mojibake-guard-bypassed-by-an-engine-quiet", probe: "moji", args: eng("pdftotext", "-q")},
	}
}
