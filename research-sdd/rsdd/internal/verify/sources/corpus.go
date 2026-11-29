package sources

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/findx"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// isBlockName is `-iname '*block*.md' -o -iname '*bloque*.md'` without the templates (`-not -name '*.template.md'`).
func isBlockName(name string) bool {
	if findx.NameSuffix(name, ".template.md", false) {
		return false
	}
	return findx.NameGlob(name, "block", ".md", true) || findx.NameGlob(name, "bloque", ".md", true)
}

// resolveCorpus is the script's corpus-root resolution. The target itself when it holds a block file directly;
// otherwise the directory of the SHALLOWEST block file within three levels (fewest slashes in its path, then bytewise
// smallest), skipping paths under a .git directory; otherwise the target again. A target that is a symlink is not
// entered by `find`, so it never yields a block file.
func resolveCorpus(target string) string {
	var root []string
	findx.Walk(target, 1, func(e findx.Entry) {
		if e.IsRegular() && isBlockName(e.Name) {
			root = append(root, e.Path)
		}
	})
	if len(root) > 0 {
		return target
	}
	var found []string
	findx.Walk(target, 3, func(e findx.Entry) {
		if e.IsRegular() && isBlockName(e.Name) && !strings.Contains(e.Path, "/.git/") {
			found = append(found, e.Path)
		}
	})
	if anchor := shallowest(found); anchor != "" {
		return strings.TrimRight(shellx.DirName(anchor), "\n")
	}
	return target
}

// shallowest is `awk '{print gsub(/\//,"/") "\t" $0}' | sort -t TAB -k1,1n -k2,2 | head -1 | cut -f2-` over the
// printed paths: the text pipeline, so a path with a newline in it is several records, an empty record sorts first,
// and a record is ordered by its slash count, then by its text up to the first tab, then as a whole line.
func shallowest(paths []string) string {
	recs := mapfileLines(paths)
	if len(recs) == 0 {
		return ""
	}
	return slices.MinFunc(recs, compareRecords)
}

// compareRecords orders two records as the sort did: the slash count, then the text up to the first tab, then the
// whole "<count>\t<record>" line, all bytewise.
func compareRecords(a, b string) int {
	na, nb := strings.Count(a, "/"), strings.Count(b, "/")
	return cmp.Or(cmp.Compare(na, nb), strings.Compare(firstField(a), firstField(b)),
		strings.Compare(strconv.Itoa(na)+"\t"+a, strconv.Itoa(nb)+"\t"+b))
}

// firstField is the text up to the first tab: field 2 of the "<count>\t<record>" line.
func firstField(s string) string {
	if i := strings.IndexByte(s, '\t'); i >= 0 {
		return s[:i]
	}
	return s
}
