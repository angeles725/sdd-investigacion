package parity

const (
	dArg = "{R}/tokens.css"
	bArg = "{R}/block-1.md"
)

// mk is a case over the default pair (deliverable tokens.css, block block-1.md) unless args are given.
func mk(name string, files map[string]string, args ...string) dcase {
	if len(args) == 0 {
		args = []string{dArg, bArg}
	}
	return dcase{name: name, files: files, args: args}
}

// pair is the usual two-file box.
func pair(deliverable, block string) map[string]string {
	return map[string]string{"tokens.css": deliverable, "block-1.md": block}
}

// argCases: usage errors, missing inputs, and the arguments the script ignores.
func argCases() []dcase {
	ok := pair(":root { --a: #112233; }\n", "palette #112233\n")
	return []dcase{
		{name: "args/none", files: ok},
		mk("args/deliverable-only", ok, dArg),
		mk("args/empty-deliverable", ok, "", bArg),
		mk("args/empty-block", ok, dArg, ""),
		mk("args/both-empty", ok, "", ""),
		mk("args/extra-ignored", ok, dArg, bArg, "extra", "--more"),
		mk("args/deliverable-missing", map[string]string{"block-1.md": "#112233\n"}),
		mk("args/block-missing", map[string]string{"tokens.css": "#112233\n"}),
		mk("args/both-missing", nil),
		mk("args/deliverable-missing-wins", nil, "{R}/nope.css", "{R}/nope-block"),
		mk("args/deliverable-is-dir", map[string]string{"tokens.css/": "", "block-1.md": "#112233\n"}),
		mk("args/deliverable-trailing-slash", ok, dArg+"/", bArg),
		mk("args/block-trailing-slash-on-file", ok, dArg, bArg+"/"),
		mk("args/same-file-both", ok, dArg, dArg),
		mk("args/parity-ok", ok),
	}
}
