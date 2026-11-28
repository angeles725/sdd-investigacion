package tool

// brewInstall is the script's brew_install <tool> <probe>: user-space, no sudo. 0 when the probe is already present
// (row `already`) or `brew install <probe>` worked (row `installed`); 4 otherwise, without a row (the caller's).
func (t *tool) brewInstall(name, probe string) int {
	if !t.have("brew") {
		return exitFailed
	}
	if t.have(probe) {
		t.log(name, "brew (present)", "already")
		return 0
	}
	if t.quiet("brew", "install", probe) != 0 {
		return exitFailed
	}
	t.log(name, "brew install "+probe, "installed")
	return 0
}

// brewRecipe is a recipe that is brew and nothing else: brew_install, else a failed row.
type brewRecipe struct {
	name, probe string // the recipe name and the command that proves it present
	failHow     string // the `how` of the failed row
	failNote    string
}

var brewRecipes = []brewRecipe{
	{"apktool", "apktool", "brew apktool", ""},
	{"yara", "yara", "brew yara", ""},
	{"kaitai", "kaitai-struct-compiler", "brew kaitai-struct-compiler", "needs brew + java at runtime"},
	{"hexedit", "hexedit", "brew hexedit", ""},
	{"bvi", "bvi", "brew bvi", ""},
}

func (t *tool) brewRecipe(r brewRecipe) int {
	// brew_install logs its rows under the probe name: kaitai logs as kaitai-struct-compiler, its failure row as kaitai
	if t.brewInstall(r.probe, r.probe) == 0 {
		return 0
	}
	t.log(r.name, r.failHow, "failed", r.failNote)
	return exitFailed
}

// jadx tries brew, then apt through non-interactive sudo.
func (t *tool) jadx() int {
	if t.brewInstall("jadx", "jadx") == 0 {
		return 0
	}
	return t.aptInstall(aptSpec{tool: "jadx", pkg: "jadx", how: "sudo apt jadx", failHow: "jadx"})
}
