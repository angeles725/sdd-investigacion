package sources

import (
	"bytes"
	"os"
	"strings"
)

// mdSet is what "$corpus"/*.md expands to and how the script's loops and greps use it.
//
//   - the glob: names ending in ".md" that do not start with "." (an unlistable directory, or no match, leaves the
//     literal pattern, a path that does not exist);
//   - `[ -f ]` loops (the marker count, the LEVEL 4 probe) keep what is a regular file after following symlinks;
//   - `grep -r` greps read the operands themselves: a directory named *.md is searched file by file (symlinks inside
//     are skipped, one on the command line is followed), and an operand or file that cannot be read makes the
//     grep exit 2 even when it matched (what `grep -rl ... && ...` sees).
type mdSet struct {
	corpus  string
	loaded  bool
	files   []mdFile // the `[ -f ]` operands, each read once
	grep    []mdFile // every file a grep -r reads
	grepErr bool     // a grep -r operand or file was missing or unreadable
}

type mdFile struct {
	path string
	data []byte
	err  error
}

func newMDSet(corpus string) *mdSet { return &mdSet{corpus: corpus} }

// operands is the glob expansion.
func (m *mdSet) operands() []string {
	var out []string
	if f, err := os.Open(m.corpus); err == nil {
		names, _ := f.Readdirnames(-1)
		f.Close()
		for _, n := range names {
			if strings.HasSuffix(n, ".md") && !strings.HasPrefix(n, ".") {
				out = append(out, m.corpus+"/"+n)
			}
		}
	}
	if len(out) == 0 {
		return []string{m.corpus + "/*.md"}
	}
	return out
}

func (m *mdSet) load() {
	if m.loaded {
		return
	}
	m.loaded = true
	for _, op := range m.operands() {
		st, err := os.Stat(op)
		if err != nil {
			m.grepErr = true
			continue
		}
		if st.Mode().IsRegular() {
			f := readMD(op)
			m.files = append(m.files, f)
			m.addGrep(f)
		} else if st.IsDir() {
			m.walk(op)
		}
	}
}

func readMD(path string) mdFile {
	b, err := os.ReadFile(path)
	return mdFile{path: path, data: b, err: err}
}

func (m *mdSet) addGrep(f mdFile) {
	if f.err != nil {
		m.grepErr = true
		return
	}
	m.grep = append(m.grep, f)
}

// walk is grep -r below a directory operand: regular files only, symlinks skipped.
func (m *mdSet) walk(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		m.grepErr = true
		return
	}
	names, _ := d.Readdirnames(-1)
	d.Close()
	for _, n := range names {
		p := dir + "/" + n
		st, err := os.Lstat(p)
		if err != nil { // an entry that vanished since the listing
			continue
		}
		switch {
		case st.IsDir():
			m.walk(p)
		case st.Mode().IsRegular():
			m.addGrep(readMD(p))
		}
	}
}

// regular are the files `[ -f ]` keeps.
func (m *mdSet) regular() []mdFile { m.load(); return m.files }

// readers are the files a grep -r reads (the ones it could read).
func (m *mdSet) readers() []mdFile { m.load(); return m.grep }

// anyContains is `grep -rlF "$pat" "$corpus"/*.md` succeeding: some file holds the pattern and nothing went wrong.
func (m *mdSet) anyContains(pat string) bool {
	m.load()
	if m.grepErr {
		return false
	}
	for _, f := range m.grep {
		if grepQF(f.data, pat) {
			return true
		}
	}
	return false
}

// textFiles are the files a `grep -o` prints from: a file with a NUL byte is binary and prints nothing.
func (m *mdSet) textFiles() []mdFile {
	var out []mdFile
	for _, f := range m.readers() {
		if bytes.IndexByte(f.data, 0) < 0 {
			out = append(out, f)
		}
	}
	return out
}
