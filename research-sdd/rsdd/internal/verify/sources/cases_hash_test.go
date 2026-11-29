package sources

import "os"

// LEVEL 6 (the registered sha256 against the file) and the count of the rows it does not cover.

func hashCases() []runCase {
	b := block("1", "see sources/web-snapshots/x.md")
	good := shaOf("page")
	hex := func(s string) fixture {
		return fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(row("web-snapshots/x.md", s, "B1"))}}
	}
	return []runCase{
		{name: "hash-full-ok", fx: hex(good), want: []string{"web-snapshot hashes: 1 verified · 0 unverifiable", "== exit 0 =="}},
		{name: "hash-full-mismatch", fx: hex(shaOf("other")), want: []string{"hash-mismatch: sources/web-snapshots/x.md — registered " + shaOf("other")[:16] + "… but file hashes " + good[:16] + "…", "== exit 1 =="}},
		{name: "hash-full-uppercase-ok", fx: hex(toUpper(good)), want: []string{"1 verified"}},
		{name: "hash-full-in-backticks-and-blanks", fx: hex("` " + good + " `"), want: []string{"1 verified"}},
		{name: "hash-prefix-ok", fx: hex(good[:12] + "…"), want: []string{"1 verified"}},
		{name: "hash-prefix-ascii-ellipsis-ok", fx: hex(good[:12] + "..."), want: []string{"1 verified"}},
		{name: "hash-prefix-uppercase-ok", fx: hex(toUpper(good[:10]) + "…"), want: []string{"1 verified"}},
		{name: "hash-prefix-bare-ok", fx: hex(good[:9]), want: []string{"1 verified"}},
		{name: "hash-prefix-mismatch", fx: hex("deadbeefdead…"), want: []string{"prefix-mismatch: sources/web-snapshots/x.md — registered prefix deadbeefdead… but file hashes " + good[:12] + "…", "== exit 1 =="}},
		{name: "hash-prefix-too-long-for-the-hash", fx: hex(good + good[:6] + "…"), want: []string{"registered prefix " + good + good[:6] + "… but file hashes " + good + "…"}},
		{name: "hash-prefix-64-with-ellipsis-ok", fx: hex(good + "…"), want: []string{"1 verified"}},
		{name: "hash-prefix-short", fx: hex(good[:7] + "…"), want: []string{"unverifiable-hash: sources/web-snapshots/x.md — registered hash is truncated (prefix 7 chars < 8; too short to verify)", "0 verified · 1 unverifiable"}},
		{name: "hash-prefix-seven-is-below-the-minimum-eight-is-not", fx: hex(good[:8]), want: []string{"1 verified"}},
		{name: "hash-not-hex", fx: hex("zzzzzzzzzz"), want: []string{"prefix 10 chars < 8"}},
		{name: "hash-mixed-text", fx: hex("see above"), want: []string{"prefix 8 chars"}},
		{name: "hash-unicode-text-counts-characters", fx: hex("héllo"), want: []string{"prefix 5 chars"}},
		{name: "hash-ellipsis-first", fx: hex("…abc"), want: []string{"prefix 0 chars"}},
		{name: "hash-ascii-ellipsis-first", fx: hex("...abc"), want: []string{"prefix 0 chars"}},
		{name: "hash-prefix-with-form-feed", fx: hex(good[:4] + "\f" + good[4:12] + "…"), want: []string{"1 verified"}},
		{name: "hash-prefix-with-vertical-tab", fx: hex(good[:4] + "\v" + good[4:12] + "…"), want: []string{"1 verified"}},
		{name: "hash-prefix-with-carriage-return", fx: hex(good[:4] + "\r" + good[4:12] + "..."), want: []string{"1 verified"}},
		{name: "hash-prefix-with-newline-impossible-but-tab-inside", fx: hex(good[:4] + "\t" + good[4:12] + "…"), want: []string{"1 verified"}},
		{name: "hash-missing", fx: hex(""), want: []string{"unverifiable-hash: sources/web-snapshots/x.md — registered hash is missing; integrity not checkable"}},
		{name: "hash-placeholder", fx: hex("(unhashed)"), want: []string{"registered hash is missing"}},
		{name: "hash-63-hex", fx: hex(good[:63]), want: []string{"1 verified"}},
		{name: "hash-65-hex", fx: hex(good + "a"), want: []string{"prefix-mismatch"}},
		{name: "hash-snapshot-empty-file", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "", "sources/SOURCES.md": reg(row("web-snapshots/x.md", shaOf(""), "B1"))}}, want: []string{"1 verified", "empty-digest"}},
		{name: "hash-root-form-row", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(row("sources/web-snapshots/x.md", shaOf("zz"), "B1"))}}, want: []string{"hash-mismatch"}},
		{name: "hash-registered-but-absent", fx: fixture{files: m{"b-block1.md": "x\n", "sources/SOURCES.md": reg(row("web-snapshots/gone.md", good, ""))}}, want: []string{"== exit 0 =="}, absent: []string{"hash-mismatch", "unverifiable", "unreadable"}},
		{name: "hash-unreadable-snapshot", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(row("web-snapshots/x.md", good, "B1"))}, modes: map[string]os.FileMode{"sources/web-snapshots/x.md": 0}},
			want: []string{"unreadable-snapshot: sources/web-snapshots/x.md — registered file exists but cannot be read; hash integrity not checkable (FAIL)", "== exit 1 =="}, unreadable: true},
		{name: "hash-snapshot-is-symlink", fx: fixture{files: m{"b-block1.md": b, "real.txt": "page", "sources/SOURCES.md": reg(row("web-snapshots/x.md", good, "B1"))}, links: m{"sources/web-snapshots/x.md": "../../real.txt"}}, want: []string{"== exit 0 =="}},
		{name: "hash-snapshot-name-with-backslash", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/a\\b.md": "page", "sources/SOURCES.md": reg(row("web-snapshots/a\\b.md", good, ""))}}, want: []string{"1 verified"}},
		{name: "hash-snapshot-name-with-backslash-tampered", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/a\\b.md": "page", "sources/SOURCES.md": reg(row("web-snapshots/a\\b.md", shaOf("no"), ""))}}, want: []string{"hash-mismatch"}},
		{name: "hash-extra-pipes-late-still-verified", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg("| web-snapshots/x.md | doc | u | d | " + good + " | B1 | a | b |")}}, want: []string{"1 verified"}},
		{name: "hash-extra-pipes-early-unverifiable", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg("| web-snapshots/x.md | doc | u | a | b | " + good + " | B1 |")}}, want: []string{"unverifiable-hash"}},
		{name: "hash-fewer-pipes-skipped", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg("| web-snapshots/x.md | doc | u | " + shaOf("no") + " | B1 |")}}, want: []string{"malformed row", "web-snapshots: 1 file(s)"}, absent: []string{"hash-mismatch", "web-snapshot hashes"}},
		{name: "hash-seven-pipes-no-closing", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg("| web-snapshots/x.md | doc | u | d | " + good + " | B1 | tail")}}, want: []string{"1 verified"}},
		{name: "hash-six-pipes-is-skipped", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg("| web-snapshots/x.md | doc | u | d | " + shaOf("no") + " | B1")}}, want: []string{"malformed row (got 5 columns"}, absent: []string{"hash-mismatch", "web-snapshot hashes"}},
		{name: "hash-row-after-prose", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": "# t\n\n" + regHead + "\ntext\n\n" + row("web-snapshots/x.md", shaOf("no"), "B1") + "\n"}}, want: []string{"hash-mismatch"}},
		{name: "hash-appended-rows-after-heading", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg() + "\n## more\n" + row("web-snapshots/x.md", shaOf("no"), "B1") + "\n"}}, want: []string{"hash-mismatch"}},
		{name: "hash-last-row-unterminated-unread", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": regHead + row("web-snapshots/x.md", shaOf("no"), "B1")}}, want: []string{"web-snapshots: 1 file(s) checked"}, absent: []string{"hash-mismatch", "web-snapshot hashes", "orphan-snapshot"}},
		{name: "hash-rows-first-middle-last", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/a.md": "a", "sources/web-snapshots/b.md": "b", "sources/web-snapshots/c.md": "c",
			"sources/SOURCES.md": reg(row("web-snapshots/a.md", shaOf("a"), ""), row("web-snapshots/b.md", shaOf("x"), ""), row("web-snapshots/c.md", "dead", ""))}}, want: []string{"1 verified · 1 unverifiable"}, diffOnly: true},
		{name: "hash-escaped-pipe-in-earlier-cell", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(`| web-snapshots/x.md | d \| e | u | d | ` + good + ` | B1 |`)}}, want: []string{"1 verified"}},
		{name: "hash-d2-counted", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/m.pdf": "", "sources/SOURCES.md": reg(row("ds.pdf", "abcd1234", ""), row("sources/m.pdf", "DEADBEEF", ""))}}, want: []string{"non-web-snapshot rows with on-disk files and hashes: 2 not hash-verified"}},
		{name: "hash-d2-skips", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg(row("gone.pdf", "abcd1234", ""), row("ds.pdf", "", ""), row("ds.pdf", "(unhashed)", ""), row("ds.pdf", "zzzz", ""), row("File", "abcd", ""), row("a---b", "abcd", ""))}}, want: []string{"== exit 0 =="}},
		{name: "hash-d2-hex-first-char-only", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg(row("ds.pdf", "f-nonsense", ""))}}, want: []string{"1 not hash-verified"}},
		{name: "hash-d2-uppercase-hex-char", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg(row("ds.pdf", "F-nonsense", ""))}}, want: []string{"1 not hash-verified"}},
		{name: "hash-d2-root-form-key", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg(row("sources/ds.pdf", "abcd1234", ""))}}, want: []string{"1 not hash-verified"}},
		{name: "hash-d2-escaped-pipe-in-origin-cell", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg(`| ds.pdf | doc | http://x/a\|b | 2026-01-01 | abcd1234 | |`)}}, want: []string{"1 not hash-verified"}},
		{name: "hash-d2-web-snapshot-rows-excluded", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(row("web-snapshots/x.md", good, "B1"))}}, want: []string{"== exit 0 =="}},
		{name: "hash-d2-needs-seven-pipes", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg("| ds.pdf | doc | u | abcd1234 | B1 |")}}, want: []string{"== exit 0 =="}},
	}
}
