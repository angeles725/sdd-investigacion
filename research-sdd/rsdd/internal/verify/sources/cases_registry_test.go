package sources

import "os"

// LEVEL 2 (rows, schema), 2b (preserved files not named) and 3 (cited sources/ paths exist).

func registryCases() []runCase {
	doc := block("1", "## 1.1 [CERT-doc] sources/ds.pdf §1 — cites a datasheet.")
	ok := m{"b-block1.md": doc, "sources/ds.pdf": ""}
	with := func(md string) fixture {
		f := m{"b-block1.md": doc, "sources/ds.pdf": "", "sources/SOURCES.md": md}
		return fixture{files: f}
	}
	r1 := reg(row("ds.pdf", "abcd1234", "B1"))
	return []runCase{
		{name: "reg-good", fx: with(r1), want: []string{"registered data rows: 1", "== exit 0 =="}},
		{name: "reg-empty-file", fx: with(""), want: []string{"registered data rows: 0", "0 data rows (registry unpopulated)"}},
		{name: "reg-empty-file-cert-a-only", fx: fixture{files: m{"b-block1.md": "[CERT-a] x\n", "sources/SOURCES.md": ""}}, want: []string{"0 data rows (registry unpopulated)"}},
		{name: "reg-empty-file-doc-and-a", fx: fixture{files: m{"b-block1.md": "[CERT-a] [CERT-doc] x\n", "sources/SOURCES.md": ""}}, want: []string{"0 data rows (registry unpopulated)"}},
		{name: "reg-empty-file-web-only-no-warn", fx: fixture{files: m{"b-block1.md": "[CERT-web] x\n", "sources/SOURCES.md": ""}}, want: []string{"registered data rows: 0"}, absent: []string{"unpopulated"}},
		{name: "reg-header-only", fx: with(reg()), want: []string{"registered data rows: 0", "unregistered on disk: sources/ds.pdf"}},
		{name: "reg-prose-only", fx: with("# notes\n\nnothing here\n"), want: []string{"registered data rows: 0"}},
		{name: "reg-counts-skip-header-like-rows", fx: with(reg("| Filename | x |", "|:--|--:|", "| : | :", "| File | y |", row("ds.pdf", "abcd1234", "B1"))),
			want: []string{"registered data rows: 1"}},
		{name: "reg-row-needs-pipe-space", fx: with(reg("|ds.pdf| doc | u | d | abcd1234 | B1 |")), want: []string{"registered data rows: 0"}},
		{name: "reg-crlf-rows", fx: with("| File | Type | Origin | Date | sha256 | Blocks |\r\n|---|---|---|---|---|---|\r\n| ds.pdf | doc | u | d | abcd1234 | B1 |\r\n"),
			want: []string{"registered data rows: 1"}},
		{name: "reg-last-row-unterminated", fx: with(regHead + row("ds.pdf", "abcd1234", "B5")), want: []string{"registered data rows: 1"}},
		{name: "reg-unreadable", fx: fixture{files: m{"b-block1.md": doc, "sources/ds.pdf": "", "sources/SOURCES.md": r1}, modes: map[string]os.FileMode{"sources/SOURCES.md": 0}}, unreadable: true,
			want: []string{"registered data rows: 0", "empty-digest scan DEGRADED (awk exit 2, no scan trailer)"}},
		{name: "reg-dir-named-sources-md", fx: fixture{files: m{"b-block1.md": doc, "sources/SOURCES.md/x": ""}}, want: []string{"is MISSING"}},
		{name: "reg-symlink", fx: fixture{files: m{"b-block1.md": doc, "sources/ds.pdf": "", "real.md": r1}, links: m{"sources/SOURCES.md": "../real.md"}}, want: []string{"registered data rows: 1"}},
		{name: "reg-dangling-symlink", fx: fixture{files: m{"b-block1.md": doc, "sources/ds.pdf": ""}, links: m{"sources/SOURCES.md": "../gone.md"}}, want: []string{"is MISSING"}},
		{name: "reg-invalid-utf8-row-is-not-counted", fx: with(reg(row("a1", "abcd1234", "B1"), row("ds.pdf", "abcd1234", "B1"), "| caf\xe9 | x | y | z | w | v |", row("zz", "abcd1234", "B1"))),
			want: []string{"registered data rows: 3"}},
		{name: "reg-invalid-utf8-in-first-row", fx: with(reg("| caf\xe9 | x | y | z | w | v |", row("ds.pdf", "abcd1234", "B1"))), want: []string{"registered data rows: 1"}},
		{name: "reg-with-nul", fx: with(reg(row("ds.pdf", "abcd1234", "B1")) + "\x00\n"), want: []string{"registered data rows: 0"}},
		{name: "reg-missing-doc-cite", fx: fixture{files: ok}, want: []string{"is MISSING", "== exit 1 =="}},
		{name: "reg-missing-no-cite", fx: fixture{files: m{"b-block1.md": block("1", "[CERT] local")}}, want: []string{"== exit 0 =="}},
		{name: "schema-five-columns", fx: with("| File | Type | Origin | Date | sha256 |\n|---|---|---|---|---|\n| ds.pdf | doc | u | d | abcd1234 |\n"), want: []string{"registry header has 5 columns"}},
		{name: "schema-seven-columns", fx: with("| File | Type | Origin | Date | sha256 | Blocks | Extra |\n|---|---|---|---|---|---|---|\n| ds.pdf | d | u | d | abcd1234 | B1 | x |\n"), want: []string{"registry header has 7 columns"}},
		{name: "schema-uppercase-and-ticks", fx: with("| File | Type | Origin | Date | `SHA256` | Blocks |\n|---|---|---|---|---|---|\n| ds.pdf | d | u | d | abcd1234 | B1 | extra |\n"), want: []string{"line 3 — malformed row (got 7 columns"}},
		{name: "schema-short-row-first-middle-last", fx: with(reg("| a | b |", row("ds.pdf", "abcd1234", "B1"), "| c | d | e | f | g |", row("x", "abcd1234", "B1"), "| last |")),
			want: []string{"line 5 — malformed row (got 2 columns", "line 7 — malformed row (got 5 columns", "line 9 — malformed row (got 1 columns"}},
		{name: "schema-single-short-row", fx: with(reg("| only |")), want: []string{"line 5 — malformed row (got 1 columns"}},
		{name: "schema-second-table-not-checked", fx: with(reg(row("ds.pdf", "abcd1234", "B1")) + "\n| a | b |\n|---|---|\n| 1 | 2 | 3 |\n")},
		{name: "schema-blank-line-splits-block", fx: with(reg(row("ds.pdf", "abcd1234", "B1")) + "\n| x | y |\n")},
		{name: "schema-escaped-pipe-is-one-cell", fx: with(reg(`| ds.pdf | d \| e | u | d | abcd1234 | B1 |`)), want: []string{"== exit 0 =="}},
		{name: "schema-double-backslash-pipe", fx: with(reg(`| ds.pdf | d \\| e | u | d | abcd1234 | B1 |`))},
		{name: "schema-separator-first-in-block", fx: with("|---|---|\n| File | Type | Origin | Date | sha256 | Blocks |\n| ds.pdf | d | u | d | abcd1234 | B1 |\n")},
		{name: "schema-no-closing-pipe", fx: with(regHead + "| ds.pdf | d | u | d | abcd1234 | B1\n")},
		{name: "schema-sha256-in-data-row", fx: with("| ds.pdf | d | u | d | abcd1234 | B1 |\n| x | sha256 | u | d | e |\n")},
		{name: "schema-data-row-with-extra-cell", fx: with("| File | Type | Origin | Date | sha256 | Blocks |\n|---|---|---|---|---|---|\n| ds.pdf | d | u | d | abcd1234 | B1 | z |\n")},
		{name: "ondisk-pdf-html-htm-unregistered", fx: fixture{files: m{"b-block1.md": "x\n", "sources/a.pdf": "", "sources/SOURCES.md": reg()}}, want: []string{"unregistered on disk: sources/a.pdf"}},
		{name: "ondisk-html", fx: fixture{files: m{"b-block1.md": "x\n", "sources/d/p.html": "", "sources/SOURCES.md": reg()}}, want: []string{"unregistered on disk: sources/d/p.html"}},
		{name: "ondisk-htm", fx: fixture{files: m{"b-block1.md": "x\n", "sources/p.htm": "", "sources/SOURCES.md": reg()}}, want: []string{"unregistered on disk: sources/p.htm"}},
		{name: "ondisk-other-extensions-and-case-ignored", fx: fixture{files: m{"b-block1.md": "x\n", "sources/a.PDF": "", "sources/a.txt": "", "sources/SOURCES.md": reg()}}},
		{name: "ondisk-registered-by-name-anywhere", fx: fixture{files: m{"b-block1.md": "x\n", "sources/deep/a.pdf": "", "sources/SOURCES.md": reg(row("a.pdf", "abcd1234", ""))}}},
		{name: "ondisk-spaced-name", fx: fixture{files: m{"b-block1.md": "x\n", "sources/My File.pdf": "", "sources/SOURCES.md": reg()}}, want: []string{"unregistered on disk: sources/My File.pdf"}},
		{name: "ondisk-unicode-name", fx: fixture{files: m{"b-block1.md": "x\n", "sources/ñandú.pdf": "", "sources/SOURCES.md": reg(row("ñandú.pdf", "abcd1234", ""))}}},
		{name: "ondisk-newline-name", fx: fixture{files: m{"b-block1.md": "x\n", "sources/a\nb.pdf": "", "sources/SOURCES.md": reg(row("a", "abcd1234", ""))}}, diffOnly: true},
		{name: "ondisk-trailing-newline-name", fx: fixture{files: m{"b-block1.md": "x\n", "sources/a.pdf\n": "", "sources/SOURCES.md": reg()}}, diffOnly: true},
		{name: "ondisk-empty-pattern-line", fx: fixture{files: m{"b-block1.md": "x\n", "sources/\n.pdf": "", "sources/SOURCES.md": reg()}}, diffOnly: true},
		{name: "ondisk-several-in-directory-order", fx: fixture{files: m{"b-block1.md": "x\n", "sources/a.pdf": "", "sources/b.pdf": "", "sources/c.htm": "", "sources/SOURCES.md": reg()}}, diffOnly: true},
		{name: "ondisk-reg-unreadable", fx: fixture{files: m{"b-block1.md": "x\n", "sources/a.pdf": "", "sources/SOURCES.md": reg(row("a.pdf", "abcd1234", ""))}, modes: map[string]os.FileMode{"sources/SOURCES.md": 0}},
			want: []string{"unregistered on disk: sources/a.pdf"}, unreadable: true},
		{name: "cited-missing", fx: fixture{files: m{"b-block1.md": "see sources/ghost.pdf and sources/ds.pdf\n", "sources/ds.pdf": "", "sources/SOURCES.md": reg(row("ds.pdf", "abcd1234", ""))}},
			want: []string{"cited-but-missing: sources/ghost.pdf", "== exit 1 =="}},
		{name: "cited-every-extension", fx: fixture{files: m{"b-block1.md": "sources/a.jsonl sources/b.ndjson sources/c.gz sources/d.pdf sources/e.md sources/f.html sources/g.htm sources/h.txt sources/i.json sources/j.csv\n"}},
			want: []string{"cited-but-missing: sources/a.jsonl", "sources/i.json\n", "sources/b.ndjson"}},
		{name: "cited-longest-extension-wins", fx: fixture{files: m{"b-block1.md": "sources/x.jsonl and sources/y.json.\n", "sources/x.jsonl": ""}}, want: []string{"cited-but-missing: sources/y.json"}},
		{name: "cited-elided-and-registry-excluded", fx: fixture{files: m{"b-block1.md": "sources/.../a.pdf sources/SOURCES.md sources/x.SOURCES.md.pdf\n"}}, want: []string{"all sources/ paths cited in blocks exist"}},
		{name: "cited-twice-and-sorted", fx: fixture{files: m{"b-block1.md": "sources/z.pdf sources/a.pdf sources/z.pdf\n", "c-block2.md": "sources/m.pdf sources/a.pdf\n"}}, want: []string{"sources/a.pdf\n   cited-but-missing: sources/m.pdf\n   cited-but-missing: sources/z.pdf"}},
		{name: "cited-inside-word", fx: fixture{files: m{"b-block1.md": "see websources/x.pdf here\n"}}, want: []string{"cited-but-missing: sources/x.pdf"}},
		{name: "cited-path-with-dotdot", fx: fixture{files: m{"b-block1.md": "sources/../b-block1.md\n", "sources/keep": ""}}, want: []string{"all sources/ paths"}},
		{name: "cited-is-a-directory", fx: fixture{files: m{"b-block1.md": "sources/dir.md\n", "sources/dir.md/x": ""}}, want: []string{"cited-but-missing: sources/dir.md"}},
		{name: "cited-from-block-with-leading-nul-ignored", fx: fixture{files: m{"b-block1.md": "\x00sources/a.pdf\n"}}, want: []string{"all sources/ paths"}},
		{name: "cited-from-binary-block-ignored", fx: fixture{files: m{"b-block1.md": "sources/a.pdf\x00\n"}}, want: []string{"all sources/ paths"}},
		{name: "cited-from-dir-named-md", fx: fixture{files: m{"b-block1.md": "x\n", "d.md/in.txt": "sources/deep.pdf\n", "d.md/s/in2.txt": "sources/deeper.pdf\n"}}, want: []string{"cited-but-missing: sources/deep.pdf", "sources/deeper.pdf"}},
		{name: "cited-dir-md-symlink-inside-skipped", fx: fixture{files: m{"b-block1.md": "x\n", "d.md/a.txt": "x\n", "real.txt": "sources/viaLink.pdf\n"}, links: m{"d.md/ln.txt": "../real.txt"}}, want: []string{"all sources/ paths"}},
		{name: "cited-invalid-utf8-line", fx: fixture{files: m{"b-block1.md": "caf\xe9 sources/a.pdf\n"}}, want: []string{"cited-but-missing: sources/a.pdf"}},
		{name: "cited-no-block-files", fx: fixture{files: m{"notes.txt": "sources/a.pdf\n"}}, want: []string{"all sources/ paths"}},
	}
}
