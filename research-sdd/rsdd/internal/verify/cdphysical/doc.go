// Package cdphysical is `rsdd verify cd-physical [<dir> ...]`: the lint guard that a script-directory or kit-root
// derivation which climbs with `..` resolves PHYSICALLY (`cd -P`). It is the Go port of toolbelt/verify-cd-physical.sh
// (kit issues #1024, #1033, #1921 and #2270); the header of the frozen script
// (testdata/legacy/verify-cd-physical.sh) is the specification of what it recognises and what it excludes.
//
// A variable assignment `[local|export|declare|readonly] VAR="$(cd [-P] "<expr>" && pwd [-P])"` is tracked once its
// <expr> names `dirname "$0"`, BASH_SOURCE or an already tracked variable; one whose cd climbs with `..` without
// its own `-P` is a HIT unless the line (or the one before) carries `# LINT-CD-PHYSICAL-OK: <reason>`.
//
//	splitCommands (split.go)   the quote/substitution-aware splitter of a physical line (_cdp_split)
//	scanLines     (scan.go)    the taint tracking over the lines of one file (_lint_scan_file)
//	discoverFiles (discover.go) find "$d" -type f -name '*.sh' | sort -u, with the default-scope prune
//	scanFiles     (report.go)  the ALLOWED / HIT / UNCLASSIFIABLE lines and the summary
//
// Exit: 0 clean (ALLOWED entries do not fail the run), 1 one or more un-allow-marked HITs, 2 no scan directory found
// or no *.sh file under any (typed absent-input and empty-input; a scan that sees no climbing construct at all
// prints the typed no-match and still exits 0).
//
// Differences from verify-cd-physical.sh (numbered as the tests cite them; each is pinned by a test and listed in
// tool-registry.d/verify-cd-physical.md):
//  1. Files are scanned in bytewise path order; the script's sort -u followed the caller's locale.
//  2. A scan directory whose name starts with `-` (or is `!`, `(`, `)` or `,`) is scanned as named; the script handed
//     it to find, which read it as an option or an expression (TestDiscoverScansDirectoriesNamedLikeOptions).
//  3. A file of the list that cannot be read prints `verify-cd-physical: cannot read <file>: <cause>` and still counts
//     as scanned; the script printed bash's own redirection error, which names the script's line
//     (TestRunUnreadableFileIsNamedAndStillCounted).
//  4. Characters are bytes and [[:space:]] is ASCII, whatever the caller's locale: a `#` after a non-ASCII space such
//     as U+2003 is not a comment here, and was one to bash in a UTF-8 locale (TestRunSeesCharactersAsBytes...).
//  5. The default scope is resolved from `--toolbelt <dir>` (the shim hands over its own directory; the binary cannot
//     see it) or, run directly, by the kit resolution of hook-kit-run.sh; a kit that cannot be resolved is the typed
//     absent-input, exit 2 (TestRunWithoutToolbeltResolvesTheKit).
//  6. stdout and stderr are two streams: stdout is written when the run ends, stderr as it happens, so a merged 2>&1
//     shows the ALLOWED and summary lines after the HIT lines, not between them.
//  7. A line ending in an incomplete UTF-8 sequence is a line of its own; bash's read in a UTF-8 locale joined it with
//     the next line (TestReadLines).
//  8. The reason of an allow-marker is the rest of the line byte for byte; the script's `grep -o '.*'` stopped at the
//     first invalid UTF-8 byte in a UTF-8 locale (TestAllowReason).
package cdphysical
