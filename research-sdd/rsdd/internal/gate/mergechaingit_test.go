package gate

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/gitfixture"
)

// The commit-chain walk against REAL git: a main worktree, a linked worktree on branch lane and a stub gentle-ai
// that answers by the HEAD it finds in --cwd (so the test sees what a real assess would see). No build tag: the
// walk's process seams (mergechainenv.go) are covered here under `-tags nodiff` too.

const cgStub = `#!/usr/bin/env bash
cwd=""; base=""
while [ $# -gt 0 ]; do
  case "$1" in --cwd) cwd=$2; shift ;; --base-ref) base=$2; shift ;; esac
  shift
done
head=$(git -C "$cwd" rev-parse HEAD)
echo "$head $base" >> "$STUB_DIR/log"
if [ -f "$STUB_DIR/${head}_${base}" ]; then cat "$STUB_DIR/${head}_${base}"; else cat "$STUB_DIR/default"; fi
`

type cgRepo struct {
	t              *testing.T
	root, main, wt string
	bin, stub      string
	tip, mb        string
}

func (r *cgRepo) git(dir string, args ...string) string { return mustRun(r.t, dir, "git", args...) }

func (r *cgRepo) commit(file, msg string) {
	if err := os.WriteFile(filepath.Join(r.wt, file), []byte(msg+"\n"), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git(r.wt, "add", file)
	r.git(r.wt, "commit", "-q", "-m", msg)
}

// newCgRepo is main (commit c0, tag base) and a linked worktree `lane` with n commits on top of it.
func newCgRepo(t *testing.T, n int) *cgRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq not on PATH")
	}
	root := t.TempDir()
	r := &cgRepo{t: t, root: root, main: filepath.Join(root, "main"), wt: filepath.Join(root, "lane"), bin: filepath.Join(root, "bin"), stub: filepath.Join(root, "stub")}
	for _, d := range []string{r.main, r.bin, r.stub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustRun(t, r.main, "git", "init", "-q", "-b", "main")
	r.git(r.main, "commit", "-q", "--allow-empty", "-m", "c0")
	r.git(r.main, "tag", "base")
	r.mb = r.git(r.main, "rev-parse", "HEAD")
	r.git(r.main, "worktree", "add", "-q", "-b", "lane", r.wt, "base")
	for i := 1; i <= n; i++ {
		r.commit("f"+string(rune('0'+i)), "step "+string(rune('0'+i)))
	}
	r.tip = r.git(r.wt, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(r.bin, "gentle-ai"), []byte(cgStub), 0o755); err != nil {
		t.Fatal(err)
	}
	r.answer("default", "true", "high_risk")
	return r
}

