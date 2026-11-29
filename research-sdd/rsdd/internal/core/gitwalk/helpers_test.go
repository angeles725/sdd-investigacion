package gitwalk

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/gitfixture"
)

// run is real git in dir; a failing command is a test failure.
func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	r := realGit(dir, args...)
	if r.RC != 0 {
		t.Fatalf("git %v in %s: rc %d: %s", args, dir, r.RC, r.Out)
	}
	return strings.TrimSpace(r.Out)
}

// realGit is the Git of the tests: real git, a hermetic environment.
func realGit(dir string, args ...string) Result {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = gitfixture.Env(append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t",
		"GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"))
	out, err := cmd.Output()
	rc := 0
	if ee, ok := err.(*exec.ExitError); ok {
		rc = ee.ExitCode()
	} else if err != nil {
		rc = 127
	}
	return Result{RC: rc, Out: string(out)}
}

func git(dir string, args ...string) Result { return realGit(dir, args...) }

// repo is a main worktree (commit c0, tag base) and a linked worktree `lane` with n commits on top of it.
type repo struct {
	main, wt string
	shas     []string // the lane's commits, oldest first
	mb       string
}

func newRepo(t *testing.T, n int) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	root := t.TempDir()
	r := &repo{main: filepath.Join(root, "main"), wt: filepath.Join(root, "lane")}
	if err := os.MkdirAll(r.main, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, r.main, "init", "-q", "-b", "main")
	run(t, r.main, "commit", "-q", "--allow-empty", "-m", "c0")
	run(t, r.main, "tag", "base")
	r.mb = run(t, r.main, "rev-parse", "HEAD")
	run(t, r.main, "worktree", "add", "-q", "-b", "lane", r.wt, "base")
	for i := 1; i <= n; i++ {
		r.commit(t, "f"+string(rune('0'+i)), "step "+string(rune('0'+i)))
	}
	return r
}

func (r *repo) commit(t *testing.T, file, msg string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.wt, file), []byte(msg+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, r.wt, "add", file)
	run(t, r.wt, "commit", "-q", "-m", msg)
	r.shas = append(r.shas, run(t, r.wt, "rev-parse", "HEAD"))
}

func (r *repo) tip() string { return r.shas[len(r.shas)-1] }

// counting wraps a Git and records every command it runs.
type counting struct {
	calls []string
	fail  map[string]Result // an answer by command prefix, instead of git's
}

func (c *counting) git(dir string, args ...string) Result {
	key := strings.Join(args, " ")
	c.calls = append(c.calls, key)
	for p, res := range c.fail {
		if strings.HasPrefix(key, p) {
			return res
		}
	}
	return realGit(dir, args...)
}

func (c *counting) ran(prefix string) int {
	n := 0
	for _, l := range c.calls {
		if strings.HasPrefix(l, prefix) {
			n++
		}
	}
	return n
}

func writeFile(path, body string) error { return os.WriteFile(path, []byte(body), 0o644) }

// fakeEnv is the process seams of a walk: no file is locked and no signal is installed.
type fakeEnv struct {
	chans    chan os.Signal
	stopped  int
	held     bool // another walk has the lock
	lockErr  error
	paths    []string
	released int
}

func (f *fakeEnv) Lock(path string) (func(), bool, error) {
	f.paths = append(f.paths, path)
	if f.lockErr != nil {
		return nil, false, f.lockErr
	}
	if f.held {
		return nil, false, nil
	}
	return func() { f.released++ }, true, nil
}

func (f *fakeEnv) Signals() (<-chan os.Signal, func()) {
	f.chans = make(chan os.Signal, 1)
	return f.chans, func() { f.stopped++ }
}

func (f *fakeEnv) Exit(int) {}
