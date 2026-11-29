package sources

import "os"

// Usage errors and the resolution of the corpus root.

func layoutCases() []runCase {
	b1 := block("1", "## 1.1 [CERT] file.c:10 — local claim.")
	doc := block("1", "## 1.1 [CERT-doc] sources/ds.pdf §1 — cites a datasheet.")
	return []runCase{
		{name: "usage-no-args", args: []string{}},
		{name: "usage-empty-arg", args: []string{""}},
		{name: "usage-missing-dir", args: []string{"{D}/nope"}},
		{name: "usage-a-file", fx: fixture{files: m{"f.md": "x"}}, args: []string{"{D}/f.md"}},
		{name: "extra-args-ignored", fx: fixture{files: m{"g-block1.md": b1}}, args: []string{"{D}", "{D}/nope"}, want: []string{"== verify-sources: c =="}},
		{name: "empty-dir", fx: fixture{files: m{}}, want: []string{"[CERT-doc] 0", "all sources/ paths"}},
		{name: "flat-clean", fx: fixture{files: m{"g-block1.md": b1}}, want: []string{"== exit 0 =="}},
		{name: "subdir-corpus", fx: fixture{files: m{"corpus/g-block1.md": doc, "corpus/sources/ds.pdf": "", "corpus/sources/SOURCES.md": reg(row("ds.pdf", "abcd1234", "B1"))}},
			want: []string{"-- corpus root: corpus/ (blocks in a subdir)", "registered data rows: 1"}},
		{name: "subdir-unregistered-fails", fx: fixture{files: m{"corpus/g-block1.md": doc}}, want: []string{"is MISSING", "== exit 1 =="}},
		{name: "flat-wins-over-notes", fx: fixture{files: m{"n-block1.md": b1, "notes/bloque2.md": doc}}, want: []string{"[CERT-doc] 0"}},
		{name: "notes-only-descends", fx: fixture{files: m{"notes/bloque2.md": doc}}, want: []string{"-- corpus root: notes/", "is MISSING"}},
		{name: "tie-lexical-first", fx: fixture{files: m{"a/x-block1.md": doc, "b/x-block1.md": b1}}, want: []string{"-- corpus root: a/"}},
		{name: "tie-lexical-last", fx: fixture{files: m{"b/x-block1.md": b1, "a/x-block1.md": doc}}, want: []string{"-- corpus root: a/"}},
		{name: "shallowest-wins", fx: fixture{files: m{"q/z-block1.md": doc, "a/b/x-block1.md": b1}}, want: []string{"-- corpus root: q/"}},
		{name: "depth-three-found", fx: fixture{files: m{"a/b/x-block1.md": doc}}, want: []string{"-- corpus root: a/b/"}},
		{name: "depth-four-not-found", fx: fixture{files: m{"a/b/c/x-block1.md": doc}}, want: []string{"[CERT-doc] 0"}},
		{name: "git-dir-excluded", fx: fixture{files: m{".git/x-block1.md": doc, "s/y-block1.md": b1}}, want: []string{"-- corpus root: s/"}},
		{name: "git-only-excluded", fx: fixture{files: m{".git/x-block1.md": doc}}, want: []string{"[CERT-doc] 0"}},
		{name: "template-excluded", fx: fixture{files: m{"t-block1.template.md": doc, "s/y-block1.md": b1}}, want: []string{"-- corpus root: s/"}},
		{name: "template-only-still-a-markdown-file", fx: fixture{files: m{"t-block1.template.md": doc}}, want: []string{"[CERT-doc] 1"}},
		{name: "names-fold-case", fx: fixture{files: m{"k/X-BLOCK1.MD": doc}}, want: []string{"-- corpus root: k/"}},
		{name: "bloque-name", fx: fixture{files: m{"k/x-Bloque2.md": doc}}, want: []string{"-- corpus root: k/"}},
		{name: "block-name-needs-md", fx: fixture{files: m{"k/x-block1.txt": doc}}, want: []string{"[CERT-doc] 0"}},
		{name: "md-alone-is-no-block", fx: fixture{files: m{"k/block": doc, "k/.md": doc}}, want: []string{"[CERT-doc] 0"}},
		{name: "block-symlink-is-no-root-block", fx: fixture{files: m{"real.txt": doc, "s/y-block1.md": doc}, links: m{"x-block1.md": "real.txt"}}, want: []string{"-- corpus root: s/"}},
		{name: "target-trailing-slash", fx: fixture{files: m{"corpus/g-block1.md": doc}}, args: []string{"{D}/"}, want: []string{"is MISSING"}},
		{name: "target-double-slash", fx: fixture{files: m{"corpus/g-block1.md": doc}}, args: []string{"{D}//"}, want: []string{"is MISSING"}},
		{name: "target-symlink", fx: fixture{files: m{"corpus/g-block1.md": doc}}, args: []string{"{L}"}, want: []string{"== verify-sources: ln =="}},
		{name: "target-symlink-flat", fx: fixture{files: m{"g-block1.md": doc}}, args: []string{"{L}"}, want: []string{"[CERT-doc] 1", "is MISSING"}},
		{name: "target-symlink-slash", fx: fixture{files: m{"corpus/g-block1.md": doc}}, args: []string{"{L}/"}, want: []string{"-- corpus root"}},
		{name: "name-with-space", fx: fixture{files: m{"my corpus/g block-block1.md": doc}}, want: []string{"-- corpus root: my corpus/"}},
		{name: "name-with-unicode", fx: fixture{files: m{"corpús ñandú/g-block1.md": doc}}, want: []string{"-- corpus root: corpús ñandú/"}},
		{name: "name-with-newline", fx: fixture{files: m{"a\nb/x-block1.md": doc, "z/y-block1.md": b1}}, diffOnly: true},
		{name: "newline-name-alone", fx: fixture{files: m{"a\nb/x-block1.md": doc}}, diffOnly: true},
		{name: "name-with-tab-tie", fx: fixture{files: m{"a\tb/x-block1.md": doc, "a/x-block1.md": b1}}, diffOnly: true},
		{name: "unlistable-subdir", fx: fixture{files: m{"p/x-block1.md": doc, "q/y-block1.md": b1}, modes: map[string]os.FileMode{"p": 0}}, unreadable: true, diffOnly: true},
		{name: "unreadable-target", fx: fixture{files: m{"x-block1.md": doc}, modes: map[string]os.FileMode{".": 0}}, unreadable: true, diffOnly: true},
	}
}
