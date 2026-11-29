package sources

import (
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/findx"
)

// listUnregistered is LEVEL 2b: preserved PDF/HTML files on disk that SOURCES.md never names.
func (v *scan) listUnregistered() {
	files := findx.Files(v.corpus+"/sources", findx.NoLimit, func(e findx.Entry) bool {
		return strings.HasSuffix(e.Name, ".pdf") || strings.HasSuffix(e.Name, ".html") || strings.HasSuffix(e.Name, ".htm")
	})
	for _, f := range mapfileLines(files) { // `while read` over find's output: a newline in a name splits it
		if f != "" && !v.src.contains(baseCmd(f)) {
			v.say("   unregistered on disk: %s (not named in SOURCES.md)", strings.TrimPrefix(f, v.corpus+"/"))
		}
	}
}
