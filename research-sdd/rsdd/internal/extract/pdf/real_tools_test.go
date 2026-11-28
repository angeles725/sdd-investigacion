//go:build unix && !nodiff

package pdf

import (
	"os"
	"os/exec"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// TestRealPopplerParity is the one optional parity check against the real tools: the frozen script and the Go
// command read testdata/tiny.pdf (two pages of text, one non-embedded Helvetica) with the host's pdfinfo, pdffonts
// and pdftotext and must write the same extract. Every other test uses stubs. It reads the fixture through a copy
// and writes only inside the test's temp directories. Without poppler on the host it is skipped with a typed
// message, never silently.
func TestRealPopplerParity(t *testing.T) {
	var found []string
	for _, tool := range []string{"pdfinfo", "pdffonts", "pdftotext"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("SKIP: real-tool parity needs poppler's %s on the host (not found): the check was not run", tool)
		}
		found = append(found, tool)
	}
	fixture, err := os.ReadFile("testdata/tiny.pdf")
	if err != nil {
		t.Fatal(err)
	}
	stage := kitworld.Stage(t, "testdata/legacy", "extract-pdf.sh")
	for _, args := range [][]string{
		{"-f", "--engine", "pdftotext", "-o", "{work}/o.md", "in/tiny.pdf"},
		{"-f", "-o", "{work}/o.md", "in/tiny.pdf"}, // auto route: a text layer, no venv python, so the pdftotext fallback
		{"-f", "-p", "2", "-o", "{work}/o.md", "in/tiny.pdf"},
		{"-f", "-p", "1-1", "-q", "-o", "{work}/o.md", "in/tiny.pdf"},
		{"-f", "--engine", "tesseract", "-o", "{work}/o.md", "in/tiny.pdf"}, // pdftoppm and tesseract are not on the private PATH
		{"in/tiny.pdf"}, // default output path next to the input
	} {
		w1, w2 := newWorld(t, scenario{}), newWorld(t, scenario{})
		for _, w := range []*world{w1, w2} {
			w.write("work/in/tiny.pdf", string(fixture))
			for _, tool := range found {
				p, _ := exec.LookPath(tool)
				_ = os.Remove(w.bin + "/" + tool)
				if err := os.Symlink(p, w.bin+"/"+tool); err != nil {
					t.Fatal(err)
				}
			}
		}
		a1, a2 := A(args...)(w1), A(args...)(w2)
		l := kitworld.RunBash(t, w1.work, w1.environ(), stage+"/extract-pdf.sh", a1...)
		legacy := ran{out: w1.norm(l.Out), err: w1.norm(l.Err), rc: l.RC, tree: w1.snapshot()}
		got := w2.goRun(a2)
		if legacy != got {
			t.Errorf("%v: real-tool run differs\n--- legacy %+v\n--- go %+v", args, legacy, got)
		}
	}
}
