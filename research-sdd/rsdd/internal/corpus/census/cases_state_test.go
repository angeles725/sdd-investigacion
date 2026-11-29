package census

import (
	"os"
	"strings"
)

// The audit cross-check (--state): verdicts, the three input states, section scoping and token boundaries. The
// fixtures are those of the shell suite (tests/census-target.test.sh, cases 19-80), so every shell case has a
// byte-level twin here. The default target has three starred types of different counts, so the sorted list has a
// FIRST (.aaa, 7 files), a MIDDLE (.bbb, 6) and a LAST (.ccc, 5) row; .zzz (1 file) is not starred.

const (
	bt        = "`"
	noSection = "-NOSECTION-"
)

// mkst is the state file of the shell suite: a backlog, an iteration history and an optional Dismissed section.
func mkst(backlog, dismissed string) string {
	s := "# state\n\n## Gap-backlog\n\n" + backlog + "\n\n## Iteration history\n\nnotes\n"
	if dismissed != noSection {
		s += "\n## Dismissed file types\n\n" + dismissed + "\n"
	}
	return s
}

func targetXT() map[string]string {
	return merge(n("f", "aaa", 7), n("g", "bbb", 6), n("h", "ccc", 5), n("one", "zzz", 1))
}

func targetShort() map[string]string { // .c and .js: types of 1-2 characters
	return merge(n("a", "c", 5), n("b", "js", 5))
}

func targetComp() map[string]string { return merge(n("a", "gz", 5), n("b", "tar", 5)) }

func targetNoExt() map[string]string {
	m := map[string]string{}
	for _, i := range []string{"1", "2", "3", "4", "5"} {
		m["corpus/LICENSE"+i] = "x\n"
	}
	return m
}

// st is one case over a target and a state file.
func st(name string, target map[string]string, state string, extra ...string) ccase {
	return ccase{name: "xc-" + name, files: merge(target, map[string]string{"st.md": state}),
		args: append([]string{"@C@", "--state", "@T@/st.md"}, extra...)}
}

const irrelevant = "- .zzz — dismissed: irrelevant"

