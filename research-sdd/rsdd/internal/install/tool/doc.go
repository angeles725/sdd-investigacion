// Package tool is the Go port of toolbelt/install-tool.sh: `rsdd install tool` provisions one RE tool from a known
// recipe (brew, apt through non-interactive sudo, pipx, pip --user, cargo, dotnet, a pinned jar, a git build), probes
// presence (--check), lists the recipes (--list) and appends a row to INSTALLED-TOOLS.md next to the script (--log
// and every recipe). Policy of the script, unchanged: only KNOWN recipes and OFFICIAL sources, sudo is always
// `sudo -n` (a password makes the row needs-approval instead of hanging), nothing is piped to a shell.
//
// Exit codes (kept; they are NOT the rsdd degraded contract, so the command is registered PlainExit3):
// 0 installed or already present, 1 usage of a missing operand, 2 unknown flag, 3 needs-approval, 4 failed,
// 5 incompatible target.
//
// The frozen script (testdata/legacy/install-tool.sh) is the oracle: the differential test compares stdout, stderr,
// the exit code, the call log of every stubbed tool (argv, working directory, order) and every file written. The
// messages bash itself printed (`line N: 1: cmd`, `HOME: unbound variable`, `command not found`, a ledger redirect
// error) are reproduced from the frozen line numbers by bashmsg.go.
//
// Deliberate differences (each pinned by a test, none visible on the exit code or the ledger):
//   - Every child runs under core/proc: a bound (2 h per installer step, 60 s per probe, RSDD_INSTALL_TOOL_TIMEOUT
//     seconds overrides both), a joint output cap, a process group stopped by its recorded pid, and /dev/null as
//     stdin (the script let children inherit the caller's stdin). A step that hits a bound counts as failed.
//   - date(1), dirname, mkdir, mktemp, mv, rm, sed and sort are not run: the clock, the filesystem and the catalog
//     do the same work, so a PATH without them no longer breaks the ledger date or --list. The text of their own
//     error messages (mkdir, mktemp, mv, rm) is rsdd's, and --list sorts bytes (LC_ALL=C) whatever the locale.
//   - `--list` is the catalog compiled in, not a sed over the script's own source, so it works from a shim.
package tool
