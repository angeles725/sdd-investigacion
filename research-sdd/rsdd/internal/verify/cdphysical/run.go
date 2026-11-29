package cdphysical

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/fsview"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kit"
)

// Exit codes of verify-cd-physical.sh: 0 clean, 1 an un-allow-marked HIT, 2 operational failure.
const (
	exitHit         = 1
	exitOperational = 2
)

// Run is `rsdd verify cd-physical [--toolbelt <dir>] [<dir> ...]`.
//
// Every argument is a directory to scan (there are no options). Without one, the kit's own toolbelt/ and install/
// are scanned, resolved from the toolbelt directory: the shim passes its own with a leading `--toolbelt <dir>`
// (the binary cannot see where the script lives); run directly, the kit is resolved as hook-kit-run.sh does. Only
// the FIRST argument is read as the flag, so a directory literally named `--toolbelt` is still scannable later.
func Run(args []string, s cli.Stdio) int {
	toolbelt := ""
	if len(args) >= 2 && args[0] == "--toolbelt" {
		toolbelt, args = args[1], args[2:]
	}
	view := fsview.View{Cwd: s.Cwd}
	dirs, defaultScope := args, false
	if len(dirs) == 0 {
		var err error
		if dirs, err = defaultDirs(view, toolbelt, s); err != nil {
			fmt.Fprintf(s.Err, "verify-cd-physical: absent-input: no scan directory found among: %v\n", err)
			return exitOperational
		}
		defaultScope = true
	}
	joined := strings.Join(dirs, " ")
	found := false
	for _, d := range dirs {
		found = found || view.IsDir(d)
	}
	if !found {
		fmt.Fprintf(s.Err, "verify-cd-physical: absent-input: no scan directory found among: %s\n", joined)
		return exitOperational
	}
	files := discoverFiles(view, dirs, defaultScope)
	if len(files) == 0 {
		fmt.Fprintf(s.Err, "verify-cd-physical: empty-input: no *.sh files found under: %s\n", joined)
		return exitOperational
	}
	t := scanFiles(s, view, files)
	return t.summary(s, dirs)
}

// defaultDirs is the default scope: <kit>/toolbelt and <kit>/install, the kit being the physical parent of the
// toolbelt directory (`cd -P "$_SELF_DIR/.." && pwd -P`; when that fails the script's kit root was empty and the
// directories were "/toolbelt" and "/install").
func defaultDirs(view fsview.View, toolbelt string, s cli.Stdio) ([]string, error) {
	if toolbelt == "" {
		script, _, err := kit.ResolveKitScript("toolbelt/verify-cd-physical.sh", s.Env)
		if err != nil {
			return nil, fmt.Errorf("(%w)", err)
		}
		toolbelt = filepath.Dir(script)
	}
	root := ""
	if phys, err := filepath.EvalSymlinks(view.At(toolbelt)); err == nil {
		root = filepath.Dir(phys)
	}
	return []string{root + "/toolbelt", root + "/install"}, nil
}
