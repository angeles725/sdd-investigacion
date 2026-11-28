package census

import (
	"os"
	"strings"
)

// walk is `find "$TARGET" -type f -not -path '*/.git/*' -printf '%s %p\n'` in one pass: emit gets the size and the
// path of every regular file, spelled the way find spells it (the start path as given, then /name for each level,
// with no second slash after a start path that ends in one). It also counts what find reported on stderr, one per
// path it could not traverse: a directory that cannot be listed, an entry of a directory that cannot be searched.
//
// Like find without -L, a symlink is never followed, the start path included: a start path that is a symlink to a
// directory yields no file and no error.
type walker struct {
	emit   func(size int64, path string)
	denied int
}

// excluded is -path '*/.git/*': the path holds a .git directory component followed by something. Only the
// printed path counts, so a start path that itself sits under a .git directory excludes everything and a relative
// start path of ".git" excludes nothing.
func excluded(path string) bool { return strings.Contains(path, "/.git/") }

// run walks the start path. printed is the path as the caller wrote it; abs is where it lives on disk.
func (w *walker) run(printed, abs string) {
	st, err := os.Lstat(abs)
	if err != nil {
		w.denied++
		return
	}
	if st.IsDir() {
		w.dir(printed, abs)
	}
}

func (w *walker) dir(printed, abs string) {
	f, err := os.Open(abs)
	if err != nil {
		w.denied++
		return
	}
	entries, err := f.ReadDir(-1) // directory order: the report does not depend on it, and sorting costs
	_ = f.Close()
	if err != nil {
		w.denied++
	}
	prefix := printed
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	for _, e := range entries {
		switch {
		case e.IsDir():
			// A directory the parent forbids searching is one error of its own, found when it is entered.
			w.dir(prefix+e.Name(), abs+"/"+e.Name())
		case e.Type() == 0:
			info, err := e.Info()
			if err != nil {
				w.denied++
				continue
			}
			if child := prefix + e.Name(); !excluded(child) {
				w.emit(info.Size(), child)
			}
		default:
			// A link or a special file: find stats every entry, so a failure there is an error all the same.
			if _, err := os.Lstat(abs + "/" + e.Name()); err != nil {
				w.denied++
			}
		}
	}
}
