package sources

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// Run is `rsdd verify sources <target-dir>`.
//
// Exit: 0 ok - 1 preserved-source markers exist but SOURCES.md is missing, a cited sources/ file is absent on disk,
// a block named in the registry's "cite it" column does not reference the source (LEVEL 4), a web snapshot is not
// registered (LEVEL 5), its hash does not match (LEVEL 6), or a registry cell is the digest of EMPTY input
// (LEVEL 7) - 2 bad arguments.
func Run(args []string, s cli.Stdio) int {
	target := ""
	if len(args) > 0 {
		target = args[0]
	}
	if st, err := os.Stat(target); err != nil || !st.IsDir() {
		fmt.Fprintln(s.Err, "usage: verify-sources.sh <target-dir>")
		return cli.ExitUsage
	}
	v := &scan{w: s.Out, target: target, blockText: map[string][]byte{}}
	v.corpus = resolveCorpus(target)
	v.mds = newMDSet(v.corpus)
	v.src = loadRegistry(v.corpus + "/sources/SOURCES.md")
	v.report()
	return v.rc
}

func (v *scan) report() {
	v.say("== verify-sources: %s ==", strings.TrimRight(shellx.BaseName(v.target), "\n")) // a target that starts with "-" is a path here
	if v.corpus != v.target {
		v.say("-- corpus root: %s/ (blocks in a subdir)", strings.TrimPrefix(v.corpus, v.target+"/"))
	}
	doc, a, web := markerCounts(v.mds.regular())
	v.say("-- blocks citing preserved-source markers: [CERT-doc] %d · [CERT-a] %d · [CERT-web] %d", doc, a, web)
	if doc+a > 0 && !v.src.exists {
		v.say("   FAIL: %d block(s) cite [CERT-doc]/[CERT-a] but %s is MISSING.", doc+a, v.src.path)
		v.say("         §5: preserved sources MUST be registered (file · type · origin · date · sha256 · blocks).")
		v.rc = 1
	}
	if v.src.exists {
		v.checkRegistry(doc + a)
	}
	v.checkCited()
	v.checkSnapshots()
	if v.src.exists {
		v.checkHashes()
		v.countUncovered()
		v.checkEmptyDigests()
	}
	v.say("== exit %d ==", v.rc)
}

// checkRegistry is LEVEL 2 (rows, schema), 2b (unregistered files) and 4 (the citation cross-check).
func (v *scan) checkRegistry(preserved int) {
	rows := 0
	if v.src.readErr == nil {
		rows = dataRows(v.src.data)
	}
	v.say("-- SOURCES.md present · registered data rows: %d", rows)
	if preserved > 0 && rows == 0 {
		v.say("   WARN: preserved-source markers exist but SOURCES.md has 0 data rows (registry unpopulated).")
	}
	for _, w := range schemaWarnings(v.src.records()) {
		v.say("%s", w)
	}
	v.listUnregistered()
	cited := v.crossCheckCitations()
	if cited > 0 {
		v.say("-- cross-checked %d registry→block citation claim(s) against block content", cited)
	}
	if cited == 0 && rows > 0 {
		v.warnUnchecked()
	}
}
