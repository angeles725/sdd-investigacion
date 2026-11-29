package sources

import (
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/findx"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// registeredKeys are the File cells of the registry as LEVEL 5 reads them: rows that start with "|" in column 1,
// the first cell with backticks and blanks removed, the header and separator cells dropped, one leading `sources/`
// cut (the repo-root form). A registry that is missing or unreadable has none.
func registeredKeys(r registry) []string {
	var keys []string
	for _, line := range r.records() {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		k := unmask(shellx.RemoveBlanks(cellAt(rowFields(line), 2), "`"))
		if k == "" || k == "File" || strings.Trim(k, "-:") == "" {
			continue
		}
		keys = append(keys, strings.TrimPrefix(k, "sources/"))
	}
	return keys
}

// degenerateTail is true for an elided-citation tail that would match nearly every snapshot (`...md`, `....md`):
// it needs a real `<name>.<ext>` once its leading dots are gone.
func degenerateTail(tail string) bool {
	t := strings.TrimLeft(tail, ".") // no leading dot is left, so the last dot is never at 0
	return strings.LastIndexByte(t, '.') < 1
}

// elidedCited is true when a block cites this snapshot as `web-snapshots/...<tail>`.
func elidedCited(tails []string, base, rel string) bool {
	for _, tail := range tails {
		if tail == "" || degenerateTail(tail) {
			continue
		}
		if strings.HasSuffix(base, tail) || strings.HasSuffix(rel, tail) {
			return true
		}
	}
	return false
}

// checkSnapshots is LEVEL 5, web-snapshot integrity: every file under sources/web-snapshots must be registered by
// its exact path relative to sources/ (an orphan has lost its chain of custody: FAIL) and should be cited by a
// block (a registered but uncited one is only a WARN).
func (v *scan) checkSnapshots() {
	keys := registeredKeys(v.src)
	tails := elidedTails(v.mds)
	prefix := v.corpus + "/sources/"
	snaps := 0
	for _, f := range mapfileLines(findx.Files(v.corpus+"/sources/web-snapshots", findx.NoLimit, nil)) {
		if f == "" { // `while read` over find's output: a newline in a name splits it
			continue
		}
		snaps++
		rel := shellx.TrimBlanks(strings.TrimPrefix(f, prefix))
		shown := strings.TrimPrefix(f, v.corpus+"/")
		if !grepQxF(keys, rel) {
			v.say("   orphan-snapshot: %s (in web-snapshots/ but not registered in SOURCES.md — provenance lost)", shown)
			v.rc = 1
			continue
		}
		if v.mds.anyContains(rel) || elidedCited(tails, baseCmd(f), rel) {
			continue
		}
		v.say("   uncited-snapshot: %s (registered but no block references it — dead weight?)", shown)
	}
	if snaps > 0 {
		v.say("-- web-snapshots: %d file(s) checked (registration = FAIL if orphaned, citation = WARN)", snaps)
	}
}
