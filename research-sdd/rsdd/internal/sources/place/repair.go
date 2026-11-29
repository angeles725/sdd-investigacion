package place

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/srcregistry"
)

func (p *Placer) rename(oldpath, newpath string) error {
	if p.Rename != nil {
		return p.Rename(oldpath, newpath)
	}
	return os.Rename(oldpath, newpath)
}

func (p *Placer) retarget(sdir, oldFile, newFile, sha string) (int, error) {
	if p.Retarget != nil {
		return p.Retarget(sdir, oldFile, newFile, sha)
	}
	return srcregistry.Retarget(sdir, oldFile, newFile, sha)
}

// ShellQuote quotes s as one POSIX shell word, so a repair command printed in a message can be pasted as is.
func ShellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// undoArchive puts the old bytes back after the row update failed, so the tree and SOURCES.md agree again: the
// rename is reversed (nothing was moved when the versioned copy already existed). When the reverse rename fails too
// the old bytes stay under their versioned name, still unregistered there, and the message names the command that
// restores the tree. It returns the exit status.
func (p *Placer) undoArchive(dest, vpath string, moved bool) int {
	if moved {
		if err := p.rename(vpath, dest); err != nil {
			fmt.Fprintf(p.Err, "fetch-doc: ERROR: could not move the old bytes back (%v): the old bytes are in %s, %s is missing and SOURCES.md still lists it; repair: mv -- %s %s\n",
				err, vpath, dest, ShellQuote(vpath), ShellQuote(dest))
			return ExitFailure
		}
	}
	fmt.Fprintf(p.Err, "fetch-doc: the archive step was undone; the current bytes are kept in %s and nothing was replaced\n", dest)
	return ExitFailure
}
