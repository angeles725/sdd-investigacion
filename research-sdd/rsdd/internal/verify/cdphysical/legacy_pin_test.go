package cdphysical

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// legacyScriptSHA256 pins the frozen verify-cd-physical.sh (copied byte-identical from research-sdd/toolbelt at
// origin/main c1649722, before the port). The oracle never changes: an edit of the frozen copy must fail here before
// it can hide a behaviour change. The pin moves only with a recorded reason.
const legacyScriptSHA256 = "7f4c2db24277a10e9b61b1d5dd0f9e179dee60e49265d60d2f6a177b88ea5444"

func TestFrozenLegacyScriptIsByteIdentical(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join("testdata", "legacy", "verify-cd-physical.sh"))
	if err != nil {
		t.Fatalf("frozen script unreadable (an absent oracle proves nothing): %v", err)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != legacyScriptSHA256 {
		t.Errorf("verify-cd-physical.sh drifted: sha256 %s, pinned %s", got, legacyScriptSHA256)
	}
}
