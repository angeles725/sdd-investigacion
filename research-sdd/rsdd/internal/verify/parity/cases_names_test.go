package parity

// utf8 marks a case whose legacy answer depends on the locale: grep's [[:alnum:]] and [^/] follow it, the Go command
// is locale-independent (the C-locale class of lib/block-files.sh, the one core/kit pins).
func utf8(c dcase) dcase { c.utf8 = true; return c }

// nameCases: names with a newline, spaces, a leading dot or non-ASCII text - in the block set and in the header.
func nameCases() []dcase {
	d := func(name string, files map[string]string, args ...string) dcase {
		if len(args) == 0 {
			args = []string{dArg, cArg}
		}
		return mk(name, files, args...)
	}
	two := "#111111 #222222\n"
	return []dcase{
		d("names/newline-in-block-name", corpus(two, map[string]string{"pre\nproj-block1.md": "#111111\n"})),
		d("names/newline-inside-block-name", corpus(two, map[string]string{"proj-block1.md\nz.md": "#111111\n", "q-block2.md": "#222222\n"})),
		d("names/newline-then-bare-block-name", corpus(two, map[string]string{"x\ny-block1.md": "#111111\n", "q-block2.md": "#222222\n"})),
		d("names/newline-name-not-ending-md", corpus(two, map[string]string{"proj-block1.md\nz": "#111111\n", "q-block2.md": "#222222\n"})),
		d("names/newline-only-noise", corpus(two, map[string]string{"a\nb.md": "#111111\n"})),
		d("names/newline-in-deliverable-name", map[string]string{"tok\nens.css": "#111111\n", "b-block1.md": "#111111\n"}, "{R}/tok\nens.css", "{R}/b-block1.md"),
		d("names/trailing-newline-deliverable-name", map[string]string{"tokens.css\n": "#111111\n", "b-block1.md": "#111111\n"}, "{R}/tokens.css\n", "{R}/b-block1.md"),
		d("names/trailing-newline-block-dir-name", map[string]string{"tokens.css": "#111111\n", "co\n/p-block1.md": "#111111\n"}, dArg, "{R}/co\n"),
		d("names/spaces-and-unicode-deliverable", map[string]string{"mi paleta ñ.css": "#111111\n", "b-block1.md": "#111111\n"}, "{R}/mi paleta ñ.css", "{R}/b-block1.md"),
		d("names/glob-characters", map[string]string{"t[1]*.css": "#111111\n", "c*/p-block1.md": "#111111\n"}, "{R}/t[1]*.css", "{R}/c*"),
		d("names/shell-metacharacters", map[string]string{"a;b $x `y`.css": "#111111\n", "b-block1.md": "#111111\n"}, "{R}/a;b $x `y`.css", "{R}/b-block1.md"),
		utf8(d("names/non-ascii-slug", corpus(two, map[string]string{"proj-block1-é.md": "#111111\n", "q-block2.md": "#222222\n"}))),
		utf8(d("names/high-byte-prefix", corpus(two, map[string]string{"\xff\xfe-block1.md": "#111111\n", "q-block2.md": "#222222\n"}))),
		d("names/utf8-prefix", corpus(two, map[string]string{"ñandú-block1.md": "#111111\n", "q-block2.md": "#222222\n"})),
	}
}
