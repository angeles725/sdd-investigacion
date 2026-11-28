package census

import (
	"reflect"
	"strings"
	"testing"
)

func TestAsLines(t *testing.T) {
	for _, c := range []struct{ in, want []string }{
		{nil, []string{""}}, {[]string{""}, []string{""}}, {[]string{"", ""}, []string{""}}, {[]string{"a"}, []string{"a"}},
		{[]string{"a", "", ""}, []string{"a"}}, {[]string{"", "a"}, []string{"", "a"}}, {[]string{"a", " ", ""}, []string{"a", " "}}, {[]string{"a", "", "b", ""}, []string{"a", "", "b"}},
	} {
		if got := asLines(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("asLines(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestStripped(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      []string
		open      bool
	}{
		{"empty file", "", nil, false},
		{"one blank line", "\n", []string{""}, false},
		{"no final newline", "a\nb", []string{"a", "b"}, false},
		{"one-line comment", "x <!-- c --> y\n", []string{"x  y"}, false},
		{"two comments", "<!-- a -->x<!-- b -->\n", []string{"x"}, false},
		{"multi-line comment", "a <!-- c\nhidden\nd --> e\nf\n", []string{"a ", "", " e", "f"}, false},
		{"comment ending then opening", "<!-- a --> b <!-- c\n--> d\n", []string{" b ", " d"}, false},
		{"unterminated comment", "a\n<!-- open\nhidden\n", []string{"a", "", ""}, true},
		{"terminator without opener", "a --> b\n", []string{"a --> b"}, false},
		{"opener inside a span", "`<!--` x\n--> y\n", []string{"`<!--` x", "--> y"}, false},
		{"opener after a span", "`a` <!-- c -->\n", []string{"`a` "}, false},
		{"empty span before a span holding an opener", "`` `<!--` x\ny\n", []string{"`` `<!--` x", "y"}, false},
		{"unpaired backtick keeps the comment live", "it`s <!-- c --> z\n", []string{"it`s  z"}, false},
		{"span with opener inside then a real comment", "`<!--` <!-- real --> k\n", []string{"`<!--`  k"}, false},
		{"backtick after the opener belongs to the comment", "<!-- `x --> y\n", []string{" y"}, false},
		{"fence hides its lines", "a\n```\nhidden\n```\nb\n", []string{"a", "", "", "", "b"}, false},
		{"tilde fence", "~~~\nx\n~~~\n", []string{"", "", ""}, false},
		{"indented fence opener", "  ```go\nx\n```\n", []string{"", "", ""}, false},
		{"unclosed fence", "```\nx\ny\n", []string{"", "", ""}, false},
		{"comment opens inside a fence and swallows its closer", "```\n<!-- c\n```\nz\n--> w\n", []string{"", "", "", "", ""}, false},
		{"fence line inside a comment is no fence", "<!--\n```\n-->\nq\n", []string{"", "", "", "q"}, false},
		{"fence opener after a comment on the line", "<!-- c --> ```\nx\n```\n", []string{"", "", ""}, false},
		{"four backticks are a fence too", "````\nx\n````\n", []string{"", "", ""}, false},
		{"a fence needs to start the line", "text ```\nx\n", []string{"text ```", "x"}, false},
	} {
		got, open := c8.stripped(c.src)
		if !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && len(c.want) == 0) || open != c.open {
			t.Errorf("%s: stripped(%q) = %q, %v; want %q, %v", c.name, c.src, got, open, c.want, c.open)
		}
	}
}

func TestHeadings(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []string
		want []string
	}{
		{"column-0 ATX is kept", []string{"## A", "# B", "### C"}, []string{"## A", "# B", "### C"}},
		{"indented ATX is moved to column 0", []string{"  ## A", " # B", "   ## C"}, []string{"## A", "# B", "## C"}},
		{"four spaces is code", []string{"    ## A"}, []string{"    ## A"}},
		{"empty headings get a trailing blank", []string{"#", "##", "  #", " ##"}, []string{"# ", "## ", "# ", "## "}},
		{"not a heading without the blank", []string{"##A", "#x", "####"}, []string{"##A", "#x", "####"}},
		{"tab after the hashes", []string{"##\tA"}, []string{"##\tA"}},
		{"setext h1", []string{"Title", "====="}, []string{"# Title"}},
		{"setext h2", []string{"Title", "-----"}, []string{"## Title"}},
		{"setext underline with trailing blanks and indent", []string{"Title", "  ---  "}, []string{"## Title"}},
		{"setext title is trimmed", []string{"  Title  ", "---"}, []string{"## Title"}},
		{"four-space underline is no underline", []string{"Title", "    ---"}, []string{"Title", "    ---"}},
		{"mixed rule characters", []string{"Title", "-=-"}, []string{"Title", "-=-"}},
		{"underline with text", []string{"Title", "--- x"}, []string{"Title", "--- x"}},
		{"thematic break after a blank line", []string{"", "---"}, []string{"", "---"}},
		{"blank title is no title", []string{"   ", "---"}, []string{"   ", "---"}},
		{"after a heading", []string{"## H", "---"}, []string{"## H", "---"}},
		{"after a dropped underline", []string{"Title", "---", "---"}, []string{"## Title", "---"}},
		{"list item title", []string{"- item", "---", "* item", "===", "+ item", "---", "1. item", "---", "12) item", "---"}, []string{"- item", "---", "* item", "===", "+ item", "---", "1. item", "---", "12) item", "---"}},
		{"list items numbered 0 and 9", []string{"0. item", "---", "9) item", "---", "5. item", "==="}, []string{"0. item", "---", "9) item", "---", "5. item", "==="}},
		{"digits only is a title", []string{"12", "---"}, []string{"## 12"}},
		{"dot with no digits is a title", []string{". item", "---", ") item", "==="}, []string{"## . item", "# ) item"}},
		{"underline on the first line has no title", []string{"---"}, []string{"---"}},
		{"number then letter is text", []string{"1a. item", "---"}, []string{"## 1a. item"}},
		{"list marker without space is text", []string{"-item", "---"}, []string{"## -item"}},
		{"number without dot is text", []string{"12 item", "---"}, []string{"## 12 item"}},
		{"quote and table rows are not titles", []string{"> q", "---", "| r |", "---", "  > q", "---", "   | r |", "---"}, []string{"> q", "---", "| r |", "---", "  > q", "---", "   | r |", "---"}},
		{"four-space quote is a title", []string{"    > q", "---"}, []string{"## > q"}},
		{"blank lines of comments and fences", []string{"Para", "", "---"}, []string{"Para", "", "---"}},
		{"equals single", []string{"Title", "="}, []string{"# Title"}},
	} {
		if got := c8.headings(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: headings(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestSections(t *testing.T) {
	lines := strings.Split("pre\n# One\na\n## Gap-backlog\nb\n### Sub\nc\n## Other\nd\n## Dismissed file types\ne\n# Top\nf\n## Gap-backlogs\ng", "\n")
	for _, c := range []struct {
		names []string
		want  []string
	}{
		{[]string{"Gap-backlog", "Dismissed file types"}, []string{"## Gap-backlog", "b", "### Sub", "c", "## Dismissed file types", "e", "## Gap-backlogs", "g"}},
		{[]string{"Dismissed file types"}, []string{"## Dismissed file types", "e"}},
		{[]string{"Nothing"}, []string{""}},
	} {
		if got := c8.sections(lines, c.names...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("sections(%q) = %q, want %q", c.names, got, c.want)
		}
	}
	for _, c := range []struct {
		line    string
		heading bool
		named   bool
	}{
		{"# x", true, false}, {"#\tx", true, false}, {"##\tx", true, false}, {"## x", true, false}, {"#  ", true, false}, {"###", false, false}, {"# #", true, false}, {"##", false, false}, {"### x", false, false}, {"#x", false, false}, {"#", false, false}, {"# ", true, false}, {"## ", true, false},
		{"##\tGap-backlog", true, true}, {"##  Gap-backlog", true, true}, {"## gap-backlog", true, false}, {"##Gap-backlog", false, false},
		{"# Gap-backlog", true, false}, {"## Gap-backlog x", true, true},
	} {
		if got := c8.levelOneOrTwo(c.line); got != c.heading {
			t.Errorf("levelOneOrTwo(%q) = %v, want %v", c.line, got, c.heading)
		}
		if got := c8.named(c.line, []string{"Gap-backlog"}); got != c.named {
			t.Errorf("named(%q) = %v, want %v", c.line, got, c.named)
		}
	}
	if !c8.has([]string{"x", "## Gap-backlog"}, "Gap-backlog") || c8.has([]string{"## Gap-backlog"}, "Dismissed file types") || c8.has(nil, "Gap-backlog") {
		t.Error("has finds a section heading anywhere in the live text")
	}
}
