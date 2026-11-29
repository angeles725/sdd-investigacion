package gate

import (
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The rig of the commit-chain walk tests (kit issue #2506): a scripted repository whose HEAD really moves when the
// gate asks git to move it, and a gentle-ai that answers by the commit HEAD is at. No process is started.
// Nothing here may live behind the `nodiff` build tag: gremlins builds the package with it.

const (
	cwBranch  = "refs/heads/lane"
	cwGitDir  = "/repo/.git/worktrees/lane"
	cwCommon  = "/repo/.git"
	cwLock    = cwGitDir + "/rsdd-merge-walk.lock"
	cwListKey = "log --first-parent --reverse --format=%H%x09%P%x09%s --max-count=61 " + hBase + ".." + hHead
)

// cwCommit is one first-parent commit of the range; parents is the whole %P field (a merge has two).
type cwCommit struct{ sha, parents, subject string }

// cwSha is the n-th (1-based) commit id of a chain of total commits: the last one is the worktree head.
func cwSha(n, total int) string {
	if n == total {
		return hHead
	}
	return fmt.Sprintf("c%07x%032x", n, 0)
}

// cwChain is a linear chain of n commits on top of the merge base; its tip is hHead.
func cwChain(n int) []cwCommit {
	var out []cwCommit
	prev := hBase
	for i := 1; i <= n; i++ {
		sha := cwSha(i, n)
		out = append(out, cwCommit{sha: sha, parents: prev, subject: fmt.Sprintf("step %d", i)})
		prev = sha
	}
	return out
}

func (c cwCommit) first() string { return strings.Fields(c.parents)[0] }

type chainScn struct {
	*scn
	commits []cwCommit
	steps   map[string]mgCmd // commit sha -> the assess answer for that commit (default already_reviewed)
	head    string           // where HEAD points now
	sym     string           // the attached ref, "" when detached
	gitDir  string
	common  string
	staged  bool
	failGit map[string]mgCmd // a git call (by key prefix) that answers this instead of the model

	// a restore that "succeeds" and still leaves HEAD elsewhere
	restoreSkew     string
	headFailOnce    bool     // the next HEAD read fails
	headReads       []string // the next HEAD reads answer these, in order, before the model does
	restoreDetaches bool

	moves    []string // every git call that changed HEAD, in order
	assessAt []string // "<cwd> <base> <HEAD at the call>" of every per-commit assess
	// afterAssess runs once an assess of step i (0-based) is answered, before the gate looks at HEAD again.
	afterAssess func(c *chainScn, i int)
}

func newChain(t *testing.T, n int) *chainScn {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	sc := &chainScn{scn: newScn(t), commits: cwChain(n), steps: map[string]mgCmd{}, head: hHead, sym: cwBranch,
		gitDir: cwGitDir, common: cwCommon, failGit: map[string]mgCmd{}}
	sc.assess = okOut(assessJSON("true", "high_risk"))
	sc.gitAns["rev-list --count "+hBase+"..HEAD"] = okOut(fmt.Sprint(n) + "\n")
	sc.via = sc
	return sc
}

func (c *chainScn) Git(dir string, args ...string) mgCmd {
	key := strings.Join(args, " ")
	for prefix, ans := range c.failGit {
		if strings.HasPrefix(key, prefix) {
			c.calls = append(c.calls, "git "+key)
			return ans
		}
	}
	switch {
	case key == cwListKey:
		c.calls = append(c.calls, "git "+key)
		var lines []string
		for _, k := range c.commits {
			lines = append(lines, k.sha+"\t"+k.parents+"\t"+k.subject)
		}
		if len(lines) > 61 {
			lines = lines[len(lines)-61:]
		}
		return okOut(strings.Join(lines, "\n") + "\n")
	case key == "rev-parse --path-format=absolute --git-dir --git-common-dir":
		c.calls = append(c.calls, "git "+key)
		return okOut(c.gitDir + "\n" + c.common + "\n")
	case key == "diff --cached --quiet":
		c.calls = append(c.calls, "git "+key)
		if c.staged {
			return mgCmd{RC: 1}
		}
		return mgCmd{}
	case key == "symbolic-ref -q HEAD":
		c.calls = append(c.calls, "git "+key)
		if c.sym == "" {
			return mgCmd{RC: 1}
		}
		return okOut(c.sym + "\n")
	case key == "rev-parse --verify HEAD":
		c.calls = append(c.calls, "git "+key)
		if len(c.headReads) > 0 {
			next := c.headReads[0]
			c.headReads = c.headReads[1:]
			return okOut(next + "\n")
		}
		if c.headFailOnce {
			c.headFailOnce = false
			return failWith(128, "fatal")
		}
		return okOut(c.head + "\n")
	case strings.HasPrefix(key, "update-ref -m "):
		c.calls = append(c.calls, "git "+key)
		f := strings.Fields(key)
		c.head, c.sym = f[len(f)-1], ""
		c.moves = append(c.moves, "update-ref --no-deref HEAD "+c.head)
		return mgCmd{}
	case strings.HasPrefix(key, "symbolic-ref HEAD "):
		c.calls = append(c.calls, "git "+key)
		c.sym, c.head = strings.TrimPrefix(key, "symbolic-ref HEAD "), hHead // the branch tip never moved
		c.moves = append(c.moves, key)
		if c.restoreSkew != "" {
			c.head = c.restoreSkew
		}
		if c.restoreDetaches {
			c.sym = ""
		}
		return mgCmd{}
	}
	return c.scn.Git(dir, args...)
}

func (c *chainScn) GentleAI(args ...string) mgCmd {
	key := strings.Join(args, " ")
	c.calls = append(c.calls, "gentle-ai "+key)
	base := argAfter(args, "--base-ref")
	if base == hBase && len(c.moves) == 0 { // the whole range, before the walk moves anything
		c.assessRan = true
		return c.assess
	}
	for i, k := range c.commits {
		if k.first() != base {
			continue
		}
		c.assessAt = append(c.assessAt, argAfter(args, "--cwd")+" "+base+" "+c.head)
		ans, ok := c.steps[k.sha]
		if !ok {
			ans = okOut(assessJSON("false", "already_reviewed"))
		}
		if c.afterAssess != nil {
			c.afterAssess(c, i)
		}
		return ans
	}
	c.t.Fatalf("unscripted assess: %s", key)
	return mgCmd{}
}

func argAfter(args []string, name string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == name {
			return args[i+1]
		}
	}
	return ""
}

// signal delivers sig to the walk and waits until its handler has run Exit.
func (c *chainScn) signal(sig syscall.Signal) {
	c.sigs <- sig
	for end := time.Now().Add(5 * time.Second); len(c.exitCodes()) == 0 && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
	}
}

// restored reports whether HEAD is back on the branch it started on, at the pinned head.
func (c *chainScn) restored() bool { return c.head == hHead && c.sym == cwBranch }
