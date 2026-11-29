package parity

// corpus is a deliverable at the box root and a directory of block files under corpus/.
func corpus(deliverable string, blocks map[string]string) map[string]string {
	m := map[string]string{"tokens.css": deliverable, "corpus/": ""}
	for n, b := range blocks {
		m["corpus/"+n] = b
	}
	return m
}

const cArg = "{R}/corpus"

// blockCases: how a block DIRECTORY resolves to its canonical block files.
func blockCases() []dcase {
	d := func(name string, files map[string]string, args ...string) dcase {
		if len(args) == 0 {
			args = []string{dArg, cArg}
		}
		return mk(name, files, args...)
	}
	canon := map[string]string{
		"proj-block1.md": "a #111111\n", "proj-bloque2.md": "b #222222\n", "proj-block3-suffix.md": "c #333333\n",
		"p-block4-a_b-c.md": "d #444444\n", "my-proj-block5.md": "e #555555\n", "x-block006.md": "f #666666\n",
	}
	decoys := map[string]string{
		"blocked-notes.md": "#d00001\n", "block12.md": "#d00002\n", "Proj-Block1.md": "#d00003\n", "proj-block.md": "#d00004\n",
		"proj-block1.txt": "#d00005\n", "proj-block1.md.bak": "#d00006\n", "proj-block1.template.md": "#d00007\n",
		"proj-block1x.md": "#d00008\n", "x-block1-.md": "#d00009\n", "-block1.md": "#d0000a\n", "proj-BLOCK2.md": "#d0000b\n",
	}
	withDecoys := func(real map[string]string) map[string]string {
		m := map[string]string{}
		for k, v := range real {
			m[k] = v
		}
		for k, v := range decoys {
			m[k] = v
		}
		return m
	}
	all := "#111111 #222222 #333333 #444444 #555555 #666666\n"
	return []dcase{
		d("blocks/canonical-forms-union", corpus(all, canon)),
		d("blocks/canonical-drift", corpus(all+"#999999\n", canon)),
		d("blocks/single-block-first", corpus("#111111\n", map[string]string{"a-block1.md": "#111111\n"})),
		d("blocks/decoys-do-not-inject", corpus("#111111 #d00001 #d00002 #d00003 #d00004\n", withDecoys(map[string]string{"proj-block1.md": "#111111\n"}))),
		d("blocks/decoys-every-one", corpus("#d00001 #d00003 #d00005 #d00007 #d00009 #d0000b #d0000a\n", withDecoys(map[string]string{"proj-block1.md": "#111111\n"}))),
		d("blocks/only-decoys", corpus("#111111\n", decoys)),
		d("blocks/empty-dir", map[string]string{"tokens.css": "#111111\n", "corpus/": ""}),
		d("blocks/dir-no-markdown", corpus("#111111\n", map[string]string{"notes.txt": "#111111\n", "block1.txt": "#111111\n"})),
		d("blocks/nested-only", map[string]string{"tokens.css": "#111111\n", "corpus/sub/proj-block1.md": "#111111\n"}),
		d("blocks/nested-ignored", map[string]string{"tokens.css": "#111111 #222222\n", "corpus/proj-block1.md": "#111111\n", "corpus/sub/proj-block2.md": "#222222\n"}),
		d("blocks/hidden-file", corpus("#111111\n", map[string]string{".proj-block1.md": "#111111\n"})),
		d("blocks/same-hex-in-many", corpus("#111111\n", map[string]string{"a-block1.md": "#111111\n", "a-block2.md": "#111111\n", "a-block3.md": "#111111 #222222\n"})),
		d("blocks/dir-trailing-slash", corpus("#111111\n", canon), dArg, cArg+"/"),
		d("blocks/dir-double-slash", corpus("#111111\n", canon), dArg, cArg+"//"),
		d("blocks/dir-dot-suffix", corpus("#111111\n", canon), dArg, cArg+"/."),
		d("blocks/file-noncanonical-name", map[string]string{"tokens.css": "#111111 #222222\n", "notes.txt": "#111111\n"}, dArg, "{R}/notes.txt"),
		d("blocks/file-decoy-name-explicit", map[string]string{"tokens.css": "#d00001\n", "blocked-notes.md": "#d00001\n"}, dArg, "{R}/blocked-notes.md"),
		d("blocks/spaces-in-names", map[string]string{"my tokens.css": "#111111\n", "my corpus/my proj-block1.md": "#111111\n"}, "{R}/my tokens.css", "{R}/my corpus"),
		d("blocks/unicode-names", map[string]string{"tókens.css": "#111111\n", "corpús/proyecto-bloque1.md": "#111111\n", "corpús/é-block2.md": "#222222\n"}, "{R}/tókens.css", "{R}/corpús"),
	}
}
