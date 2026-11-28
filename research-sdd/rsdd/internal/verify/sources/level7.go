package sources

import (
	"fmt"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// emptyDigests are the digests of EMPTY input, in the order the script's table lists them.
var emptyDigests = []struct{ name, hex string }{
	{"sha256", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
	{"sha1", "da39a3ee5e6b4b0d3255bfef95601890afd80709"},
	{"md5", "d41d8cd98f00b204e9800998ecf8427e"},
}

// emptyDigestFindings is LEVEL 7: a registry hash that equals the digest of EMPTY input proves nothing (the file was
// missing or empty when it was hashed). Every cell of every table row is checked, not only column 5, so a row whose
// cells shifted left cannot hide it. The match is exact on the cell without backticks and blanks, lowercased; an
// elided prefix (`…` or `...`) of at least minPrefix hex also counts, a shorter one is no claim.
func emptyDigestFindings(records []string) []string {
	var out []string
	for i, line := range records {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		f := rowFields(line)
		for _, c := range f[1:] { // a row with no closing pipe has a real last cell: every field after the first
			p := strings.ToLower(shellx.RemoveBlanks(c, "`"))
			p, elided := trimElision(p)
			if !isHexString(p) {
				continue
			}
			for _, d := range emptyDigests {
				if p == d.hex || (elided && len(p) >= minPrefix && strings.HasPrefix(d.hex, p)) {
					more := ""
					if len(p) > 16 {
						more = "…"
					}
					out = append(out, fmt.Sprintf("   empty-digest: SOURCES.md line %d — a cell holds the %s digest of EMPTY input (%s%s) — proves nothing (file missing/empty when hashed); re-hash the real file", i+1, d.name, head(p, 16), more))
				}
			}
		}
	}
	return out
}

// trimElision is sub(/…$/, "", p) || sub(/\.\.\.$/, "", p).
func trimElision(p string) (string, bool) {
	if s, ok := strings.CutSuffix(p, "…"); ok {
		return s, true
	}
	return strings.CutSuffix(p, "...")
}

// checkEmptyDigests runs LEVEL 7 over the whole registry. A registry that cannot be read is not a clean registry:
// the scan reports its own degraded state and fails, as the awk it replaces did (exit 2, no trailer).
func (v *scan) checkEmptyDigests() {
	if v.src.readErr != nil {
		fmt.Fprintf(v.w, "   ERROR: empty-digest scan DEGRADED (awk exit 2, no scan trailer) — SOURCES.md NOT checked for empty-input digests\n")
		v.rc = 1
		return
	}
	found := emptyDigestFindings(v.src.records())
	for _, l := range found {
		v.say("%s", l)
	}
	if len(found) > 0 {
		v.rc = 1
		fmt.Fprintf(v.w, "-- empty-input digests in SOURCES.md: %d (FAIL)\n", len(found))
	}
}
