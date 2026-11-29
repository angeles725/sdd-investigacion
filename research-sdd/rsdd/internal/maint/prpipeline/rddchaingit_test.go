package prpipeline

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/gitfixture"
)

// The per-commit walk against REAL git: a main worktree, a linked worktree on branch lane, the real lock and the real
// git runner of the pipeline. Stub rdd-start and rdd-drive log the HEAD they find, as a real assess would see it.

var gitEnv = gitfixture.Env(append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"))

func rgit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir, c.Env = dir, gitEnv
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

type realWalk struct {
	t               *testing.T
	main, wt, state string
	shas            []string
	mb, log         string
	p               *pipeline
	out, errOut     *bytes.Buffer
}

func newRealWalk(t *testing.T, n int) *realWalk {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	root := t.TempDir()
	r := &realWalk{t: t, main: filepath.Join(root, "main"), wt: filepath.Join(root, "lane"), state: filepath.Join(root, "st"), log: filepath.Join(root, "steps.log")}
	for _, d := range []string{r.main, r.state} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	rgit(t, r.main, "init", "-q", "-b", "main")
	rgit(t, r.main, "commit", "-q", "--allow-empty", "-m", "c0")
	rgit(t, r.main, "tag", "c0")
	r.mb = rgit(t, r.main, "rev-parse", "HEAD")
	rgit(t, r.main, "worktree", "add", "-q", "-b", "lane", r.wt, "main")
	for i := 1; i <= n; i++ {
		f := "f" + string(rune('0'+i))
		if err := os.WriteFile(filepath.Join(r.wt, f), []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
		rgit(t, r.wt, "add", f)
		rgit(t, r.wt, "commit", "-q", "-m", "step "+string(rune('0'+i)))
		r.shas = append(r.shas, rgit(t, r.wt, "rev-parse", "HEAD"))
	}
	var o, e bytes.Buffer
	r.out, r.errOut = &o, &e
	real, _ := cli.OSStdio()
	s := cli.Stdio{In: strings.NewReader(""), Out: &o, Err: &e, Cwd: r.wt, Clock: real.Clock,
		Env: func(k string) string { return "" }, Environ: func() []string { return gitEnv }}
	d := deps{start: r.step("start", 0), drive: r.step("drive", 0), sleep: func(time.Duration) {}}
	r.p = &pipeline{o: options{pr: "7", base: "main", perCommit: true}, s: s, env: gitEnv, wt: r.wt, state: r.state, d: d,
		kr: &kitmaint.Runner{Env: gitEnv, Cwd: r.wt, Now: real.Clock, Err: io.Discard, Getenv: s.Env, Sleep: func(time.Duration) {}}}
	return r
}

// step logs "<name> <HEAD> <base>" and answers 16 to the whole range (a base named by a ref) and rc to every commit.
func (r *realWalk) step(name string, rc int) Step {
	return func(args []string, s cli.Stdio) int {
		c := exec.Command("git", "rev-parse", "HEAD")
		c.Dir, c.Env = r.wt, gitEnv
		head, _ := c.Output()
		base := ""
		if name == "start" {
			base = args[1]
		}
		f, err := os.OpenFile(r.log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			r.t.Fatal(err)
		}
		defer f.Close()
		_, _ = f.WriteString(strings.TrimSpace(name+" "+strings.TrimSpace(string(head))+" "+base) + "\n")
		if name == "start" && len(base) != 40 { // the whole range, named by a ref; a commit's base is a full id
			return 16
		}
		return rc
	}
}

func (r *realWalk) steps() []string {
	b, _ := os.ReadFile(r.log)
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func (r *realWalk) form() string {
	sym := ""
	c := exec.Command("git", "symbolic-ref", "-q", "HEAD")
	c.Dir, c.Env = r.wt, gitEnv
	if out, err := c.Output(); err == nil {
		sym = strings.TrimSpace(string(out))
	}
	return sym + " " + rgit(r.t, r.wt, "rev-parse", "HEAD")
}

func TestPerCommitRealGit(t *testing.T) {
	r := newRealWalk(t, 3)
	before, status := r.form(), rgit(t, r.wt, "status", "--porcelain")
	code, stop := r.p.rdd()
	if code != 0 || stop {
		t.Fatalf("rdd = %d, %v\n%s%s", code, stop, r.out, r.errOut)
	}
	want := []string{"start " + r.shas[2] + " main"}
	prev := r.mb
	for _, sha := range r.shas {
		want = append(want, "start "+sha+" "+prev, "drive "+sha)
		prev = sha
	}
	if got := r.steps(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("steps\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if after := r.form(); after != before || after != "refs/heads/lane "+r.shas[2] {
		t.Errorf("HEAD %q, want %q", after, before)
	}
	if got := rgit(t, r.wt, "status", "--porcelain"); got != status {
		t.Errorf("the worktree changed: %q -> %q", status, got)
	}
	lock := rgit(t, r.wt, "rev-parse", "--path-format=absolute", "--git-dir") + "/" + gitwalk.LockName
	if release, held, err := (gitwalk.OS{}).Lock(lock); !held || err != nil {
		t.Errorf("the lock %s is free after the walk: held=%v err=%v", lock, held, err)
	} else {
		release()
	}
	if !strings.Contains(r.out.String(), "rdd-chain: 3 commits: "+r.shas[0][:8]+" reviewed, "+r.shas[1][:8]+" reviewed, "+r.shas[2][:8]+" reviewed\n") {
		t.Errorf("summary missing:\n%s", r.out)
	}
}

func TestPerCommitRealGitDetachedHeadStaysDetached(t *testing.T) {
	r := newRealWalk(t, 2)
	rgit(t, r.wt, "update-ref", "--no-deref", "HEAD", r.shas[1])
	before := r.form()
	if code, _ := r.p.rdd(); code != 0 || r.form() != before || !strings.HasPrefix(before, " ") {
		t.Fatalf("rdd = %d, HEAD %q, was %q", code, r.form(), before)
	}
}

func TestPerCommitRealGitRefusals(t *testing.T) {
	t.Run("another walk holds the lock", func(t *testing.T) {
		r := newRealWalk(t, 2)
		lock := rgit(t, r.wt, "rev-parse", "--path-format=absolute", "--git-dir") + "/" + gitwalk.LockName
		release, held, err := gitwalk.OS{}.Lock(lock)
		if !held || err != nil {
			t.Fatalf("held=%v err=%v", held, err)
		}
		defer release()
		code, stop := r.p.rdd()
		if code != 27 || !stop || !strings.Contains(r.out.String(), "rdd-chain-not-walkable: #7: walk-locked (another kit-pr-pipeline commit-chain walk holds "+lock+")") {
			t.Fatalf("rdd = %d, %v\n%s", code, stop, r.out)
		}
		if len(r.steps()) != 1 || r.form() != "refs/heads/lane "+r.shas[1] {
			t.Errorf("steps %v, HEAD %q", r.steps(), r.form())
		}
	})
	t.Run("staged changes", func(t *testing.T) {
		r := newRealWalk(t, 2)
		if err := os.WriteFile(filepath.Join(r.wt, "new"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		rgit(t, r.wt, "add", "new")
		if code, _ := r.p.rdd(); code != 27 || !strings.Contains(r.out.String(), "rdd-chain-not-walkable: #7: staged-changes, commit or unstage them\n") || len(r.steps()) != 1 {
			t.Fatalf("rdd = %d steps %v\n%s", code, r.steps(), r.out)
		}
	})
	t.Run("main worktree", func(t *testing.T) {
		r := newRealWalk(t, 2)
		rgit(t, r.main, "merge", "-q", "--ff-only", "lane")
		r.p.wt, r.p.o.base = r.main, "c0"
		if code, _ := r.p.rdd(); code != 27 || !strings.Contains(r.out.String(), "rdd-chain-not-walkable: #7: main-worktree, run the pipeline from a linked worktree\n") {
			t.Fatalf("rdd = %d\n%s", code, r.out)
		}
	})
}
