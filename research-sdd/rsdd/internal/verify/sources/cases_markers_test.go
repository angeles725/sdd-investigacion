package sources

import "os"

// LEVEL 1: how many blocks use a preserved-source marker in their body (not in the header legend).

func markerCases() []runCase {
	body := "## 1.1 [CERT-a] the datasheet asserts Vcc=3.3V.\n"
	return []runCase{
		{name: "marker-legend-only", fx: fixture{files: m{"l-block1.md": "# B\n" + legend + "## 1.1 [CERT] file.c:10 — local.\n"}},
			want: []string{"[CERT-doc] 0 · [CERT-a] 0 · [CERT-web] 0", "== exit 0 =="}},
		{name: "marker-real-body-cite", fx: fixture{files: m{"l-block1.md": "# B\n" + legend + body}},
			want: []string{"[CERT-a] 1", "SOURCES.md is MISSING", "== exit 1 =="}},
		{name: "marker-no-fence-counts-whole-file", fx: fixture{files: m{"l-block1.md": "# B\n> [CERT-a] = legend line\n\n## 1.1 text\n"}},
			want: []string{"[CERT-a] 1"}},
		{name: "marker-fence-after-heading-ignored", fx: fixture{files: m{"l-block1.md": "# B\n> [CERT-doc] legend\n## 1 heading\n---\n[CERT-web] x\n"}},
			want: []string{"[CERT-doc] 1", "[CERT-web] 1"}},
		{name: "marker-heading-needs-space", fx: fixture{files: m{"l-block1.md": "# B\n> legend [CERT-a]\n##x\n---\n[CERT-web] after\n"}},
			want: []string{"[CERT-a] 0", "[CERT-web] 1"}},
		{name: "marker-bare-hashes-no-heading", fx: fixture{files: m{"l-block1.md": "# B\n> legend [CERT-a]\n##\n---\n[CERT-web] after\n"}},
			want: []string{"[CERT-a] 0", "[CERT-web] 1"}},
		{name: "marker-heading-unicode-space", fx: fixture{files: m{"l-block1.md": "# B\n> legend [CERT-a]\n##\u2003x\n---\n[CERT-web] after\n"}},
			want: []string{"[CERT-a] 1", "[CERT-web] 1"}},
		{name: "marker-heading-nbsp-is-no-space", fx: fixture{files: m{"l-block1.md": "# B\n> legend [CERT-a]\n##\u00a0x\n---\n[CERT-web] after\n"}},
			want: []string{"[CERT-a] 0", "[CERT-web] 1"}},
		{name: "marker-fence-before-quote", fx: fixture{files: m{"l-block1.md": "# B\n---\n> [CERT-a] legend\n\n---\n[CERT-web] w\n"}},
			want: []string{"[CERT-a] 0", "[CERT-web] 1"}},
		{name: "marker-fence-trailing-blanks", fx: fixture{files: m{"l-block1.md": "# B\n> [CERT-a] legend\n---  \t \n[CERT-web] w\n"}},
			want: []string{"[CERT-a] 0", "[CERT-web] 1"}},
		{name: "marker-fence-crlf", fx: fixture{files: m{"l-block1.md": "# B\r\n> [CERT-a] legend\r\n---\r\n[CERT-web] w\r\n"}},
			want: []string{"[CERT-a] 0", "[CERT-web] 1"}},
		{name: "marker-fence-with-text-is-no-fence", fx: fixture{files: m{"l-block1.md": "# B\n> [CERT-a] legend\n--- x\n[CERT-web] w\n"}},
			want: []string{"[CERT-a] 1"}},
		{name: "marker-quote-indented-and-tabbed", fx: fixture{files: m{"l-block1.md": "# B\n \t> [CERT-doc] legend\n---\nbody\n"}},
			want: []string{"[CERT-doc] 0"}},
		{name: "marker-first-fence-wins", fx: fixture{files: m{"l-block1.md": "# B\n> q\n---\n[CERT-a] one\n---\n"}},
			want: []string{"[CERT-a] 1"}},
		{name: "marker-with-nul-between-parts", fx: fixture{files: m{"l-block1.md": "# B\n[CERT\x00-doc] split by NUL\n"}},
			want: []string{"[CERT-doc] 1"}},
		{name: "marker-files-first-middle-last", fx: fixture{files: m{
			"a-block1.md": "# 1\n[CERT-doc] x\n", "b-block2.md": "# 2\nplain\n", "c-block3.md": "# 3\n[CERT-doc] y [CERT-a] z\n", "d-block4.md": "# 4\n[CERT-doc]\n"}},
			want: []string{"[CERT-doc] 3 · [CERT-a] 1"}},
		{name: "marker-single-file", fx: fixture{files: m{"only-block1.md": "[CERT-web] w\n"}}, want: []string{"[CERT-web] 1"}},
		{name: "marker-counts-each-file-once", fx: fixture{files: m{"a-block1.md": "[CERT-doc] [CERT-doc] [CERT-doc]\n"}}, want: []string{"[CERT-doc] 1"}},
		{name: "marker-other-md-file-counts", fx: fixture{files: m{"a-block1.md": "x\n", "README.md": "[CERT-doc] in a readme\n"}}, want: []string{"[CERT-doc] 1"}},
		{name: "marker-hidden-md-ignored", fx: fixture{files: m{"a-block1.md": "x\n", ".hidden.md": "[CERT-doc]\n"}}, want: []string{"[CERT-doc] 0"}},
		{name: "marker-non-md-ignored", fx: fixture{files: m{"a-block1.md": "x\n", "notes.txt": "[CERT-doc]\n", "UP.MD": "[CERT-doc]\n"}}, want: []string{"[CERT-doc] 0"}},
		{name: "marker-dir-named-md-skipped", fx: fixture{files: m{"a-block1.md": "x\n", "d.md/in.md": "[CERT-doc]\n"}}, want: []string{"[CERT-doc] 0"}},
		{name: "marker-symlinked-md-counts", fx: fixture{files: m{"a-block1.md": "x\n", "real.txt": "[CERT-doc]\n"}, links: m{"ln.md": "real.txt"}}, want: []string{"[CERT-doc] 1"}},
		{name: "marker-dangling-md-link", fx: fixture{files: m{"a-block1.md": "[CERT-doc]\n"}, links: m{"gone.md": "nowhere"}}, want: []string{"[CERT-doc] 1"}},
		{name: "marker-unreadable-block", fx: fixture{files: m{"a-block1.md": "[CERT-doc]\n", "b-block2.md": "[CERT-doc]\n"}, modes: map[string]os.FileMode{"a-block1.md": 0}},
			want: []string{"[CERT-doc] 1"}, unreadable: true},
		{name: "marker-invalid-utf8-block", fx: fixture{files: m{"a-block1.md": "caf\xe9 [CERT-doc]\n"}}, want: []string{"[CERT-doc] 1"}},
		{name: "marker-empty-block", fx: fixture{files: m{"a-block1.md": ""}}, want: []string{"[CERT-doc] 0"}},
		{name: "marker-cr-only-lines", fx: fixture{files: m{"a-block1.md": "# B\r> q\r---\r[CERT-doc]\r"}}, want: []string{"[CERT-doc] 1"}},
		{name: "marker-no-final-newline", fx: fixture{files: m{"a-block1.md": "# B\n> q\n---\n[CERT-doc]"}}, want: []string{"[CERT-doc] 1"}},
	}
}
