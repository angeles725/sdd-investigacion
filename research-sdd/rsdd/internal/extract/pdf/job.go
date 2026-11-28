package pdf

import "sync"

// job is one run: its options, its tools and what the probe found.
type job struct {
	d  Deps
	o  options
	mu sync.Mutex // serialises stderr
	t  tools

	in, out  string // the resolved input and the output path as given or derived
	sha      string
	pages    string // pdfinfo's page count (may be empty or multi-line)
	pf, pl   string // the halves of -p
	fonts    int
	chars    int
	hasText  bool
	mojibake bool
	fatal    bool // the script itself would have exited here, silently, with status 1
}
