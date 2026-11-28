package flakehunt

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// legacyName is the frozen script under testdata/legacy.
const legacyName = "kit-flake-hunt.sh"

// legacySHA256 pins the frozen pre-port script (kit-flake-hunt.sh at origin/main 3c24631b, 336 lines). The differential
// test and the goldens are only meaningful against these exact bytes: moving the pin needs a recorded reason
// (go-port.md section 4.9 rule 7).
const legacySHA256 = "8fe010878dbc1ea9ca6e675c86ba1a50a334985a78033d641eecb21994a450e5"

func TestLegacyScriptIsFrozen(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/legacy/" + legacyName)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256.Sum256(b); hex.EncodeToString(got[:]) != legacySHA256 {
		t.Fatalf("the frozen legacy script changed: sha256 %x, pinned %s", got, legacySHA256)
	}
}
