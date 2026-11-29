package gate

import (
	"fmt"
	"testing"
)

// Shapes 8 and 9 of kit issue #2859: a scalar over several lines hides the jobs after it (a column-0 or tab-led
// continuation line) or fakes a `name:` line. A quoted scalar that does not end on its line, and a tab-led line,
// make the workflow unknown; the content of a block scalar is skipped and read as before.

func TestPfShapeScalars(t *testing.T) {
	const lint = "job name shape of lint"
	pfCheckShapes(t, []pfShape{
		// shape 8: a continuation line that ends the jobs section or is mis-indented
		{name: "column-0 continuation", job: pfLint("    runs-on: \"foo\nbar\"\n"), why: lint},
		{name: "tab-led continuation", job: pfLint("    runs-on: \"foo\n\tbar\"\n"), why: lint},
		{name: "single-quoted over lines", job: pfLint("    runs-on: 'foo\nbar'\n"), why: lint},
		{name: "tab-led line", job: pfLint("\tname: shellcheck\n"), why: lint},
		{name: "tab after the indent", job: pfLint("    \tname: shellcheck\n"), why: lint},
		// shape 9: a fake name key inside the scalar
		{name: "fake name inside a double-quoted scalar", job: pfLint("    runs-on: \"foo\n    name: other\"\n"), why: lint},
		{name: "fake name that carries the check", job: pfLint("    runs-on: 'foo\n    name: shellcheck'\n"), why: lint},
		{name: "job key with a scalar over lines", job: "  lint: \"foo\n  bar\"\n", why: lint},
		// other places a quoted scalar starts
		{name: "in a sequence item", job: pfLint("    steps:\n      - \"foo\n        bar\"\n"), why: lint},
		{name: "after a key in an item", job: pfLint("    steps:\n      - run: \"foo\n        bar\"\n"), why: lint},
		{name: "in a flow sequence", job: pfLint("    runs-on: [\"a\", \"b\n    c\"]\n"), why: lint},
		{name: "in a flow mapping", job: pfLint("    env: {A: 'b\n    c'}\n"), why: lint},
		{name: "after a tag", job: pfLint("    runs-on: !!str \"foo\n    bar\"\n"), why: lint},
		{name: "after an anchor", job: pfLint("    runs-on: &a 'foo\n    bar'\n"), why: lint},
		{name: "quoted key", job: pfLint("    \"runs-on\": \"foo\n    bar\"\n"), why: lint},
		{name: "a backslash at the end continues the scalar", job: pfLint("    runs-on: \"foo\\\n    bar\"\n"), why: lint},
		{name: "an escaped quote does not close it", job: pfLint("    runs-on: \"foo\\\" bar\n    x\"\n"), why: lint},
		{name: "a doubled single quote does not close it", job: pfLint("    runs-on: 'it''s\n    x'\n"), why: lint},
		// what ends on its line is read as before
		{name: "closed quotes", job: pfLint("    runs-on: \"ubuntu\" # it's\n    env: {A: \"x\", B: 'y'}\n"), named: "lint"},
		{name: "a doubled single quote closed", job: pfLint("    runs-on: 'it''s'\n"), named: "lint"},
		{name: "an escaped backslash closes", job: pfLint("    runs-on: \"a\\\\\"\n"), named: "lint"},
		{name: "quotes inside a plain scalar", job: pfLint("    run: echo \"foo: \"bar\n    if: it's fine\n"), named: "lint"},
		{name: "a closed quoted key", job: pfLint("    \"runs-on\": x\n    name: shellcheck\n"), named: "shellcheck", not: "lint"},
		{name: "a quote in a comment", job: pfLint("    runs-on: x # \"foo\n    name: shellcheck\n"), named: "shellcheck", not: "lint"},
		// a block scalar's content is skipped, and the key after it is read again
		{name: "block scalar with quotes and colons", job: pfLint("    steps:\n      - run: |\n          echo \"Error: \"$x\n          echo 'it\n          name: other\n    name: shellcheck\n"), named: "shellcheck", not: "lint"},
		{name: "block scalar with an indicator", job: pfLint("    description: >-2\n      \"foo: \"bar\n    name: shellcheck\n"), named: "shellcheck", not: "lint"},
		{name: "block scalar item", job: pfLint("    steps:\n      - |\n        'foo\n    name: shellcheck\n"), named: "shellcheck", not: "lint"},
		{name: "block scalar after a tag", job: pfLint("    steps:\n      - run: !!str |\n          'foo\n"), named: "lint"},
		{name: "the sibling key after a block scalar is read", job: pfLint("    steps:\n      - run: |\n          echo hi\n        if: \"foo\n    bar\"\n"), why: lint},
		{name: "a comment line inside a block scalar", job: pfLint("    steps:\n      - run: |\n          echo hi\n# a comment\n          \"foo\n"), named: "lint"},
	}, nil)
}

