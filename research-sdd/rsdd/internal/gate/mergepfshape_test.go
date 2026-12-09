package gate

import (
	"fmt"
	"strings"
	"testing"
)

// The shapes of kit issue #2859: workflow YAML the line reader of pfScanWorkflow cannot decode with certainty
// makes the job "could be anything" (the typed note "job name shape of <job>", the check stays required); the
// few it decodes exactly are decoded. Every case runs with the job first, in the middle, last and alone.

type pfShape struct {
	name  string
	job   string // the job under test as workflow text at two-space indent; its id is lint unless id says so
	id    string
	why   string // the typed note when the job could be anything; "" when the job is decoded exactly
	named string // decoded: the check name the job carries
	not   string // decoded: a name the job must NOT carry (the id its name replaced)
}

const (
	pfHead = "on:\n  pull_request:\n    paths:\n      - \"docs/**\"\njobs:\n"
	pfPre  = "  pre:\n    runs-on: x\n"
	pfPost = "  post:\n    runs-on: x\n"
)

// pfWorkflow is a workflow whose jobs are the job under test and pre/post around it as pos says.
func pfWorkflow(pos, job string) string {
	switch pos {
	case "first":
		return pfHead + job + pfPre + pfPost
	case "middle":
		return pfHead + pfPre + job + pfPost
	case "last":
		return pfHead + pfPre + pfPost + job
	}
	return pfHead + job
}

// pfCheckShapes is the one helper every shape table runs through. tweak rewrites the workflow text (a line
// ending, say) before the scan.
func pfCheckShapes(t *testing.T, cases []pfShape, tweak func(string) string) {
	t.Helper()
	for _, c := range cases {
		for _, pos := range []string{"first", "middle", "last", "alone"} {
			t.Run(c.name+"/"+pos, func(t *testing.T) {
				src := pfWorkflow(pos, c.job)
				if tweak != nil {
					src = tweak(src)
				}
				id := c.id
				if id == "" {
					id = "lint"
				}
				scan := func(chk string) pfScan { return pfScanWorkflow(cmdSub(src), chk) }
				if c.why != "" {
					if got := scan(id).unsup; got != c.why {
						t.Fatalf("unsup = %q, want %q", got, c.why)
					}
					return
				}
				if sc := scan(c.named); sc.unsup != "" || !sc.job {
					t.Fatalf("check %q: unsup = %q job = %v, want the job decoded as its carrier", c.named, sc.unsup, sc.job)
				}
				if c.not != "" && scan(c.not).job {
					t.Fatalf("the job also carries %q", c.not)
				}
				for _, other := range []string{"pre", "post"} {
					if strings.Contains(src, "  "+other+":") && !scan(other).job {
						t.Fatalf("job %s is hidden", other)
					}
				}
			})
		}
	}
}

func pfLint(body string) string { return "  lint:\n" + body }

