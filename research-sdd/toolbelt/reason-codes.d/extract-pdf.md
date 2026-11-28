### extract-pdf

- No registry state: `extract-pdf.sh` (now `rsdd extract pdf`, engine `internal/extract/pdf`) emits none of the typed `degraded:` / `absent-input` /
  `empty-input` tokens; every failure is the untyped line `extract-pdf: <reason>` on stderr with exit 1 (the script has no other code), so the shim is
  listed in `GO_NO_TYPED` of `reason-codes.test.sh`. The input states stay distinguishable in the message and the front matter:
  - absent-input: `extract-pdf: no input PDF (use -h for help)`, `extract-pdf: file not found: <path>` (a missing file, a directory and a dangling link),
    exit 1, nothing written.
  - empty-input: a zero-byte PDF is found and read; `pdfinfo` answers nothing, so `pages_total:` is empty and the run takes the scanned route (or
    the forced engine). It is never reported as a count of zero pages.
  - no-match: a `pdfinfo` with no `Pages:` line gives an empty `pages_total:`; a text layer with no ASCII letter or digit is `text_layer : mojibake (garbled — re-render)`
    in the report and goes to Tier 2.
  - degraded: `extract-pdf: poppler (pdfinfo) not in PATH` (exit 1, untyped as in the script; no exit 3). A missing optional tool is not an error
    by itself: the chain moves to the next route, and the end of the chain is `extract-pdf: extraction failed (text_layer=<0|1> fonts=<n> chars=<n>;
    check that the venv or ocrmypdf/tesseract are available)`, which says what the probe saw. Continuation: install poppler, or the venv
    (`RESEARCH_SDD_VENV`) / `ocrmypdf` / `tesseract` + `pdftoppm`, and re-run with `-f`.
  - New (the script had none): `extract-pdf: <tool> timed out after <d> and was killed`, `extract-pdf: <tool> printed more than <n> bytes and was killed`
    and `extract-pdf: <tool> could not be stopped cleanly: <why>` on stderr; the tool counts as absent for the probe and as a failed route for an
    engine, so a hung probe reads as a scanned PDF only after this line says why. Continuation: raise `EXTRACT_PDF_PROBE_TIMEOUT` /
    `EXTRACT_PDF_ENGINE_TIMEOUT` (seconds) for a very large document.
