//go:build unix && !nodiff

package census

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/execfile"
)

// Differential test: the FROZEN legacy script (testdata/legacy, the bytes of toolbelt/census-target.sh before the
// port) and the Go command run the same case in the same world, under the C locale and under C.UTF-8; stdout,
// stderr and the exit code must be equal. The legacy side also (re)generates testdata/replay/cases.json with
// CENSUS_UPDATE=1, so replay_test.go, which runs everywhere (including gremlins' -tags nodiff builds), checks the
// port against the same recorded behaviour without bash driving the legacy script. A missing bash FAILS: a skipped
// differential proves nothing.

// The frozen oracle is deliberate: refreeze by copying the script from the toolbelt and updating the digest in the
// same commit, with the reason.
const (
	legacyPath = "testdata/legacy/census-target.sh"
	legacySHA  = "468e5d6d1acfc10baa354a1003bd4838078f26cbbee114377739c518ea1ba820"
)

func TestLegacyOracleIsFrozen(t *testing.T) {
	data, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != legacySHA {
		t.Errorf("%s changed: sha256 %s, pinned %s", legacyPath, got, legacySHA)
	}
}

func updateReplay() bool { return os.Getenv("CENSUS_UPDATE") == "1" }

func needBash(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("differential: bash not found in PATH; the Go port is NOT proven against the legacy script: %v", err)
	}
	return bash
}

var utf8Once sync.Once

// needUTF8Locale fails when the machine has no C.UTF-8 locale: the legacy side would silently run as C and the
// UTF-8 half of the differential would compare nothing.
func needUTF8Locale(t *testing.T, bash string) {
	t.Helper()
	utf8Once.Do(func() {
		c := exec.Command(bash, "-c", "printf %s ${#1}", "_", "é")
		c.Env = []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=" + locUTF8}
		out, err := c.Output()
		if err != nil || string(out) != "1" {
			t.Errorf("the %s locale is not installed (bash counts %q characters in é): the UTF-8 half of the differential would not run", locUTF8, out)
		}
	})
}

// stage writes the frozen script into a fresh directory outside every world.
func stage(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "census-target.sh")
	must(t, execfile.WriteFile(p, data, 0o755))
	return p
}

// reGawkMultibyte is the diagnostic gawk prints, once, at the first record that holds bytes that are not valid in a
// UTF-8 locale. Its FNR is the position of that record in find's directory order, which the port does not track:
// a declared divergence (the classification of such a name IS the same, and is compared).
var reGawkMultibyte = regexp.MustCompile(`(?m)^awk: cmd\. line:\d+: \(FILENAME=\S+ FNR=\d+\) warning: Invalid multibyte data detected\. There may be a mismatch between your data and your locale\n`)

func (w *world) runLegacy(bash, script, loc string, args []string) result {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bash, append([]string{script}, args...)...)
	cmd.Dir, cmd.Env = w.dir(), w.env(loc)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	rc := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			w.t.Fatalf("legacy run: %v", err)
		}
		rc = ee.ExitCode()
	}
	return result{RC: rc, Stdout: so.String(), Stderr: reGawkMultibyte.ReplaceAllString(se.String(), "")}
}

func TestDifferential(t *testing.T) {
	bash := needBash(t)
	needUTF8Locale(t, bash)
	script := stage(t)
	var mu sync.Mutex
	recordings := map[string]recording{}
	cases := append(allCases(), randomCases()...)
	t.Run("cases", func(t *testing.T) {
		for _, c := range cases {
			for _, loc := range c.locations() {
				t.Run(c.name+"/"+loc, func(t *testing.T) {
					t.Parallel()
					w := newWorld(t, c)
					args := w.resolve(c.args)
					var want, got result
					w.guarded(func() {
						want = w.runLegacy(bash, script, loc, args)
						got = w.runGo(loc, args)
					})
					if d := diffResult(want, got); d != "" {
						t.Errorf("Go differs from the frozen script (args %q, LC_ALL=%s):\n%s", args, loc, d)
					}
					if !c.live {
						mu.Lock()
						recordings[key(c.name, loc)] = record(result{RC: want.RC, Stdout: w.norm(want.Stdout), Stderr: w.norm(want.Stderr)})
						mu.Unlock()
					}
				})
			}
		}
	})
	if updateReplay() && !t.Failed() {
		data, err := json.MarshalIndent(compact(recordings), "", " ")
		must(t, err)
		must(t, os.MkdirAll(filepath.Dir(replayPath), 0o755))
		must(t, os.WriteFile(replayPath, append(data, '\n'), 0o644))
	}
}
