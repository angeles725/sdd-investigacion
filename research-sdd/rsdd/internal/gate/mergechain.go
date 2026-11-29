package gate

import (
	"strconv"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// The commit-chain walk (kit issue #2506). The review budget refuses a candidate past ~1.5k lines, so a large change
// is reviewed one commit at a time against its parent and each commit is acknowledged; `gentle-ai review assess`
// then reads the whole range as due although every part of it is reviewed. When (and only when) the whole range is
// review_due, the gate walks the PR's first-parent commits oldest first and assesses each against its first parent,
// with HEAD at the commit. assess names no head, and a review's authority is bound to the worktree it ran in, so the
// walk moves HEAD of --cwd (mergechainhead.go) instead of using another worktree. It allows only when EVERY step is
// already_reviewed, passive or under_budget; a merge commit is a step like any other (its first parent is the base).

const (
	chainMax     = 60 // longest chain walked; a longer one is refused, never sampled
	chainLockTag = "rsdd-merge-walk.lock"
)

// chainVerdict is how walkChain ended: the walk does not apply (the whole-range refusal stands, with its note), the
// chain is reviewed (g.reason is set) or the gate ends with the returned exit code (its line is already said).
type chainVerdict int

const (
	chainSkip chainVerdict = iota
	chainAllow
	chainExit
)

type chainStep struct{ sha, parent, subject string }

// chainEnd is a finished walk before HEAD is restored: nothing is printed until the restore is known.
type chainEnd struct {
	kind int // endAllow (text = g.reason), endRefuse (text = the whole line) or endDegraded (text = why)
	text string
}

const (
	endAllow = iota
	endRefuse
	endDegraded
)

func (g *mergeGate) walkChain() (v chainVerdict, code int, note string) {
	if g.ahead == "1" {
		return chainSkip, 0, "" // one commit in the range: the whole range IS the step, and nothing more is asked of git
	}
	steps, why := g.chainSteps()
	if why != "" {
		return chainExit, g.degraded(why), ""
	}
	if len(steps) < 2 {
		return chainSkip, 0, "" // a first-parent chain of one commit (the rest is a merged side branch)
	}
	if len(steps) > chainMax {
		return chainSkip, 0, " (commit chain not walked: chain-too-long, more than " + strconv.Itoa(chainMax) + " first-parent commits)"
	}
	for _, s := range steps {
		if s.parent == "" {
			return chainExit, g.degraded("commit " + s.sha + " has no parent in " + g.mb + ".." + g.head), ""
		}
	}
	dirs := lines(g.cmdOut("rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir"))
	if len(dirs) != 2 || dirs[0] == "" || dirs[1] == "" {
		return chainExit, g.degraded("cannot read the git directories of " + g.cwd), ""
	}
	if dirs[0] == dirs[1] {
		return chainSkip, 0, " (commit chain not walked: main-worktree, run the gate from a linked worktree)"
	}
	switch g.r.Git(g.cwd, "diff", "--cached", "--quiet").RC {
	case 0:
	case 1:
		return chainSkip, 0, " (commit chain not walked: staged-changes, commit or unstage them)"
	default:
		return chainExit, g.degraded("cannot read the index state of " + g.cwd), ""
	}
	w := &chainWalk{g: g}
	var ok bool
	if w.orig, ok = w.readForm(); !ok {
		return chainExit, g.degraded("cannot read the HEAD form of " + g.cwd), ""
	}
	if w.orig.sha != g.head {
		return chainExit, g.degraded("HEAD moved before the commit-chain walk (" + g.head + " -> " + w.orig.sha + "); rerun"), ""
	}
	lock := dirs[0] + "/" + chainLockTag
	release, held, err := g.r.Lock(lock)
	if err != nil {
		return chainExit, g.degraded("cannot take the walk lock " + lock + ": " + err.Error()), ""
	}
	if !held {
		return chainExit, g.degraded("walk-locked (another merge-gate commit-chain walk holds " + lock + ")"), ""
	}
	defer release()
	return g.finishWalk(w, steps)
}

// finishWalk runs the steps with the signal handler installed, restores HEAD and only then says the verdict.
func (g *mergeGate) finishWalk(w *chainWalk, steps []chainStep) (chainVerdict, int, string) {
	ch, stop := g.r.Signals()
	done := make(chan struct{})
	go w.watch(ch, done)
	defer func() { close(done); stop() }()
	defer w.restore() // a panic still puts HEAD back

	end := g.walkSteps(w, steps)
	if why := w.restore(); why != "" {
		return chainExit, g.degraded(why), ""
	}
	if sig := w.signalled(); sig != "" {
		return chainExit, g.degraded("interrupted (" + sig + ") during the commit-chain walk; HEAD restored"), ""
	}
	switch end.kind {
	case endAllow:
		g.reason = end.text
		return chainAllow, 0, ""
	case endRefuse:
		g.say("%s", end.text)
		return chainExit, cli.ExitOperational, ""
	}
	return chainExit, g.degraded(end.text), ""
}

// walkSteps assesses every commit against its first parent with HEAD at the commit.
func (g *mergeGate) walkSteps(w *chainWalk, steps []chainStep) chainEnd {
	var parts []string
	interrupted := chainEnd{kind: endDegraded, text: "interrupted"} // finishWalk says the real verdict
	for _, s := range steps {
		if w.signalled() != "" {
			return interrupted
		}
		if !w.move(s.sha) {
			if w.signalled() != "" {
				return interrupted
			}
			return chainEnd{kind: endDegraded, text: "cannot move HEAD to commit " + s.sha + " (git update-ref failed)"}
		}
		c := g.r.GentleAI("review", "assess", "--cwd", g.cwd, "--base-ref", s.parent, "--committed-only", "--json")
		if w.signalled() != "" {
			return interrupted
		}
		if c.RC != 0 {
			return chainEnd{kind: endDegraded, text: "commit " + s.sha + ": " + assessFailWhy(c, g.cwd)}
		}
		if now, _ := g.git("rev-parse", "--verify", "HEAD"); now != s.sha {
			if now == "" {
				now = "unknown"
			}
			return chainEnd{kind: endDegraded, text: "HEAD moved during the commit-chain walk (" + s.sha + " -> " + now + "); rerun"}
		}
		due, reason, why := readAssessment(string(c.Stdout))
		if why != "" {
			return chainEnd{kind: endDegraded, text: "commit " + s.sha + ": " + why}
		}
		if due {
			return chainEnd{kind: endRefuse, text: "refuse: review_due (commit " + s.sha + " " + s.subject + ": " + reason + ") (head=" + g.head + " base=" + g.base + " merge_base=" + g.mb + ") — review this commit against its parent before merging"}
		}
		parts = append(parts, s.sha[:8]+" "+reason)
	}
	return chainEnd{kind: endAllow, text: "commit_chain_reviewed (" + strconv.Itoa(len(parts)) + " commits: " + strings.Join(parts, ", ") + ")"}
}

// chainSteps lists the first-parent commits of mb..head, oldest first, at most chainMax+1 of them (the newest ones
// when there are more, which only the count needs). why is non-empty when git cannot answer or answers nothing.
func (g *mergeGate) chainSteps() (steps []chainStep, why string) {
	rng := g.mb + ".." + g.head
	c := g.r.Git(g.cwd, "log", "--first-parent", "--reverse", "--format=%H%x09%P%x09%s", "--max-count="+strconv.Itoa(chainMax+1), rng)
	if c.RC != 0 {
		return nil, "cannot list the first-parent commits of " + rng
	}
	for _, l := range lines(cmdSub(string(c.Stdout))) {
		f := strings.SplitN(l, "\t", 3)
		if len(f) != 3 || len(f[0]) < 8 {
			return nil, "cannot list the first-parent commits of " + rng
		}
		parent, _, _ := strings.Cut(f[1], " ")
		steps = append(steps, chainStep{sha: f[0], parent: parent, subject: chainSubject(f[2])})
	}
	if len(steps) == 0 {
		return nil, "cannot list the first-parent commits of " + rng
	}
	return steps, ""
}

// cmdOut is git's stdout in cwd, empty when it fails.
func (g *mergeGate) cmdOut(args ...string) string {
	out, _ := g.git(args...)
	return out
}
