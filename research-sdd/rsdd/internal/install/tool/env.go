package tool

import (
	"slices"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// envView is the environment of the run: what the script's `$VAR` and `${VAR:-x}` read, and the KEY=VALUE list the
// children get (the whole environment, nothing added: the script exported nothing of its own).
type envView struct {
	environ []string
	vals    map[string]string
}

// keysRead are the variables this command reads; a Stdio without Environ (a golden case) is rebuilt from them.
var keysRead = []string{"HOME", "TMPDIR", "RESEARCH_TARGET", "RESEARCH_SDD_TOOL_HOME", "BLUTTER_TARGET", "RSDD_INSTALL_TOOL_TIMEOUT", "LC_ALL", "LC_CTYPE", "LANG"}

func newEnvView(s cli.Stdio) envView {
	environ := s.Environment()
	if environ == nil {
		// PATH is always present, even empty: a child must never be searched on an ambient default.
		environ = []string{"PATH=" + s.Env("PATH")}
		for _, k := range keysRead {
			if v := s.Env(k); v != "" {
				environ = append(environ, k+"="+v)
			}
		}
	}
	vals := make(map[string]string, len(environ))
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			vals[k] = v
		}
	}
	return envView{environ: slices.Clone(environ), vals: vals}
}

// get is "${k:-}": unset reads as empty.
func (e envView) get(k string) string { return e.vals[k] }

// isSet is `[[ -v k ]]`: set, even to the empty string.
func (e envView) isSet(k string) bool { _, ok := e.vals[k]; return ok }
