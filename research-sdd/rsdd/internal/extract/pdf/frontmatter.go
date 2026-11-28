package pdf

import (
	"os"
	"strings"
)

// frontMatter is the YAML header every tier writes: where the text came from, the pdf's digest and page count, the
// method that produced it and how far to trust it.
func (j *job) frontMatter(src, method, reliability string) string {
	var b strings.Builder
	b.WriteString("---\nsource_pdf: " + src + "\nsha256: " + j.sha + "\npages_total: " + j.pages + "\nmethod: " + method +
		"\nreliability: " + reliability + "\n---\n\n")
	return b.String()
}

const (
	textLayer = "text-layer"
	ocrLossy  = "ocr-lossy"
)

// abs is a path as the shell's cwd sees it.
func (j *job) abs(p string) string {
	if strings.HasPrefix(p, "/") {
		return p
	}
	return j.d.Cwd + "/" + p
}

// create is `> path`: create or truncate. A failure is silent, as the redirect's message went to /dev/null.
func (j *job) create(path string) (*os.File, bool) {
	f, err := os.OpenFile(j.abs(path), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	return f, err == nil
}

// appendTo is `>> path`.
func (j *job) appendTo(path string) (*os.File, bool) {
	f, err := os.OpenFile(j.abs(path), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o666)
	return f, err == nil
}

// writeAll is `{ ...; } > path`: the redirect is opened first and, when it cannot be, nothing is written. The
// parts are written in order.
func (j *job) writeAll(path string, parts ...string) {
	f, ok := j.create(path)
	if !ok {
		return
	}
	for _, p := range parts {
		_, _ = f.WriteString(p)
	}
	_ = f.Close()
}

// nonEmpty is `[ -s path ]`: the path exists (a symlink is followed) and its size is not zero. It is the size, not
// the kind: a directory in the output's place has one, and the script took that for an extract.
func (j *job) nonEmpty(path string) bool {
	fi, err := os.Stat(j.abs(path))
	return err == nil && fi.Size() > 0
}

// okIfNonEmpty is the closing `[ -s "$out" ] && echo OK || return 1` of a tier: 0, or 1.
func (j *job) okIfNonEmpty(path string) int {
	if j.nonEmpty(path) {
		return 0
	}
	return 1
}

// isFile is `[ -f path ]`: a regular file, a symlink followed.
func (j *job) isFile(path string) bool {
	fi, err := os.Stat(j.abs(path))
	return err == nil && fi.Mode().IsRegular()
}
