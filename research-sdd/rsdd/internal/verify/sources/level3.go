package sources

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var (
	citedRE = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompilePOSIX(`sources/[A-Za-z0-9_./-]+\.(jsonl|ndjson|gz|pdf|md|html|htm|txt|json)`)
	})
	elidedRE = sync.OnceValue(func() *regexp.Regexp {
		return regexp.MustCompilePOSIX("web-snapshots/\\.\\.\\.[^ )`]+")
	})
)

// grepO is `grep -hoE <re>` over the text files of the corpus: every match, line by line.
func grepO(files []mdFile, re *regexp.Regexp) []string {
	var out []string
	for _, f := range files {
		for _, line := range strings.Split(string(f.data), "\n") {
			out = append(out, re.FindAllString(line, -1)...)
		}
	}
	return out
}

// citedPaths is the LEVEL 3 input: the sources/ paths the blocks cite, minus display-only elisions ("...") and the
// registry itself, sorted bytewise and unique.
func citedPaths(m *mdSet) []string {
	var refs []string
	for _, r := range grepO(m.textFiles(), citedRE()) {
		if !strings.Contains(r, "...") && !strings.Contains(r, "SOURCES.md") {
			refs = append(refs, r)
		}
	}
	return sortU(refs)
}

// sortU is `sort -u` in a bytewise locale.
func sortU(in []string) []string {
	sort.Strings(in)
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// checkCited is LEVEL 3: every sources/ path a block cites must be a file on disk.
func (v *scan) checkCited() {
	missing := false
	for _, ref := range citedPaths(v.mds) {
		if st, err := os.Stat(v.corpus + "/" + ref); err != nil || !st.Mode().IsRegular() {
			v.say("   cited-but-missing: %s", ref)
			missing, v.rc = true, 1
		}
	}
	if !missing {
		v.say("-- all sources/ paths cited in blocks exist on disk (or none cited)")
	}
}

// elidedTails are the `<tail>` of every `web-snapshots/...<tail>` display-only citation.
func elidedTails(m *mdSet) []string {
	var tails []string
	for _, s := range grepO(m.textFiles(), elidedRE()) {
		tails = append(tails, strings.Replace(s, "web-snapshots/...", "", 1))
	}
	return sortU(tails)
}
