import sys
src, out, method, sha, total, pf, pl = sys.argv[1:8]
try:
    import pymupdf4llm, fitz
except Exception as e:
    print(f"IMPORT_FAIL {e}", file=sys.stderr); sys.exit(3)
doc = fitz.open(src)
pages = None
if pf and pl:
    pages = list(range(int(pf)-1, int(pl)))          # 0-indexed
chunks = pymupdf4llm.to_markdown(doc, pages=pages, page_chunks=True)
# pymupdf4llm 1.28 leaves metadata['page']=None; derive the real page from the
# requested list (or sequential order when extracting all pages).
pagelist = pages if pages is not None else list(range(len(chunks)))
parts = []
for i, ch in enumerate(chunks):
    n = pagelist[i] + 1
    parts.append(f"\n\n<!-- ===== p.{n} ===== -->\n\n{ch['text'].rstrip()}")
body = "".join(parts).lstrip()
hdr = (f"---\nsource_pdf: {src}\nsha256: {sha}\npages_total: {total}\n"
       f"page_range: {pf+'-'+pl if pf and pl else 'all'}\nmethod: {method}\n"
       f"reliability: {'ocr-lossy' if 'ocr' in method or 'tesseract' in method or 'marker' in method or 'docling' in method else 'text-layer'}\n---\n\n")
open(out, "w").write(hdr + body + "\n")
print("OK")
