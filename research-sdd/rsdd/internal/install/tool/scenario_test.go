//go:build unix

package tool

import (
	"strings"
	"sync"
	"testing"
)

// A scenario is one run of the command in a fresh world: the args after the program, a setup that plants stubs and
// files, the exit code BOTH sides must answer and the labels of the stubbed tools that must have been called, in
// order. The expectations make the differential non-vacuous: two sides that both fail to reach the stub they were
// meant to call would agree and prove nothing.
type scenario struct {
	name  string
	args  []string
	setup func(w *world)
	rc    int
	calls string // labels of the CALL lines, "," joined, in call order
	loose string // non-empty: stderr is a declared divergence (the reason); compare everything else
}

// forkMu keeps the writing of a stub away from every fork in the test process. A child forked while another goroutine
// holds a stub open for writing inherits that descriptor until its own exec, and the stub then cannot be executed
// (ETXTBSY, "text file busy"): worlds are built under the write lock, runs hold the read lock.
var forkMu sync.RWMutex

// run builds the scenario's world and runs one side in it.
func (sc scenario) run(t *testing.T, side func(*world, ...string) outcome) outcome {
	t.Helper()
	w := sc.world(t)
	forkMu.RLock()
	defer forkMu.RUnlock()
	return side(w, w.args(sc.args)...)
}

func (sc scenario) world(t *testing.T) *world {
	t.Helper()
	forkMu.Lock()
	defer forkMu.Unlock()
	w := newWorld(t)
	if sc.setup != nil {
		sc.setup(w)
	}
	return w
}

// args expands the <ROOT> placeholder of the scenario's args to this world's root.
func (w *world) args(in []string) []string {
	out := make([]string, len(in))
	for i, a := range in {
		out[i] = strings.ReplaceAll(a, "<ROOT>", w.root)
	}
	return out
}

// labels is the ordered list of stubbed tools a run called.
func labels(calls string) string {
	var out []string
	for _, l := range strings.Split(calls, "\n") {
		if rest, ok := strings.CutPrefix(l, "CALL "); ok {
			label, _, _ := strings.Cut(rest, " ")
			out = append(out, label)
		}
	}
	return strings.Join(out, ",")
}

// checkExpectations fails when a side did not do what the scenario was written to exercise.
func (sc scenario) checkExpectations(t *testing.T, side string, o outcome) {
	t.Helper()
	if o.RC != sc.rc {
		t.Errorf("%s %s: exit %d, scenario expects %d\nstdout: %q\nstderr: %q", side, sc.name, o.RC, sc.rc, o.Out, o.Err)
	}
	if got := labels(o.Calls); got != sc.calls {
		t.Errorf("%s %s: stubbed calls %q, scenario expects %q", side, sc.name, got, sc.calls)
	}
}

// families is the table of scenario families; each scenario file registers its own in init, so a file can be added or
// dropped without touching a shared list.
var families []func() []scenario

func register(f func() []scenario) { families = append(families, f) }

// allScenarios is the whole table.
func allScenarios() []scenario {
	var all []scenario
	for _, f := range families {
		all = append(all, f()...)
	}
	return all
}
