package parity

import (
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kit"
)

// blockLines is the block set the script built from its second argument, as the lines it iterated over.
//
// A plain file (anything that is not a directory) is the set by itself. A directory is `find <dir> -maxdepth 1 -type f
// -name '*.md'` filtered by lib/block-files.sh: only a regular file directly inside it, named
// `<prefix>-(block|bloque)<N>[-suffix].md`, counts (the discriminator is core/kit's, the one copy of that library; a
// decoy such as blocked-notes.md must not inject hexes). The script read find's output line by line, so a name with a
// newline is several lines, each judged on its own; the lines are kept that way, and a line that names no file is still
// counted (the report says how many block files were seen) and simply yields no token.
func blockLines(block string, dir bool) []string {
	if !dir {
		return []string{block}
	}
	// find does not follow a symlink given as its start point (without a trailing slash); the test follows it.
	if fi, err := os.Lstat(block); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	ents, _ := os.ReadDir(block) // an unreadable directory lists nothing (find 2>/dev/null); the entries read before an error stay
	var paths []string
	for _, e := range ents {
		if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".md") {
			paths = append(paths, joinFind(block, e.Name()))
		}
	}
	if len(paths) == 0 {
		return nil
	}
	lines, err := kit.FilterBlockFiles(kit.SplitLines(strings.Join(paths, "\n")+"\n"), false, "")
	if err != nil {
		return nil
	}
	return lines
}

// joinFind is how find prints an entry: the start point, a slash unless it already ends in one, the name.
func joinFind(dir, name string) string {
	if strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + "/" + name
}

// isRegular is `[ -f path ]`: it follows symlinks.
func isRegular(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}

// collect adds the tokens of every readable regular file of lines to set. A line that is not a regular file, or a file
// that cannot be read, contributes nothing and is not reported: the script skipped both without a word.
func collect(lines []string, set map[string]struct{}) {
	for _, f := range lines {
		if f == "" || !isRegular(f) {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		tokens(b, set)
	}
}
