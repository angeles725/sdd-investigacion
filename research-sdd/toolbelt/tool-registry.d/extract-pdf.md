### extract-pdf

| Tool | Description |
|---|---|
| `rsdd extract pdf [-o FILE] [-p RANGE] [--lang L] [--premium] [--engine E] [-f\|--force] [-q\|--quiet] <input.pdf>` | Go port of `extract-pdf.sh` (epic #2270); the row `extract-pdf.sh` in the PDF table above still describes the two tiers and the page anchors. A PDF becomes Markdown with a `<!-- ===== p.N ===== -->` anchor before every page and a front matter (`source_pdf`, `sha256`, `pages_total`, `method`, `reliability`) that flags OCR text as lossy. Tier 1 (a text layer: fonts and more than 100 non-space characters in pages 1-5): `pymupdf4llm` through the venv's python, else `pdftotext -layout` split on its form feeds. Tier 2 (scanned, or a text layer with no ASCII letter or digit, which is treated as mojibake): `marker` then `docling` with `--premium`, then `ocrmypdf` + Tier 1, then `pdftoppm` + `tesseract` (all pages in parallel). `--engine` forces one route and skips the mojibake guard. Exit 0 on success, the cached notice or `-h`; exit 1 on every failure (the script has no other code). `extract-pdf.sh` is now a compatibility shim (`rsdd_exec extract pdf "$@"`); callers (`profile-target.sh`'s routing text, the doctrine) are unchanged. Engine package: `internal/extract/pdf`. |

Environment: `RESEARCH_SDD_VENV` (default `$HOME/.local/share/research-sdd-tools/venv`) holds `bin/python`, `bin/ocrmypdf`, `bin/marker_single` and
`bin/docling`; the venv's python has no PATH fallback, the others do. New: `EXTRACT_PDF_PROBE_TIMEOUT` (default 300 s: pdfinfo, pdffonts, the
text probe) and `EXTRACT_PDF_ENGINE_TIMEOUT` (default 14400 s: every extraction tool, each OCR page on its own), whole seconds, an invalid value
means the default. Every child leads its own process group, is stopped (TERM, then KILL) through `core/proc` by its recorded id, and may print at
most 512 MiB; a stopped tool is reported on stderr (`extract-pdf: <tool> timed out after <d> and was killed`) and counts as a failed tier.

Intended divergences from the retired script (the old side is pinned in `divergence_legacy_test.go`, the new one in `divergence_test.go` and
`bounds_test.go`, package `internal/extract/pdf`):

- **An option with no value names itself.** `-o`, `-p`, `--lang` or `--engine` as the last word is `extract-pdf: option -o needs a value`
  (exit 1); the script died with bash's `line 49: $2: unbound variable`.
- **An unset `HOME` is an empty one.** The script died on it, even for `-h`.
- **An unreadable input is reported as `extract-pdf: cannot read <path>: Permission denied`** and the run goes on with an empty sha256,
  as the script did with the shell's redirect error.
- **A `-o` value that starts with `-` is a path.** The script handed it to `dirname` and `mkdir` as an option and printed their errors.
- **The OCR language list is never run as shell text.** The script put it unquoted inside `sh -c`, so `--lang 'eng;cmd'` ran `cmd`. The port
  passes it as argv, split on blanks like the unquoted shell text (`--lang 'eng deu'` is two words, `--lang ''` none).
- **A TMPDIR with a space works.** The script word-split the OCR page list, so every fragment of the path became a page anchor.
- **A glob in `-p` is not expanded** (the script expanded `-p '*'` against the working directory).
- **The probe needs no temporary file.** An unusable TMPDIR no longer prints the `mktemp` errors and zeroes the sample.
- **`find -name '*.md'` order is name order, depth first** (the script took directory order, which is undefined).
- **The venv python gets the program as `-c PROGRAM ARGS` instead of `- ARGS` with the program on stdin** (every child's stdin is /dev/null).
  `sys.argv[1:]` is identical; the embedded program is the heredoc byte for byte (`TestTheEmbeddedProgramIsTheHeredocOfTheFrozenScript`).
- **Bounded children** (timeouts, output cap): see above; the script had none and could hang for ever.
- **`-p` with the OCR tier**: page numbers are counted like bash's `printf '%d'` and `$((n+1))` for integer literals (decimal, 0-octal, 0x hex)
  joined by `+`; a word ends the run silently with exit 1 and any other malformed number abandons the tier, as bash did, but the temporary
  directory is removed (the script leaked it). Operators other than `+` are not evaluated.
- **OCR page order is byte order** (the script used the locale's `sort`). The temporary names are `tmp.<digits>`, not `tmp.<10 letters>`.
- **Quotes in `mkdir` messages follow the locale** (`‘x’` in a UTF-8 locale, `'x'` in C) as GNU mkdir does; `rm` always uses `'x'`.

Kept byte-identical on purpose, though they are defects of the script (follow-ups, not part of the port): `-h` prints lines 2-40 of the old script,
which run past the comment block into its first lines of code; the `ocrmypdf` route records the deleted temporary PDF as `source_pdf`; the
`pdftotext` fallback always "succeeds" (a header and one anchor even when the tool is missing or failed); `[ -s ]` on the output counts a directory
as an extract; the missing `pdfinfo` is exit 1, not the typed degraded exit 3; the mojibake guard assumes a Latin-script corpus.