func stateCases() []ccase {
	xt := targetXT()
	cs := []ccase{
		st("19-all-named-ok", xt, mkst("| high | G1 Read the .aaa files | x |", "- .bbb — 6 files · 0.0 MB — dismissed: fixtures\n- .ccc — 5 files · 0.0 MB — dismissed: fixtures")),
		st("20-first-uncovered", xt, mkst("| high | G1 .bbb and .ccc | x |", irrelevant)),
		st("21-middle-uncovered", xt, mkst("| high | G1 .aaa and .ccc | x |", irrelevant)),
		st("22-last-uncovered", xt, mkst("| high | G1 .aaa and .bbb | x |", irrelevant)),
		st("23-all-uncovered", xt, mkst("| high | G1 nothing relevant | x |", irrelevant)),
		st("23b-single-starred-type", n("a", "txt", 5), mkst("| high | G1 .zzz | x |", irrelevant)),
		st("23c-single-starred-type-ok", n("a", "txt", 5), mkst("| high | G1 .txt | x |", irrelevant)),
		st("24-mention-outside-sections", xt, mkst("| high | G1 .aaa and .bbb | x |", irrelevant)+"\n## Blocked gaps\n\n.ccc was mentioned here only\n"),
		st("25-boundary-and-case", xt, mkst("| high | G1 .aaax xaaa .BBB .ccc | x |", irrelevant)),
		st("27-no-sections", xt, "# state\n\n## Coverage\n\nx\n"),
		st("28-no-dismissed-section", xt, mkst("| high | G1 .aaa .bbb .ccc | x |", noSection)),
		st("28b-only-dismissed-section", xt, "# state\n\n## Dismissed file types\n\n- .aaa, .bbb, .ccc — x\n"),
		st("29-no-starred", n("a", "txt", 1), mkst("| high | G1 .aaa | x |", irrelevant)),
		st("30-no-ext-uncovered", targetNoExt(), mkst("| high | G1 ext files | x |", irrelevant)),
		st("30b-no-ext-dismissed", targetNoExt(), mkst("| high | G1 x | x |", "- (no ext) — 5 files · 0.0 MB — dismissed: license texts")),
		st("30c-no-ext-case-insensitive", targetNoExt(), mkst("| high | G1 x | x |", "- (NO EXT) — dismissed")),
		st("30d-no-ext-in-backlog-prose", targetNoExt(), mkst("| high | G1 the (no ext) files | x |", irrelevant)),
		st("31-inherited", xt, mkst("| high | G1 x | x |", "- none — census inherited from parent corpus bootstrap (scoped focus; reads subset x already classified)")),
		st("31b-inherited-upper-case", xt, mkst("| high | G1 x | x |", "  - NONE — Census Inherited from the parent")),
		st("31c-inherited-no-bullet-dash", xt, mkst("| high | G1 x | x |", "none — census inherited")),
		st("31d-inherited-star-bullet", xt, mkst("| high | G1 x | x |", "* none — census inherited")),
		st("31e-inherited-without-stars", n("a", "txt", 1), mkst("| high | G1 x | x |", "- none — census inherited")),
		st("31f-inherited-hyphen-only", xt, mkst("| high | G1 x | x |", "- none - census inherited")),
		st("40-inherited-in-wrong-section", xt, mkst("- none — census inherited from parent corpus bootstrap (in the WRONG section)", irrelevant)),
		st("41-inherited-ascii-dashes", xt, mkst("| high | G1 x | x |", "- none -- census inherited from parent corpus bootstrap (scoped focus)")),
		st("42-headings-inside-comment", xt, "# state\n\n<!--\n## Gap-backlog\n## Dismissed file types\n- .aaa .bbb .ccc\n-->\n\n## Coverage\n\nx\n"),
		st("44-state-empty-file", xt, ""),
		st("44b-state-one-blank-line", xt, "\n"),
		st("44c-state-no-trailing-newline", xt, "## Gap-backlog\n.aaa .bbb .ccc"),
		st("44d-state-crlf", xt, "# state\r\n\r\n## Gap-backlog\r\n\r\n| high | G1 .aaa .bbb .ccc | x |\r\n\r\n## Dismissed file types\r\n\r\n- .zzz — x\r\n"),
		st("44e-state-crlf-heads", xt, "## Gap-backlog\r\n\r\n## Dismissed file types\r\n\r\n- aaa, bbb, ccc — dismissed\r\n"),
		st("46-compound-filename", xt, mkst("| high | G1 bundles/app.bbb .ccc and then .aaa.map | x |", irrelevant)),
	}
	// Cases 26 and 45: the state path is absent, a directory, a dangling link, unreadable, a pipe.
	cs = append(cs, ccase{name: "xc-26-state-absent", files: xt, args: []string{"@C@", "--state", "@T@/no-such-state.md"}},
		ccase{name: "xc-45-state-is-directory", files: merge(xt, map[string]string{"state-is-dir/": ""}), args: []string{"@C@", "--state", "@T@/state-is-dir"}},
		ccase{name: "xc-45b-state-dangling-symlink", files: xt, links: map[string]string{"dangling.md": "nowhere.md"}, args: []string{"@C@", "--state", "@T@/dangling.md"}},
		ccase{name: "xc-45c-state-symlink-to-file", files: merge(xt, map[string]string{"real.md": stateOK}), links: map[string]string{"link.md": "real.md"}, args: []string{"@C@", "--state", "@T@/link.md"}},
		ccase{name: "xc-45d-state-unreadable", files: merge(xt, map[string]string{"locked.md": stateOK}), modes: map[string]os.FileMode{"locked.md": 0}, args: []string{"@C@", "--state", "@T@/locked.md"}},
		ccase{name: "xc-45e-state-is-fifo", files: xt, fifos: []string{"p.fifo"}, args: []string{"@C@", "--state", "@T@/p.fifo"}},
		ccase{name: "xc-45f-no-state-flag", files: xt},
		ccase{name: "xc-45g-state-given-twice-last-wins", files: merge(xt, map[string]string{"a.md": stateOK, "b.md": mkst("x", irrelevant)}), args: []string{"@C@", "--state", "@T@/a.md", "--state", "@T@/b.md"}},
		ccase{name: "xc-45h-state-path-with-spaces", files: merge(xt, map[string]string{"my state.md": stateOK}), args: []string{"@C@", "--state", "@T@/my state.md"}},
	)
	return append(cs, stateBoundaryCases()...)
}

