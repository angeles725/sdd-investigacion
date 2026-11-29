package sources

// LEVEL 4: the registry's "Blocks that cite it" column against the block files.

func citationCases() []runCase {
	reg1 := func(file, blocks string) string { return reg(row(file, "abcd1234", blocks)) }
	files := func(blocks string, extra m) fixture {
		f := m{"sources/ds.pdf": ""}
		for k, v := range extra {
			f[k] = v
		}
		f["sources/SOURCES.md"] = reg1("ds.pdf", blocks)
		return fixture{files: f}
	}
	cites := block("1", "see ds.pdf")
	plain := block("2", "no mention")
	return []runCase{
		{name: "cite-ok", fx: files("B1", m{"b-block1.md": cites}), want: []string{"cross-checked 1 registry→block citation claim(s)", "== exit 0 =="}},
		{name: "cite-fabricated", fx: files("B2", m{"b-block2.md": plain}), want: []string{"FABRICATED-CITE: SOURCES.md claims B2 cites 'ds.pdf', but none of 1 *block2.md file(s) reference it.", "== exit 1 =="}},
		{name: "cite-unresolved-block", fx: files("B9", m{"b-block1.md": cites}), want: []string{"WARN: SOURCES.md names B9 for 'ds.pdf', but no *block9.md/*bloque9.md resolves"}},
		{name: "cite-forms", fx: files("B1, [Block 2], Bloque 3, block4 b5 BLOQUE6", m{"b-block1.md": cites}), want: []string{"cross-checked 6 registry"}},
		{name: "cite-form-b-space-digits", fx: files("B 1", m{"b-block1.md": cites}), want: []string{"cross-checked 1"}},
		{name: "cite-not-after-word-char", fx: files("AB1 _B2 xblock3 É4 éB5", m{"b-block1.md": cites}), want: []string{"== exit 0 =="}},
		{name: "cite-after-punctuation", fx: files("-B1;B2/B3.(B4)", m{"b-block1.md": cites}), want: []string{"cross-checked 3 registry"}},
		{name: "cite-after-combining-mark", fx: files("éB1", m{"b-block1.md": cites}), want: []string{"== exit 0 =="}},
		{name: "cite-greedy-digits", fx: files("B12345", m{"b-block12345.md": cites}), want: []string{"cross-checked 1"}},
		{name: "cite-parenthetical-notes-skipped", fx: files("B1 (cross-ref vs B12) (and B13", m{"b-block1.md": cites}), want: []string{"cross-checked 2", "names B13"}},
		{name: "cite-unbalanced-paren-kept", fx: files("(B1", m{"b-block1.md": cites}), want: []string{"cross-checked 1"}},
		{name: "cite-empty-and-dash-cells", fx: files("—", m{"b-block1.md": cites}), want: []string{"== exit 0 =="}},
		{name: "cite-duplicates-and-order", fx: files("B3, B1, B3, B01", m{"b-block1.md": cites, "b-block3.md": cites, "b-block01.md": cites}), want: []string{"cross-checked 2 registry"}},
		{name: "cite-leading-zero-first-spelling", fx: files("B007, B7", m{"b-block7.md": cites, "b-block007.md": plain}), want: []string{"B007"}},
		{name: "cite-leading-zero-second-spelling", fx: files("B7, B007", m{"b-block7.md": plain, "b-block007.md": cites}), want: []string{"B7 cites"}},
		{name: "cite-numeric-order", fx: files("B10, B9, B2", m{"x-block2.md": plain, "x-block9.md": plain, "x-block10.md": plain}), want: []string{"B2 cites 'ds.pdf'", "B9 cites", "B10 cites"}},
		{name: "cite-huge-number", fx: files("B99999999999999999999999", nil), want: []string{"names B99999999999999999999999"}},
		{name: "cite-multi-focus-any-matches", fx: files("B1", m{"a-block1.md": plain, "b-block1.md": cites, "c-bloque1.md": plain}), want: []string{"== exit 0 =="}},
		{name: "cite-multi-focus-none-matches", fx: files("B1", m{"a-block1.md": plain, "b-block1.md": plain, "c-bloque1.md": plain}), want: []string{"none of 3 *block1.md file(s)"}},
		{name: "cite-block-name-must-end-in-number", fx: files("B1", m{"a-block11.md": cites, "a-block1x.md": cites}), want: []string{"no *block1.md/*bloque1.md resolves"}},
		{name: "cite-block-name-folds-case", fx: files("B1", m{"A-BLOCK1.MD": cites}), want: []string{"== exit 0 =="}},
		{name: "cite-bare-block-name", fx: files("B1", m{"block1.md": cites}), want: []string{"== exit 0 =="}},
		{name: "cite-hidden-block-name", fx: files("B1", m{".block1.md": cites}), want: []string{"== exit 0 =="}},
		{name: "cite-block-symlink-not-a-file", fx: fixture{files: m{"real.txt": "ds.pdf", "sources/ds.pdf": "", "sources/SOURCES.md": reg1("ds.pdf", "B1")}, links: m{"b-block1.md": "real.txt"}}, want: []string{"no *block1.md/*bloque1.md resolves"}},
		{name: "cite-block-name-with-newline", fx: files("B1", m{"a\nx-block1.md": cites}), diffOnly: true},
		{name: "cite-fcell-backticks", fx: fixture{files: m{"b-block1.md": cites, "sources/ds.pdf": "", "sources/SOURCES.md": reg1("`ds.pdf`", "B1")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-path-uses-basename", fx: fixture{files: m{"b-block1.md": cites, "sources/sub/ds.pdf": "", "sources/SOURCES.md": reg1("sources/sub/ds.pdf", "B1")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-trailing-slash", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("ds.pdf/", "B1")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-tab-padded", fx: fixture{files: m{"b-block1.md": cites, "sources/ds.pdf": "", "sources/SOURCES.md": reg("|\tds.pdf\t| doc | u | d | abcd1234 | B1 |")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-spaced-name", fx: fixture{files: m{"b-block1.md": block("1", "see My File.pdf"), "sources/My File.pdf": "", "sources/SOURCES.md": reg1("  My File.pdf  ", "B1")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-collapsed-blank-fails", fx: fixture{files: m{"b-block1.md": block("1", "see MyFile.pdf"), "sources/SOURCES.md": reg1("My File.pdf", "B1")}}, want: []string{"FABRICATED-CITE"}},
		{name: "cite-fcell-unicode-blank-padded", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("\u3000ds.pdf\u2003", "B1")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-nbsp-is-not-blank", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("\u00a0ds.pdf", "B1")}}, want: []string{"FABRICATED-CITE"}},
		{name: "cite-fcell-header-and-dashes-skipped", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg("| File | x | y | z | w | B1 |", "| a---b | x | y | z | w | B1 |")}}, want: []string{"== exit 0 =="}},
		{name: "cite-fcell-leading-dash", fx: fixture{files: m{"b-block1.md": plain, "sources/SOURCES.md": reg1("-x.pdf", "B1")}}, diffOnly: true},
		{name: "cite-fcell-dash-alone", fx: fixture{files: m{"b-block1.md": block("1", "a - b"), "sources/SOURCES.md": reg1("-", "B1")}}, diffOnly: true},
		{name: "cite-fcell-newline-impossible-but-glob-chars", fx: fixture{files: m{"b-block1.md": block("1", "x [a]*.pdf"), "sources/SOURCES.md": reg1("[a]*.pdf", "B1")}}, want: []string{"== exit 0 =="}},
		{name: "cite-escaped-pipe-in-file-cell", fx: fixture{files: m{"b-block1.md": block("1", "see a|b.pdf"), "sources/SOURCES.md": reg(`| a\|b.pdf | doc | u | d | abcd1234 | B1 |`)}}, want: []string{"== exit 0 =="}},
		{name: "cite-escaped-pipe-in-blocks-cell", fx: files(`B1 \| B2`, m{"b-block1.md": cites, "b-block2.md": cites}), want: []string{"cross-checked 2"}},
		{name: "cite-extra-pipes-shift-blocks-cell", fx: fixture{files: m{"b-block1.md": plain, "sources/SOURCES.md": reg("| ds.pdf | doc | u | d | abcd1234 | B1 | tail | B2 |")}}, diffOnly: true},
		{name: "cite-short-row", fx: fixture{files: m{"b-block1.md": plain, "sources/SOURCES.md": reg("| ds.pdf | doc | B1 |")}}, want: []string{"== exit 0 =="}},
		{name: "cite-last-row-unterminated-is-unread", fx: fixture{files: m{"b-block2.md": plain, "sources/SOURCES.md": regHead + row("ds.pdf", "abcd1234", "B2")}}, want: []string{"== exit 0 =="}},
		{name: "cite-first-middle-last-row", fx: fixture{files: m{"x-block1.md": cites, "x-block2.md": plain, "x-block3.md": cites, "sources/SOURCES.md": reg(row("ds.pdf", "abcd1234", "B1"), row("ds.pdf", "abcd1234", "B2"), row("ds.pdf", "abcd1234", "B3"))}}, want: []string{"cross-checked 3", "claims B2 cites"}},
		{name: "cite-nonverbatim-leading-paren", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("(not committed) ds.pdf", "B1")}}, want: []string{"File cell [(not committed) ds.pdf] is not a verbatim in-block token"}},
		{name: "cite-nonverbatim-parenthetical", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("ds.pdf (from the vendor)", "B1")}}, want: []string{"is not a verbatim in-block token"}},
		{name: "cite-nonverbatim-unicode-blank-paren", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("ds.pdf\u2003(old)", "B1")}}, want: []string{"is not a verbatim in-block token"}},
		{name: "cite-nonverbatim-nbsp-paren-is-verbatim", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("ds.pdf\u00a0(old)", "B1")}}, want: []string{"FABRICATED-CITE"}},
		{name: "cite-nonverbatim-no-block-named", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("(not committed) ds.pdf", "—")}}, want: []string{"== exit 0 =="}},
		{name: "cite-nonverbatim-block-only-in-note", fx: fixture{files: m{"b-block1.md": cites, "sources/SOURCES.md": reg1("(x) ds.pdf", "(see B1)")}}, want: []string{"== exit 0 =="}},
		{name: "zero-unparseable-cell-warns", fx: fixture{files: m{"b-block1.md": cites, "sources/ds.pdf": "", "sources/SOURCES.md": reg1("ds.pdf", "TBD")}}, want: []string{"LEVEL-4 fabricated-citation cross-check ran on 0 declared block citations"}},
		{name: "zero-nothing-cited-no-warn", fx: fixture{files: m{"b-block1.md": plain, "sources/ds.pdf": "", "sources/SOURCES.md": reg1("ds.pdf", "TBD")}}, want: []string{"== exit 0 =="}},
		{name: "zero-any-extension-counts", fx: fixture{files: m{"b-block1.md": block("1", "uses notes.dat"), "sources/notes.dat": "", "sources/SOURCES.md": reg1("x.pdf", "")}}, want: []string{"UNCHECKED"}},
		{name: "zero-registry-itself-excluded", fx: fixture{files: m{"b-block1.md": block("1", "see SOURCES.md"), "sources/SOURCES.md": reg1("x.pdf", "")}}, want: []string{"== exit 0 =="}},
		{name: "zero-nested-source-named-anywhere", fx: fixture{files: m{"b-block1.md": block("1", "see deep.bin"), "sources/a/b/deep.bin": "", "sources/SOURCES.md": reg1("x.pdf", "")}}, want: []string{"UNCHECKED"}},
		{name: "zero-no-data-rows-no-warn", fx: fixture{files: m{"b-block1.md": cites, "sources/ds.pdf": "", "sources/SOURCES.md": reg()}}, want: []string{"== exit 0 =="}},
		{name: "zero-symlinked-block-counts", fx: fixture{files: m{"real.txt": "see ds.pdf", "sources/ds.pdf": "", "sources/SOURCES.md": reg1("ds.pdf", "")}, links: m{"ln.md": "real.txt"}}, want: []string{"UNCHECKED"}},
	}
}
