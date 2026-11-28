package pdf

import "strings"

// The external tools of the command are ALWAYS stubs on a private PATH in tests: scripts that log their argv to
// $STUB_LOG ("name [arg] [arg]", one write per call so parallel OCR pages never interleave) and then do what the
// real tool would, in the smallest way that exercises the command. The same bytes serve the frozen legacy script
// and the Go command, each in a world of its own.

// stubDef is one installed executable: its path under the world root and its script.
type stubDef struct{ path, script string }

// logHead is the shared preamble: one line, one write.
const logHead = `l=$SN; for a in "$@"; do l="$l [$a]"; done; printf '%s\n' "$l" >> "$STUB_LOG"` + "\n"

func sh(name, body string) string { return "#!/bin/sh\nSN=" + name + "\n" + logHead + body + "\n" }

// Probe presets: what `pdftotext -f 1 -l 5 IN -` prints. The counts are the thresholds of the command: more than
// 100 non-space characters is a text layer, zero ASCII letters or digits in it is mojibake.
var probes = map[string]string{
	"good":    `printf 'The quick brown fox jumps over the lazy dog. The quick brown fox jumps over the lazy dog. The quick brown fox jumps over the lazy dog.\n'`,
	"n100":    `printf '%0100d\n' 0`,
	"n101":    `printf '%0101d\n' 0`,
	"moji":    `printf '%s\n' '` + strings.Repeat("é", 120) + `'`,
	"punct":   `printf '%0101d\n' 0 | tr 0 .`,
	"spaces":  `printf '   \n\t \n \n'`,
	"empty":   `:`,
	"ws101":   `printf 'a\r\n\v\f\n'; printf '%0100d\n' 0`,
	"digits":  `printf '%0150d\n' 7`,
	"latin1a": `printf '%s\n' '` + strings.Repeat("é", 100) + `a'`,
}

// Layout presets: what `pdftotext -layout ... IN -` prints (form feeds end the pages).
var layouts = map[string]string{
	"pages3":  `printf 'alpha\nbeta\n\fgamma\n\f'`,
	"one":     `printf 'only one page\n'`,
	"noeol":   `printf 'tail without newline'`,
	"empty":   `:`,
	"ffonly":  `printf '\f'`,
	"ffmid":   `printf 'a\n\fb\n\fc'`,
	"blank":   `printf '\n\n\n\f\n'`,
	"unicode": `printf 'déjà vu \\ x\n\f'`,
	"fail":    `printf 'partial\n'; exit 3`,
}

// pdftotextStub answers the probe call and the layout call differently, as the real tool's two uses differ.
func pdftotextStub(probe, layout string) stubDef {
	return stubDef{"bin/pdftotext", sh("pdftotext", "case \"$1\" in -layout) "+layouts[layout]+" ;; *) "+probes[probe]+" ;; esac")}
}

