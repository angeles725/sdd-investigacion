package flakehunt

import "os"

// scenario is one case of the differential and golden tests: build edits a fresh world (the same way for both sides),
// args gives the command line, env adds environment entries (@W@ is the world directory, @R@ the repo), gh puts the gh
// stub first on PATH, and want is the exit code both sides must give.
type scenario struct {
	name   string
	build  func(w *world)
	args   func(w *world) []string
	env    []string
	gh     bool
	inRepo bool // run with the repo as working directory
	want   int
}

// hunt is the common command line: --repo <repo> --out <fresh out>, then extra.
func hunt(extra ...string) func(*world) []string {
	return func(w *world) []string { return append([]string{"--repo", w.repo, "--out", w.out()}, extra...) }
}

// huntArgs is hunt with arguments that need the world (a path below it).
func huntArgs(f func(w *world) []string) func(*world) []string {
	return func(w *world) []string { return append([]string{"--repo", w.repo, "--out", w.out()}, f(w)...) }
}

// raw is a command line given verbatim.
func raw(args ...string) func(*world) []string { return func(*world) []string { return args } }

func std(w *world) { w.standard() }

func nothing(*world) {}

func (sc scenario) cwdIn(w *world) string {
	if sc.inRepo {
		return w.repo
	}
	return w.cwd
}

// allScenarios is every case of the package.
func allScenarios() []scenario {
	var all []scenario
	for _, g := range [][]scenario{huntScenarios(), summaryScenarios(), selectionScenarios(), outDirScenarios(), usageScenarios(),
		degradedScenarios(), loadScenarios(), issueScenarios()} {
		all = append(all, g...)
	}
	return all
}

var _ = os.Stdout
