package pdf

import "os"

// scenario is one run of the differential: the same files, the same PATH of stubs and the same arguments for the
// frozen legacy script and for the Go command.
type scenario struct {
	name string
	// stubs are installed on top of baseStubs (pdfinfo, pdffonts); probe and layout choose what the pdftotext stub
	// prints for the text probe and for the layout extraction ("" = the defaults, probe "none" = not installed).
	stubs         []string
	probe, layout string
	without       []string // stub paths removed after the install (a tool that is absent)
	env           []string // KEY=VALUE, {root} and {work} expanded
	venv          string   // a venv directory under the root other than the default one
	setup         func(w *world)
	args          func(w *world) []string
	needs         []string // host programs the scenario needs (a skip with a typed message when absent)
	skipRoot      bool     // permission scenarios mean nothing to root
	leaksTmp      bool     // the legacy script leaves its temporary directory behind: TMPDIR is not compared
}

// A builds an argument list, expanding {root} and {work}.
func A(parts ...string) func(*world) []string {
	return func(w *world) []string {
		out := make([]string, len(parts))
		for i, p := range parts {
			out[i] = w.sub(p)
		}
		return out
	}
}

// auto is an automatic-routing run writing {work}/o.md; eng forces an engine; both overwrite (-f).
func auto(more ...string) func(*world) []string {
	return A(append(append([]string{"-f", "-o", "{work}/o.md"}, more...), "in/a.pdf")...)
}

func eng(engine string, more ...string) func(*world) []string {
	return A(append(append([]string{"--engine", engine, "-f", "-o", "{work}/o.md"}, more...), "in/a.pdf")...)
}

func existing(rel, body string) func(*world) {
	return func(w *world) { w.write(rel, body) }
}

func symlink(target, link string) func(*world) {
	return func(w *world) {
		w.t.Helper()
		if err := os.MkdirAll(w.work+"/"+dirOf(link), 0o755); err != nil {
			w.t.Fatal(err)
		}
		if err := os.Symlink(target, w.work+"/"+link); err != nil {
			w.t.Fatal(err)
		}
	}
}

func dirOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[:i]
		}
	}
	return "."
}
