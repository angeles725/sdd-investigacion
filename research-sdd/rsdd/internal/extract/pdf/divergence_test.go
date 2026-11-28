package pdf

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

// The intended divergences from extract-pdf.sh, the new side (divergence_legacy_test.go pins the old one). Each
// is a place where the script's behaviour was an accident of the shell, not a contract; the plan lists them in
// docs and the registry row.

func goRunWith(t *testing.T, sc scenario, setup func(*world), args ...string) (*world, ran) {
	t.Helper()
	w := newWorld(t, sc)
	if setup != nil {
		setup(w)
	}
	return w, w.goRun(args)
}

func TestAnOptionWithoutItsValueNamesTheOption(t *testing.T) {
	for _, flag := range []string{"-o", "-p", "--lang", "--engine"} {
		_, r := goRunWith(t, scenario{}, nil, "in/a.pdf", flag)
		if r.rc != 1 || r.out != "" || r.err != "extract-pdf: option "+flag+" needs a value\n" {
			t.Errorf("%s: rc=%d out=%q err=%q", flag, r.rc, r.out, r.err)
		}
		if strings.Contains(r.tree, "extracted") {
			t.Errorf("%s: a rejected command line wrote something: %s", flag, r.tree)
		}
	}
}

func TestAnUnsetHomeIsAnEmptyHomeNotAFatalError(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"python"}})
	environ := withoutHome(w.environ())
	adjust := func(d *Deps) {
		d.Environ = environ
		d.Env = func(k string) string {
			for _, kv := range environ {
				if v, ok := strings.CutPrefix(kv, k+"="); ok {
					return v
				}
			}
			return ""
		}
	}
	if r := w.goRun([]string{"-h"}, adjust); r.rc != 0 || r.out != helpText || r.err != "" {
		t.Errorf("help: rc=%d err=%q", r.rc, r.err)
	}
	// the venv is then /.local/share/...: there is no python, so Tier 1 falls back to pdftotext
	r := w.goRun([]string{"-f", "-o", w.work + "/o.md", "in/a.pdf"}, adjust)
	if r.rc != 0 || !strings.Contains(r.out, "method     : pdftotext") {
		t.Errorf("run: rc=%d out=%q err=%q", r.rc, r.out, r.err)
	}
}

func TestAnUnreadableInputIsReportedAndTheRunGoesOn(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("SKIP: permission bits mean nothing to root: the scenario was not run")
	}
	w := newWorld(t, scenario{})
	if err := os.Chmod(w.work+"/in/a.pdf", 0); err != nil {
		t.Fatal(err)
	}
	r := w.goRun([]string{"--engine", "pdftotext", "-o", w.work + "/o.md", "in/a.pdf"})
	if r.rc != 0 || r.err != "extract-pdf: cannot read <R>/work/in/a.pdf: Permission denied\n" || !strings.Contains(r.tree, "\\nsha256: \\npages_total:") {
		t.Errorf("rc=%d err=%q tree=%s", r.rc, r.err, r.tree)
	}
	if !strings.Contains(r.out, "| a.pdf | PDF | local | … | method:pdftotext |") {
		t.Errorf("the SOURCES.md row of an unreadable input: %q", r.out)
	}
}

func TestAnOutputNameStartingWithADashIsAPath(t *testing.T) {
	w, r := goRunWith(t, scenario{}, nil, "-q", "--engine", "pdftotext", "-o", "-n", "in/a.pdf")
	if r.rc != 0 || r.out != "-n\n" || r.err != "" {
		t.Errorf("rc=%d out=%q err=%q", r.rc, r.out, r.err)
	}
	if b, err := os.ReadFile(w.work + "/-n"); err != nil || !strings.HasPrefix(string(b), "---\nsource_pdf: ") {
		t.Errorf("the extract is not in the file named -n: %v", err)
	}
}

func TestTheLanguageListIsNeverRunAsAShellCommand(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"pdftoppm1", "tesseract"}})
	r := w.goRun([]string{"--engine", "tesseract", "-f", "--lang", "eng;touch " + w.work + "/pwned;", "-o", w.work + "/o.md", "in/a.pdf"})
	if _, err := os.Stat(w.work + "/pwned"); err == nil {
		t.Error("the language list was executed as a shell command")
	}
	if r.rc != 0 || !strings.Contains(r.tree, "[-l] [eng;touch] [<R>/work/pwned;] [--psm] [1]") {
		t.Errorf("rc=%d tree=%s", r.rc, r.tree)
	}
}

func TestTheLanguageListSplitsOnBlanksLikeTheUnquotedShellText(t *testing.T) {
	// the script put the list unquoted into `sh -c`, so "eng deu" became two words; the port keeps that, as argv
	w := newWorld(t, scenario{stubs: []string{"pdftoppm1", "tesseract"}})
	r := w.goRun([]string{"--engine", "tesseract", "-f", "--lang", "eng  deu", "-o", w.work + "/o.md", "in/a.pdf"})
	if r.rc != 0 || !strings.Contains(r.tree, "[-l] [eng] [deu] [--psm] [1]") {
		t.Errorf("rc=%d tree=%s", r.rc, r.tree)
	}
}

