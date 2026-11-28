package pdf

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

// legacyScript is the frozen oracle of the differential: the bytes of toolbelt/extract-pdf.sh at the commit
// before the port (the live script is a shim now). The pin makes editing it to pass the differential fail here
// first; the oracle sha moves only with a recorded reason (plan section 4.9 rule 7).
const (
	legacyScript = "testdata/legacy/extract-pdf.sh"
	legacySHA    = "5553a1b28cf97176cdd1c2e3544c4eddc6f22544f958e0fc5c09aa77437b5bdc"
)

func TestLegacyScriptIsPinned(t *testing.T) {
	b, err := os.ReadFile(legacyScript)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	if got := hex.EncodeToString(h[:]); got != legacySHA {
		t.Errorf("%s: sha256 %s, pinned %s", legacyScript, got, legacySHA)
	}
	if n := strings.Count(string(b), "\n"); n != 259 {
		t.Errorf("%s has %d lines, the script it freezes had 259", legacyScript, n)
	}
}
