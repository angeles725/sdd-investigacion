package cdphysical

import (
	"os"
	"sort"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/fsview"
)

// discoverFiles is the script's
//
//	for d in dirs: [ -d "$d" ] && find "$d" -type f -name '*.sh' [-not ( -path '*/tests/*' -name '*.test.sh' )]
//	| sort -u
//
// returned as the lines `read` would see: each printed path split at its newlines, bytewise sorted, deduplicated.
// find does not follow symbolic links (a symlinked scan directory without a trailing slash is not entered, a
// symlinked file or directory below one is never listed), prints a path as "<d minus one trailing slash>/<rel>" and
// skips an unreadable directory silently.
func discoverFiles(view fsview.View, dirs []string, defaultScope bool) []string {
	var printed strings.Builder
	for _, d := range dirs {
		if !view.IsDir(d) {
			continue
		}
		if fi, err := os.Lstat(view.At(d)); err != nil || !fi.IsDir() {
			continue // a symlink to a directory: find reports the link itself, which is not a regular file
		}
		walk(view.At(d), strings.TrimSuffix(d, "/"), defaultScope, &printed)
	}
	if printed.Len() == 0 {
		return nil
	}
	lines := strings.Split(strings.TrimSuffix(printed.String(), "\n"), "\n")
	sort.Strings(lines)
	out := lines[:0]
	for i, l := range lines {
		if i == 0 || l != lines[i-1] {
			out = append(out, l)
		}
	}
	return out
}

// walk lists the regular *.sh files below the directory at fsPath, printed under the prefix shown.
func walk(fsPath, shown string, defaultScope bool, out *strings.Builder) {
	entries, err := os.ReadDir(fsPath)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		switch t := e.Type(); {
		case t.IsDir():
			walk(strings.TrimSuffix(fsPath, "/")+"/"+name, shown+"/"+name, defaultScope, out)
		case t.IsRegular() && strings.HasSuffix(name, ".sh"):
			p := shown + "/" + name
			if defaultScope && strings.HasSuffix(name, ".test.sh") && strings.Contains(p, "/tests/") {
				continue // the default scope prunes the suites under tests/, not the test infrastructure
			}
			out.WriteString(p + "\n")
		}
	}
}