func TestPfShapeKeys(t *testing.T) {
	const lint = "job name shape of lint"
	pfCheckShapes(t, []pfShape{
		// shape 1: a quoted key
		{name: "quoted key", job: pfLint("    \"name\": shellcheck\n"), why: lint},
		{name: "single-quoted key", job: pfLint("    'name': shellcheck\n"), why: lint},
		{name: "quoted key, blank before the colon", job: pfLint("    \"name\" : shellcheck\n"), why: lint},
		{name: "quoted key with an escape", job: pfLint("    \"n\\u0061me\": shellcheck\n"), why: lint},
		{name: "quoted other key", job: pfLint("    \"runs-on\": x\n"), named: "lint"},
		// shape 2: a job that is not a block mapping
		{name: "flow-mapping job", id: "shellcheck", job: "  shellcheck: {name: other, runs-on: x}\n", why: "job name shape of shellcheck"},
		{name: "flow-mapping job without a name", job: "  lint: {runs-on: x}\n", why: lint},
		{name: "flow-mapping job over lines", job: "  lint: {\n    name: shellcheck\n  }\n", why: lint},
		{name: "block-scalar job", job: "  lint: |\n    name: shellcheck\n", why: lint},
		{name: "job with a comment after the colon", job: "  lint: # why\n    runs-on: x\n", named: "lint"},
		// shape 3: a complex key
		{name: "complex key", job: pfLint("    ? name\n    : shellcheck\n"), why: lint},
		{name: "complex quoted key", job: pfLint("    ? \"name\"\n    : shellcheck\n"), why: lint},
		// shape 4: blanks before the colon
		{name: "blank before the colon", job: pfLint("    name : shellcheck\n"), named: "shellcheck", not: "lint"},
		{name: "blanks, quotes and a comment", job: pfLint("    name   :  \"shellcheck\"  # c\n"), named: "shellcheck", not: "lint"},
		{name: "tab before the colon", job: pfLint("    name\t: shellcheck\n"), why: lint},
		{name: "no blank after a spaced colon", job: pfLint("    name :shellcheck\n"), why: lint},
		{name: "empty spaced name", job: pfLint("    name :\n"), why: lint},
		// shape 5: the case of the key
		{name: "capitalised key", job: pfLint("    Name: other\n"), why: lint},
		{name: "upper-case key", job: pfLint("    NAME: other\n"), why: lint},
		{name: "capitalised key, blank before the colon", job: pfLint("    Name : other\n"), why: lint},
		// shape 6: a null name is the id
		{name: "tilde name", job: pfLint("    name: ~\n"), named: "lint", not: "~"},
		{name: "null name", job: pfLint("    name: null\n"), named: "lint", not: "null"},
		{name: "null name with a comment", job: pfLint("    name: null # c\n"), named: "lint", not: "null"},
		{name: "tilde name, spaced colon", job: pfLint("    name : ~\n"), named: "lint", not: "~"},
		{name: "Null name", job: pfLint("    name: Null\n"), why: lint},
		{name: "NULL name", job: pfLint("    name: NULL\n"), why: lint},
		{name: "quoted null is the string", job: pfLint("    name: \"null\"\n"), named: "null", not: "lint"},
		{name: "single-quoted tilde is the string", job: pfLint("    name: '~'\n"), named: "~", not: "lint"},
		// what the reader decoded before it still decodes
		{name: "plain name", job: pfLint("    name: shellcheck\n"), named: "shellcheck", not: "lint"},
		{name: "quoted value", job: pfLint("    name: \"shellcheck\" # c\n"), named: "shellcheck", not: "lint"},
		{name: "no name", job: pfLint("    runs-on: x\n"), named: "lint"},
		{name: "other keys near the word name", job: pfLint("    names: a\n    namex: b\n    runs-on: x\n"), named: "lint"},
		{name: "empty name", job: pfLint("    name:\n"), why: lint},
		{name: "templated name", job: pfLint("    name: x-${{ matrix.y }}\n"), why: lint},
		{name: "anchored name", job: pfLint("    name: *a\n"), why: lint},
	}, nil)
}

// The note reaches the merge gate: the workflow is unknown, so a required check stays required.
func TestPfShapeKeysReachTheGate(t *testing.T) {
	wf := func(job string) string {
		return "name: t\non:\n  pull_request:\n    paths:\n      - \"nothing/**\"\njobs:\n  toolbelt-tests:\n    runs-on: x\n" + job
	}
	for _, c := range []struct{ name, job, why string }{
		{"quoted key", pfLint("    \"name\": shellcheck\n"), "job name shape of lint"},
		{"complex key", pfLint("    ? name\n    : shellcheck\n"), "job name shape of lint"},
		{"flow job", "  shellcheck: {name: other}\n", "job name shape of shellcheck"},
		{"capitalised key", pfLint("    Name: shellcheck\n"), "job name shape of lint"},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := wf(c.job)
			out, rc, _ := pfRun(t, text, text, filesJSON("docs/yy.md"))
			note := "cannot parse the jobs of " + wfPath + " (" + c.why + ", head tree)"
			if out != notEval("shellcheck", note)+notEval("toolbelt-tests", note)+missingCI || rc != 1 {
				t.Fatalf("out=%q rc=%d", out, rc)
			}
		})
	}
	t.Run("a decoded spaced name carries the check", func(t *testing.T) {
		text := wf("  lint:\n    name : shellcheck\n")
		out, rc, _ := pfRun(t, text, text, filesJSON("docs/yy.md"))
		want := fmt.Sprintf(skipNote, "shellcheck", wfPath, 1) + fmt.Sprintf(skipNote, "toolbelt-tests", wfPath, 1)
		if !strings.HasPrefix(out, want) || rc != 0 {
			t.Fatalf("out=%q rc=%d", out, rc)
		}
	})
}
