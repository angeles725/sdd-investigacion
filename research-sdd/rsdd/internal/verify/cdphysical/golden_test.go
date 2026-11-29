package cdphysical

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

// Recorded goldens: what the FROZEN verify-cd-physical.sh printed (stdout, stderr, exit code) for every case of the
// shared tables. This test runs in BOTH builds. The default build records them from the script (never from the Go
// side), so a golden cannot be recorded green against the port, and also compares the Go side with the script live
// (differential_test.go); the nodiff build (what mutation testing compiles) replays only the Go side against the
// file, which is what kills mutants on a host without bash.
//
// A stale golden FAILS. Re-record deliberately, in the default build, with
//
//	go test ./internal/verify/cdphysical/ -run 'Golden' -update-cdphysical
var updateGoldens = flag.Bool("update-cdphysical", false, "re-record testdata/golden/cases.golden from the frozen script (default build only)")

var goldenPath = filepath.Join("testdata", "golden", "cases.golden")

// norm writes the corpus directory {D}, so an entry does not depend on where the temporary directory is.
func norm(s, dir string) string { return strings.ReplaceAll(s, dir, "{D}") }

func renderEntry(c runCase, dir string, o observed) string {
	args := fmt.Sprintf("%q", c.args)
	if c.kit {
		args = "[kit default scope " + c.toolbelt() + "]"
	}
	return fmt.Sprintf("%s\n  args   %s\n  files  %s\n  exit   %d\n  stdout %q\n  stderr %q\n",
		c.name, args, digestCase(c), o.code, norm(o.stdout, dir), norm(o.stderr, dir))
}

// digestCase pins the corpus bytes of a case without repeating them: a changed file changes the digest.
func digestCase(c runCase) string {
	names := make([]string, 0, len(c.files))
	for n := range c.files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		fmt.Fprintf(h, "%q:%q;", n, c.files[n])
	}
	links := make([]string, 0, len(c.links))
	for n, target := range c.links {
		links = append(links, fmt.Sprintf("%q->%q;", n, target))
	}
	sort.Strings(links)
	fmt.Fprintf(h, "links:%s;kit:%v,%q,%q", strings.Join(links, ""), c.kit, c.kitRoot, c.kitVia)
	return fmt.Sprintf("n=%d sha256=%x", len(c.files), h.Sum(nil)[:8])
}

func allCases() []runCase {
	cs := append(classCases(), edgeCases()...)
	return append(cs, generatedCases()...)
}

func goldenCases() []runCase { return allCases() }

func TestGoldens(t *testing.T) {
	t.Parallel()
	cases := goldenCases()
	names := make([]string, len(cases))
	seen := map[string]bool{}
	for i, c := range cases {
		if seen[c.name] || strings.Contains(c.name, "\n") {
			t.Fatalf("case name %q is repeated or holds a newline: golden names must be unique single lines", c.name)
		}
		seen[c.name], names[i] = true, c.name
	}
	if *updateGoldens {
		recordGoldens(t, cases)
		return
	}
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("golden file: %v (record it with -update-cdphysical in the default build)", err)
	}
	// Entries are six lines: the name, then args, files, exit, stdout and stderr.
	const perEntry = 6
	recorded := map[string]string{}
	ls := strings.SplitAfter(string(raw), "\n")
	for i := 0; i+perEntry <= len(ls); i += perEntry {
		recorded[strings.TrimSuffix(ls[i], "\n")] = strings.Join(ls[i:i+perEntry], "")
	}
	if len(recorded) != len(cases) {
		t.Errorf("the golden file holds %d entries, the case tables produce %d: stale golden (re-record with -update-cdphysical)", len(recorded), len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := build(t, c)
			got := renderEntry(c, dir, runGo(dir, goArgs(c, dir)...))
			want, ok := recorded[c.name]
			if !ok {
				t.Fatalf("no golden recorded (re-record with -update-cdphysical)")
			}
			if want != got {
				t.Errorf("differs from the golden\n--- golden (the frozen script)\n%s--- go\n%s", want, got)
			}
		})
	}
}

func recordGoldens(t *testing.T, cases []runCase) {
	t.Helper()
	if recordOracle == nil {
		t.Fatal("-update-cdphysical needs the default build (the frozen script is the source of the goldens)")
	}
	entries := make([]string, len(cases))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6) // each case is one bash child: bounded, never one per case
	for i, c := range cases {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			dir := build(t, c)
			entries[i] = renderEntry(c, dir, recordOracle(t, c, dir))
		}()
	}
	wg.Wait()
	b := strings.Builder{}
	for _, e := range entries {
		b.WriteString(e)
	}
	must(t, os.MkdirAll(filepath.Dir(goldenPath), 0o755))
	must(t, os.WriteFile(goldenPath, []byte(b.String()), 0o644))
	t.Logf("recorded %d golden entries", len(cases))
}
