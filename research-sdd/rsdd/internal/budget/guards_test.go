package budget

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// Guards the differential tests pin against the frozen script, pinned here too so they also hold under -tags
// nodiff, the tag the mutation run uses (kit issue #2592): the pi record counters, the sandbox copy's failure
// report, where the work directory goes, a `hooks` value that is not an object, and the --toolbelt flag.

// Every record kind moves the counters the report prints: exact output, so no counter can drift unseen.
func TestReducePiCounts(t *testing.T) {
	const n = "abc"
	run := func(nexts int, recs ...string) string {
		var b bytes.Buffer
		(&meter{out: &b}).reducePi(strings.Join(recs, "\n")+"\n", n, nexts)
		return b.String()
	}
	got := run(3, n+"\tS\ta.ts\tk\t10\tpending", n+"\tS\tb.ts\tk\t20\tdegraded-text", n+"\tT\ta.ts\t1", n+"\tT\tb.ts\t1",
		n+"\tU\tc.ts\treturned systemPrompt", n+"\tE\tc.ts\tload failed: boom", n+"\tZ\t3")
	want := "section[a.ts] k chars=10 status=degraded(sweeps pending)\n" +
		"section[b.ts] k chars=20 status=degraded(section text reports DEGRADED)\n" +
		"ext[c.ts] status=unmeasured(returned systemPrompt)\n" +
		"ext[c.ts] status=degraded(load failed: boom)\n" +
		"aggregate[pi]: 30 chars (budget < 8000) OK (partial: 4 degraded)\n" +
		"state: degraded (4 of 6 pi records could not be fully measured)\n"
	if got != want {
		t.Errorf("pending, degraded text, unmeasured and failed extension:\n got %q\nwant %q", got, want)
	}
	got = run(2, n+"\tS\ta.ts\tk\t5\tok", n+"\tT\ta.ts\t1", "garbage")
	want = "section[a.ts] k chars=5 status=ok\n" +
		"harness: degraded(incomplete record set: 1 of 2 extensions finished, closing marker missing)\n" +
		"harness: degraded(1 unauthenticated or malformed record line(s) ignored: an extension wrote to the helper's stdout)\n" +
		"aggregate[pi]: 5 chars (budget < 8000) OK (partial: 2 degraded)\n" +
		"state: degraded (2 of 4 pi records could not be fully measured)\n"
	if got != want {
		t.Errorf("short record set with a forged line:\n got %q\nwant %q", got, want)
	}
}

