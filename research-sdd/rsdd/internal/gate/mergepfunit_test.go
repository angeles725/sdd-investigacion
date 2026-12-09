package gate

import "testing"

// Unit tests of the helpers behind pfScanWorkflow (kit issue #2859): the edges of each rule, one call per case.

func TestPfBareAndStrip(t *testing.T) {
	for _, c := range []struct{ in, bare, strip string }{
		{"a", "a", "a"},
		{"  a  ", "a", "a"},
		{"a # c", "a", "a"},
		{"a\t# c", "a", "a"},
		{"a  \t # c", "a", "a"},
		{"a#c", "a#c", "a#c"},
		{" # c", "", ""},
		{"#c", "#c", "#c"},
		{"\"a b\" # c", "\"a b\"", "a b"},
		{"'x'", "'x'", "x"},
		{"\"x'", "\"x'", "\"x'"},
		{"'x\"", "'x\"", "'x\""},
		{"\"", "\"", "\""},
		{"\"\"", "\"\"", ""},
		{"", "", ""},
		{"a b", "a b", "a b"},
	} {
		if got := pfBare(c.in); got != c.bare {
			t.Errorf("pfBare(%q) = %q, want %q", c.in, got, c.bare)
		}
		if got := pfStrip(c.in); got != c.strip {
			t.Errorf("pfStrip(%q) = %q, want %q", c.in, got, c.strip)
		}
	}
}

func TestPfColonsAndJobKey(t *testing.T) {
	for _, c := range []struct{ in, before, after string }{
		{"a:b:c", "a", "b:c"}, {":x", "", "x"}, {"a:", "a", ""}, {"abc", "abc", "abc"}, {"", "", ""},
	} {
		if got := beforeColon(c.in); got != c.before {
			t.Errorf("beforeColon(%q) = %q, want %q", c.in, got, c.before)
		}
		if got := afterColon(c.in); got != c.after {
			t.Errorf("afterColon(%q) = %q, want %q", c.in, got, c.after)
		}
	}
	for in, want := range map[string]bool{
		"a:": true, "z:": true, "A:": true, "Z:": true, "0:": true, "9:": true, "_:": true, "-:": true, "ab-C_9: x": true,
		"@:": false, "[:": false, "`:": false, "{:": false, "/:": false, ":": false, "": false, "a": false, "ab": false, "a :": false, "\"a\":": false,
	} {
		if got := pfJobKey(in); got != want {
			t.Errorf("pfJobKey(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestPfKeyColon(t *testing.T) {
	for in, want := range map[string]int{
		"a: b": 1, "a:": 1, "a:\tb": 1, "a:b: c": 3, ":": 0, "a:b": -1, "a": -1, "": -1,
		"a #b: c": -1, "a#b: c": 3, "#a: b": 2, "a: b # c: d": 1, "a\t#b: c": -1,
	} {
		if got := pfKeyColon(in); got != want {
			t.Errorf("pfKeyColon(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestPfBodyKey(t *testing.T) {
	for _, c := range []struct {
		in   string
		kind pfKeyKind
		val  string
	}{
		{"name: x", pfKeyName, " x"}, {"name:x", pfKeyName, "x"}, {"name :  x", pfKeyName, "  x"}, {"name  :", pfKeyName, ""},
		{"name\t: x", pfKeyOdd, ""}, {"name :x", pfKeyOdd, ""}, {"Name: x", pfKeyOdd, ""}, {"nAME : x", pfKeyOdd, ""},
		{"names: x", pfKeyOther, ""}, {"name", pfKeyOther, ""}, {"runs-on: x", pfKeyOther, ""}, {"- name: x", pfKeyOther, ""},
		{"?", pfKeyOdd, ""}, {"? name", pfKeyOdd, ""}, {"?\tname", pfKeyOdd, ""}, {"?name: x", pfKeyOther, ""},
		{"\"name\": x", pfKeyOdd, ""}, {"'name' : x", pfKeyOdd, ""}, {"\" Name \": x", pfKeyOdd, ""}, {"\"na\\x6de\": x", pfKeyOdd, ""},
		{"\"runs-on\": x", pfKeyOther, ""}, {"\"name\" x", pfKeyOther, ""}, {"\"name", pfKeyOther, ""}, {"\"name\"", pfKeyOther, ""},
	} {
		kind, val := pfBodyKey(c.in)
		if kind != c.kind || val != c.val {
			t.Errorf("pfBodyKey(%q) = (%d, %q), want (%d, %q)", c.in, kind, val, c.kind, c.val)
		}
	}
}

func TestPfQuoteEnd(t *testing.T) {
	for in, want := range map[string]int{
		"\"a\"": 3, "'a'": 3, "\"a\" b": 3, "\"a": -1, "'a": -1, "\"": -1, "\"a\\\"b\"": 6, "\"a\\\\\"": 5, "\"a\\": -1,
		"'a''b'": 6, "'a'''": 5, "'a''": -1, "'a\\'": 4, "\"a'\"": 4, "'a\"'": 4,
	} {
		if got := pfQuoteEnd(in); got != want {
			t.Errorf("pfQuoteEnd(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestPfJobName(t *testing.T) {
	for _, c := range []struct {
		in, name string
		ok       bool
	}{
		{" x", "x", true}, {" ~", "id", true}, {" null # c", "id", true}, {" \"null\"", "null", true}, {" Null", "", false},
		{"", "", false}, {" # c", "", false}, {" a-${{ b }}", "", false}, {" >", "", false}, {" |", "", false}, {" &a", "", false},
		{" *a", "", false}, {" !t", "", false}, {" a>b", "a>b", true},
	} {
		if name, ok := pfJobName("id", c.in); name != c.name || ok != c.ok {
			t.Errorf("pfJobName(%q) = (%q, %v), want (%q, %v)", c.in, name, ok, c.name, c.ok)
		}
	}
}

func TestPfMixedEnds(t *testing.T) {
	for in, want := range map[string]bool{
		"": false, "a\nb": false, "a\r\nb\r\nc": false, "a\r\nb\r\nc\r": false, "a\r": false, "\r": false,
		"a\nb\r": true, "a\r\nb\n": true, "a\r\nb\nc\r\n": true, "a\rb": true, "a\r\nb\rc\r\n": true, "a\r\r\nb": true, "\r\n\n": true,
	} {
		if got := pfMixedEnds(in); got != want {
			t.Errorf("pfMixedEnds(%q) = %v, want %v", in, got, want)
		}
	}
}
