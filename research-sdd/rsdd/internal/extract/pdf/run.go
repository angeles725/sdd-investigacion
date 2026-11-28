package pdf

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/srcregistry"
)

// Execute is `extract-pdf.sh [options] <input.pdf>`. Exit 0 is success, the cached notice or the help; 1 is every
// failure (the script has no other code). The environment of the children is the caller's.
func Execute(args []string, d Deps) int {
	p := parseArgs(args)
	j := &job{d: d, o: p.o}
	if p.help {
		fmt.Fprint(d.Out, helpText)
		return 0
	}
	if p.problem != "" {
		return j.die("%s", p.problem)
	}
	j.resolveTools()
	if j.o.in == "" {
		return j.die("no input PDF (use -h for help)")
	}
	if !j.isFile(j.o.in) {
		return j.die("file not found: %s", j.o.in)
	}
	if !j.have("pdfinfo") {
		return j.die("poppler (pdfinfo) not in PATH")
	}
	if code, done := j.locate(); done {
		return code
	}
	j.measure()
	method, stop := j.extract()
	if stop || j.fatal {
		return 1
	}
	if method == "" {
		return j.die("extraction failed (text_layer=%d fonts=%d chars=%d; check that the venv or ocrmypdf/tesseract are available)",
			b2i(j.hasText), j.fonts, j.chars)
	}
	j.report(method)
	return 0
}

// locate resolves the input, derives the output path, makes its directory and answers the idempotency check. It
// reports done with the exit status when the run is over (the cached notice: 0).
func (j *job) locate() (code int, done bool) {
	real, err := filepath.EvalSymlinks(j.abs(j.o.in))
	if err != nil {
		return j.die("cannot resolve %s: %s", j.o.in, errText(err)), true
	}
	j.in = strings.TrimRight(real, "\n")
	j.out = j.o.out
	if j.out == "" {
		j.out = shellx.DirName(j.in) + "/../extracted/" + shellx.BaseName(trimExt(j.in)) + ".md"
	}
	if msg := j.mkdirP(shellx.DirName(j.out)); msg != "" {
		fmt.Fprintln(j.d.Err, msg)
	}
	if j.isFile(j.out) && !j.o.force {
		if j.o.quiet {
			fmt.Fprintln(j.d.Out, j.out)
		} else {
			fmt.Fprintf(j.d.Out, "extract-pdf: cached (use -f to redo) -> %s\n", j.out)
		}
		return 0, true
	}
	return 0, false
}

// trimExt is `${p%.*}`: the shortest suffix that starts with a dot goes, wherever the dot is (a dot in a directory
// name counts when the file name has none).
func trimExt(p string) string {
	if i := strings.LastIndex(p, "."); i >= 0 {
		return p[:i]
	}
	return p
}

// measure takes the digest, the page count, the page range and the text-layer probe.
func (j *job) measure() {
	sha, err := srcregistry.FileSHA256(j.in)
	if err != nil {
		j.notef("cannot read %s: %s", j.in, errText(err))
	}
	j.sha = sha
	j.pages = j.pagesTotal(j.in)
	if j.o.rng != "" {
		j.pf, j.pl = j.o.rng, j.o.rng
		if i := strings.Index(j.o.rng, "-"); i >= 0 {
			j.pf = j.o.rng[:i]
		}
		if i := strings.LastIndex(j.o.rng, "-"); i >= 0 {
			j.pl = j.o.rng[i+1:]
		}
	}
	j.probeLayer(j.in)
}

// extract runs the chosen route and returns the method that produced the output ("" when none did), and stop when
// the run ends here with the error already printed. With --force the stale output goes first, so a failed run
// cannot pass a previous extract off as the new one. An unknown engine is the error of this step, after the probe
// and the removal.
func (j *job) extract() (method string, stop bool) {
	if j.o.force {
		j.rmForce(j.out)
	}
	if j.o.engine != "" && !knownEngines[j.o.engine] {
		j.die("unknown engine: %s", j.o.engine)
		return "", true
	}
	return j.dispatch(), false
}

func (j *job) die(format string, a ...any) int {
	fmt.Fprintf(j.d.Err, "extract-pdf: "+format+"\n", a...)
	return 1
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
