package parity

// relCases run with the box as the working directory and relative arguments, so they are sequential: the header names
// the last path element, which for ".", ".." and a trailing slash is the interesting part.
func relCases() []dcase {
	files := func() map[string]string {
		return map[string]string{"tokens.css": "#111111 #222222\n", "corpus/proj-block1.md": "#111111\n", "corpus/proj-block2.md": "#222222\n", "sub/": ""}
	}
	r := func(name string, f map[string]string, args ...string) dcase {
		return dcase{name: name, files: f, args: args, rel: true}
	}
	return []dcase{
		r("rel/dir", files(), "tokens.css", "corpus"),
		r("rel/dir-slash", files(), "tokens.css", "corpus/"),
		r("rel/dir-dot-slash", files(), "./tokens.css", "./corpus/"),
		r("rel/dot-block-no-blocks", files(), "tokens.css", "."),
		r("rel/missing-deliverable", files(), "nope.css", "corpus"),
		r("rel/missing-block", files(), "tokens.css", "nope"),
		r("rel/block-is-the-deliverable", files(), "tokens.css", "tokens.css"),
		r("rel/dir-with-dot-blocks", map[string]string{"tokens.css": "#111111\n", "p-block1.md": "#111111\n"}, "tokens.css", "."),
		r("rel/newline-names-relative", map[string]string{"tokens.css": "#111111\n", "co/x\np-block1.md": "#111111\n", "p-block1.md": "#222222\n"}, "tokens.css", "co"),
	}
}
