package gate

import (
	"strings"
	"testing"
)

// Shape 7 of kit issue #2859: a CR. Mixed endings (some lines LF, a CR inside a line) make the workflow unknown with
// a typed note. A file that ends every line with CRLF is NOT decoded (deliberate, see pfMixedEnds): it stays unknown
// exactly as the frozen bash original reads it ("jobs is not a block mapping").

func pfCRLF(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }

func TestPfShapeLineEndings(t *testing.T) {
	const mixed, crlf = "line endings are not consistently CRLF", "jobs is not a block mapping"
	t.Run("mixed endings are unknown wherever the job is", func(t *testing.T) {
		pfCheckShapes(t, []pfShape{
			{name: "cr on the name line only", job: "  lint:\n    name: shellcheck\r\n", why: mixed},
			{name: "cr on a blank line only", job: "  lint:\n    name: other\n\r\n", why: mixed},
			{name: "cr on another key only", job: "  lint:\n    runs-on: x\r\n    name: shellcheck\n", why: mixed},
			{name: "a CR inside a line", job: "  lint:\n    name: shell\rcheck\n", why: mixed},
		}, nil)
	})
	t.Run("a CRLF file with one LF line, or a CR inside a line, is mixed", func(t *testing.T) {
		pfCheckShapes(t, []pfShape{
			{name: "one lf line", job: pfLint("    name: shellcheck\n"), why: mixed},
		}, func(s string) string { return strings.Replace(pfCRLF(s), "lint:\r\n", "lint:\n", 1) })
		pfCheckShapes(t, []pfShape{
			{name: "cr inside a crlf line", job: pfLint("    name: shell\rcheck\n"), why: mixed},
		}, pfCRLF)
	})
	t.Run("a CRLF file stays unknown as before, not decoded", func(t *testing.T) {
		pfCheckShapes(t, []pfShape{
			{name: "crlf name", job: pfLint("    name: shellcheck\n\n"), why: crlf},
			{name: "crlf null name", job: pfLint("    name: ~\n\n"), why: crlf},
		}, pfCRLF)
		pfCheckShapes(t, []pfShape{
			{name: "crlf, last line without an ending", job: pfLint("    name: shellcheck\n"), why: crlf},
		}, func(s string) string { return strings.TrimSuffix(pfCRLF(s), "\r\n") })
	})
	t.Run("an LF file is read as before", func(t *testing.T) {
		pfCheckShapes(t, []pfShape{
			{name: "lf name", job: pfLint("    name: shellcheck\n\n"), named: "shellcheck", not: "lint"},
		}, nil)
	})
}

func TestPfShapeLineEndingsReachTheGate(t *testing.T) {
	wf := wfFixture(t, "wf-paths.yml")
	cases := []struct{ name, text, why string }{
		{"a CRLF workflow stays unknown", pfCRLF(wf), "jobs is not a block mapping"},
		{"mixed endings are unknown", strings.Replace(wf, "jobs:\n", "jobs:\r\n", 1), "line endings are not consistently CRLF"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			why := "cannot parse the jobs of " + wfPath + " (" + c.why + ", head tree)"
			out, rc, _ := pfRun(t, c.text, c.text, filesJSON("docs/yy.md"))
			if out != notEval("shellcheck", why)+notEval("toolbelt-tests", why)+missingCI || rc != 1 {
				t.Fatalf("out=%q rc=%d", out, rc)
			}
		})
	}
}
