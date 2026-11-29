package cdphysical

import (
	"reflect"
	"testing"
)

// Guard-to-test table. The suite verify-cd-physical.test.sh mutated the text of the bash script (one sed mutant per
// guard); the script is a shim now, so each guard is pinned here and was mutation-checked by hand: with the guard
// reverted, the named test turns red (the mutants are listed in the package doc of the PR, not committed).
//
//	guard (suite tooth)                                    Go guard                         test
//	rsdd-self-taint: "$_rsdd_s" roots a derivation         rootedLiterals                   rsdd-self-bare, TestIsRooted
//	export-prefix: local|export|declare|readonly           assignRE group 4                 local-export, TestAssignShapes
//	second-climb: EVERY climbing segment is judged         climbReason loop                 second-climb
//	or-pipe-split: || and | cut segments                   splitter.separator               or-pipe, split_test.go
//	semicolon-in-subst: ; inside $( ) is data (stmt)       splitter.separator stmtMode      semi-in-subst, split_test.go
//	quote-context: quotes toggle d                         splitter.step case '"'           quoted-semicolons
//	nested-mask: an inner cd -P cannot vouch              splitter.openLevel mask          nested-subst
//	comment-kept: a # comment is dropped                   splitter.code '#' case           quoted-semicolons (line 5)
//	glob-split: no glob expansion of a statement           (none: Go has no word splitting) glob-star (behaviour kept)
//	raw-dotdot: a .. through a nested body still climbs    split.raw                        nested-dotdot
//	apostrophe-in-dq: ' inside "..." is data               splitter.step case '\''          splitter-guards, split_test.go
//	brace-context: ; inside ${ } is data                   splitter.code top != 'c'         splitter-guards
//	backslash-escape: \; is data                           splitter.step case '\\'          splitter-guards
//	open-context / stray-paren: typed unclassifiable       split.open                       unclassifiable, split_test.go
//	funchead / kwflags / tabcd                             assignRE, hasCD                  oneline-function, keyword-flags, tab-after-cd
//	L2: default scope prunes *.test.sh under tests/ only   walk                             discover_test.go
type scanCase struct {
	fixture string
	want    []finding
}

func scanCases() []scanCase {
	c := func(l int) finding { return finding{l, reasonClimb} }
	ok := func(l int) finding { return finding{l, reasonOK} }
	u := func(l int) finding { return finding{l, reasonUnclassifiable} }
	return []scanCase{
		{"safe", nil}, {"bad", []finding{c(2)}}, {"fixed", []finding{ok(2)}}, {"cdp-only", []finding{ok(2)}},
		{"word-boundary", nil}, {"per-cd", []finding{c(2)}}, {"dirname-dashdash", []finding{c(2)}}, {"dirname-braced", []finding{c(2)}},
		{"local-export", []finding{c(2), c(3)}}, {"split-globs", []finding{c(3)}}, {"glob-star", nil},
		{"second-climb", []finding{c(2), ok(3)}}, {"keyword-like", []finding{c(3), c(5)}},
		{"or-pipe", []finding{c(2), ok(3), c(4)}}, {"semi-in-subst", []finding{c(2), c(3), c(4)}}, {"semi-in-subst-fixed", []finding{ok(2)}},
		{"rsdd-self-bare", []finding{c(4)}}, {"rsdd-self-fixed", []finding{ok(4)}},
		{"quoted-semicolons", []finding{c(2), c(3), c(4)}}, {"nested-subst", []finding{c(2), ok(3)}}, {"nested-dotdot", []finding{c(2), ok(3)}},
		{"unclassifiable", []finding{u(2), u(3), u(4), u(5), ok(6)}}, {"unclassifiable-casesub", []finding{u(2)}},
		{"splitter-guards", []finding{c(2), c(3), c(4)}}, {"compliant-only", []finding{ok(2)}},
		{"oneline-function", []finding{c(2), ok(3)}}, {"keyword-flags", []finding{c(2), c(3), ok(4)}}, {"tab-after-cd", []finding{c(2), ok(3)}},
		{"chained", []finding{c(3)}}, {"unrelated", nil}, {"semicolon-taint", []finding{c(2)}},
		{"allow-same-line", []finding{c(2)}}, {"allow-prev-line", []finding{c(3)}}, {"allow-empty-reason", []finding{c(2)}}, {"plain", nil},
	}
}

func TestScanLines(t *testing.T) {
	t.Parallel()
	for _, c := range scanCases() {
		t.Run(c.fixture, func(t *testing.T) {
			t.Parallel()
			got := scanLines(readLines([]byte(fx(c.fixture))))
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("scanLines(%s) = %v, want %v", c.fixture, got, c.want)
			}
		})
	}
}

func TestScanTaintIsPerFileState(t *testing.T) {
	t.Parallel()
	rooted := `S="$(cd "$(dirname "$0")" && pwd)"`
	climb := `K="$(cd "$S/.." && pwd)"`
	if got := scanLines([]string{climb, rooted, climb}); !reflect.DeepEqual(got, []finding{{3, reasonClimb}}) {
		t.Errorf("a climb is judged only after the taint is defined: %v", got)
	}
	if got := scanLines([]string{climb}); got != nil {
		t.Errorf("a fresh scan has no taint: %v", got)
	}
}

func TestAssignShapes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, name string
	}{
		{`K="$(cd x && pwd)"`, "K"}, {`  K="$(cd x && pwd)"`, "K"}, {`local K=1`, "K"}, {`export K=1`, "K"}, {`declare K=1`, "K"}, {`readonly K=1`, "K"},
		{`declare -rx K=1`, "K"}, {`declare -r -x K=1`, "K"}, {`local -r K=1`, "K"}, {`f(){ local K=1`, "K"}, {`f () {K=1`, "K"}, {`f(){ K=1`, "K"}, {`x() K=1`, "K"},
		{`exported_dir=1`, "exported_dir"}, {`localdir=1`, "localdir"}, {`export=1`, "export"}, {`local local=1`, "local"}, {`_a1=1`, "_a1"},
	}
	for _, c := range cases {
		m := assignRE().FindStringSubmatch(c.in)
		if m == nil || m[6] != c.name {
			t.Errorf("assignRE(%q) = %q, want VAR %q", c.in, m, c.name)
		}
	}
	for _, in := range []string{`1K=1`, `K =1`, `a b=1`, `typeset K=1`, `local -r`, `K`, `"K"=1`, `echo K=1`, `declare - K=1`} {
		if m := assignRE().FindStringSubmatch(in); m != nil {
			t.Errorf("assignRE(%q) matched VAR %q; it is not an assignment statement", in, m[6])
		}
	}
}
