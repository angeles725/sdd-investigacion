package flakehunt

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// Each unit below pins one rule of the port in isolation (the differential test pins the whole). The table of
// bash `printf %q` answers was measured with bash 5.2 in the C and C.UTF-8 locales.

func TestQuote(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in   string
		utf8 bool
		want string
	}{
		{"", false, "''"}, {"abc-1.2/x_y:z=1@h+%", false, "abc-1.2/x_y:z=1@h+%"}, {"a b", false, `a\ b`}, {`a"b`, false, `a\"b`},
		{"a,b", false, `a\,b`}, {"{a}", false, `\{a\}`}, {"x[1]", false, `x\[1\]`}, {"a^b!c", false, `a\^b\!c`}, {`a\b`, false, `a\\b`},
		{"#a", false, `\#a`}, {"a#", false, "a#"}, {"~", false, `\~`}, {"a~", false, "a~"}, {"a=~b", false, `a=\~b`}, {"a:~b", false, `a:\~b`},
		{"a\nb", false, `$'a\nb'`}, {"a\tb", false, `$'a\tb'`}, {"a'b\n", false, `$'a\'b\n'`}, {"a\\b\n", false, `$'a\\b\n'`},
		{"a b\"c$d\n", false, `$'a b"c$d\n'`}, {"\x01", false, `$'\001'`}, {"\x1b", false, `$'\E'`}, {"\x7f", false, `$'\177'`},
		{"é", false, `$'\303\251'`}, {"é", true, "é"}, {"é\n", true, `$'é\n'`}, {"\xff", true, `$'\377'`}, {"a\xc3", true, `$'a\303'`},
		{"日本", false, `$'\346\227\245\346\234\254'`}, {"日本", true, "日本"},
	} {
		if got := quote(tc.in, tc.utf8); got != tc.want {
			t.Errorf("quote(%q, utf8=%v) = %s, want %s", tc.in, tc.utf8, got, tc.want)
		}
	}
	if got := quoteAll([]string{"gh", "a b", ""}, false); got != `gh a\ b '' ` {
		t.Errorf("quoteAll = %q: every word is followed by a space, the last one too", got)
	}
}

func TestUTF8LocalePrecedence(t *testing.T) {
	t.Parallel()
	get := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	for _, tc := range []struct {
		env  map[string]string
		want bool
	}{
		{nil, false}, {map[string]string{"LANG": "C.UTF-8"}, true}, {map[string]string{"LANG": "en_US.utf8"}, true},
		{map[string]string{"LC_ALL": "C", "LANG": "C.UTF-8"}, false}, {map[string]string{"LC_ALL": "C.UTF-8", "LANG": "C"}, true},
		{map[string]string{"LC_CTYPE": "C", "LANG": "C.UTF-8"}, false},
	} {
		if got := utf8Locale(get(tc.env)); got != tc.want {
			t.Errorf("utf8Locale(%v) = %v, want %v", tc.env, got, tc.want)
		}
	}
}