// stubs is the catalogue; a scenario names the ones it installs (a later name on the same path wins).
var stubs = map[string]stubDef{
	"pdfinfo":         {"bin/pdfinfo", sh("pdfinfo", `printf 'Title:          t\nPages:          3\nPage size:      612 x 792 pts\n'`)},
	"pdfinfo-12":      {"bin/pdfinfo", sh("pdfinfo", `printf 'Pages:          12\n'`)},
	"pdfinfo-first":   {"bin/pdfinfo", sh("pdfinfo", `printf 'Pages:   5\nTitle: t\nAuthor: a\n'`)},
	"pdfinfo-last":    {"bin/pdfinfo", sh("pdfinfo", `printf 'Title: t\nAuthor: a\nPages:   5\n'`)},
	"pdfinfo-multi":   {"bin/pdfinfo", sh("pdfinfo", `printf 'Pages: 3\nPages: 4\n'`)},
	"pdfinfo-novalue": {"bin/pdfinfo", sh("pdfinfo", `printf 'Pages:\n'`)},
	"pdfinfo-glued":   {"bin/pdfinfo", sh("pdfinfo", `printf 'Pages:12\nPages: 7 extra\n'`)},
	"pdfinfo-nomatch": {"bin/pdfinfo", sh("pdfinfo", `printf 'Title: t\n pages: 3\nNumPages: 3\n'`)},
	"pdfinfo-empty":   {"bin/pdfinfo", sh("pdfinfo", `exit 1`)},
	"pdfinfo-hang":    {"bin/pdfinfo", sh("pdfinfo", hang)},
	"marker-hang":     {"bin/marker_single", sh("marker_single", hang)},
	"python-hang":     {"venv/bin/python", pythonStub(hang)},
	"tesseract-hang2": {"bin/tesseract", sh("tesseract", `case "$1" in *-2.pgm) `+hang+`;; esac; printf 'TEXT of %s\n' "$(basename "$1")" > "$2.txt"`)},
	"tesseract-slow":  {"bin/tesseract", sh("tesseract", `d="$STUB_LOCK"; if mkdir "$d" 2>/dev/null; then sleep 0.15; printf 'TEXT of %s\n' "$(basename "$1")" > "$2.txt"; rmdir "$d"; else printf 'OVERLAP\n' >> "$STUB_LOG"; fi`)},
	"pdffonts":        {"bin/pdffonts", sh("pdffonts", `printf 'name type encoding emb sub uni object ID\n---------------------------------\nABCDEF+Helvetica TrueType WinAnsi yes yes yes 5 0\nABCDEF+Times Type1 WinAnsi yes yes yes 6 0\n'`)},
	"pdffonts-one":    {"bin/pdffonts", sh("pdffonts", `printf 'name type\n------\nF1 TrueType\n'`)},
	"pdffonts-header": {"bin/pdffonts", sh("pdffonts", `printf 'name type\n------\n'`)},
	"pdffonts-short":  {"bin/pdffonts", sh("pdffonts", `printf 'name type\n'`)},
	"pdffonts-noeol":  {"bin/pdffonts", sh("pdffonts", `printf 'name type\n------\nF1 TrueType'`)},
	"pdffonts-none":   {"bin/pdffonts", sh("pdffonts", `exit 1`)},
	"python":          {"venv/bin/python", pythonStub("printf 'PYMUPDF method=%s sha=%s total=%s pf=%s pl=%s\\n' \"$3\" \"$4\" \"$5\" \"$6\" \"$7\" > \"$2\"")},
	"python-fail3":    {"venv/bin/python", pythonStub("exit 3")},
	"python-partial":  {"venv/bin/python", pythonStub("printf 'PARTIAL\\n' > \"$2\"; exit 1")},
	"python-nofile":   {"venv/bin/python", pythonStub(":")},
	"python-empty":    {"venv/bin/python", pythonStub(": > \"$2\"")},
	"ocrmypdf":        {"bin/ocrmypdf", sh("ocrmypdf", `for last; do :; done; printf 'OCRED' > "$last"`)},
	"ocrmypdf-venv":   {"venv/bin/ocrmypdf", sh("ocrmypdf-venv", `for last; do :; done; printf 'OCRED-VENV' > "$last"`)},
	"ocrmypdf-fail":   {"bin/ocrmypdf", sh("ocrmypdf", `exit 1`)},
	"marker":          {"bin/marker_single", sh("marker_single", `mkdir -p "$3/doc"; printf '# Marker\nbody\n' > "$3/doc/doc.md"`)},
	"marker-venv":     {"venv/bin/marker_single", sh("marker_single-venv", `mkdir -p "$3/doc"; printf '# Marker venv\n' > "$3/doc/doc.md"`)},
	"marker-nomd":     {"bin/marker_single", sh("marker_single", `mkdir -p "$3/doc"; printf '{}' > "$3/doc/meta.json"`)},
	"marker-emptymd":  {"bin/marker_single", sh("marker_single", `mkdir -p "$3/doc"; : > "$3/doc/doc.md"`)},
	"marker-fail":     {"bin/marker_single", sh("marker_single", `mkdir -p "$3/doc"; printf 'x' > "$3/doc/doc.md"; exit 1`)},
	"marker-two":      {"bin/marker_single", sh("marker_single", `mkdir -p "$3/b" "$3/a"; printf 'from b\n' > "$3/b/doc.md"; printf 'from a\n' > "$3/a/z.md"; printf 'top\n' > "$3/top.md"`)},
	"marker-spaces":   {"bin/marker_single", sh("marker_single", `mkdir -p "$3/my doc"; printf 'spaced md\n' > "$3/my doc/my doc.md"`)},
	"docling":         {"bin/docling", sh("docling", `mkdir -p "$5"; printf '# Docling\nbody\n' > "$5/doc.md"`)},
	"docling-nomd":    {"bin/docling", sh("docling", `mkdir -p "$5"`)},
	"docling-fail":    {"bin/docling", sh("docling", `exit 2`)},
	"pdftoppm1":       {"bin/pdftoppm", sh("pdftoppm", `for last; do :; done; printf 'P5 1' > "$last-1.pgm"`)},
	"pdftoppm3":       {"bin/pdftoppm", sh("pdftoppm", `for last; do :; done; for i in 1 2 3; do printf "P5 $i" > "$last-$i.pgm"; done`)},
	"pdftoppm12":      {"bin/pdftoppm", sh("pdftoppm", `for last; do :; done; for i in 01 02 03 04 05 06 07 08 09 10 11 12; do printf "P5 $i" > "$last-$i.pgm"; done`)},
	"pdftoppm-fail":   {"bin/pdftoppm", sh("pdftoppm", `for last; do :; done; printf 'P5' > "$last-1.pgm"; exit 1`)},
	"pdftoppm-none":   {"bin/pdftoppm", sh("pdftoppm", `:`)},
	"tesseract":       {"bin/tesseract", sh("tesseract", `printf 'TEXT of %s\n' "$(basename "$1")" > "$2.txt"`)},
	"tesseract-nonl":  {"bin/tesseract", sh("tesseract", `printf 'TEXT of %s' "$(basename "$1")" > "$2.txt"`)},
	"tesseract-fail2": {"bin/tesseract", sh("tesseract", `case "$1" in *-2.pgm) exit 1;; esac; printf 'TEXT of %s\n' "$(basename "$1")" > "$2.txt"`)},
	"tesseract-none":  {"bin/tesseract", sh("tesseract", `:`)},
}

// hang announces itself, then blocks until signalled: the sleeping child's pid is recorded so a test can prove the
// whole process group was stopped, not only the stub.
const hang = `: > "$STUB_HANG_MARKER"; sleep 20 & echo $! > "$STUB_HANG_PIDFILE"; wait`

// pythonStub is the venv interpreter. The legacy script feeds the program on stdin (`python - ARGS`), the Go
// command passes it as `-c PROGRAM ARGS`; the stub drops either form so both log the same seven arguments.
func pythonStub(body string) string {
	return "#!/bin/sh\nSN=python\ncase \"$1\" in -c) shift 2;; -) shift;; esac\ncat > /dev/null\n" + logHead + body + "\n"
}

// baseStubs are installed in every scenario unless it asks otherwise.
var baseStubs = []string{"pdfinfo", "pdffonts"}
