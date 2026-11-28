#!/usr/bin/env bash
# extract-pdf.test.sh — harness for extract-pdf.sh (PDF → page-anchored Markdown).
#
# extract-pdf.sh is a compatibility shim over `rsdd extract pdf` (Go). The engine is pinned in
# research-sdd/rsdd/internal/extract/pdf: a differential against the frozen script (testdata/legacy, scenarios over every
# flag, usage error, input state, missing tool, tool failure, range form and filesystem failure), a golden replay of
# its answers for builds without bash, unit tests, bounded-child tests and package teeth (`make teeth`). This suite is
# the thin black-box layer on top: the shim forwards arguments, the exit code and both streams, the stub-tool failure
# paths still fail loudly, and a PDF whose text layer is mojibake is re-rendered (real PyMuPDF fixtures, when present).
#
# --prove-teeth mutates the SHIM (arguments, command and group name, exit code, the library guard). The old controls
# that edited the retired script body are typed SKIPs naming the Go test that replaces each:
#   tier2_marker `[ -s "$2" ]` guard (teeth A)  -> TestDifferential/engine-marker (success is kept) and /engine-marker-writes-an-empty-markdown-keeps-the-header
#   tier2_marker `[ -n "$md" ]` guard (teeth B) -> TestDifferential/engine-marker-writes-no-markdown, /engine-docling-writes-no-markdown
#   #2190 positional sha256sum read (teeth bs)  -> TestTheShaOfABackslashNameIsTheBareDigest, TestDifferential/input-name-with-a-backslash-keeps-the-bare-digest
#   IS_MOJIBAKE override (teeth)                -> TestDifferential/mojibake-goes-to-tier-2, /mojibake-guard-bypassed-by-an-engine
#
# Usage: extract-pdf.test.sh [--prove-teeth]
# Exit:  0 all held · 1 regression · 2 harness error (SUT or critical tool missing)
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
SUT="$HERE/../extract-pdf.sh"
[ -f "$SUT" ] || { echo "FATAL: SUT not found: $SUT" >&2; exit 2; }
SUT_IS_SHIM=0; grep -q "rsdd_exec" "$SUT" && SUT_IS_SHIM=1
MUT=""
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP" ${MUT:+"$MUT"}' EXIT
pass=0; fail=0
ok(){ printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no(){ printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }
skip(){ printf '  SKIP  %s\n' "$1"; }
# Loaded only by the --prove-teeth branches, so plain runs never depend on the helper.
load_mutant() {
  # shellcheck source=lib/mutant.sh
  . "$HERE/lib/mutant.sh"
  mutant_bootstrap mutant_sed mutant_tooth || exit 2
  tooth(){ if mutant_tooth "$@"; then pass=$((pass+1)); else fail=$((fail+1)); fi; }
}

echo "== extract-pdf.test.sh (SUT: $(basename "$SUT")) =="

# The minimal PDF is the one fetch-doc.test.sh uses: a valid Catalog→Pages→Page→Contents PDF (type1/Helvetica,
# "Hello" text, correct xref, ~535 B). Fixtures here need no PyMuPDF.
_min_pdf="$TMP/minimal.pdf"
base64 -d <<'ENDPDF' > "$_min_pdf"
JVBERi0xLjQKMSAwIG9iajw8L1R5cGUvQ2F0YWxvZy9QYWdlcyAyIDAgUj4+ZW5kb2JqCjIgMCBv
Ymo8PC9UeXBlL1BhZ2VzL0tpZHNbMyAwIFJdL0NvdW50IDE+PmVuZG9iagozIDAgb2JqPDwvVHlw
ZS9QYWdlL1BhcmVudCAyIDAgUi9NZWRpYUJveFswIDAgNjEyIDc5Ml0vUmVzb3VyY2VzPDwvRm9u
dDw8L0YxIDUgMCBSPj4+Pi9Db250ZW50cyA0IDAgUj4+ZW5kb2JqCjQgMCBvYmo8PC9MZW5ndGgg
Mzc+PgpzdHJlYW0KQlQgL0YxIDEyIFRmIDEwMCA3MDAgVGQgKEhlbGxvKSBUaiBFVAplbmRzdHJl
YW0KZW5kb2JqCjUgMCBvYmo8PC9UeXBlL0ZvbnQvU3VidHlwZS9UeXBlMS9CYXNlRm9udC9IZWx2
ZXRpY2E+PmVuZG9iagp4cmVmCjAgNgowMDAwMDAwMDAwIDY1NTM1IGYgCjAwMDAwMDAwMDkgMDAw
MDAgbiAKMDAwMDAwMDA1MiAwMDAwMCBuIAowMDAwMDAwMTAxIDAwMDAwIG4gCjAwMDAwMDAyMTEg
MDAwMDAgbiAKMDAwMDAwMDI5NSAwMDAwMCBuIAp0cmFpbGVyPDwvU2l6ZSA2L1Jvb3QgMSAwIFI+
PgpzdGFydHhyZWYKMzU2CiUlRU9GCg==
ENDPDF

# ── Stub tools on a private front of PATH: pdfinfo (the dependency check) and the converters ──────────────────────────
STUBS="$TMP/bin"; mkdir -p "$STUBS"
printf '#!/bin/sh\nprintf "Pages:          1\\n"\n' > "$STUBS/pdfinfo"
# pdftotext stub: the probe call and the layout call both print one short page
printf '#!/bin/sh\nprintf "Hello from the stub\\n\\f"\n' > "$STUBS/pdftotext"
# marker stub: exits 0 and writes a .md with content in --output_dir (the success path)
cat > "$STUBS/marker_ok" <<'STUBEOF'
#!/bin/sh
nextdir=0; tmpdir=""
for a; do
  if [ "$nextdir" = 1 ]; then tmpdir="$a"; nextdir=0
  elif [ "$a" = "--output_dir" ]; then nextdir=1; fi
done
[ -n "$tmpdir" ] && mkdir -p "$tmpdir" && printf '# Stub output\n\nContent.\n' > "$tmpdir/output.md"
exit 0
STUBEOF
printf '#!/bin/sh\n# stub: exits 0, produces no .md in --output_dir\nexit 0\n' > "$STUBS/marker_single"
cp "$STUBS/marker_single" "$STUBS/docling"
chmod +x "$STUBS"/*
# Tools of the host must not leak into the stub cases: no venv, and a PATH that finds the stubs first.
export RESEARCH_SDD_VENV="$TMP/no-venv"

# run SUT ARGS... -> sets _rc, _out, _err (stdout and stderr kept apart)
run(){ _rc=0; PATH="$STUBS:$PATH" bash "$SUT" "$@" >"$TMP/out" 2>"$TMP/err" || _rc=$?; _out="$(cat "$TMP/out")"; _err="$(cat "$TMP/err")"; }

# ── Stub-no-output failures: the converter exits 0 but writes no Markdown ─────────────────────────────────────────────
for _tool in marker docling; do
  run -f --engine "$_tool" -o "$TMP/out-$_tool-noop.md" "$_min_pdf"
  if [ "$_rc" -eq 1 ] && [ ! -s "$TMP/out-$_tool-noop.md" ] && [[ "$_err" == "extract-pdf: extraction failed ("* ]]; then
    ok "tier2_$_tool [ -s guard ]: stub-no-output → exit 1 with the extraction-failed message, no output file"
  else
    no "tier2_$_tool [ -s guard ]: expected exit 1 + 'extraction failed'; got rc=$_rc err='$_err' file=$([ -s "$TMP/out-$_tool-noop.md" ] && echo non-empty || echo empty/absent)"
  fi
done

# ── A converter that does write Markdown: the shim passes success, the method and the output path through ───────────
cp "$STUBS/marker_ok" "$STUBS/marker_single"
run -f --engine marker -o "$TMP/out-marker-ok.md" "$_min_pdf"
if [ "$_rc" -eq 0 ] && grep -q '^  method     : marker  \[ocr-lossy' <<<"$_out" && grep -q "^  output     : $TMP/out-marker-ok.md\$" <<<"$_out" \
   && grep -q '^# Stub output$' "$TMP/out-marker-ok.md" && grep -q '^method: marker$' "$TMP/out-marker-ok.md"; then
  ok "engine marker: success output, method line and front matter reach the caller through the shim"
else
  no "engine marker success: rc=$_rc out='$_out'"
fi
run -f -q --engine marker -o "$TMP/out-marker-q.md" "$_min_pdf"
if [ "$_rc" -eq 0 ] && [ "$_out" = "$TMP/out-marker-q.md" ]; then ok "-q: only the output path is printed"; else no "-q: rc=$_rc out='$_out'"; fi
run --engine marker -o "$TMP/out-marker-q.md" "$_min_pdf"
if [ "$_rc" -eq 0 ] && [ "$_out" = "extract-pdf: cached (use -f to redo) -> $TMP/out-marker-q.md" ]; then ok "an existing output is skipped (idempotent) unless -f"; else no "cached: rc=$_rc out='$_out'"; fi

# ── Arguments, streams and exit codes pass through the shim unchanged ─────────────────────────────────────────────────
run -h
if [ "$_rc" -eq 0 ] && [ "$(sed -n 2p <<<"$_out")" = "# extract-pdf.sh — Research-SDD PDF → page-anchored Markdown extractor." ]; then ok "-h prints the script header"; else no "-h: rc=$_rc first='$(head -2 <<<"$_out")'"; fi
run --bogus "$_min_pdf"
if [ "$_rc" -eq 1 ] && [ -z "$_out" ] && [ "$_err" = "extract-pdf: unknown option: --bogus" ]; then ok "usage error: exit 1, stderr only"; else no "usage: rc=$_rc out='$_out' err='$_err'"; fi
run "$TMP/does-not-exist.pdf"
if [ "$_rc" -eq 1 ] && [ "$_err" = "extract-pdf: file not found: $TMP/does-not-exist.pdf" ]; then ok "absent input: exit 1 and the path in the message"; else no "absent: rc=$_rc err='$_err'"; fi
_rc=0; RSDD_BIN="$TMP/no-such-rsdd" bash "$SUT" "$_min_pdf" >"$TMP/out" 2>"$TMP/err" || _rc=$?
if [ "$SUT_IS_SHIM" = 1 ]; then
  if [ "$_rc" -eq 2 ] && grep -q 'degraded: rsdd-unavailable' "$TMP/err" && [ ! -s "$TMP/out" ]; then ok "no rsdd binary: typed degraded, exit 2, nothing on stdout"; else no "no binary: rc=$_rc err='$(cat "$TMP/err")'"; fi
fi

# ── #2190: SHA in the front matter must be the bare digest for a backslash name ───────────────────────────────────────
_bs_pdf="$TMP/we\\ird.pdf"; cp "$_min_pdf" "$_bs_pdf"
_want_sha="$(sha256sum < "$_min_pdf" | cut -d' ' -f1)"
run -f --engine pdftotext -o "$TMP/out-bs.md" "$_bs_pdf"
_got_sha="$(sed -n 's/^sha256: //p' "$TMP/out-bs.md" 2>/dev/null | head -1)"
if [ "$_got_sha" = "$_want_sha" ] && [ -n "$_want_sha" ]; then
  ok "#2190 extract-pdf: backslash in the PDF name still records the bare sha256"
else
  no "#2190 extract-pdf: backslash name sha256 want=[$_want_sha] got=[$_got_sha]"
fi

# ── fitz-dependent tests (mojibake detection) ─────────────────────────────────────────────────────────────────────────
# Run only when python3+fitz+poppler are all present; typed SKIP lines otherwise. The real venv and the real tools are
# used here (the stubs and the empty venv above are for the cases that must not depend on the host).
_have_fitz=false; _have_poppler=true
command -v python3 >/dev/null 2>&1 && python3 -c "import fitz" 2>/dev/null && _have_fitz=true
for _t in pdfinfo pdftotext pdffonts; do
  command -v "$_t" >/dev/null 2>&1 || { _have_poppler=false; break; }
done
if ! $_have_fitz || ! $_have_poppler; then
  if ! $_have_poppler; then skip "mojibake tests: pdffonts/pdftotext/pdfinfo not in PATH"; else skip "mojibake tests: python3+fitz not found"; fi
else
  unset RESEARCH_SDD_VENV
  GOOD_PDF="$TMP/good.pdf"
  python3 - "$GOOD_PDF" <<'PY'
import sys, fitz
doc = fitz.open()
page = doc.new_page(width=612, height=792)
rect = fitz.Rect(50, 50, 560, 750)
text = ("This is a properly encoded research document with readable text content. " * 8)
page.insert_textbox(rect, text, fontsize=10)
doc.save(sys.argv[1])
PY
  [ -f "$GOOD_PDF" ] || { echo "FATAL: could not create good-text fixture" >&2; exit 2; }
  MOJI_PDF="$TMP/mojibake.pdf"
  python3 - "$MOJI_PDF" <<'PY'
import sys, fitz
doc = fitz.open()
page = doc.new_page(width=612, height=792)
rect = fitz.Rect(50, 50, 560, 750)
garbage = "".join(chr(c) for c in range(0xA0, 0xFF)) * 6  # 570 chars, 0 ASCII letters
page.insert_textbox(rect, garbage, fontsize=10)
doc.save(sys.argv[1])
PY
  [ -f "$MOJI_PDF" ] || { echo "FATAL: could not create mojibake fixture" >&2; exit 2; }
  _g_fonts=$(pdffonts "$GOOD_PDF" 2>/dev/null | tail -n +3 | wc -l | tr -d ' ')
  _g_chars=$(pdftotext -f 1 -l 5 "$GOOD_PDF" - 2>/dev/null | tr -d '[:space:]' | wc -c | tr -d ' ')
  _g_ascii=$(pdftotext -f 1 -l 5 "$GOOD_PDF" - 2>/dev/null | tr -cd 'A-Za-z0-9' | wc -c | tr -d ' ')
  _m_fonts=$(pdffonts "$MOJI_PDF" 2>/dev/null | tail -n +3 | wc -l | tr -d ' ')
  _m_chars=$(pdftotext -f 1 -l 5 "$MOJI_PDF" - 2>/dev/null | tr -d '[:space:]' | wc -c | tr -d ' ')
  _m_ascii=$(pdftotext -f 1 -l 5 "$MOJI_PDF" - 2>/dev/null | tr -cd 'A-Za-z0-9' | wc -c | tr -d ' ')
  if [ "${_g_fonts:-0}" -gt 0 ] && [ "${_g_chars:-0}" -gt 100 ] && [ "${_g_ascii:-0}" -gt 50 ]; then
    ok "fixture-sanity: good PDF — fonts=${_g_fonts} chars=${_g_chars} ascii=${_g_ascii} (readable)"
  else no "fixture-sanity: good PDF fails probe expectations (fonts=${_g_fonts} chars=${_g_chars} ascii=${_g_ascii})"; fi
  if [ "${_m_fonts:-0}" -gt 0 ] && [ "${_m_chars:-0}" -gt 100 ] && [ "${_m_ascii:-0}" -eq 0 ]; then
    ok "fixture-sanity: mojibake PDF — fonts=${_m_fonts} chars=${_m_chars} ascii=${_m_ascii} (garbage)"
  else no "fixture-sanity: mojibake PDF fails probe expectations (fonts=${_m_fonts} chars=${_m_chars} ascii=${_m_ascii})"; fi

  OUT_GOOD="$TMP/out-good.md"
  if bash "$SUT" -f -o "$OUT_GOOD" "$GOOD_PDF" >/dev/null 2>&1 && [ -f "$OUT_GOOD" ]; then
    _method=$(awk '/^method:/{print $2; exit}' "$OUT_GOOD")
    case "$_method" in
      pymupdf|pdftotext) ok "good-text: routes to Tier 1 (method=$_method) — no change to valid text handling";;
      *) no "good-text: expected Tier-1 method (pymupdf|pdftotext), got '$_method'";;
    esac
  else no "good-text: extract-pdf.sh failed or produced no output on valid-text fixture"; fi

  # A mojibake text layer must NOT be returned as "text-layer" output: it is routed to Tier 2 (re-render / OCR).
  OUT_MOJI="$TMP/out-moji.md"; _moji_rc=0
  bash "$SUT" -f -o "$OUT_MOJI" "$MOJI_PDF" >/dev/null 2>&1 || _moji_rc=$?
  if [ "$_moji_rc" -eq 0 ] && [ -f "$OUT_MOJI" ]; then
    _method=$(awk '/^method:/{print $2; exit}' "$OUT_MOJI")
    case "$_method" in
      pdftotext|pymupdf) no "mojibake: routed to Tier 1 (method=$_method) — garbage chars returned as 'text-layer' output (BUG)";;
      *) ok "mojibake: did NOT route to Tier 1 (method=$_method) — garbage text not returned verbatim";;
    esac
  elif [ "$_moji_rc" -ne 0 ]; then
    if command -v pdftoppm >/dev/null 2>&1 && command -v tesseract >/dev/null 2>&1; then
      no "mojibake: extract-pdf.sh failed (rc=$_moji_rc) despite pdftoppm+tesseract being available"
    else
      ok "mojibake: extract-pdf.sh failed (rc=$_moji_rc) — correctly refused to return garbage; Tier-2 tools absent"
    fi
  else no "mojibake: extract-pdf.sh exited 0 but produced no output file"; fi
fi

# ── Teeth for the shim itself ─────────────────────────────────────────────────────────────────────────────────────────
if [ "${1:-}" = "--prove-teeth" ]; then
  if [ "$SUT_IS_SHIM" != 1 ]; then
    no "teeth: extract-pdf.sh is not an rsdd shim: the body mutants of the retired script were removed with the port"
  else
    echo "-- teeth: mutation controls for extract-pdf.sh (shim) --"
    skip "teeth A (tier2_marker size guard): Go TestDifferential/engine-marker and /engine-marker-writes-an-empty-markdown-keeps-the-header, package teeth"
    skip "teeth B (tier2_marker md guard): Go TestDifferential/engine-marker-writes-no-markdown and /engine-docling-writes-no-markdown, package teeth"
    skip "teeth #2190 (positional sha256sum read): Go TestTheShaOfABackslashNameIsTheBareDigest and TestDifferential/input-name-with-a-backslash-keeps-the-bare-digest"
    skip "teeth mojibake (IS_MOJIBAKE override): Go TestDifferential/mojibake-goes-to-tier-2 and /mojibake-guard-bypassed-by-an-engine, package teeth"
    load_mutant
    MUT="$(mktemp -d)"
    # The mutant copies sit in a kit layout of their own, so they need the binary by path: the one run-all builds
    # (RSDD_BIN), else the kit's own, else one built here.
    if [ -z "${RSDD_BIN:-}" ]; then
      if [ -x "$HERE/../../bin/rsdd" ]; then RSDD_BIN="$HERE/../../bin/rsdd"
      elif command -v go >/dev/null 2>&1 && (cd "$HERE/../../rsdd" && go build -o "$TMP/rsdd" ./cmd/rsdd) >/dev/null 2>&1; then RSDD_BIN="$TMP/rsdd"; fi
    fi
    if [ -z "${RSDD_BIN:-}" ]; then
      no "teeth: no rsdd binary to run the shim mutants with (set RSDD_BIN, build research-sdd/bin/rsdd or install go)"
    else
      export RSDD_BIN
      # mkshim NAME [SEDEXPR] -> a (mutant) shim with the lib beside it, in a kit layout: $MUT/NAME/toolbelt
      mkshim() {
        local d="$MUT/$1/toolbelt"
        mkdir -p "$d/lib" && cp "$HERE/../lib/rsdd-exec.sh" "$d/lib/"   # stage-libs-ok: the shim sources only lib/rsdd-exec.sh
        if [ -z "${2:-}" ]; then cp "$SUT" "$d/extract-pdf.sh"; return 0; fi
        mutant_sed "$SUT" "$d/extract-pdf.sh" "$2" >/dev/null 2>&1 || { no "teeth $1: could not build the mutant (refused by lib/mutant.sh)"; return 1; }
      }
      export PATH="$STUBS:$PATH"
      SHIM_LINE='^rsdd_exec extract pdf "\$@"'
      GOODSHIM="$MUT/good/toolbelt/extract-pdf.sh"
      mkshim good "" || exit 2
      if mkshim A 's#'"$SHIM_LINE"'#rsdd_exec extract pdf#'; then
        tooth "teeth(shim-args): arguments no longer forwarded → no input PDF, not an extract" 0 1 "$MUT/A/toolbelt/extract-pdf.sh" \
          --orig "$GOODSHIM" --good-has 'extract-pdf: OK' -- bash @SUT@ -f --engine marker -o "$TMP/teeth-A.md" "$_min_pdf"
      fi
      if mkshim B 's#^rsdd_exec extract pdf #rsdd_exec extract pdfs #'; then
        tooth "teeth(shim-command): wrong subcommand name → an unknown command, not an extract" 0 2 "$MUT/B/toolbelt/extract-pdf.sh" \
          --orig "$GOODSHIM" --good-has 'extract-pdf: OK' -- bash @SUT@ -f --engine marker -o "$TMP/teeth-B.md" "$_min_pdf"
      fi
      if mkshim F 's#^rsdd_exec extract #rsdd_exec extracts #'; then
        tooth "teeth(shim-group): wrong group name → an unknown group, not an extract" 0 2 "$MUT/F/toolbelt/extract-pdf.sh" \
          --orig "$GOODSHIM" --good-has 'extract-pdf: OK' -- bash @SUT@ -f --engine marker -o "$TMP/teeth-F.md" "$_min_pdf"
      fi
      if mkshim D 's#'"$SHIM_LINE"'#( rsdd_exec extract pdf "$@" ); exit 0#'; then
        tooth "teeth(shim-exit): exit code laundered to 0 → a failed extraction no longer fails the caller" 1 0 "$MUT/D/toolbelt/extract-pdf.sh" \
          --orig "$GOODSHIM" --good-has 'extraction failed' -- bash @SUT@ -f --engine docling -o "$TMP/teeth-D.md" "$_min_pdf"
      fi
      mkdir -p "$MUT/Cgood" "$MUT/C"
      cp "$SUT" "$MUT/Cgood/extract-pdf.sh"
      if mutant_sed "$SUT" "$MUT/C/extract-pdf.sh" 's#exit 2; }   \# SENTINEL-RSDD-EXEC-GUARD#exit 0; }   \# SENTINEL-RSDD-EXEC-GUARD#' >/dev/null 2>&1; then
        tooth "teeth(shim-guard): missing-library guard exits 0 → a missing rsdd reads as a successful extract" 2 0 "$MUT/C/extract-pdf.sh" \
          --orig "$MUT/Cgood/extract-pdf.sh" --good-has 'rsdd-exec.sh missing' -- bash @SUT@ -f --engine marker -o "$TMP/teeth-C.md" "$_min_pdf"
      else no "teeth(shim-guard): could not build the mutant (refused by lib/mutant.sh)"; fi
    fi
  fi
fi

# Whole-suite skip: when NO case ran, emit a "SKIP:" line so run-all.sh classifies this as a SKIPPED suite, not a
# "zero test cases" failure (it keys skip off '^SKIP:').
if [ $((pass + fail)) -eq 0 ]; then
  echo "SKIP: extract-pdf.test.sh — no cases executed"
  exit 0
fi

echo "== $pass passed · $fail failed =="
[ "$fail" -eq 0 ] || exit 1
