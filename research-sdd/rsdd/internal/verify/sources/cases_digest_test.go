package sources

// LEVEL 7: a registry cell that is the digest of EMPTY input.

func digestCases() []runCase {
	with := func(md string) fixture { return fixture{files: m{"b-block1.md": "x\n", "sources/SOURCES.md": md}} }
	cell := func(c string) fixture { return with(reg(row("ds.pdf", c, ""))) }
	return []runCase{
		{name: "digest-sha256", fx: cell(emptySHA256), want: []string{"empty-digest: SOURCES.md line 5 — a cell holds the sha256 digest of EMPTY input (e3b0c44298fc1c14…) — proves nothing (file missing/empty when hashed); re-hash the real file", "empty-input digests in SOURCES.md: 1 (FAIL)", "== exit 1 =="}},
		{name: "digest-sha1", fx: cell(emptySHA1), want: []string{"the sha1 digest of EMPTY input (da39a3ee5e6b4b0d…)"}},
		{name: "digest-md5", fx: cell(emptyMD5), want: []string{"the md5 digest of EMPTY input (d41d8cd98f00b204…)"}},
		{name: "digest-uppercase", fx: cell(toUpper(emptySHA256)), want: []string{"sha256 digest"}},
		{name: "digest-backticks-and-blanks", fx: cell("` " + emptyMD5 + " `"), want: []string{"md5 digest"}},
		{name: "digest-elided-prefix-unicode", fx: cell(emptySHA256[:12] + "…"), want: []string{"empty-digest:"}},
		{name: "digest-elided-prefix-ascii", fx: cell(emptySHA1[:10] + "..."), want: []string{"sha1 digest"}},
		{name: "digest-elided-prefix-eight", fx: cell(emptyMD5[:8] + "…"), want: []string{"(d41d8cd9)"}},
		{name: "digest-elided-prefix-sixteen", fx: cell(emptySHA256[:16] + "…"), want: []string{"(e3b0c44298fc1c14)"}},
		{name: "digest-elided-prefix-seventeen", fx: cell(emptySHA256[:17] + "…"), want: []string{"(e3b0c44298fc1c14…)"}},
		{name: "digest-elided-prefix-seven-is-no-claim", fx: cell(emptyMD5[:7] + "…"), want: []string{"== exit 0 =="}},
		{name: "digest-bare-prefix-is-no-claim", fx: cell(emptySHA256[:20]), want: []string{"== exit 0 =="}},
		{name: "digest-substring-of-longer-hex", fx: cell("00" + emptySHA256), want: []string{"== exit 0 =="}},
		{name: "digest-inside-a-url", fx: with(reg("| ds.pdf | doc | http://x/" + emptySHA256 + " | d | abcd1234 | |")), want: []string{"== exit 0 =="}},
		{name: "digest-in-any-column", fx: with(reg("| " + emptyMD5 + " | " + emptySHA1 + " | u | d | w | " + emptySHA256 + " |")), want: []string{"line 5", "md5 digest", "sha1 digest", "sha256 digest", "empty-input digests in SOURCES.md: 3"}},
		{name: "digest-shifted-cells", fx: with(reg("| ds.pdf | doc | " + emptySHA256 + " |")), want: []string{"sha256 digest"}},
		{name: "digest-row-without-closing-pipe", fx: with(reg("| ds.pdf | doc | u | d | " + emptySHA256)), want: []string{"sha256 digest"}},
		{name: "digest-row-in-last-unterminated-line", fx: with(regHead + "| ds.pdf | doc | u | d | " + emptySHA256 + " |"), want: []string{"sha256 digest"}},
		{name: "digest-first-middle-last-row", fx: with(reg(row("a", emptyMD5, ""), row("b", "abcd1234", ""), row("c", emptySHA1, ""), row("d", "abcd1234", ""), row("e", emptySHA256, ""))), want: []string{"line 5", "line 7", "line 9", "digests in SOURCES.md: 3"}},
		{name: "digest-escaped-pipe-masks-the-cell", fx: with(reg(`| ds.pdf | doc | x \| ` + emptySHA256 + ` | d | abcd1234 | |`)), want: []string{"== exit 0 =="}},
		{name: "digest-escaped-pipe-leaves-a-clean-cell", fx: with(reg(`| ds.pdf | a \| b | u | d | ` + emptySHA256 + ` | |`)), want: []string{"sha256 digest"}},
		{name: "digest-in-prose-line-is-not-scanned", fx: with(reg() + "\n" + emptySHA256 + "\n"), want: []string{"== exit 0 =="}},
		{name: "digest-in-indented-row-is-not-scanned", fx: with(reg() + "  | x | " + emptySHA256 + " |\n"), want: []string{"== exit 0 =="}},
		{name: "digest-crlf-row", fx: with(reg() + "| x | " + emptySHA256 + " |\r\n"), want: []string{"sha256 digest"}},
		{name: "digest-clean-registry", fx: with(reg(row("ds.pdf", "abcd1234", ""))), want: []string{"== exit 0 =="}},
		{name: "digest-full-md5-with-ellipsis", fx: cell(emptyMD5 + "…"), want: []string{"md5 digest"}},
		{name: "digest-nul-in-row", fx: with(reg(row("ds.pdf", emptySHA256, "")) + "\x00\n"), want: []string{"sha256 digest"}},
		{name: "digest-invalid-utf8-row", fx: with(reg("| caf\xe9 | " + emptySHA256 + " |")), want: []string{"sha256 digest"}},
	}
}