// copyClaude reports the first stderr line of a cp that failed, and nothing when every copy worked.
func TestCopyClaudeReportsFailure(t *testing.T) {
	src, bin := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "entry"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	run := func(path string) (string, string) {
		dst := t.TempDir()
		fail := env{stdioFor([]string{"PATH=" + path}, "/", &out, &errb)}.copyClaude(src, dst)
		b, _ := os.ReadFile(filepath.Join(dst, "entry"))
		return fail, string(b)
	}
	if fail, copied := run(os.Getenv("PATH")); fail != "" || copied != "x" {
		t.Errorf("a working cp: fail %q, copied %q", fail, copied)
	}
	if err := os.WriteFile(filepath.Join(bin, "cp"), []byte("#!/bin/sh\necho 'cp: cannot open entry: boom' >&2\necho second >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if fail, copied := run(bin); fail != "cp: cannot open entry: boom" || copied != "" {
		t.Errorf("a failing cp: fail %q (want its first stderr line), copied %q", fail, copied)
	}
	if fail, _ := run(t.TempDir()); fail != "cp: command not found" {
		t.Errorf("no cp on PATH: fail %q", fail)
	}
}

// The work directory goes where `mktemp -d` puts one: $TMPDIR, else /tmp.
func TestTmpRoot(t *testing.T) {
	var out, errb bytes.Buffer
	for _, c := range []struct {
		env  []string
		want string
	}{{[]string{"TMPDIR=/some/where"}, "/some/where"}, {nil, "/tmp"}, {[]string{"TMPDIR="}, "/tmp"}} {
		if got := (&meter{env: env{stdioFor(c.env, "/", &out, &errb)}}).tmpRoot(); got != c.want {
			t.Errorf("tmpRoot with %q = %q, want %q", c.env, got, c.want)
		}
	}
}

// An absent or null `hooks` selects nothing; one that is neither null nor an object fails the selection, as jq did.
func TestSelectHooksValueShapes(t *testing.T) {
	for body, wantErr := range map[string]string{
		`{}`: "", `{"hooks":null}`: "", `{"hooks":{}}`: "",
		`{"hooks":"x"}`: `Cannot index string with string "SessionStart"`,
		`{"hooks":[]}`:  `Cannot index array with string "SessionStart"`,
		`{"hooks":5}`:   `Cannot index number with string "SessionStart"`,
	} {
		doc, ok := parseSettings([]byte(body))
		if !ok {
			t.Fatalf("settings %s did not parse", body)
		}
		stream, err := selectHooks(doc, "startup")
		if got := map[bool]string{true: "", false: errText(err)}[err == nil]; got != wantErr || stream != "" {
			t.Errorf("selectHooks(%s) = %q, %q; want an empty stream and error %q", body, stream, got, wantErr)
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// head -1 and cut -c1-120 of a tool's complaint.
func TestFirstLineCut120(t *testing.T) {
	for in, want := range map[string]string{"": "", "one": "one", "a\nb\nc": "a", "\nsecond": "", "tail\n": "tail"} {
		if got := firstLine([]byte(in)); got != want {
			t.Errorf("firstLine(%q) = %q, want %q", in, got, want)
		}
	}
	for _, n := range []int{0, 1, 119, 120, 121, 500} {
		if got, want := cut120(strings.Repeat("é", n)), strings.Repeat("é", n)[:min(2*n, 120)]; got != want {
			t.Errorf("cut120 of %d two-byte characters keeps %d bytes, want %d", n, len(got), len(want))
		}
	}
}

// Where the pi harness looks for the kit, its extension and the measuring helper, read from the typed lines it
// prints before any sandbox is needed. A stand-in node that claims type stripping gets the run that far.
func TestPiLocations(t *testing.T) {
	sb := newSbx(t)
	bin := sb.mkbin("bin-fakenode", "node", "bwrap") // no bwrap: a run that finds everything stops at the sandbox
	sb.shim(bin, "node", "#!/bin/sh\necho strip\n")
	tb := filepath.Join(sb.root, "k1", "toolbelt")       // a toolbelt with no helper in it
	tbHelper := filepath.Join(sb.root, "k3", "toolbelt") // and one that has it
	for _, d := range []string{tb, filepath.Join(tbHelper, "lib")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(tbHelper, "lib", "session-budget-pi.mjs"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	extFile := filepath.Join(sb.root, "ext.ts")
	if err := os.WriteFile(extFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	target := sb.target("empty")
	for _, c := range []struct {
		what     string
		env      []string
		args     []string
		kit, why string
	}{
		{"the kit is the toolbelt's parent, the extension is the kit's", nil, []string{"--toolbelt", tb},
			filepath.Dir(tb), "kit extension not found: " + filepath.Dir(tb) + "/install/pi/research-sdd-hooks.ts"},
		{"RSDD_BUDGET_KIT names the kit", []string{"RSDD_BUDGET_KIT=/k2"}, []string{"--toolbelt", tb},
			"/k2", "kit extension not found: /k2/install/pi/research-sdd-hooks.ts"},
		{"RSDD_BUDGET_PI_HOOKS names the extension; the helper is the toolbelt's", []string{"RSDD_BUDGET_PI_HOOKS=" + extFile}, []string{"--toolbelt", tb},
			filepath.Dir(tb), "measuring helper not found: " + tb + "/lib/session-budget-pi.mjs"},
		{"no toolbelt at all", []string{"RSDD_BUDGET_PI_HOOKS=" + extFile, "RESEARCH_SDD_KIT=" + sb.root + "/no-such-kit"}, nil,
			"", "measuring helper not found: lib/session-budget-pi.mjs (toolbelt directory unknown; run it through verify-session-budget.sh)"},
		{"extension and helper found: the next need is the sandbox", []string{"RSDD_BUDGET_PI_HOOKS=" + extFile}, []string{"--toolbelt", tbHelper},
			filepath.Dir(tbHelper), "no-sandbox: bwrap not installed"},
	} {
		var out, errb bytes.Buffer
		args := append(append([]string{"budget", "session"}, c.args...), "--harness", "pi", target)
		rc := cli.Run(Commands, args, stdioFor(sb.environ(append([]string{"PATH=" + bin}, c.env...)...), sb.cwd, &out, &errb))
		ls := lines(out.String())
		want := []string{"kit: " + c.kit, "pi: DEGRADED — " + c.why, "state: degraded (" + c.why + "; nothing was measured on pi)", piMixedLine()}
		if rc != 0 || len(ls) < 4 || strings.Join(ls[len(ls)-4:], "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: rc=%d, last lines\n%s\nwant\n%s", c.what, rc, strings.Join(ls, "\n"), strings.Join(want, "\n"))
		}
	}
}

// --toolbelt takes a value and is only read in first position; without a target the run is a usage error.
func TestToolbeltFlagUsage(t *testing.T) {
	d := t.TempDir()
	for _, args := range [][]string{{"--toolbelt"}, {"--toolbelt", d}, {d, "--toolbelt", d}, {"--toolbelt", d, "--toolbelt", d}, {"--harness"}, {"--toolbelt", d, "--harness"}} {
		var out, errb bytes.Buffer
		rc := runCLI(append([]string{"budget", "session"}, args...), &out, &errb)
		if rc != 2 || out.Len() != 0 || errb.String() != usageLine+"\n" {
			t.Errorf("args %q: rc=%d stdout=%q stderr=%q; want the usage line and rc 2", args, rc, out.String(), errb.String())
		}
	}
	var out, errb bytes.Buffer
	if rc := runCLI([]string{"budget", "session", "--toolbelt", "/nowhere", d}, &out, &errb); rc != 0 || !strings.HasPrefix(out.String(), "verify-session-budget: ") {
		t.Errorf("--toolbelt <dir> <target> is a run: rc=%d stdout=%q stderr=%q", rc, out.String(), errb.String())
	}
}
