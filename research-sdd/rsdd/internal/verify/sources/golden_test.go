package sources

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Recorded goldens: what the frozen verify-sources.sh printed (stdout, stderr, exit code) for every case of the
// tables, as the Go command prints it. This test runs in BOTH builds. The default build also compares the Go side
// against the bash script (differential_test.go), so a golden that differs from the script cannot be recorded green;
// the nodiff build (what mutation testing compiles) replays only the Go side against the file, which is what kills
// mutants without bash.
//
// A stale golden FAILS. Re-record deliberately, in the default build, with
//
//	go test ./internal/verify/sources/ -run 'Golden|Differential' -update-sources
var updateGoldens = flag.Bool("update-sources", false, "re-record testdata/golden/cases.golden from the Go side (default build, after the differential passes)")

var goldenPath = filepath.Join("testdata", "golden", "cases.golden")

// digestFixture pins the corpus of a case without repeating it: a changed file, link or mode changes the digest.
func digestFixture(fx fixture) string {
	h := sha256.New()
	for _, n := range keysOf(fx.files) {
		fmt.Fprintf(h, "f%q:%q;", n, fx.files[n])
	}
	for _, n := range keysOf(fx.links) {
		fmt.Fprintf(h, "l%q:%q;", n, fx.links[n])
	}
	modes := make([]string, 0, len(fx.modes))
	for n, md := range fx.modes {
		modes = append(modes, fmt.Sprintf("%s=%o", n, md))
	}
	sort.Strings(modes)
	fmt.Fprintf(h, "m%q", modes)
	return fmt.Sprintf("n=%d sha256=%x", len(fx.files)+len(fx.links), h.Sum(nil)[:8])
}

// goldenEntry runs one case in process and renders it; the temporary directory is written {D} (and its symlink {L}).
func goldenEntry(t *testing.T, c runCase) string {
	t.Helper()
	dir := c.fx.build(t)
	got := runGo(c.argsFor(dir)...)
	link := strings.TrimSuffix(dir, "/c") + "/ln"
	norm := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, link, "{L}"), dir, "{D}") }
	return fmt.Sprintf("%s\n  args   %q\n  files  %s\n  exit   %d\n  stdout %q\n  stderr %q\n",
		c.name, c.args, digestFixture(c.fx), got.code, norm(got.stdout), norm(got.stderr))
}

func goldenCases() []runCase {
	var out []runCase
	for _, c := range allCases() {
		if !c.diffOnly {
			out = append(out, c)
		}
	}
	return out
}

func TestGoldens(t *testing.T) {
	cases := goldenCases()
	names := make([]string, len(cases))
	entries := make(map[string]string, len(cases))
	for i, c := range cases {
		names[i] = c.name
		if c.unreadable && os.Geteuid() == 0 {
			continue // root reads a mode 000 file: the entry cannot be produced here
		}
		entries[c.name] = goldenEntry(t, c)
	}
	if *updateGoldens {
		var b strings.Builder
		for _, n := range names {
			b.WriteString(entries[n])
		}
		must(t, os.MkdirAll(filepath.Dir(goldenPath), 0o755))
		must(t, os.WriteFile(goldenPath, []byte(b.String()), 0o644))
		t.Logf("recorded %d golden entries", len(names))
		return
	}
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("golden file: %v (record it with -update-sources in the default build)", err)
	}
	// Entries are six lines: the name, then args, files, exit, stdout and stderr.
	const perEntry = 6
	recorded := map[string]string{}
	lines := strings.SplitAfter(string(raw), "\n")
	for i := 0; i+perEntry <= len(lines); i += perEntry {
		recorded[strings.TrimSuffix(lines[i], "\n")] = strings.Join(lines[i:i+perEntry], "")
	}
	if len(recorded) != len(names) {
		t.Errorf("the golden file holds %d entries, the case tables produce %d: stale golden (re-record with -update-sources)", len(recorded), len(names))
	}
	for _, n := range names {
		want, ok := recorded[n]
		if !ok {
			t.Errorf("%s: no golden recorded (re-record with -update-sources)", n)
			continue
		}
		if got, ran := entries[n]; ran && want != got {
			t.Errorf("%s: differs from the golden\n--- golden\n%s--- go\n%s", n, want, got)
		}
	}
}

func TestGoldenFileHoldsEveryCaseOnce(t *testing.T) {
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Skip("no golden file yet")
	}
	for _, c := range goldenCases() {
		if n := strings.Count(string(raw), "\n"+c.name+"\n") + btoi(strings.HasPrefix(string(raw), c.name+"\n")); n != 1 {
			t.Errorf("%s appears %d times in the golden file", c.name, n)
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
