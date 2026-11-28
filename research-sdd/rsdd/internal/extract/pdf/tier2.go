package pdf

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// mktemp makes a private temporary file (suffix ".pdf" or none) or directory under TMPDIR, named like mktemp's
// (tmp.<random>). The empty string says it could not.
func (j *job) mktempFile(suffix string) string {
	f, err := os.CreateTemp(j.abs(j.d.TmpDir), "tmp.*"+suffix)
	if err != nil {
		return ""
	}
	_ = f.Close()
	return f.Name()
}

func (j *job) mktempDir() string {
	d, err := os.MkdirTemp(j.abs(j.d.TmpDir), "tmp.*")
	if err != nil {
		return ""
	}
	return d
}

// firstMarkdown is `find DIR -name '*.md' | head -1`. find lists in directory order, which is not defined; the
// port takes the first in name order, depth first.
func firstMarkdown(dir string) string {
	found := ""
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return filepath.SkipAll
		}
		if ok, _ := path.Match("*.md", d.Name()); ok && p != dir {
			found = p
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// tier2Markdown is the shared body of marker and docling: run the converter into a temporary directory, take the
// first Markdown it wrote and put it under a front matter that says the text is OCR-lossy. The front matter is
// written even when the Markdown cannot be read, so the tier then succeeds with a header only (as the script).
func (j *job) tier2Markdown(method, tool string, argv func(tmp string) []string, src, out string) int {
	if tool == "" {
		return 3
	}
	tmp := j.mktempDir()
	if tmp == "" {
		return 1
	}
	defer removeAll(tmp)
	if !j.engineRun(argv(tmp)...).succeeded() {
		return 1
	}
	md := firstMarkdown(tmp)
	if md == "" {
		return 1
	}
	body, _ := os.ReadFile(md)
	j.writeAll(out, j.frontMatter(src, method, ocrLossy), string(body))
	return j.okIfNonEmpty(out)
}

// tier2Marker is `marker_single SRC --output_dir TMP --output_format markdown`.
func (j *job) tier2Marker(src, out string) int {
	return j.tier2Markdown("marker", j.t.marker, func(tmp string) []string {
		return []string{j.t.marker, src, "--output_dir", tmp, "--output_format", "markdown"}
	}, src, out)
}

// tier2Docling is `docling SRC --to md --output TMP`.
func (j *job) tier2Docling(src, out string) int {
	return j.tier2Markdown("docling", j.t.docling, func(tmp string) []string {
		return []string{j.t.docling, src, "--to", "md", "--output", tmp}
	}, src, out)
}

// tier2OCRmyPDF is the default scan route: ocrmypdf adds a text layer to a temporary PDF, then Tier 1 reads it.
// The temporary file is what Tier 1 sees as its source, so it is the source_pdf the front matter records (the
// script did the same, and the file is gone when the run ends).
func (j *job) tier2OCRmyPDF(src, out string) int {
	if j.t.ocrmypdf == "" {
		return 3
	}
	tmp := j.mktempFile(".pdf")
	if tmp == "" {
		return 1
	}
	defer removeAll(tmp)
	if !j.engineRun(j.t.ocrmypdf, "-l", j.o.lang, "--force-ocr", "--output-type", "pdf", src, tmp).succeeded() {
		return 1
	}
	return j.tier1PyMuPDF(tmp, out, "ocrmypdf+pymupdf")
}
