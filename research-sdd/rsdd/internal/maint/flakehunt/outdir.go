package flakehunt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// defaultOut is ${XDG_STATE_HOME:-$HOME/.local/state}/research-sdd/flake-hunt/<timestamp>-<pid>.
func defaultOut(s cli.Stdio, pid int) string {
	base := s.Env("XDG_STATE_HOME")
	if base == "" {
		base = s.Env("HOME") + "/.local/state"
	}
	return fmt.Sprintf("%s/research-sdd/flake-hunt/%s-%d", base, s.Clock().Format("20060102T150405"), pid)
}

// resolveOut resolves the output directory and judges it BEFORE anything is created: the repo itself, anything
// inside it (also through `.`, `..` or a symlink) and an existing non-empty directory are refused, so the tool never
// removes or fills a directory it did not create. It then creates <out>/logs. The second result is the degraded
// reason ("" when the directory is ready).
func resolveOut(p *plan, s cli.Stdio, d deps) (string, string) {
	out := p.o.out
	if out == "" {
		out = defaultOut(s, d.pid())
	}
	if !strings.HasPrefix(out, "/") {
		out = s.Cwd + "/" + out
	}
	out, why := locate(out)
	if why != "" {
		return "", why
	}
	if kitmaint.Inside(out, p.repo) {
		return "", "output directory " + out + " is the repo or inside it (" + p.repo + "); choose another --out"
	}
	if kitmaint.IsDir(out) && !dirEmpty(out) {
		return "", "output directory " + out + " exists and is not empty; choose a fresh --out"
	}
	if err := os.MkdirAll(out+"/logs", 0o755); err != nil {
		return "", "cannot create output directory " + out
	}
	return out, ""
}

// dirEmpty is a directory with no entry at all (dotfiles count); one that cannot be listed reads as empty, as the
// bash glob under nullglob did.
func dirEmpty(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err != nil || len(entries) == 0
}

// locate is the physical path of an output directory that may not exist yet: the nearest existing ancestor is resolved
// (symlinks followed) and the missing tail appended. A `.` or `..` in the missing tail would hide where it really lands,
// so it is refused. Nothing is created. The second result is the degraded reason.
func locate(out string) (string, string) {
	base, tail := out, ""
	for !kitmaint.IsDir(base) && base != "/" {
		comp := base[strings.LastIndex(base, "/")+1:]
		if comp == "." || comp == ".." {
			return "", "output directory '" + out + "' has a '.' or '..' component below its first missing directory; pass a normalized --out"
		}
		tail = "/" + comp + tail
		if base = base[:strings.LastIndex(base, "/")]; base == "" {
			base = "/"
		}
	}
	phys, err := filepath.EvalSymlinks(base)
	if err != nil {
		return "", "cannot resolve output directory " + out
	}
	return strings.TrimSuffix(phys, "/") + tail, ""
}
