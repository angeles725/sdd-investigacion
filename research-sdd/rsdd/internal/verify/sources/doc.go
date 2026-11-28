// Package sources is `rsdd verify sources <target-dir>`: the SOURCES.md preservation linter of a Research-SDD
// corpus (METHODOLOGY section 5), ported from toolbelt/verify-sources.sh (kit issue #2270).
//
// If a claim leans on a datasheet, a manual, a forum or a link, the document is downloaded, preserved and registered
// in sources/SOURCES.md with a sha256 ("URLs die; evidence does not"). The linter checks a corpus actually did it:
//
//	LEVEL 1  preserved-source markers ([CERT-doc], [CERT-a]) demand a registry
//	LEVEL 2  the registry has data rows and a well-formed table (2b: preserved files on disk it never names)
//	LEVEL 3  sources/ paths cited in blocks exist on disk
//	LEVEL 4  the "Blocks that cite it" column does not fabricate citations
//	LEVEL 5  every web snapshot on disk is registered (cited is a WARN)
//	LEVEL 6  the registered sha256 of a web snapshot matches the file
//	LEVEL 7  no registry cell is the digest of EMPTY input
//
// The report is byte-identical to the script's. The script's tools (find, grep, awk, sort, sha256sum) are
// reproduced in process, down to the quirks the report depends on (kept, listed in tool-registry.d/verify-sources.md):
// a registry row on a last line without a newline is invisible to LEVELs 4 and 6, an unreadable SOURCES.md reads as an
// empty one, `\|` is a literal pipe, and a file name with a newline is several lines.
//
// Differences from the script, each pinned by a Go test: stderr carries only the usage line (the diagnostics of
// find, grep, awk and bash are not reproduced); there is no "sha256sum not found" or "row scan FAILED" notice
// because nothing external runs; sorted output is bytewise whatever the caller's locale; the \b of the block-reference
// pattern uses Go's Unicode tables outside ASCII.
package sources
