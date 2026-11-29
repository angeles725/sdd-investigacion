package sources

import (
	"os"
	"strings"
)

// countUncovered is the DEFECT-2 visibility count: registry rows of the other sources/ subdirectories (datasheets,
// manuals, extracted...) whose file is on disk and whose sha256 cell looks like a hash. LEVEL 6 covers web-snapshots
// only, and widening it would turn today's clean corpora red, so the surface it does not verify is made visible.
func (v *scan) countUncovered() {
	n := 0
	for _, row := range hashRows(v.src) {
		if row.name == "" || row.name == "File" || strings.Contains(row.name, "---") || strings.HasPrefix(row.name, "web-snapshots/") {
			continue
		}
		if st, err := os.Stat(v.corpus + "/sources/" + row.name); err != nil || !st.Mode().IsRegular() {
			continue
		}
		if row.digest == "" || strings.HasPrefix(row.digest, "(") {
			continue
		}
		if c := strings.ToLower(row.digest[:1]); !isHexString(c) {
			continue
		}
		n++
	}
	if n > 0 {
		v.say("-- non-web-snapshot rows with on-disk files and hashes: %d not hash-verified (LEVEL 6 covers web-snapshots/ only)", n)
	}
}
