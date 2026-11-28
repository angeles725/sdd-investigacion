package tool

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// frozenSHA pins the frozen oracle: toolbelt/install-tool.sh as it was on origin/main 3c24631b (last changed by
// c50cc441), copied byte-identical. It sources no library. The oracle never changes: a later edit of the live script
// (now a shim) must not move the expectations, and an edit of the frozen copy must fail here before it can hide a
// behaviour change. The oracle sha moves only with a recorded reason.
const (
	frozenPath = "testdata/legacy/install-tool.sh"
	frozenSHA  = "d9a0187503194bdd7e91bc052121935c34ab0f1d62d54e7557a615ad55392678"
)

func TestFrozenLegacyScriptIsByteIdentical(t *testing.T) {
	b, err := os.ReadFile(frozenPath)
	if err != nil {
		t.Fatalf("the frozen script is unreadable (an absent oracle proves nothing): %v", err)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != frozenSHA {
		t.Errorf("%s drifted: sha256 %s, pinned %s", frozenPath, got, frozenSHA)
	}
}
