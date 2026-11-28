// Package pdf is `rsdd extract pdf`, the port of toolbelt/extract-pdf.sh: a PDF becomes page-anchored Markdown
// (`<!-- ===== p.N ===== -->` before every page) with its extraction method recorded in the front matter, so OCR
// text is flagged. Tier 1 reads a text layer (pymupdf4llm, else pdftotext); Tier 2 adds a text layer to a scanned
// PDF first (marker, docling, ocrmypdf) or OCRs the pages (pdftoppm + tesseract).
//
// Files by responsibility: args.go (the command line), tools.go (which external tools exist), probe.go (the
// text-layer probe and the mojibake guard), tier1.go and pymupdf.go (text-layer tiers), tier2.go and ocr.go
// (scan tiers), dispatch.go (which tier runs), report.go (what is printed), run.go (Execute), exec.go (bounded
// child processes), and the small shell-semantics helpers (shellnum.go, awknum.go, mkdirp.go, mktemp.go).
package pdf

import (
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// Commands is this package's contribution to the command table. The exit codes are the script's: 0 success or
// help, 1 every failure (it has no separate usage code), so no mapping or generic DEGRADED: line is needed.
var Commands = []cli.Command{{
	Name:    "pdf",
	Group:   "extract",
	Summary: "extract a PDF to page-anchored Markdown with the extraction method recorded (port of extract-pdf.sh)",
	Run:     Run,
}}

// Run is `rsdd extract pdf [options] <input.pdf>`.
func Run(args []string, s cli.Stdio) int { return Execute(args, ProductionDeps(s)) }
