package sources

import (
	"os"
	"strings"
	"testing"
)

// runCase is one run of the command on one corpus: the name is the golden key, args hold {D} (the target) and {L}
// (a symlink to it), want lists substrings the report must hold (so a case cannot pass by printing nothing of
// interest), diffOnly keeps a case out of the recorded goldens (its output depends on the order the file system
// lists a directory), unreadable cases are skipped as root, where a mode 000 file is still readable.
type runCase struct {
	name       string
	fx         fixture
	args       []string
	want       []string
	absent     []string // substrings the report must NOT hold: a quirk pinned by what it hides
	diffOnly   bool
	unreadable bool
}

type m = map[string]string

func (c runCase) argsFor(dir string) []string {
	args := c.args
	if args == nil {
		args = []string{"{D}"}
	}
	out := make([]string, len(args))
	link := strings.TrimSuffix(dir, "/c") + "/ln"
	for i, a := range args {
		out[i] = strings.ReplaceAll(strings.ReplaceAll(a, "{D}", dir), "{L}", link)
	}
	return out
}

func skipRoot(t *testing.T, c runCase) {
	t.Helper()
	if c.unreadable && os.Geteuid() == 0 {
		t.Skip("running as root: a mode 000 file is still readable")
	}
}
