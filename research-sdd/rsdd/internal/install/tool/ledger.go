package tool

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kit"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

const (
	ledgerFile   = "INSTALLED-TOOLS.md"
	ledgerHeader = "# Installed tools log — Research-SDD\n\n> Append-only. Written by install-tool.sh. status: installed | already | needs-approval | failed\n\n| Tool | How | Status | Target | Date (UTC) | Notes |\n|---|---|---|---|---|---|\n"
)

// ledgerPath is "$HERE/INSTALLED-TOOLS.md": the ledger sits in the directory of the script as it was started
// (HERE is `cd "$(dirname "${BASH_SOURCE[0]}")" && pwd`, the logical path). Without --prog (a direct `rsdd install
// tool`) the kit's toolbelt is resolved like the hooks resolve it. ok is false when there is nowhere to write.
func (t *tool) ledgerPath() (string, bool) {
	if t.named {
		dir := shellx.DirName(t.prog)
		if !strings.HasPrefix(dir, "/") {
			dir = t.s.Cwd + "/" + dir
		}
		return filepath.Clean(dir) + "/" + ledgerFile, true
	}
	script, _, err := kit.ResolveKitScript("toolbelt/install-tool.sh", t.s.Env)
	if err != nil {
		fmt.Fprintf(t.s.Err, "%s: cannot locate %s: %v (run it through toolbelt/install-tool.sh or set RESEARCH_SDD_KIT)\n", t.prog, ledgerFile, err)
		return "", false
	}
	return shellx.DirName(script) + "/" + ledgerFile, true
}

// log is log(): append one row, writing the header when the ledger is not a file yet. A write that fails prints the
// error bash printed and goes on: the script never let a ledger failure change its exit code.
func (t *tool) log(name, how, status string, notes ...string) {
	path, ok := t.ledgerPath()
	if !ok {
		return
	}
	if fi, err := os.Stat(path); err != nil || !fi.Mode().IsRegular() {
		if err := os.WriteFile(path, []byte(ledgerHeader), 0o666); err != nil {
			t.redirectError(lineLedgerHeader, path, err)
		}
	}
	target := t.env.get("RESEARCH_TARGET")
	if target == "" {
		target = "?"
	}
	note := ""
	if len(notes) > 0 {
		note = notes[0]
	}
	row := fmt.Sprintf("| %s | `%s` | %s | %s | %s | %s |\n", name, how, status, target, timestamp(t.s.Clock()), note)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o666)
	if err != nil {
		t.redirectError(lineLedgerRow, path, err)
		return
	}
	if _, err := f.WriteString(row); err != nil {
		t.redirectError(lineLedgerRow, path, err)
	}
	if err := f.Close(); err != nil {
		t.redirectError(lineLedgerRow, path, err)
	}
}