func TestPfShapeScalarsOutsideAJob(t *testing.T) {
	const outside = "multi-line scalar or tab-led line outside a job"
	jobs := "jobs:\n  lint:\n    runs-on: x\n"
	for _, c := range []struct{ name, text, why string }{
		{"top-level name over lines", "name: \"foo\nbar\"\non:\n  pull_request:\n    paths:\n      - \"docs/**\"\n" + jobs, outside},
		{"fake jobs line in a scalar", "name: \"foo\njobs:\n  x: 1\"\n" + jobs, outside},
		{"another section", "env:\n  A: \"x\n  y\"\n" + jobs, outside},
		{"the on section", "on:\n  pull_request:\n    branches: [\"a\n    b\"]\n" + jobs, outside},
		{"a tab-led line in the on section", "on:\n\tpull_request:\n" + jobs, outside},
		{"a scalar before the first job", "jobs:\n  note: \"x\n  y\"\n  lint:\n    runs-on: x\n", "job name shape of note"},
		{"a tab-led line right after jobs:", "jobs:\n\tlint:\n    runs-on: x\n", outside},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := pfScanWorkflow(c.text, "lint").unsup; got != c.why {
				t.Fatalf("unsup = %q, want %q", got, c.why)
			}
		})
	}
	t.Run("closed top-level scalars are read as before", func(t *testing.T) {
		text := "name: \"foo\"\nenv:\n  A: 'b'\non:\n  pull_request:\n    paths:\n      - \"docs/**\"\n" + jobs
		if sc := pfScanWorkflow(text, "lint"); sc.unsup != "" || !sc.job || len(sc.pats) != 1 {
			t.Fatalf("scan = %+v", sc)
		}
	})
}

func TestPfShapeTopLevelBlockScalar(t *testing.T) {
	text := "description: |\n  echo \"a: \"b\n  'it\non:\n  pull_request:\n    paths:\n      - \"docs/**\"\njobs:\n  lint:\n    runs-on: x\n"
	if sc := pfScanWorkflow(text, "lint"); sc.unsup != "" || !sc.job || len(sc.pats) != 1 {
		t.Fatalf("scan = %+v", sc)
	}
}

func TestPfShapeScalarsReachTheGate(t *testing.T) {
	for _, c := range []struct{ name, jobs, why string }{
		{"a column-0 continuation", "  lint:\n    runs-on: \"foo\nbar\"\n  shellcheck:\n    runs-on: x\n", "job name shape of lint"},
		{"a fake name", "  shellcheck:\n    runs-on: \"foo\n    name: other\"\n", "job name shape of shellcheck"},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := "name: t\non:\n  pull_request:\n    paths:\n      - \"nothing/**\"\njobs:\n  toolbelt-tests:\n    runs-on: x\n" + c.jobs
			why := fmt.Sprintf("cannot parse the jobs of %s (%s, head tree)", wfPath, c.why)
			out, rc, _ := pfRun(t, text, text, filesJSON("docs/yy.md"))
			if out != notEval("shellcheck", why)+notEval("toolbelt-tests", why)+missingCI || rc != 1 {
				t.Fatalf("out=%q rc=%d", out, rc)
			}
		})
	}
}
