package pdf

import (
	"os"
	"os/exec"
	"path/filepath"
)

// The embedded program is run for real by a few scenarios: the venv's python is the host's python3 and the two
// modules it imports are stand-ins on PYTHONPATH, so the program's own logic (front matter, anchors, ranges,
// method labels) runs without PyMuPDF.
const fakeFitz = `class Doc:
    def __init__(self, p):
        self.p = p

def open(p):
    return Doc(p)
`

const fakePymupdf4llm = `def to_markdown(doc, pages=None, page_chunks=False):
    n = len(pages) if pages is not None else 3
    return [{"text": "chunk %d of %s\n\n| a | b |\n|---|---|\n" % (i, doc.p.rsplit("/", 1)[-1])} for i in range(n)]
`

func linkRealPython(w *world) {
	w.t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		w.t.Fatal(err)
	}
	py, err = filepath.EvalSymlinks(py)
	if err != nil {
		w.t.Fatal(err)
	}
	dir := w.root + "/" + w.venv + "/bin"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		w.t.Fatal(err)
	}
	_ = os.Remove(dir + "/python")
	if err := os.Symlink(py, dir+"/python"); err != nil {
		w.t.Fatal(err)
	}
}

func realPython(w *world) {
	w.t.Helper()
	linkRealPython(w)
	w.write("pymods/fitz.py", fakeFitz)
	w.write("pymods/pymupdf4llm.py", fakePymupdf4llm)
	w.extraEnv = append(w.extraEnv, "PYTHONPATH="+w.root+"/pymods", "PYTHONDONTWRITEBYTECODE=1")
}

func realPythonNoModules(w *world) {
	w.t.Helper()
	linkRealPython(w)
	w.extraEnv = append(w.extraEnv, "PYTHONDONTWRITEBYTECODE=1")
}
