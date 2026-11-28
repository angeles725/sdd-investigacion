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
	add("bwrap", true, func(t *tool, _ []string) int { return t.bwrap() })
	add("diec", true, func(t *tool, _ []string) int { return t.diec() })
	return out
}