func TestATemporaryDirectoryWithASpaceStillAnchorsEveryPage(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"pdftoppm3", "tesseract"}})
	spaced := w.root + "/tmp dir"
	if err := os.MkdirAll(spaced, 0o755); err != nil {
		t.Fatal(err)
	}
	w.extraEnv = append(w.extraEnv, "TMPDIR="+spaced)
	r := w.goRun([]string{"--engine", "tesseract", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) { d.TmpDir = spaced })
	b, _ := os.ReadFile(w.work + "/o.md")
	want := "\n<!-- ===== p.1 ===== -->\n\nTEXT of pg-1.pgm\n\n<!-- ===== p.2 ===== -->\n\nTEXT of pg-2.pgm\n\n<!-- ===== p.3 ===== -->\n\nTEXT of pg-3.pgm\n"
	if r.rc != 0 || !strings.HasSuffix(string(b), "---\n\n"+want) {
		t.Errorf("rc=%d out=%q", r.rc, b)
	}
}

func TestAGlobInTheRangeIsNotExpanded(t *testing.T) {
	w := newWorld(t, scenario{})
	w.write("work/aa", "")
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-p", "*", "-o", w.work + "/o.md", "in/a.pdf"})
	if r.rc != 0 || !strings.Contains(r.tree, "pdftotext [-layout] [-f] [*] [-l] [*] [<R>/work/in/a.pdf] [-]") {
		t.Errorf("rc=%d tree=%s", r.rc, r.tree)
	}
}

func TestTheProbeNeedsNoTemporaryFile(t *testing.T) {
	w := newWorld(t, scenario{})
	missing := w.root + "/no-such-dir"
	w.extraEnv = append(w.extraEnv, "TMPDIR="+missing)
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/a.pdf"}, func(d *Deps) { d.TmpDir = missing })
	if r.rc != 0 || r.err != "" || !strings.Contains(r.out, "sample_chars=108)") {
		t.Errorf("rc=%d err=%q out=%q", r.rc, r.err, r.out)
	}
}

func TestTheFirstMarkdownIsTheFirstInNameOrderDepthFirst(t *testing.T) {
	w := newWorld(t, scenario{stubs: []string{"marker-two"}})
	r := w.goRun([]string{"--engine", "marker", "-f", "-o", w.work + "/o.md", "in/a.pdf"})
	b, _ := os.ReadFile(w.work + "/o.md")
	if r.rc != 0 || !strings.HasSuffix(string(b), "---\n\nfrom a\n") {
		t.Errorf("rc=%d out=%q", r.rc, b)
	}
}

func TestAnOutputPathInAUtf8LocaleIsQuotedWithCurlyQuotes(t *testing.T) {
	for _, tc := range []struct{ env, want string }{
		{"LC_ALL=C.UTF-8", "mkdir: cannot create directory ‘<R>/work/file’: Not a directory\n"},
		{"LC_ALL=C", "mkdir: cannot create directory '<R>/work/file': Not a directory\n"},
		{"LANG=en_US.utf8", "mkdir: cannot create directory ‘<R>/work/file’: Not a directory\n"},
		{"LC_MESSAGES=de_DE.UTF-8", "mkdir: cannot create directory ‘<R>/work/file’: Not a directory\n"},
	} {
		w := newWorld(t, scenario{})
		w.write("work/file", "x")
		env := w.environ()
		var cleaned []string
		for _, kv := range env { // the world sets LC_ALL=C: drop it so LANG and LC_MESSAGES decide
			if !strings.HasPrefix(kv, "LC_ALL=") || strings.HasPrefix(tc.env, "LC_ALL=") {
				cleaned = append(cleaned, kv)
			}
		}
		w.extraEnv = append(w.extraEnv, tc.env)
		r := w.goRun([]string{"--engine", "pdftotext", "-o", w.work + "/file/sub/o.md", "in/a.pdf"}, func(d *Deps) {
			e := append(cleaned, tc.env)
			d.Environ = e
			d.Env = func(k string) string {
				v := ""
				for _, kv := range e {
					if x, ok := strings.CutPrefix(kv, k+"="); ok {
						v = x
					}
				}
				return v
			}
		})
		if !strings.HasPrefix(r.err, tc.want) {
			t.Errorf("%s: err=%q", tc.env, r.err)
		}
	}
}

// #2190: GNU sha256sum prefixes the digest with a backslash when the file NAME holds one; the front matter must
// carry the bare digest of the bytes.
func TestTheShaOfABackslashNameIsTheBareDigest(t *testing.T) {
	w := newWorld(t, scenario{})
	body := "%PDF backslash name\n"
	w.write("work/in/we\\ird.pdf", body)
	r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/we\\ird.pdf"})
	sum := sha256.Sum256([]byte(body))
	want := hex.EncodeToString(sum[:])
	b, _ := os.ReadFile(w.work + "/o.md")
	if r.rc != 0 || !strings.Contains(string(b), "\nsha256: "+want+"\n") || !strings.Contains(r.out, "| we\\ird.pdf | PDF | local | "+want[:12]+"… |") {
		t.Errorf("rc=%d front matter=%q out=%q", r.rc, b, r.out)
	}
}
