package pdf

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// pages lists dir/pg-*<ext> in byte order (the order `ls` gives in the C locale; the names pdftoppm writes are
// zero-padded to one width, so it is page order).
func pages(dir, ext string) []string {
	names, _ := filepath.Glob(escapeGlob(dir) + "/pg-*" + ext)
	sort.Strings(names)
	return names
}

func escapeGlob(s string) string {
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`).Replace(s)
}

// tier2Tesseract is the bare scan route: pdftoppm renders the range to gray 300 dpi pages, tesseract reads every
// page (all pages at once, up to Procs), and the texts are appended in page order under one anchor each. The first
// page number is the range's first (1 when none), counted with bash arithmetic. 3 without pdftoppm or tesseract.
func (j *job) tier2Tesseract(src, out string) int {
	if !j.have("pdftoppm") || !j.have("tesseract") {
		return 3
	}
	tmp := j.mktempDir()
	if tmp == "" {
		return 1
	}
	defer removeAll(tmp)
	first, last := orStr(j.pf, "1"), orStr(j.pl, j.pages)
	if !j.engineRun("pdftoppm", "-r", "300", "-gray", "-f", first, "-l", last, src, tmp+"/pg").succeeded() {
		return 1
	}
	j.readPages(tmp)
	j.writeAll(out, j.frontMatter(src, "tesseract", ocrLossy))
	f, ok := j.appendTo(out)
	n, aborted := first, false
	for _, txt := range pages(tmp, ".txt") {
		body, _ := os.ReadFile(txt)
		if ok {
			_, _ = f.WriteString("\n<!-- ===== p." + itoa(printfD(n)) + " ===== -->\n\n" + string(body))
		}
		next, how := addOne(n)
		if how != arithOK { // bash abandoned the dispatch here, after this page (or, for a word, the whole script)
			j.fatal, aborted = how == arithUnbound, true
			break
		}
		n = itoa(next)
	}
	if ok {
		_ = f.Close()
	}
	if aborted {
		return 1
	}
	return j.okIfNonEmpty(out)
}

// readPages runs tesseract over every rendered page, in parallel. A page that fails or is stopped has no text
// file and so no anchor; the others stay.
func (j *job) readPages(tmp string) {
	procs := max(j.d.Procs, 1)
	sem := make(chan struct{}, procs)
	var wg sync.WaitGroup
	for _, pgm := range pages(tmp, ".pgm") {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			// the script put the language list into a `sh -c` text unquoted: blanks split it into several words
			argv := []string{"tesseract", pgm, strings.TrimSuffix(pgm, ".pgm"), "-l"}
			j.engineRun(append(append(argv, strings.FieldsFunc(j.o.lang, isIFS)...), "--psm", "1")...)
		}()
	}
	wg.Wait()
}
