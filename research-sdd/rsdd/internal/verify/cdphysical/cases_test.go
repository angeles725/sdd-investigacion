package cdphysical

import "strings"

// The case tables are shared by the differential test (default build: the frozen bash script) and the golden test
// (both builds: the recorded answers of that script), so the two cannot drift apart.

// one is a case that scans the directory box of the corpus.
func one(name string, files map[string]string) runCase {
	return runCase{name: name, files: files, args: []string{"{D}/box"}}
}

// fixt is a case whose box holds one fixture script as fixed.sh.
func fixt(name, fixture string) runCase {
	return one(name, map[string]string{"box/fixed.sh": fx(fixture)})
}

func lines(l ...string) string { return strings.Join(l, "\n") + "\n" }

const (
	bad  = `KIT="$(cd "$(dirname "$0")/.." && pwd)"`
	good = `KIT="$(cd -P "$(dirname "$0")/.." && pwd -P)"`
	pad  = `echo padding`
)

// classCases are the behaviours of the suite verify-cd-physical.test.sh, one case per fixture.
func classCases() []runCase {
	cs := []runCase{
		fixt("non-climbing derivation is not flagged", "safe"),
		fixt("climbing derivation lacking -P is a HIT", "bad"),
		fixt("climbing derivation with -P is clean", "fixed"),
		fixt("cd -P alone with a bare pwd is clean", "cdp-only"),
		fixt("word boundary: $KX is not a tainted K", "word-boundary"),
		fixt("per-cd precision: cd .. then cd -P .", "per-cd"),
		fixt("dirname -- $0 is rooted", "dirname-dashdash"),
		fixt("dirname ${0} is rooted", "dirname-braced"),
		fixt("local and export prefixes", "local-export"),
		fixt("a later bare cd .. after a compliant climb", "second-climb"),
		fixt("keyword-like identifiers keep their name", "keyword-like"),
		fixt("|| and | split segments", "or-pipe"),
		fixt("; inside $( ) at first, middle and last", "semi-in-subst"),
		fixt("the -P twin of ; inside $( )", "semi-in-subst-fixed"),
		fixt("_RSDD_SELF bare climb", "rsdd-self-bare"),
		fixt("_RSDD_SELF -P climb", "rsdd-self-fixed"),
		fixt("quoted, backtick and commented semicolons", "quoted-semicolons"),
		fixt("nested substitutions judge the outer cd", "nested-subst"),
		fixt("a .. through a nested substitution", "nested-dotdot"),
		fixt("unclassifiable lines", "unclassifiable"),
		fixt("unclassifiable case inside $( )", "unclassifiable-casesub"),
		fixt("splitter guards", "splitter-guards"),
		fixt("an all-compliant file is not no-match", "compliant-only"),
		fixt("one-line function body", "oneline-function"),
		fixt("keyword flags", "keyword-flags"),
		fixt("tab after cd", "tab-after-cd"),
		fixt("chained two-hop derivation", "chained"),
		fixt("dirname of an unrelated variable", "unrelated"),
		fixt("semicolon-separated statements propagate taint", "semicolon-taint"),
		fixt("allow-marker on the line", "allow-same-line"),
		fixt("allow-marker on the line before", "allow-prev-line"),
		fixt("allow-marker with an empty reason", "allow-empty-reason"),
		fixt("no climbing construct at all is no-match", "plain"),
		one("glob characters in a comment", map[string]string{"box/fixed.sh": fx("split-globs"), "box/somefile.txt": "", "box/anotherfile.txt": ""}),
		one("a bare * statement and a file named like an assignment", map[string]string{
			"box/fixed.sh": fx("glob-star"),
			`box/K="$(cd "$(dirname "$0")" && cd .. && pwd)"`: "",
		}),
		one("the file name is printed as scanned", map[string]string{"box/with space.sh": fx("bad"), "box/ünï.sh": fx("bad")}),
	}
	return append(cs, scopeCases()...)
}

func scopeCases() []runCase {
	return []runCase{
		{name: "absent directory", args: []string{"{D}/nope"}},
		{name: "empty directory", files: map[string]string{"box/readme.txt": "not a script\n"}, args: []string{"{D}/box"}},
		{name: "a directory with no files at all", files: map[string]string{"box/": ""}, args: []string{"{D}/box"}},
		{name: "a file argument is not a directory", files: map[string]string{"f.sh": fx("bad")}, args: []string{"{D}/f.sh"}},
		{name: "explicit tests directory is scanned in full", files: map[string]string{"box/tests/some.test.sh": fx("infra")}, args: []string{"{D}/box/tests"}},
		{name: "explicit directory above tests scans the suites too", files: map[string]string{"box/tests/some.test.sh": fx("infra"), "box/x.sh": fx("infra")}, args: []string{"{D}/box"}},
		{name: "default scope lints test infrastructure, prunes suites", kit: true, files: map[string]string{
			"kit/toolbelt/tests/lib/infra.sh": fx("infra"), "kit/toolbelt/tests/runner.sh": fx("infra"), "kit/toolbelt/tests/some.test.sh": fx("infra"),
		}},
		{name: "default scope with the infrastructure fixed", kit: true, files: map[string]string{
			"kit/toolbelt/tests/lib/infra.sh": fx("infra-fixed"), "kit/toolbelt/tests/runner.sh": fx("infra-fixed"), "kit/toolbelt/tests/some.test.sh": fx("infra"),
		}},
		{name: "default scope reads toolbelt and install", kit: true, files: map[string]string{
			"kit/toolbelt/a.sh": fx("bad"), "kit/install/b.sh": fx("bad"), "kit/install/tests/c.test.sh": fx("bad"), "kit/other/d.sh": fx("bad"),
		}},
		{name: "default scope: a suite outside tests/ is scanned", kit: true, files: map[string]string{"kit/toolbelt/x.test.sh": fx("bad"), "kit/toolbelt/mytests/y.test.sh": fx("bad")}},
		{name: "default scope: suites at any depth under tests/ are pruned", kit: true, files: map[string]string{"kit/toolbelt/tests/a/b/c.test.sh": fx("bad"), "kit/toolbelt/tests/a/b/d.sh": fx("bad")}},
		{name: "default scope under a directory named tests prunes every suite", kit: true, kitRoot: "tests/kit", files: map[string]string{"tests/kit/toolbelt/s.test.sh": fx("bad")}},
		{name: "default scope without install/", kit: true, files: map[string]string{"kit/toolbelt/a.sh": fx("bad")}},
		{name: "default scope through a symlink to the toolbelt", kit: true, kitVia: "via/link", files: map[string]string{"kit/toolbelt/a.sh": fx("bad"), "kit/install/b.sh": fx("fixed")}},
		{name: "default scope holding only the script itself", kit: true},
	}
}
