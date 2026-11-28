//go:build !nodiff

package flakehunt

import (
	"encoding/json"
	"flag"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// updateGolden rewrites testdata/golden/scenarios.json from the frozen legacy script:
//
//	go test ./internal/maint/flakehunt -run TestFlakeHuntDifferential -update-golden
var updateGolden = flag.Bool("update-golden", false, "rewrite testdata/golden/scenarios.json from the legacy script")

// slots bounds the scenarios running at once: each one forks suites and busy loops.
var slots = make(chan struct{}, 4)

// legacy runs the frozen bash script (staged below stage) in the world.
func legacy(w *world, stage string, sc scenario) ran {
	r := kitworld.RunBash(w.t, sc.cwdIn(w), w.env(sc.gh, sc.env), stage+"/"+legacyName, sc.args(w)...)
	return ran{w.norm(r.Out), bashNoise.ReplaceAllString(w.norm(r.Err), ""), r.RC, w.snapshot()}
}

// bashNoise is what bash and coreutils themselves print on stderr in the legacy run, and the Go command does not:
// mkdir's own refusal (the tool's typed line follows it), a job-status line when a suite dies of SIGKILL, and the
// `[` complaint about a number beyond int64 (the typed refusal follows it). Declared divergences, one row each in
// tool-registry.d/kit-flake-hunt.md.
var bashNoise = regexp.MustCompile(`(?m)^(mkdir: cannot create directory [^\n]*|[^\n]*kit-flake-hunt\.sh: line [0-9]+: [^\n]*)\n`)

// The differential test: every scenario builds two identical worlds, runs the frozen legacy script (testdata/legacy)
// in one and the Go command in the other, and the two must agree on exit code, stdout, stderr and every file written
// below the world (the out dir, the gh stub's records, whatever the fake suites wrote), byte for byte. Under -tags
// nodiff (the mutation run, which has no bash oracle) the same scenarios replay against the goldens this test records.
func TestFlakeHuntDifferential(t *testing.T) {
	stage := kitworld.Stage(t, "testdata/legacy", legacyName)
	golden := map[string]goldenCase{}
	for _, sc := range allScenarios() {
		golden[sc.name] = goldenCase{}
	}
	results := make(chan struct {
		name string
		g    goldenCase
	}, len(golden))
	t.Run("scenarios", func(t *testing.T) {
		for _, sc := range allScenarios() {
			t.Run(sc.name, func(t *testing.T) {
				t.Parallel()
				slots <- struct{}{}
				defer func() { <-slots }()
				wl, wg := newWorld(t), newWorld(t)
				sc.build(wl)
				sc.build(wg)
				l := legacy(wl, stage, sc)
				g := wg.goRun(sc.cwdIn(wg), wg.env(sc.gh, sc.env), sc.args(wg))
				if l.rc != sc.want || g.rc != sc.want {
					t.Fatalf("exit codes: legacy %d, go %d, scenario wants %d\nlegacy out=%q err=%q\ngo out=%q err=%q", l.rc, g.rc, sc.want, l.out, l.err, g.out, g.err)
				}
				if l.out != g.out {
					t.Errorf("stdout differs\n--- legacy\n%s\n--- go\n%s", l.out, g.out)
				}
				if l.err != g.err {
					t.Errorf("stderr differs\n--- legacy\n%s\n--- go\n%s", l.err, g.err)
				}
				if !reflect.DeepEqual(l.snap, g.snap) {
					t.Errorf("written files differ\n%s", snapDiff(l.snap, g.snap))
				}
				if strings.TrimSpace(l.out+l.err) == "" && len(l.snap) == 0 {
					t.Errorf("the oracle printed and wrote nothing: the comparison would prove nothing")
				}
				results <- struct {
					name string
					g    goldenCase
				}{sc.name, goldenCase{Out: l.out, Err: l.err, RC: l.rc, Files: l.snap}}
			})
		}
	})
	close(results)
	if *updateGolden {
		for r := range results {
			golden[r.name] = r.g
		}
		b, err := json.MarshalIndent(golden, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenFile, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// snapDiff names the paths whose presence or content differs, legacy first.
func snapDiff(l, g map[string]string) string {
	var b strings.Builder
	seen := map[string]bool{}
	for _, p := range append(sorted(l), sorted(g)...) {
		if seen[p] {
			continue
		}
		seen[p] = true
		lv, lok := l[p]
		gv, gok := g[p]
		if lok != gok || lv != gv {
			b.WriteString("  " + p + ": legacy " + show(lv, lok) + " | go " + show(gv, gok) + "\n")
		}
	}
	return b.String()
}

func show(v string, ok bool) string {
	if !ok {
		return "(absent)"
	}
	return "`" + v + "`"
}
