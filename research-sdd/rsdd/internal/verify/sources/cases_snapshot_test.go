package sources

import "os"

// LEVEL 5: web-snapshot integrity (registered = FAIL when not, cited = WARN when not).

func snapshotCases() []runCase {
	b := block("1", "see sources/web-snapshots/x.md")
	snap := func(extra m, rows ...string) fixture {
		f := m{"b-block1.md": b, "sources/web-snapshots/x.md": "page"}
		for k, v := range extra {
			f[k] = v
		}
		f["sources/SOURCES.md"] = reg(rows...)
		return fixture{files: f}
	}
	reg0 := row("web-snapshots/x.md", shaOf("page"), "B1")
	return []runCase{
		{name: "snap-registered-and-cited", fx: snap(nil, reg0), want: []string{"web-snapshots: 1 file(s) checked", "== exit 0 =="}},
		{name: "snap-orphan", fx: snap(nil), want: []string{"orphan-snapshot: sources/web-snapshots/x.md (in web-snapshots/ but not registered in SOURCES.md — provenance lost)", "== exit 1 =="}},
		{name: "snap-orphan-no-registry", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "p"}}, want: []string{"orphan-snapshot", "== exit 1 =="}},
		{name: "snap-registered-uncited", fx: fixture{files: m{"b-block1.md": "x\n", "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(row("web-snapshots/x.md", shaOf("page"), ""))}}, want: []string{"uncited-snapshot: sources/web-snapshots/x.md (registered but no block references it — dead weight?)", "== exit 0 =="}},
		{name: "snap-substring-is-not-registration", fx: snap(m{"sources/web-snapshots/report.md": "r"}, row("web-snapshots/annual-report.md", shaOf("r"), ""), reg0), want: []string{"orphan-snapshot: sources/web-snapshots/report.md"}},
		{name: "snap-root-form-registration", fx: snap(nil, row("sources/web-snapshots/x.md", shaOf("page"), "B1")), want: []string{"== exit 0 =="}},
		{name: "snap-root-form-only-one-prefix", fx: snap(nil, row("sources/sources/web-snapshots/x.md", shaOf("page"), "B1")), want: []string{"orphan-snapshot"}},
		{name: "snap-backticked-and-padded-key", fx: snap(nil, "|\t`web-snapshots/x.md` \t| doc | u | d | "+shaOf("page")+" | B1 |"), want: []string{"== exit 0 =="}},
		{name: "snap-key-with-spaces-inside-is-collapsed", fx: snap(m{"sources/web-snapshots/a b.md": "p"}, reg0, row("web-snapshots/a b.md", shaOf("p"), "")), want: []string{"orphan-snapshot: sources/web-snapshots/a b.md"}},
		{name: "snap-blank-inside-name-is-an-orphan", fx: snap(m{"sources/web-snapshots/ y.md": "p"}, reg0, row("web-snapshots/y.md", shaOf("p"), "")), want: []string{"orphan-snapshot: sources/web-snapshots/ y.md"}},
		{name: "snap-unicode-name", fx: snap(m{"sources/web-snapshots/ñandú/página.md": "p"}, reg0, row("web-snapshots/ñandú/página.md", shaOf("p"), "")), want: []string{"uncited-snapshot: sources/web-snapshots/ñandú/página.md"}},
		{name: "snap-nested-cited-relpath", fx: snap(m{"sources/web-snapshots/d/e/p.md": "p", "c-block2.md": "see web-snapshots/d/e/p.md\n"}, reg0, row("web-snapshots/d/e/p.md", shaOf("p"), "B2")), want: []string{"web-snapshots: 2 file(s)", "== exit 0 =="}},
		{name: "snap-cited-by-basename-is-not-cited", fx: snap(m{"sources/web-snapshots/d/p.md": "p", "c-block2.md": "see p.md\n"}, reg0, row("web-snapshots/d/p.md", shaOf("p"), "")), want: []string{"uncited-snapshot: sources/web-snapshots/d/p.md"}},
		{name: "snap-elided-citation", fx: snap(m{"sources/web-snapshots/example.com/page.md": "p", "c-block2.md": "see web-snapshots/...page.md\n"}, reg0, row("web-snapshots/example.com/page.md", shaOf("p"), "")), want: []string{"== exit 0 =="}},
		{name: "snap-elided-cited-nothing-matches", fx: snap(m{"sources/web-snapshots/example.com/page.md": "p", "c-block2.md": "see web-snapshots/...other.md\n"}, reg0, row("web-snapshots/example.com/page.md", shaOf("p"), "")), want: []string{"uncited-snapshot: sources/web-snapshots/example.com/page.md"}},
		{name: "snap-elided-degenerate-tail", fx: snap(m{"sources/web-snapshots/z.md": "p", "c-block2.md": "see web-snapshots/...md and web-snapshots/....md and web-snapshots/....\n"}, reg0, row("web-snapshots/z.md", shaOf("p"), "")), want: []string{"uncited-snapshot: sources/web-snapshots/z.md"}},
		{name: "snap-elided-tail-stops-at-paren-and-tick", fx: snap(m{"sources/web-snapshots/q.md": "p", "c-block2.md": "(see web-snapshots/...q.md) `web-snapshots/...zz.md`\n"}, reg0, row("web-snapshots/q.md", shaOf("p"), "")), want: []string{"== exit 0 =="}},
		{name: "snap-elided-name-with-leading-dot-ext", fx: snap(m{"sources/web-snapshots/n.md": "p", "c-block2.md": "web-snapshots/...x.y.md\n"}, reg0, row("web-snapshots/n.md", shaOf("p"), "")), want: []string{"uncited-snapshot: sources/web-snapshots/n.md"}},
		{name: "snap-elided-from-binary-block-ignored", fx: snap(m{"sources/web-snapshots/n.md": "p", "c-block2.md": "web-snapshots/...n.md\x00\n"}, reg0, row("web-snapshots/n.md", shaOf("p"), "")), want: []string{"uncited-snapshot: sources/web-snapshots/n.md"}},
		{name: "snap-cited-in-block-with-newline-name", fx: snap(m{"sources/web-snapshots/n.md": "p", "c\nblock2.md": "web-snapshots/n.md\n"}, reg0, row("web-snapshots/n.md", shaOf("p"), "")), want: []string{"== exit 0 =="}},
		{name: "snap-cited-in-dir-named-md", fx: snap(m{"sources/web-snapshots/n.md": "p", "d.md/any.txt": "web-snapshots/n.md\n"}, reg0, row("web-snapshots/n.md", shaOf("p"), "")), want: []string{"== exit 0 =="}},
		{name: "snap-unreadable-block-makes-grep-fail", fx: fixture{files: m{"b-block1.md": b, "u-block2.md": "x\n", "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(reg0)}, modes: map[string]os.FileMode{"u-block2.md": 0}},
			want: []string{"uncited-snapshot"}, unreadable: true},
		{name: "snap-dangling-md-link-makes-grep-fail", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(reg0)}, links: m{"gone.md": "nowhere"}}, want: []string{"uncited-snapshot"}},
		{name: "snap-no-md-files-at-all", fx: fixture{files: m{"sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(reg0)}}, want: []string{"uncited-snapshot"}},
		{name: "snap-symlinked-snapshot", fx: fixture{files: m{"b-block1.md": b, "real.txt": "page", "sources/SOURCES.md": reg(reg0)}, links: m{"sources/web-snapshots/x.md": "../../real.txt"}}, want: []string{"web-snapshot hashes: 1 verified"}, absent: []string{"web-snapshots: "}},
		{name: "snap-dir-is-a-regular-file", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots": "i am a file", "sources/SOURCES.md": reg(reg0)}}, want: []string{"orphan-snapshot: sources/web-snapshots"}},
		{name: "snap-several-in-directory-order", fx: snap(m{"sources/web-snapshots/a.md": "a", "sources/web-snapshots/b.md": "b", "sources/web-snapshots/c.md": "c"}, reg0), diffOnly: true},
		{name: "snap-first-middle-last-orphan", fx: snap(m{"sources/web-snapshots/m.md": "m"}, reg0), want: []string{"orphan-snapshot: sources/web-snapshots/m.md"}},
		{name: "snap-registered-key-escaped-pipe", fx: snap(m{"sources/web-snapshots/p|q.md": "p"}, reg0, `| web-snapshots/p\|q.md | doc | u | d | `+shaOf("p")+` | |`), want: []string{"uncited-snapshot: sources/web-snapshots/p|q.md"}},
		{name: "snap-registry-header-key-ignored", fx: snap(m{"sources/web-snapshots/File": "p"}, reg0), want: []string{"orphan-snapshot: sources/web-snapshots/File"}},
		{name: "snap-registry-unreadable", fx: fixture{files: m{"b-block1.md": b, "sources/web-snapshots/x.md": "page", "sources/SOURCES.md": reg(reg0)}, modes: map[string]os.FileMode{"sources/SOURCES.md": 0}}, want: []string{"orphan-snapshot"}, unreadable: true},
		{name: "snap-newline-name", fx: snap(m{"sources/web-snapshots/a\nb.md": "p"}, reg0, row("web-snapshots/a", shaOf("p"), "")), diffOnly: true},
		{name: "snap-registered-key-is-case-sensitive", fx: snap(m{"sources/web-snapshots/Up.md": "p"}, reg0, row("web-snapshots/up.md", shaOf("p"), "")), want: []string{"orphan-snapshot: sources/web-snapshots/Up.md"}},
	}
}
