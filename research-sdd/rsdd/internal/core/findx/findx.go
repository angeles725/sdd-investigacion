// Package findx reproduces the traversal of GNU `find <start> -maxdepth N` (the default -P mode, no -L) so a port
// sees the same entries, in the same order, spelled the same way as the bash script it replaces.
//
// What it keeps from find:
//   - the start point is entry 0 and is itself tested; a start point that is a symlink is never entered (unless the
//     path ends in a slash, which makes the kernel resolve it, exactly as it does for find);
//   - a child is spelled start + "/" + name, and just start + name when start already ends in a slash (`find a//`
//     prints `a//x`);
//   - entries come in directory order (the order readdir returns, NOT sorted), depth first, an entry before its
//     children: the order `find` prints on the same file system;
//   - an unreadable directory, or an entry that vanished, is skipped without a trace (find reports it on stderr,
//     which the scripts discard).
package findx

import (
	"io/fs"
	"os"
	"strings"
)

// NoLimit is a maxdepth that never stops the descent.
const NoLimit = -1

// Entry is one thing find would test and print.
type Entry struct {
	Path  string      // as find prints it
	Name  string      // the last component (the start point's own basename for depth 0)
	Depth int         // 0 for the start point
	Mode  fs.FileMode // lstat mode: a symlink reports ModeSymlink, never its target's type
}

// IsRegular is `-type f`.
func (e Entry) IsRegular() bool { return e.Mode.IsRegular() }

// IsDir is `-type d`.
func (e Entry) IsDir() bool { return e.Mode.IsDir() }

// Join is how find spells a child of parent: a slash is added unless parent already ends in one.
func Join(parent, name string) string {
	if strings.HasSuffix(parent, "/") {
		return parent + name
	}
	return parent + "/" + name
}

// Walk calls visit for the start point and everything below it down to maxDepth (NoLimit for none). A start point
// that cannot be lstat-ed yields nothing.
func Walk(start string, maxDepth int, visit func(Entry)) {
	st, err := os.Lstat(start)
	if err != nil {
		return
	}
	visit(Entry{Path: start, Name: baseOf(start), Depth: 0, Mode: st.Mode()})
	if st.IsDir() && maxDepth != 0 {
		descend(start, 1, maxDepth, visit)
	}
}

func descend(dir string, depth, maxDepth int, visit func(Entry)) {
	f, err := os.Open(dir)
	if err != nil {
		return
	}
	names, _ := f.Readdirnames(-1) // the entries read before an error still count, like find's partial listing
	f.Close()
	for _, n := range names {
		p := Join(dir, n)
		st, err := os.Lstat(p)
		if err != nil {
			continue
		}
		visit(Entry{Path: p, Name: n, Depth: depth, Mode: st.Mode()})
		if st.IsDir() && (maxDepth == NoLimit || depth < maxDepth) {
			descend(p, depth+1, maxDepth, visit)
		}
	}
}

// baseOf is the start point's name for -name: trailing slashes dropped, the last component kept ("/" stays "/").
func baseOf(p string) string {
	t := strings.TrimRight(p, "/")
	if t == "" {
		return p[:min(len(p), 1)]
	}
	return t[strings.LastIndex(t, "/")+1:]
}

// Files returns the paths of the regular files that Walk visits and keep accepts, in find's order.
func Files(start string, maxDepth int, keep func(Entry) bool) []string {
	var out []string
	Walk(start, maxDepth, func(e Entry) {
		if e.IsRegular() && (keep == nil || keep(e)) {
			out = append(out, e.Path)
		}
	})
	return out
}