// stateBoundaryCases: token boundaries, claim forms and the Dismissed head grammar (shell cases 34-70).
func stateBoundaryCases() []ccase {
	xt := targetXT()
	sh, comp := targetShort(), targetComp()
	nl := func(lines ...string) string { return strings.Join(lines, "\n") }
	return []ccase{
		st("34-multiline-comment", xt, mkst(nl("<!-- template: list the file types you read,", "     e.g. .aaa .bbb", "     and .ccc -->", "| high | G1 nothing named | x |"), irrelevant)),
		st("35-inline-comment", xt, mkst("| high | G1 .aaa .bbb | x | <!-- .ccc -->", irrelevant)),
		st("36-fenced-block", xt, mkst(nl("| high | G1 .aaa .bbb | x |", "```", "- .ccc — 5 files — dismissed: example only", "```"), irrelevant)),
		st("36b-tilde-fence", xt, mkst(nl("| high | G1 .aaa .bbb | x |", "~~~", ".ccc", "~~~"), irrelevant)),
		st("36c-indented-fence", xt, mkst(nl("| high | G1 .aaa .bbb | x |", "   ```text", ".ccc", "   ```"), irrelevant)),
		st("36d-unclosed-fence", xt, mkst(nl("| high | G1 .aaa .bbb | x |", "```", ".ccc"), irrelevant)),
		st("36e-comment-open-inside-fence", xt, mkst(nl("| high | G1 .aaa .bbb | x |", "```", "<!-- open", "```", "still hidden .ccc", "-->", ".ccc after"), irrelevant)),
		st("37-filenames-in-prose", xt, mkst("| high | G1 see notes.aaa and RESEARCH-STATE.bbb and x.ccc.map | x |", irrelevant)),
		st("38-token-forms", xt, mkst("| high | G1 reads the .aaa. Also .bbb files; dir/ccc | x |", irrelevant)),
		st("38b-token-neighbours", xt, mkst("| high | G1 (.aaa) [.bbb] \".ccc\" | x |", irrelevant)),
		st("38c-token-after-hyphen", xt, mkst("| high | G1 non-.aaa pre-.bbb and a/.ccc | x |", irrelevant)),
		st("38d-token-before-comma-and-colon", xt, mkst("| high | G1 .aaa, .bbb: .ccc; | x |", irrelevant)),
		st("38e-token-underscore-neighbour", xt, mkst("| high | G1 _.aaa .bbb_ x_.ccc | x |", irrelevant)),
		st("38f-token-at-line-edges", xt, mkst(".aaa\n.bbb\n.ccc", irrelevant)),
		st("38g-compound-prefix-chain", xt, mkst("| high | G1 x.y.aaa .p.q.bbb a.ccc | x |", irrelevant)),
		st("38h-compound-after-dot-space", xt, mkst("| high | G1 .y.aaa .bbb.ccc .zzz.aaa | x |", irrelevant)),
		st("39-short-types-need-dot-bad", sh, mkst("| high | G1 a c b and js scripts, h | x |", irrelevant)),
		st("39-short-types-need-dot-ok", sh, mkst("| high | G1 .c sources | x |", "- .js — 5 files — dismissed: fixtures")),
		st("47-bare-words", xt, mkst("| high | G1 reads aaa and bbb files, also ccc | x |", irrelevant)),
		st("48-span-claims", xt, mkst("| high | G1 reads "+bt+"aaa"+bt+" and "+bt+"bbb"+bt+" plus "+bt+"dir/ccc"+bt+" | x |", irrelevant)),
		st("48b-span-short-types", sh, mkst("| high | G1 reads "+bt+"c"+bt+" and "+bt+"js"+bt+" | x |", irrelevant)),
		st("49-dismissed-heads", xt, mkst("- ccc — a backlog bullet with a bare head", "- aaa, bbb — dismissed: fixtures\n- parser ccc — dismissed? (ccc is not the head)")),
		st("50-head-forms", xt, mkst("| high | G1 x | x |", "- aaa/bbb: dismissed\n- **ccc** — dismissed")),
		st("51-compound-dotted", comp, mkst("| high | G1 unpack .tar.gz | x |", irrelevant)),
		st("51b-compound-filename", comp, mkst("| high | G1 unpack x.tar.gz | x |", irrelevant)),
		st("52-ticked-comment-opener", xt, "# state\n\n## Gap-backlog\n\n| high | G1 .aaa .bbb, write "+bt+"<!--"+bt+" to open a comment | x |\n\n## Dismissed file types\n\n- .ccc — dismissed: fixtures\n\n## Notes\n\nthe closer is -->\n"),
		st("53-unterminated-comment", xt, "# state\n\n## Gap-backlog\n\n| high | G1 .aaa .bbb | x |\n\n<!-- forgot to close\n\n## Dismissed file types\n\n- .ccc — dismissed: fixtures\n"),
		st("53b-unterminated-and-no-sections", xt, "# state\n\n<!-- never closed\n## Gap-backlog\n"),
		st("53c-unterminated-ok-verdict", xt, mkst("| high | G1 .aaa .bbb .ccc | x |", irrelevant)+"\n<!-- trailing\n"),
		st("53d-unterminated-in-fence", xt, mkst("| high | G1 .aaa .bbb .ccc | x |", irrelevant)+"\n```\n<!-- x\n```\n"),
		st("54-level-one-ends-section", xt, "# state\n\n## Gap-backlog\n\n| high | G1 .aaa .bbb | x |\n\n# Appendix\n\n.ccc mentioned here only\n"),
		st("55-level-one-ends-dismissed", xt, "# state\n\n## Gap-backlog\n\n| high | G1 x | x |\n\n## Dismissed file types\n\n- .zzz — dismissed: irrelevant\n\n# Appendix\n\n- none — census inherited from the parent corpus (elsewhere)\n"),
		st("56-span-filenames", xt, mkst("| high | G1 "+bt+"notes.aaa"+bt+" "+bt+"RESEARCH-STATE.bbb"+bt+" "+bt+"x.ccc.map"+bt+" | x |", irrelevant)),
		st("57-unpaired-backtick", xt, "# state\n\n## Gap-backlog\n\n| high | G1 .aaa it"+bt+"s odd <!-- template: .bbb .ccc --> | x |\n\n## Dismissed file types\n\n- .zzz — dismissed: irrelevant\n"),
		st("57b-three-backticks-on-a-line", xt, mkst("| high | G1 "+bt+"aaa"+bt+" "+bt+"bbb"+bt+" "+bt+"ccc <!-- .ccc --> | x |", irrelevant)),
		st("58-span-path-separator", xt, mkst("| high | G1 .bbb .ccc, dir "+bt+"aaa\\"+bt+" | x |", irrelevant)),
		st("59-span-hyphen", xt, mkst("| high | G1 .aaa .ccc, lib "+bt+"bbb-lib"+bt+" | x |", irrelevant)),
		st("60-span-words", xt, mkst("| high | G1 .aaa .bbb, run "+bt+"ccc -d"+bt+" and "+bt+"git log"+bt+" | x |", irrelevant)),
		st("61-span-lists", xt, mkst("| high | G1 "+bt+".aaa/.bbb"+bt+" and "+bt+"ccc, .zzz"+bt+" | x |", irrelevant)),
		st("61b-span-compound", comp, mkst("| high | G1 unpack "+bt+".tar.gz"+bt+" | x |", irrelevant)),
		st("62-head-compound", comp, mkst("| high | G1 x | x |", "- .tar.gz — 5 files — dismissed: archives")),
		st("63-head-dotless-compound", comp, mkst("| high | G1 x | x |", "- tar.gz — dismissed: archives\n- gz.tar — dismissed: archives")),
		st("64-head-prose-words", xt, mkst("| high | G1 .ccc | x |", "- **aaa files** — prose, not a list\n- bbb rotation — prose\n- A handful of .zzz files")),
		st("65-head-short-bare", sh, mkst("| high | G1 x | x |", "- js, c — dismissed: too short bare")),
		st("66-head-shapes-a", xt, mkst("| high | G1 x | x |", "- **aaa, bbb** — dismissed\n- ccc - dismissed with spaced hyphen")),
		st("66-head-shapes-b", xt, mkst("| high | G1 x | x |", "- aaa: dismissed\n- bbb/ccc")),
		st("67-span-slash-paths", xt, mkst("| high | G1 .aaa, dirs "+bt+"dir/bbb"+bt+" "+bt+"b/bbb"+bt+" "+bt+"x/ccc/y"+bt+" "+bt+"bin/sh"+bt+" | x |", irrelevant)),
		st("68-trailing-separators", xt, mkst("| high | G1 dirs "+bt+"aaa/"+bt+" and "+bt+"bbb,"+bt+" | x |", "- ccc/ — directory")),
		st("69-span-mixed-list", xt, mkst("| high | G1 .bbb .ccc, run "+bt+"aaa, pdf.js"+bt+" | x |", irrelevant)),
		st("70-span-dotted-slash", xt, mkst("| high | G1 "+bt+".aaa/.bbb"+bt+" "+bt+"ccc & zzz"+bt+" | x |", irrelevant)),
	}
}