func (r *cgRepo) answer(name, due, reason string) {
	if err := os.WriteFile(filepath.Join(r.stub, name), []byte(assessJSON(due, reason)), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// steps answers every first-parent commit of mb..tip with reason (not due), against its first parent.
func (r *cgRepo) steps(reason string) []string {
	shas := strings.Fields(r.git(r.wt, "rev-list", "--first-parent", "--reverse", r.mb+".."+r.tip))
	for _, s := range shas {
		r.answer(s+"_"+r.git(r.wt, "rev-parse", s+"^1"), "false", reason)
	}
	return shas
}

func (r *cgRepo) run(cwd string, args ...string) (out, errOut string, rc int) {
	environ := gitfixture.Env(append(os.Environ(), "PATH="+r.bin+":"+os.Getenv("PATH"), "STUB_DIR="+r.stub, "HOME="+r.root,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "TMPDIR="+r.root))
	var o, e bytes.Buffer
	s := cli.Stdio{Out: &o, Err: &e, Cwd: r.root, Environ: func() []string { return environ }, Env: func(k string) string {
		v, _ := environLookup(environ, k)
		return v
	}}
	rc = RunMerge(append([]string{"--cwd", cwd, "--base-ref", "base"}, args...), s)
	return o.String(), e.String(), rc
}

// headForm is "<symbolic ref or detached> <sha>" of the linked worktree.
func (r *cgRepo) headForm() string {
	cmd := exec.Command("git", "symbolic-ref", "-q", "HEAD")
	cmd.Dir = r.wt
	sym, _ := cmd.Output()
	form := strings.TrimSpace(string(sym))
	if form == "" {
		form = "detached"
	}
	return form + " " + r.git(r.wt, "rev-parse", "HEAD")
}

func (r *cgRepo) stubLog() []string {
	b, _ := os.ReadFile(filepath.Join(r.stub, "log"))
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestChainRealGitAllReviewed(t *testing.T) {
	r := newCgRepo(t, 3)
	shas := r.steps("already_reviewed")
	form := r.headForm()
	status := r.git(r.wt, "status", "--porcelain")
	out, errOut, rc := r.run(r.wt)
	short := func(s string) string { return s[:8] }
	want := "merge-gate: allow: commit_chain_reviewed (3 commits: " + short(shas[0]) + " already_reviewed, " + short(shas[1]) + " already_reviewed, " + short(shas[2]) + " already_reviewed) (head=" + r.tip + " base=base merge_base=" + r.mb + ")" + cwRange + "\n"
	if out != want || errOut != "" || rc != 0 {
		t.Fatalf("out=%q\nwant=%q err=%q rc=%d", out, want, errOut, rc)
	}
	if got := r.headForm(); got != form || got != "refs/heads/lane "+r.tip {
		t.Fatalf("HEAD form %q, was %q", got, form)
	}
	if r.git(r.wt, "status", "--porcelain") != status || r.git(r.wt, "rev-parse", "lane") != r.tip {
		t.Fatalf("the walk touched the files, the index or the branch")
	}
	log := r.stubLog() // whole range first, then each commit with HEAD at it and its first parent as the base
	wantLog := []string{r.tip + " " + r.mb, shas[0] + " " + r.mb, shas[1] + " " + shas[0], shas[2] + " " + shas[1]}
	if strings.Join(log, "|") != strings.Join(wantLog, "|") {
		t.Fatalf("assess saw %q, want %q", log, wantLog)
	}
}

func TestChainRealGitDueStepAndDetachedHead(t *testing.T) {
	r := newCgRepo(t, 3)
	shas := r.steps("already_reviewed")
	r.answer(shas[1]+"_"+shas[0], "true", "high_risk")
	r.git(r.wt, "checkout", "-q", "--detach")
	out, _, rc := r.run(r.wt)
	want := "merge-gate: refuse: review_due (commit " + shas[1] + " step 2: high_risk) (head=" + r.tip + " base=base merge_base=" + r.mb + ") — review this commit against its parent before merging\n"
	if out != want || rc != 1 {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
	if got := r.headForm(); got != "detached "+r.tip {
		t.Fatalf("HEAD form %q: a detached HEAD stays detached at the same commit", got)
	}
}

func TestChainRealGitMergeFromMainInTheRange(t *testing.T) {
	r := newCgRepo(t, 1)
	r.git(r.main, "commit", "-q", "--allow-empty", "-m", "m1")
	r.git(r.wt, "merge", "-q", "--no-ff", "-m", "Merge main", "main")
	r.commit("g", "after the merge")
	r.tip = r.git(r.wt, "rev-parse", "HEAD")
	r.mb = r.git(r.wt, "merge-base", "HEAD", "main")
	shas := r.steps("already_reviewed")
	out, _, rc := r.run(r.wt)
	if rc != 0 || !strings.Contains(out, "allow: commit_chain_reviewed (3 commits: ") {
		t.Fatalf("a merge of main is one more step: rc=%d out=%q", rc, out)
	}
	merge := shas[1]
	if first := r.git(r.wt, "rev-parse", merge+"^1"); first != shas[0] {
		t.Fatalf("fixture: merge first parent %s, want %s", first, shas[0])
	}
	if log := r.stubLog(); len(log) < 3 || log[2] != merge+" "+shas[0] {
		t.Fatalf("the merge is assessed against its first parent: %q", log)
	}
}

func TestChainRealGitRefusesWhereItMustNotWalk(t *testing.T) {
	due := "merge-gate: refuse: review_due (high_risk) (head=%s base=base merge_base=%s) — review this exact head before merging%s\n"
	t.Run("main worktree", func(t *testing.T) {
		r := newCgRepo(t, 2)
		r.git(r.main, "merge", "-q", "--ff-only", "lane")
		out, _, rc := r.run(r.main)
		if rc != 1 || !strings.HasSuffix(out, "(commit chain not walked: main-worktree, run the gate from a linked worktree)\n") || !strings.Contains(out, "refuse: review_due (high_risk)") {
			t.Fatalf("out=%q rc=%d", out, rc)
		}
		if log := r.stubLog(); len(log) != 1 {
			t.Fatalf("only the whole range is assessed: %q", log)
		}
	})
	t.Run("staged changes", func(t *testing.T) {
		r := newCgRepo(t, 2)
		r.steps("already_reviewed")
		if err := os.WriteFile(filepath.Join(r.wt, "staged"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		r.git(r.wt, "add", "staged")
		out, _, rc := r.run(r.wt)
		want := fmt.Sprintf(due, r.tip, r.mb, " (commit chain not walked: staged-changes, commit or unstage them)")
		if out != want || rc != 1 {
			t.Fatalf("out=%q rc=%d", out, rc)
		}
		if got := r.headForm(); got != "refs/heads/lane "+r.tip {
			t.Fatalf("HEAD form %q", got)
		}
	})
	t.Run("another walk holds the lock", func(t *testing.T) {
		r := newCgRepo(t, 2)
		r.steps("already_reviewed")
		lock := filepath.Join(r.git(r.wt, "rev-parse", "--path-format=absolute", "--git-dir"), "rsdd-merge-walk.lock")
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if !kitmaint.Flock(f, 0, time.Sleep) {
			t.Skip("flock is not available")
		}
		out, errOut, rc := r.run(r.wt)
		why := "walk-locked (another merge-gate commit-chain walk holds " + lock + ")"
		if out != "merge-gate: degraded: "+why+"\n" || errOut != "DEGRADED: "+why+"\n" || rc != 3 {
			t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
		}
		if got := r.headForm(); got != "refs/heads/lane "+r.tip {
			t.Fatalf("HEAD form %q", got)
		}
	})
}
