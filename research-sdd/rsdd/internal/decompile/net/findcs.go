package net

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// hasCS is `[ -n "$(find "$OUT" -type f -name '*.cs' -print -quit)" ]`: whether a regular file whose name ends in
// ".cs" lies under root. Like find, it does not follow symlinks (a symlink root, a symlinked directory or a symlinked
// .cs file counts for nothing), visits the entries of a directory in the order the filesystem lists them and stops
// at the first match. What find would print to stderr for a path it cannot read is printed here too:
// "find: 'p': <strerror>".
func hasCS(s cli.Stdio, root string) bool {
	fi, err := os.Lstat(abs(s, root))
	if err != nil {
		fmt.Fprintf(s.Err, "find: %s: %s\n", quote(s, root), strerror(err))
		return false
	}
	return visit(s, root, fi)
}

func visit(s cli.Stdio, path string, fi os.FileInfo) bool {
	if fi.Mode().IsRegular() {
		return strings.HasSuffix(fi.Name(), ".cs")
	}
	if !fi.IsDir() {
		return false
	}
	f, err := os.Open(abs(s, path))
	if err == nil {
		var names []string
		names, err = f.Readdirnames(-1)
		f.Close()
		for _, n := range names {
			child := path + "/" + n
			if strings.HasSuffix(path, "/") {
				child = path + n
			}
			ci, lerr := os.Lstat(abs(s, child))
			if lerr == nil && visit(s, child, ci) {
				return true
			}
		}
	}
	if err != nil {
		fmt.Fprintf(s.Err, "find: %s: %s\n", quote(s, path), strerror(err))
	}
	return false
}
