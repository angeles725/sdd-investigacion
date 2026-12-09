package gate

import (
	"reflect"
	"strings"
	"testing"
)

// Unit tests of the scalar helpers of pfScanWorkflow (kit issue #2859).

func TestPfOpenQuote(t *testing.T) {
	for in, want := range map[string]bool{
		// a quoted scalar the line starts and does not end
		"\"a": true, "'a": true, "- \"a": true, "- - 'a": true, "? \"a": true, ": \"a": true, "k: \"a": true, "k:\t'a": true,
		"\"k\": \"a": true, "'k': 'a": true, "k: &a \"b": true, "k: !!str 'b": true, "k: &a !t \"b": true, "- k: \"a": true,
		"echo \"a: \"b": true, "k: [\"a\", \"b": true, "k: {a: 'b": true, "k: [a,\"b": true, "k: {a:'b": true, "k: [{\"a\": \"b": true, "k: \"a\\": true,
		// what ends on its line, or is no quoted scalar
		"\"a\"": false, "'a'": false, "k: \"a\"": false, "k: \"a\" # \"b": false, "\"k\": x": false, "\"k\"": false, "\"k\" x \"y": false,
		"k: echo \"a": false, "k: it's": false, "- it's": false, "k: a \"b": false, "\"a\" # it's": false,
		"k: [\"a\", 'b']": false, "k: [a \"b]": false, "k: {a: \"b\"} # \"c": false, "k: [a, # \"b": false, "k: ['it''s']": false,
		"": false, "k:": false, "k: &a": false, "-": false, "k: # \"a": false, "a:b \"c": false, "k: - \"a": true,
		"\"k\":\t\"a": true, "\"k\":x \"a": false, "\"k\": echo: \"a": false, "k: [a, # ,\"b": false, "k: [a,\t# ,\"b": false, "k: [a,\t,\"b": true,
	} {
		if got := pfOpenQuote(in); got != want {
			t.Errorf("pfOpenQuote(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestPfBlockOwner(t *testing.T) {
	for _, c := range []struct {
		in    string
		ind   int
		owner int
		ok    bool
	}{
		{"run: |", 4, 4, true}, {"run: >-", 0, 0, true}, {"run: |+2", 2, 2, true}, {"run: |2-  # c", 2, 2, true}, {"run: &a !t |", 3, 3, true},
		{"- run: |", 4, 6, true}, {"- |", 4, 4, true}, {"- >-", 0, 0, true}, {"-   run: |", 2, 6, true}, {"- - run: >", 2, 6, true}, {"- - |", 2, 4, true},
		{"run: |x", 4, 0, false}, {"run: ||", 4, 0, false}, {"run: |-+-", 4, 0, false}, {"run: \"|\"", 4, 0, false}, {"run: x |", 4, 0, false}, {"run: a > b", 4, 0, false},
		{": |", 4, 4, true}, {"|", 4, 0, false}, {"- run: x", 4, 0, false}, {"\"run\": |", 4, 0, false}, {"[a: |]", 4, 0, false}, {"{a: |}", 4, 0, false}, {"", 4, 0, false}, {"run:", 4, 0, false},
	} {
		if owner, ok := pfBlockOwner(c.in, c.ind); ok != c.ok || (ok && owner != c.owner) {
			t.Errorf("pfBlockOwner(%q, %d) = (%d, %v), want (%d, %v)", c.in, c.ind, owner, ok, c.owner, c.ok)
		}
	}
}

func TestPfIndentAndFlags(t *testing.T) {
	for _, c := range []struct {
		in   string
		ind  int
		skip bool
	}{
		{"", 0, true}, {"   ", 3, true}, {" \t ", 1, true}, {"# c", 0, true}, {"  # c", 2, true}, {" \t# c", 1, true}, {"a", 0, false},
		{"  a", 2, false}, {"\ta", 0, false}, {"  \ta", 2, false}, {"a #", 0, false},
	} {
		if ind, skip := pfIndent(c.in); ind != c.ind || skip != c.skip {
			t.Errorf("pfIndent(%q) = (%d, %v), want (%d, %v)", c.in, ind, skip, c.ind, c.skip)
		}
	}
	for _, c := range []struct {
		in           string
		quote, block bool
	}{
		{"", false, false}, {"a: b", false, false}, {"a: \"b\"", true, false}, {"a: 'b", true, false}, {"a: |", false, true}, {"a: >-", false, true},
		{"a: \"|\"", true, true},
	} {
		if q, b := pfLineFlags(c.in); q != c.quote || b != c.block {
			t.Errorf("pfLineFlags(%q) = (%v, %v), want (%v, %v)", c.in, q, b, c.quote, c.block)
		}
	}
}

func TestPfNodePropsAndWhy(t *testing.T) {
	for in, want := range map[string]string{"x": "x", "&a x": "x", " &a  !t x": "x", "&a": "", "!t": "", "& ": "", "": "", "!a &b c d": "c d", "x &a": "x &a"} {
		if got := pfNodeProps(in); got != want {
			t.Errorf("pfNodeProps(%q) = %q, want %q", in, got, want)
		}
	}
	const outside = "multi-line scalar or tab-led line outside a job"
	for _, c := range []struct {
		sec, cur string
		ind      int
		jobLine  bool
		line     string
		want     string
	}{
		{"jobs", "a", 4, false, "x: \"y", "job name shape of a"},
		{"jobs", "a", 2, true, "b: \"y", "job name shape of b"},
		{"jobs", "a", 2, true, "b c", "job name shape of a"},
		{"jobs", "a", 0, false, "x: \"y", outside},
		{"jobs", "a", 0, false, "\tx", "job name shape of a"},
		{"jobs", "", 4, false, "x: \"y", outside},
		{"jobs", "", 2, true, "\tb:", outside},
		{"on", "a", 4, false, "x: \"y", outside},
		{"", "", 0, false, "x: \"y", outside},
	} {
		if got := pfScalarWhy(c.sec, c.cur, c.ind, c.jobLine, c.line); got != c.want {
			t.Errorf("pfScalarWhy(%+v) = %q, want %q", c, got, c.want)
		}
	}
}

func TestPfNextLine(t *testing.T) {
	for _, c := range []struct {
		in, line, tail string
		more           bool
	}{
		{"", "", "", false}, {"a", "a", "", false}, {"a\nb", "a", "b", true}, {"a\n", "a", "", true}, {"\n", "", "", true}, {"\n\nb", "", "\nb", true},
	} {
		if line, tail, more := pfNextLine(c.in); line != c.line || tail != c.tail || more != c.more {
			t.Errorf("pfNextLine(%q) = (%q, %q, %v), want (%q, %q, %v)", c.in, line, tail, more, c.line, c.tail, c.more)
		}
	}
	// walking the text with it yields the lines strings.Split does, which the reader used to walk
	for _, text := range []string{"", "a", "a\n", "\n", "a\nb\nc", "a\n\nb\n", "\n\n"} {
		var got []string
		for rest, more := text, true; more; {
			var l string
			l, rest, more = pfNextLine(rest)
			got = append(got, l)
		}
		if want := strings.Split(text, "\n"); !reflect.DeepEqual(got, want) {
			t.Errorf("lines of %q = %q, want %q", text, got, want)
		}
	}
}
