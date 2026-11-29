package cdphysical

import (
	"reflect"
	"testing"
)

func splitHandInputs() []string {
	var out []string
	for _, c := range splitCases() {
		out = append(out, c.in)
	}
	return out
}

type splitCase struct {
	name       string
	mode       splitMode
	in         string
	parts, raw []string // raw nil: same as parts
	open       bool
}

func splitCases() []splitCase {
	return []splitCase{
		{"stmt: two statements", stmtMode, "a; b", []string{"a", " b"}, nil, false},
		{"stmt: a ; inside $( ) is data", stmtMode, `K="$(cd X; pwd)"`, []string{`K="$(cd X; pwd)"`}, nil, false},
		{"stmt: a comment drops the rest, ; included", stmtMode, "x # c; y", []string{"x "}, nil, false},
		{"stmt: a trailing ; leaves an empty statement", stmtMode, "a;b;", []string{"a", "b", ""}, nil, false},
		{"stmt: single quotes hold a ;", stmtMode, `'a;b'; c`, []string{`'a;b'`, " c"}, nil, false},
		{"stmt: an apostrophe opens a context", stmtMode, "echo it's", []string{"echo it's"}, nil, true},
		{"stmt: an apostrophe inside double quotes is data", stmtMode, `"it's"; x`, []string{`"it's"`, " x"}, nil, false},
		{"stmt: a ) that closes nothing", stmtMode, "a) b", []string{"a) b"}, nil, true},
		{"stmt: a balanced $( )", stmtMode, "$(a) b", []string{"$(a) b"}, nil, false},
		{"stmt: ( opened inside ${ } is never closed", stmtMode, "v=${x//(/y}", []string{"v=${x//(/y}"}, nil, true},
		{"stmt: a backslash-escaped ;", stmtMode, `a\;b`, []string{`a\;b`}, nil, false},
		{"stmt: a backslash at the end", stmtMode, `a\`, []string{`a\`}, nil, false},
		{"stmt: backticks hold a ;", stmtMode, "`a;b`; c", []string{"`a;b`", " c"}, nil, false},
		{"stmt: an unclosed backtick", stmtMode, "`a", []string{"`a"}, nil, true},
		{"stmt: a # inside a word is not a comment", stmtMode, "a#b; c", []string{"a#b", " c"}, nil, false},
		{"stmt: a # right after ; is a comment", stmtMode, ";# c", []string{"", ""}, nil, false},
		{"stmt: a # inside quotes is data", stmtMode, `"a # b"; c`, []string{`"a # b"`, " c"}, nil, false},
		{"stmt: a # inside $( ) is data", stmtMode, "$(a # b); c", []string{"$(a # b)", " c"}, nil, false},
		{"stmt: non-ASCII bytes pass through unchanged", stmtMode, "é; ñ\xff", []string{"é", " ñ\xff"}, nil, false},
		{"stmt: the empty text", stmtMode, "", []string{""}, nil, false},
		{"seg: every separator", segMode, "a && b || c | d; e", []string{"a ", " b ", " c ", " d", " e"}, nil, false},
		{"seg: a nested $( ) is its own command and a mask in its parent", segMode, `x="$(cd a/..; pwd)"`,
			[]string{"cd a/..", " pwd", `x="$(…)"`}, []string{"cd a/..", " pwd", `x="$(cd a/..; pwd)"`}, false},
		{"seg: a ( ) group and a backtick pair are masked too", segMode, "(a) `b`", []string{"a", "b", "(…) `…`"}, []string{"a", "b", "(a) `b`"}, false},
		{"seg: ${ } hides its separators", segMode, "a ${x:-b;c} d", []string{"a ${x:-b;c} d"}, nil, false},
		{"seg: quotes hide separators", segMode, `a "b && c" 'd | e'`, []string{`a "b && c" 'd | e'`}, nil, false},
		{"seg: a lone & is data", segMode, "a & b", []string{"a & b"}, nil, false},
		{"seg: the comment is dropped", segMode, "a && b # c && d", []string{"a ", " b "}, nil, false},
		{"seg: nesting two deep", segMode, "$(a $(b) c)", []string{"b", "a $(…) c", "$(…)"}, []string{"b", "a $(b) c", "$(a $(b) c)"}, false},
		{"seg: an unclosed $( ) is flushed innermost first", segMode, "x $(a && b", []string{"a ", " b", "x $(…)"}, []string{"a ", " b", "x $(a && b"}, true},
	}
}

func TestSplitCommands(t *testing.T) {
	t.Parallel()
	for _, c := range splitCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := splitCommands(c.mode, c.in)
			raw := c.raw
			if raw == nil {
				raw = c.parts
			}
			if !reflect.DeepEqual(got.parts, c.parts) || !reflect.DeepEqual(got.raw, raw) || got.open != c.open {
				t.Errorf("splitCommands(%q)\n got  parts %q raw %q open %v\n want parts %q raw %q open %v", c.in, got.parts, got.raw, got.open, c.parts, raw, c.open)
			}
		})
	}
}
