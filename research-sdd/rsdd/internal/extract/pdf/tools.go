package pdf

// tools are the optional extraction programs: each is looked up in the venv first, then on PATH.
type tools struct{ vpy, ocrmypdf, marker, docling string }

// have is `command -v name`.
func (j *job) have(name string) bool {
	_, err := j.d.Look(name)
	return err == nil
}

// onPath is `$(command -v name || true)`.
func (j *job) onPath(name string) string {
	p, err := j.d.Look(name)
	if err != nil {
		return ""
	}
	return p
}

// pick is `[ -x "$venv/bin/name" ]`, else `command -v name`.
func (j *job) pick(venv, name string) string {
	if p := venv + "/bin/" + name; j.d.IsExec(p) {
		return p
	}
	return j.onPath(name)
}

// resolveTools is the script's "Tool resolution" block. The venv's python has no PATH fallback (an interpreter
// without the libraries would be worse than none), the others do. An unset HOME is read as empty here; the script
// died on it with bash's unbound-variable error.
func (j *job) resolveTools() {
	venv := j.d.Env("RESEARCH_SDD_VENV")
	if venv == "" {
		venv = j.d.Env("HOME") + "/.local/share/research-sdd-tools/venv"
	}
	j.t = tools{
		ocrmypdf: j.pick(venv, "ocrmypdf"),
		marker:   j.pick(venv, "marker_single"),
		docling:  j.pick(venv, "docling"),
	}
	if py := venv + "/bin/python"; j.d.IsExec(py) {
		j.t.vpy = py
	}
}
