//go:build unix && !nodiff

package pdf

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// The intended divergences are pinned from both sides: this file runs the frozen script and asserts the OLD
// behaviour (so the divergence stays real, not a stale claim), divergence_test.go asserts the NEW one.

func legacyIn(t *testing.T, w *world, environ []string, args ...string) ran {
	t.Helper()
	stage := kitworld.Stage(t, "testdata/legacy", "extract-pdf.sh")
	l := kitworld.RunBash(t, w.work, environ, stage+"/extract-pdf.sh", args...)
	return ran{out: w.norm(l.Out), err: w.norm(l.Err), rc: l.RC, tree: w.snapshot()}
}

func legacyRun(t *testing.T, w *world, args ...string) ran {
	return legacyIn(t, w, w.environ(), args...)
}

func TestLegacyAnOptionWithoutItsValueDiesWithTheShellDiagnostic(t *testing.T) {
	for flag, line := range map[string]string{"-o": "49", "-p": "50", "--lang": "51", "--engine": "53"} {
		w := newWorld(t, scenario{})
		r := legacyRun(t, w, "in/a.pdf", flag)
		if r.rc != 1 || r.out != "" || !strings.HasSuffix(r.err, "extract-pdf.sh: line "+line+": $2: unbound variable\n") {
			t.Errorf("%s: rc=%d out=%q err=%q", flag, r.rc, r.out, r.err)
		}
	}
}

func TestLegacyAnUnsetHomeKillsEvenTheHelp(t *testing.T) {
	w := newWorld(t, scenario{})
	r := legacyIn(t, w, withoutHome(w.environ()), "-h")
	if r.rc != 1 || r.out != "" || !strings.HasSuffix(r.err, "extract-pdf.sh: line 36: HOME: unbound variable\n") {
		t.Errorf("rc=%d out=%q err=%q", r.rc, r.out, r.err)
	}
}

func TestLegacyAnUnreadableInputReportsTheShellErrorAndGoesOn(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("SKIP: permission bits mean nothing to root: the scenario was not run")
	}
	w := newWorld(t, scenario{})
	if err := os.Chmod(w.work+"/in/a.pdf", 0); err != nil {
		t.Fatal(err)
	}
	r := legacyRun(t, w, "--engine", "pdftotext", "-o", w.work+"/o.md", "in/a.pdf")
	if r.rc != 0 || !strings.Contains(r.err, "extract-pdf.sh: line 79: <R>/work/in/a.pdf: Permission denied") ||
		!strings.Contains(r.tree, "\\nsha256: \\npages_total:") {
		t.Errorf("rc=%d err=%q tree=%s", r.rc, r.err, r.tree)
	}
}

func TestLegacyAnOutputNameStartingWithADashIsTakenForAnOption(t *testing.T) {
	w := newWorld(t, scenario{})
	r := legacyRun(t, w, "-q", "--engine", "pdftotext", "-o", "-n", "in/a.pdf")
	if r.rc != 0 || r.out != "" || !strings.Contains(r.err, "dirname: invalid option -- 'n'") ||
		!strings.Contains(r.err, "mkdir: cannot create directory '': No such file or directory") {
		t.Errorf("rc=%d out=%q err=%q", r.rc, r.out, r.err)
	}
}

func TestLegacyTheLanguageListIsPartOfAShellCommand(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"pdftoppm1", "tesseract"}})
	legacyRun(t, w, "--engine", "tesseract", "-f", "--lang", "eng;touch "+w.work+"/pwned;", "-o", w.work+"/o.md", "in/a.pdf")
	if _, err := os.Stat(w.work + "/pwned"); err != nil {
		t.Errorf("the legacy script no longer runs the injected command (%v): the divergence is gone, update the claim", err)
	}
}

func TestLegacyATemporaryDirectoryWithASplitsTheOcrTexts(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"pdftoppm3", "tesseract"}})
	spaced := w.root + "/tmp dir"
	if err := os.MkdirAll(spaced, 0o755); err != nil {
		t.Fatal(err)
	}
	w.extraEnv = append(w.extraEnv, "TMPDIR="+spaced)
	r := legacyRun(t, w, "--engine", "tesseract", "-f", "-o", w.work+"/o.md", "in/a.pdf")
	if n := strings.Count(r.tree, "<!-- ===== p."); n == 3 {
		t.Errorf("the legacy script anchored the three pages correctly (%d anchors): the divergence is gone", n)
	}
}

func TestLegacyAGlobInTheRangeIsExpandedByTheShell(t *testing.T) {
	w := newWorld(t, scenario{})
	w.write("work/aa", "")
	w.write("work/bb", "")
	legacyRun(t, w, "--engine", "pdftotext", "-f", "-p", "*", "-o", w.work+"/o.md", "in/a.pdf")
	b, _ := os.ReadFile(w.log)
	if !strings.Contains(string(b), "[-f] [aa] [bb]") {
		t.Errorf("the legacy script no longer expands the glob: %s", b)
	}
}

func TestLegacyAnUnusableTmpdirIsReportedByTheProbeTempFile(t *testing.T) {
	w := newWorld(t, scenario{})
	w.extraEnv = append(w.extraEnv, "TMPDIR="+w.root+"/no-such-dir")
	r := legacyRun(t, w, "--engine", "pdftotext", "-f", "-o", w.work+"/o.md", "in/a.pdf")
	if !strings.Contains(r.err, "mktemp: failed to create file") || !strings.Contains(r.out, "sample_chars=0)") {
		t.Errorf("err=%q out=%q", r.err, r.out)
	}
}
