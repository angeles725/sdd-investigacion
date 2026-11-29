package census

import (
	"os"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/parallelfloor"
)

// Each case mostly waits on the legacy bash and its find, awk, sort and grep children: a floor of 8 parallel
// subtests (lesson L69).
func TestMain(m *testing.M) {
	parallelfloor.Raise(8)
	os.Exit(m.Run())
}
