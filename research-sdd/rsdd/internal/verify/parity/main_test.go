package parity

import (
	"os"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/parallelfloor"
)

// TestMain raises the default -parallel to 8: the differential cases wait on bash, find and grep children.
func TestMain(m *testing.M) {
	parallelfloor.Raise(8)
	os.Exit(m.Run())
}
