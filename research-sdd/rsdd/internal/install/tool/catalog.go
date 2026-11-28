package tool

// recipe is one arm of the script's `case "$RECIPE"`.
type recipe struct {
	name string
	// listed is whether --list names it: the script listed an arm only when text followed its label on the line.
	listed bool
	run    func(t *tool, args []string) int
}

// catalog is the table of known recipes. Anything else goes to the generic user-space install.
func catalog() []recipe {
	var out []recipe
	add := func(name string, listed bool, run func(*tool, []string) int) {
		out = append(out, recipe{name, listed, run})
	}
	add("blutter", false, func(t *tool, a []string) int { return t.blutter(a) })
	add("jadx", true, func(t *tool, _ []string) int { return t.jadx() })
	for _, r := range brewRecipes {
		add(r.name, true, func(t *tool, _ []string) int { return t.brewRecipe(r) })
	}
	add("pycdc", false, func(t *tool, _ []string) int { return t.pycdc() })
	add("uncompyle6", true, func(t *tool, _ []string) int { return t.uncompyle6() })
	add("frida", true, func(t *tool, _ []string) int { return t.frida() })
	add("ilspycmd", true, func(t *tool, _ []string) int { return t.ilspycmd() })
	for _, j := range jars {
		add(j.name, true, func(t *tool, _ []string) int { return t.jar(j) })
	}
	add("capa", true, func(t *tool, _ []string) int { return t.capa() })
	add("floss", true, func(t *tool, _ []string) int { return t.floss() })
	add("unblob", true, func(t *tool, _ []string) int { return t.unblob() })
	add("krak2", true, func(t *tool, _ []string) int { return t.krak2() })
	add("bwrap", true, func(t *tool, _ []string) int { return t.bwrap() })
	add("diec", true, func(t *tool, _ []string) int { return t.diec() })
	return out
}
