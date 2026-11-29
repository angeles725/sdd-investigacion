package census

import (
	"fmt"
	"os"
)

// The histogram: extension rules, the thresholds, sort order with ties, sizes, and what the walk sees (names,
// symlinks, special files, .git, unreadable subtrees). Every file holds "x\n" unless a size is given.

func treeCases() []ccase {
	var cs []ccase
	add := func(c ccase) { cs = append(cs, c) }
	one := func(paths ...string) map[string]string {
		m := map[string]string{}
		for _, p := range paths {
			m["corpus/"+p] = "x\n"
		}
		return m
	}
	// Input states of CLAUDE.md section 7.
	add(ccase{name: "state-empty-dir"})
	add(ccase{name: "state-only-empty-dirs", files: map[string]string{"corpus/a/": "", "corpus/b/c/": ""}})
	add(ccase{name: "state-single-file", files: one("a.txt")})
	add(ccase{name: "state-no-match-below-thresholds", files: merge(n("a", "txt", 4), n("b", "md", 1))})
	add(ccase{name: "state-all-starred", files: merge(n("a", "txt", 5), n("b", "md", 6))})
	// Extension grammar.
	add(ccase{name: "ext-case-folded", files: one("a.PDF", "b.pdf", "c.Pdf", "d.pDF", "e.PDF")})
	add(ccase{name: "ext-no-ext-forms", files: one("Makefile", "README", ".bashrc", ".gitignore", "a.", "b.c.", "x..")})
	add(ccase{name: "ext-leading-dot-and-second-dot", files: one(".a.b", "..foo", "...bar", ".x.", "a.b.c")})
	add(ccase{name: "ext-blank-and-symbols", files: one("a. ", "b.-x", "c.a b", "d. ")})
	add(ccase{name: "ext-longer-than-16", files: one("a.abcdefghijklmnopqrstuvwxyz", "b.abcdefghijklmnop", "c.abcdefghijklmnopq")})
	add(ccase{name: "ext-star-names", files: one("a.*", "b.?", "c.[x]", "d.a|b", "e.a&b", "f.a\\b")})
	add(ccase{name: "ext-multiple-dirs-same-ext", files: one("a/b/c.txt", "d/e.txt", "f.txt", "g/h/i/j.TXT")})
	add(ccase{name: "ext-dir-with-dot-not-counted-as-file", files: map[string]string{"corpus/x.dir/y": "x"}})
	add(ccase{name: "ext-leading-tab-and-spaces-in-names", files: one("a  b.txt", " lead.txt", "t\tab.txt", "two  sp.x  y")})
	// Sort order: count descending, ties by the whole row in reverse byte order.
	add(ccase{name: "sort-ties-first-middle-last", files: merge(n("a", "aaa", 3), n("b", "bbb", 3), n("c", "ccc", 3), n("d", "ddd", 7), n("e", "eee", 1))})
	add(ccase{name: "sort-ties-with-no-ext", files: merge(n("a", "txt", 2), one("Makefile", "LICENSE"), n("b", "zip", 2))})
	add(ccase{name: "sort-ties-punctuation-and-case", files: one("a.b-c", "b.b_c", "c.bc", "d.b.c", "e.b9", "f.bB")})
	add(ccase{name: "sort-ties-prefix-extensions", files: one("a.c", "b.ca", "c.cab", "d.c1", "e.c-")})
	add(ccase{name: "sort-ties-long-extensions", files: one("a.abcdefghijklmnopq", "b.abcdefghijklmnopr", "c.abcdefghijklmnop", "d.abcdefghijklmnopqa")})
	add(ccase{name: "sort-count-then-size-tiebreak", files: merge(n("a", "txt", 2), n("b", "md", 2)), sparse: map[string]int64{"corpus/big.txt": 3 << 19}})
	// Sizes and the MB threshold.
	add(ccase{name: "size-exactly-1mb-stars", sparse: map[string]int64{"corpus/a.iso": 1 << 20}})
	add(ccase{name: "size-one-byte-below-1mb", sparse: map[string]int64{"corpus/a.bin": 1<<20 - 1}})
	add(ccase{name: "size-aggregate-crosses-1mb", sparse: map[string]int64{"corpus/a.bin": 700000, "corpus/b.bin": 400000}})
	add(ccase{name: "size-zero-bytes", files: map[string]string{"corpus/a.txt": "", "corpus/b.txt": ""}})
	add(ccase{name: "size-rounding-halves", sparse: map[string]int64{"corpus/a.aa": 52428, "corpus/b.bb": 52429, "corpus/c.cc": 78643, "corpus/d.dd": 78644, "corpus/e.ee": 157286, "corpus/f.ff": 5 << 19}})
	add(ccase{name: "size-over-4gib-sparse", sparse: map[string]int64{"corpus/a.img": 5 << 30, "corpus/b.img": 3<<30 + 12345}})
	add(ccase{name: "size-many-small-aggregate", files: n("f", "log", 40)})
	// The walk: .git exclusion, symlinks, special files, hard links.
	add(ccase{name: "walk-git-dir-excluded", files: one(".git/objects/abc123", ".git/config", "real.txt")})
	add(ccase{name: "walk-git-nested-excluded", files: one("a/.git/x", "a/b/.git/c/d.txt", "a/real.txt")})
	add(ccase{name: "walk-git-lookalikes-counted", files: one(".git", ".github/ci.yml", ".gitignore", "a/.gitmodules", "x.git/y.txt", "git/z.txt", ".git.d/q.txt")})
	add(ccase{name: "walk-git-file-gitlink-counted", files: one("sub/.git", "sub/a.txt")})
	add(ccase{name: "walk-target-under-dot-git", files: map[string]string{".git/c/a.txt": "x"}, args: []string{"@T@/.git/c"}})
	add(ccase{name: "walk-target-is-dot-git-relative", files: map[string]string{"corpus/.git/a.txt": "x", "corpus/.git/b/c.txt": "x"}, cwd: "corpus", args: []string{".git"}})
	add(ccase{name: "walk-target-dot-git-parent", files: map[string]string{"corpus/.git/a.txt": "x", "corpus/z.txt": "x"}, cwd: "corpus", args: []string{"."}})
	add(ccase{name: "walk-symlink-to-file-not-counted", files: one("a.txt"), links: map[string]string{"corpus/l.txt": "a.txt", "corpus/dangling.txt": "nowhere"}})
	add(ccase{name: "walk-symlink-to-dir-not-followed", files: one("real/a.txt", "real/b.txt"), links: map[string]string{"corpus/link": "real", "corpus/up": ".."}})
	add(ccase{name: "walk-symlink-loop", files: one("a.txt"), links: map[string]string{"corpus/loop": "loop", "corpus/a/b": "../a"}})
	add(ccase{name: "walk-target-is-symlink-to-dir", files: map[string]string{"real/a.txt": "x"}, links: map[string]string{"link": "real"}, args: []string{"@T@/link"}})
	add(ccase{name: "walk-target-symlink-trailing-slash", files: map[string]string{"real/a.txt": "x"}, links: map[string]string{"link": "real"}, args: []string{"@T@/link/"}})
	add(ccase{name: "walk-fifo-and-socket-like-not-counted", files: one("a.txt"), fifos: []string{"corpus/p.fifo"}})
	add(ccase{name: "walk-hardlink-counted-twice", files: one("a.txt"), hardlinks: map[string]string{"corpus/b.txt": "corpus/a.txt"}})
	add(ccase{name: "walk-deep-tree", files: one("a/b/c/d/e/f/g/h/i/j/k/l.txt", "a/b/c/d/e/f/g/h/i/j/m.txt")})
	add(ccase{name: "walk-hidden-dirs-counted", files: one(".hidden/a.txt", ".hidden/.b/c.txt")})
	// Names: spaces, newlines (awk splits the find stream on them), control and non-ASCII bytes.
	add(ccase{name: "names-spaces", files: one("a folder/big report.iso", "x y/z w.txt")})
	add(ccase{name: "names-newline-splits-the-record", files: one("a/nl\nname.txt", "b.txt")})
	add(ccase{name: "names-newline-leading-blank-record", files: one("nl\n .txt", "z.txt")})
	add(ccase{name: "names-newline-empty-record", files: one("nl\n\nx.txt", "y.txt")})
	add(ccase{name: "names-newline-numeric-record", files: one("a\n123 b.c", "d.e")})
	add(ccase{name: "names-newline-size-like-records", files: one("a\n+inf x.y", "b\n1e3 z.w", "c\n0x10 q.r", "d\n-5 s.t", "e\n+nan u.v", "f\n-inf m.n", "g\n-nan o.p", "h\n1e999 j.k", "i\n.5 l.l")})
	add(ccase{name: "names-newline-in-directory", files: one("d\nir/a.txt", "d\nir/b.md")})
	add(ccase{name: "names-newline-ext-position", files: one("a.t\nxt", "b.t\n")})
	add(ccase{name: "names-tab-inside-ext", files: one("a.b\tc", "d.e\tf")})
	add(ccase{name: "names-carriage-return", files: one("a.txt\r", "b.md\r\r")})
	add(ccase{name: "names-non-ascii-ext-lower", files: one("a.é", "b.É", "c.ñandú", "d.ÑANDÚ", "e.中文", "f.Ω", "g.ω")})
	add(ccase{name: "names-non-ascii-padding", files: merge(one("a.ééééééééé", "b.中文中文中文中文", "c.abcdefghijklmnop"), n("z", "txt", 9))})
	add(ccase{name: "names-invalid-utf8", files: one("a.\xff", "b.\xe9\xe9", "c.ab\xc3", "d.\xff\xfe", "\xff.txt")})
	add(ccase{name: "names-invalid-utf8-case", files: one("a.\xc3\x89", "b.\xc3\xa9", "c.\xe9")})
	add(ccase{name: "names-bidi-and-combining", files: one("a.é", "b.\u202etxt", "c. x", "d.x y")})
	add(ccase{name: "names-glob-and-shell-chars", files: one("a b$c.txt", "$(touch x).md", "`id`.sh", "*.c", "[x].d", "q\"uote.e", "a'b.f")})
	add(ccase{name: "names-very-long-name", files: one(fmt.Sprintf("%0200d.txt", 1), fmt.Sprintf("a.%0100d", 2))})
	// Unreadable subtrees: the warning counts what find reported on stderr.
	add(ccase{name: "unreadable-locked-dir", files: one("open/visible.txt", "locked/hidden.mdb"), modes: map[string]os.FileMode{"corpus/locked": 0}})
	add(ccase{name: "unreadable-read-only-dir", files: one("ro/a.txt", "ro/b.md", "ro/deep/c.txt"), modes: map[string]os.FileMode{"corpus/ro": 0o444}})
	add(ccase{name: "unreadable-execute-only-dir", files: one("xo/a.txt", "xo/b.md"), modes: map[string]os.FileMode{"corpus/xo": 0o111}})
	add(ccase{name: "unreadable-nested-and-many", files: one("a/l1/x.txt", "a/l2/y.txt", "b/l3/z.txt", "ok.txt"),
		modes: map[string]os.FileMode{"corpus/a/l1": 0, "corpus/a/l2": 0, "corpus/b/l3": 0, "corpus/b": 0o555}})
	add(ccase{name: "unreadable-inside-git-still-counted", files: one(".git/locked/x", "a.txt"), modes: map[string]os.FileMode{"corpus/.git/locked": 0}})
	add(ccase{name: "unreadable-name-with-newline", files: one("lo\nck/x.txt", "a.txt"), modes: map[string]os.FileMode{"corpus/lo\nck": 0}})
	add(ccase{name: "unreadable-target-itself", files: one("a.txt"), modes: map[string]os.FileMode{"corpus": 0}})
	add(ccase{name: "unreadable-target-read-only", files: one("a.txt", "b/c.md"), modes: map[string]os.FileMode{"corpus": 0o444, "corpus/b": 0o444}})
	add(ccase{name: "unreadable-with-state", files: merge(one("locked/h.mdb", "a.txt"), map[string]string{"st.md": stateOK}),
		modes: map[string]os.FileMode{"corpus/locked": 0}, args: []string{"@C@", "--state", "@T@/st.md"}})
	return cs
}