func TestFindExisting(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, listing, want string }{
		{"title prefix", "77\tflake: a.test.sh failed 1/2", "77"},
		{"first match wins", "5\tother\n6\tflake: a.test.sh x\n7\tflake: a.test.sh y", "6"},
		{"suite name inside another", "8\tflake: myflaky.test.sh x", ""},
		{"longer suite name", "9\tflake: a.test.sh.old x", ""},
		{"needs the trailing space", "10\tflake: a.test.sh", ""},
		{"case matters", "11\tFLAKE: a.test.sh x", ""},
		{"prefix of the title only", "12\tfix flake: a.test.sh x", ""},
		{"leading tab dropped", "\t13\tflake: a.test.sh x", "13"},
		{"run of tabs separates", "14\t\t\tflake: a.test.sh x", "14"},
		{"no tab at all", "flake: a.test.sh x", ""},
		{"empty listing", "", ""},
		{"title with tabs inside", "15\tflake: a.test.sh x\ty", "15"},
	} {
		if got := findExisting(tc.listing, "a.test.sh"); got != tc.want {
			t.Errorf("%s: findExisting = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestFilenameSafe(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]bool{"a.test.sh": true, "A-b_c.1": true, "": true, "a b": false, "a$b": false, "é": false, "a/b": false, "a\n": false,
		"azAZ09": true, "`": false, "{": false, "@": false, "[": false, "/": false, ":": false, "-._": true} {
		if got := filenameSafe(s); got != want {
			t.Errorf("filenameSafe(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestIntegerAndDecimal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in   string
		min  int64
		want int64
		ok   bool
	}{
		{"3", 1, 3, true}, {"0", 1, 0, false}, {"0", 0, 0, true}, {"007", 1, 7, true}, {"08", 1, 8, true}, {"", 1, 0, false}, {"-1", 0, 0, false},
		{"1.5", 1, 0, false}, {" 1", 1, 0, false}, {"1 ", 1, 0, false}, {"99999999999999999999", 1, 0, false}, {"9223372036854775807", 1, 9223372036854775807, true},
	} {
		if got, ok := integer(tc.in, tc.min); ok != tc.ok || ok && got != tc.want {
			t.Errorf("integer(%q, %d) = %d, %v; want %d, %v", tc.in, tc.min, got, ok, tc.want, tc.ok)
		}
	}
	if bound(1) != time.Second || bound(1<<62) <= 0 || bound(1<<62) < bound(1<<40) {
		t.Errorf("bound must be exact for small seconds and never overflow: %v %v", bound(1), bound(1<<62))
	}
	if got := bound(maxBoundSeconds); got != time.Duration(maxBoundSeconds)*time.Second {
		t.Errorf("the largest exact bound is %v, got %v", time.Duration(maxBoundSeconds)*time.Second, got)
	}
	if got := bound(maxBoundSeconds + 1); got != time.Duration(1<<62) {
		t.Errorf("one second past it is clamped to %v, got %v", time.Duration(1<<62), got)
	}
}

func TestParse(t *testing.T) {
	t.Parallel()
	o, f := parse([]string{"--repo", "R", "--runs", "5", "--load", "2", "--load-timeout", "9", "--suite-timeout", "8", "--suites", "L", "--suite", "a", "--suite", "b",
		"--tier", "core", "--out", "O", "--evidence-url", "http://x", "--prove-teeth", "--file-issues", "--file-issues=apply"})
	want := options{repo: "R", runs: "5", load: "2", loadTimeout: "9", suiteTimeout: "8", suitesFile: "L", suiteArgs: []string{"a", "b"}, tier: "core", out: "O",
		evidence: "http://x", prove: true, fileMode: "apply"}
	if f != nil || !reflect.DeepEqual(o, want) {
		t.Errorf("parse = %+v, %v; want %+v", o, f, want)
	}
	if o, _ := parse(nil); o.runs != "3" || o.suiteTimeout != "900" || o.tier != "all" || o.fileMode != "" {
		t.Errorf("defaults: %+v", o)
	}
	if o, _ := parse([]string{"--file-issues=apply", "--file-issues"}); o.fileMode != "dry" {
		t.Errorf("the last --file-issues wins: %q", o.fileMode)
	}
	for _, args := range [][]string{{"--repo"}, {"--suite"}, {"--runs", "1", "--out"}} {
		if _, f := parse(args); f == nil || f.help || f.msg != "" {
			t.Errorf("%v: a flag without its value is the bare usage text, got %+v", args, f)
		}
	}
	if _, f := parse([]string{"--bogus", "--help"}); f == nil || f.help || f.msg != "kit-flake-hunt: unknown argument: --bogus" {
		t.Errorf("an unknown argument before --help wins: %+v", f)
	}
	if _, f := parse([]string{"-h"}); f == nil || !f.help {
		t.Errorf("-h is help: %+v", f)
	}
}

func TestSuiteEnvDropsTheTokensAndSetsItsOwn(t *testing.T) {
	t.Parallel()
	got := suiteEnv([]string{"A=1", "GH_TOKEN=s", "TMPDIR=/old", "GITHUB_TOKEN=t", "FLAKE_HUNT_RUN=9", "B=2", "FLAKE_HUNT_OUT=/o"}, "/new", 3, "s/x.test.sh")
	want := []string{"A=1", "B=2", "FLAKE_HUNT_OUT=/o", "TMPDIR=/new", "FLAKE_HUNT_RUN=3", "FLAKE_HUNT_SUITE=s/x.test.sh"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("suiteEnv = %v, want %v", got, want)
	}
}

func TestCommandLine(t *testing.T) {
	t.Parallel()
	p := &plan{tools: map[string]string{"bash": "/b/bash", "node": "/n/node"}}
	if got := p.command("s/a.test.sh", "/r/s/a.test.sh"); !reflect.DeepEqual(got, []string{"/b/bash", "/r/s/a.test.sh"}) {
		t.Errorf("shell suite: %v", got)
	}
	p.o.prove = true
	if got := p.command("s/a.test.sh", "/r/s/a.test.sh"); !reflect.DeepEqual(got, []string{"/b/bash", "/r/s/a.test.sh", "--prove-teeth"}) {
		t.Errorf("shell suite with --prove-teeth: %v", got)
	}
	if got := p.command("s/a.test.mjs", "/r/s/a.test.mjs"); !reflect.DeepEqual(got, []string{"/n/node", "/r/s/a.test.mjs"}) {
		t.Errorf("an .mjs suite runs under node and never gets --prove-teeth: %v", got)
	}
}

func TestDefaultOutName(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 28, 2, 3, 4, 0, time.UTC)
	mk := func(env map[string]string) cli.Stdio {
		return cli.Stdio{Env: func(k string) string { return env[k] }, Clock: func() time.Time { return at }}
	}
	if got := defaultOut(mk(map[string]string{"XDG_STATE_HOME": "/x", "HOME": "/h"}), 42); got != "/x/research-sdd/flake-hunt/20261128T020304-42" {
		t.Errorf("with XDG_STATE_HOME: %s", got)
	}
	if got := defaultOut(mk(map[string]string{"HOME": "/h"}), 7); got != "/h/.local/state/research-sdd/flake-hunt/20261128T020304-7" {
		t.Errorf("under HOME: %s", got)
	}
}

func TestLogFactsAndVerdict(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	logs := map[string]string{
		"pass":     "== 3 passed · 0 failed ==\n",
		"nosum":    "  PASS a\n",
		"mal":      "== 3 passed · x failed ==\n",
		"failed":   "== 3 passed · 2 failed ==\n",
		"zero":     "== 0 passed · 0 failed ==\n",
		"huge-ok":  "== 99999999999999999999 passed · 0 failed ==\n",
		"huge-ko":  "== 1 passed · 99999999999999999999 failed ==\n",
		"skip":     "SKIP: nope\n== 1 passed · 0 failed ==\n",
		"nul-sum":  "a\x00b\n== 1 passed · 0 failed ==\n  FAIL  x\n",
		"nul-mal":  "a\x00b\npassed and failed\n",
		"nul-none": "a\x00b\n  PASS x\n",
		"nul-skp":  "a\x00b\nSKIP: x\n",
		"failrc":   "  FAIL  \tx\ty\n",
	}
	for n, body := range logs {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	at := func(n string) string { return filepath.Join(dir, n) }
	for _, tc := range []struct {
		log         string
		rc          int
		wantStatus  string
		wantFirst   string
		description string
	}{
		{"pass", 0, statPass, "", "a clean summary"},
		{"nosum", 0, statFail, "exit 0 but no '== N passed · M failed ==' summary line in " + at("nosum"), "no summary"},
		{"mal", 0, statFail, "exit 0 but malformed summary line (want '== N passed · M failed ==') in " + at("mal"), "malformed"},
		{"failed", 0, statFail, "exit 0 but the summary reports 2 failed", "failures in the summary"},
		{"zero", 0, statFail, "exit 0 but the summary reports zero test cases", "zero cases"},
		{"huge-ok", 0, statPass, "", "a count beyond int64 is judged by its digits"},
		{"huge-ko", 0, statFail, "exit 0 but the summary reports 99999999999999999999 failed", "a failure count beyond int64"},
		{"skip", 0, statSkip, "", "a SKIP line"},
		{"nul-sum", 0, statFail, "exit 0 but malformed summary line (want '== N passed · M failed ==') in " + at("nul-sum"), "binary log: grep prints no summary line, so a line naming both words reads as malformed"},
		{"nul-none", 0, statFail, "exit 0 but no '== N passed · M failed ==' summary line in " + at("nul-none"), "binary log with no summary words"},
		{"nul-mal", 0, statFail, "exit 0 but malformed summary line (want '== N passed · M failed ==') in " + at("nul-mal"), "binary log: -q still matches"},
		{"nul-skp", 0, statSkip, "", "binary log: SKIP still found by grep -q"},
		{"pass", 3, statFail, "exit=3, no '  FAIL  ' line in " + at("pass"), "non-zero exit with no FAIL line"},
		{"failrc", 3, statFail, "FAIL   x y", "tabs become spaces, leading blanks go"},
		{"nul-sum", 3, statFail, "exit=3, no '  FAIL  ' line in " + at("nul-sum"), "binary log: grep prints no FAIL line"},
		{"pass", 124, statTimeout, "exit=124, no '  FAIL  ' line in " + at("pass"), "exit 124 is a timeout"},
	} {
		status, first := verdict(suiteRun{rc: tc.rc}, readLog(at(tc.log)), at(tc.log))
		if status != tc.wantStatus || first != tc.wantFirst {
			t.Errorf("%s: verdict = %s %q, want %s %q", tc.description, status, first, tc.wantStatus, tc.wantFirst)
		}
	}
}

func TestLocate(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, dir+"/lnk"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ in, want, why string }{
		{dir + "/new/deep/dir", dir + "/new/deep/dir", ""},
		{dir + "/lnk/new", dir + "/new", ""},
		{dir + "/new/", dir + "/new/", ""},
		{"/fh-nonexistent-top-level-dir", "/fh-nonexistent-top-level-dir", ""},
		{dir + "/missing/../x", "", "output directory '" + dir + "/missing/../x' has a '.' or '..' component below its first missing directory; pass a normalized --out"},
		{dir + "/missing/./x", "", "output directory '" + dir + "/missing/./x' has a '.' or '..' component below its first missing directory; pass a normalized --out"},
	} {
		if got, why := locate(tc.in); got != tc.want || why != tc.why {
			t.Errorf("locate(%q) = %q, %q; want %q, %q", tc.in, got, why, tc.want, tc.why)
		}
	}
	if _, err := os.Stat("/fh-nonexistent-top-level-dir"); err == nil {
		t.Errorf("locate created a directory")
	}
}
