package gate

import (
	"strconv"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
)

// The commit-chain walk (kit issue #2506). The review budget refuses a candidate past ~1.5k lines, so a large change
// is reviewed one commit at a time against its parent and each commit is acknowledged; `gentle-ai review assess`
// then reads the whole range as due although every part of it is reviewed. When (and only when) the whole range is
// review_due, the gate walks the PR's first-parent commits oldest first and assesses each against its first parent,
// with HEAD at the commit. assess names no head, and a review's authority is bound to the worktree it ran in, so the
// walk moves HEAD of --cwd (core/gitwalk, shared with `rsdd maint pr-pipeline --per-commit`) instead of using another
// worktree. It allows only when EVERY step is already_reviewed, passive or under_budget; a merge commit is a step like
// any other (its first parent is the base).

// chainVerdict is how walkChain ended: the walk does not apply (the whole-range refusal stands, with its note), the
// chain is reviewed (g.reason is set) or the gate ends with the returned exit code (its line is already said).
type chainVerdict int

const (
	chainSkip chainVerdict = iota
	chainAllow
	chainExit
)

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
	c, ref := gitwalk.Prepare(g.walkGit, g.r, gitwalk.Opts{Tool: "merge-gate", Runner: "the gate", Msg: chainMoveMsg, Err: g.s.Err}, g.cwd, g.mb, g.head)
	if ref != nil {
		switch ref.Kind {
		case gitwalk.Single: // a first-parent chain of one commit (the rest is a merged side branch)
			return chainSkip, 0, ""
		case gitwalk.Guard:
			return chainSkip, 0, " (commit chain not walked: " + ref.Why + ")"
		}
		return chainExit, g.degraded(ref.Why), ""
	}
	defer c.Release()
	return g.finishWalk(c.Walk, c.Steps)
}

// finishWalk runs the steps with the signal handler installed, restores HEAD and only then says the verdict.
func (g *mergeGate) finishWalk(w *gitwalk.Walk, steps []gitwalk.Step) (chainVerdict, int, string) {
	defer w.Begin(g.r)() // the signal handler; a panic still puts HEAD back

	end := g.walkSteps(w, steps)
	if why := w.Restore(); why != "" {
		return chainExit, g.degraded(why), ""
	}
	if sig := w.Signalled(); sig != "" {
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
func (g *mergeGate) walkSteps(w *gitwalk.Walk, steps []gitwalk.Step) chainEnd {
	var parts []string
	interrupted := chainEnd{kind: endDegraded, text: "interrupted"} // finishWalk says the real verdict
	for _, s := range steps {
		if w.Signalled() != "" {
			return interrupted
		}
		if !w.Move(s.Sha) {
			if w.Signalled() != "" {
				return interrupted
			}
			return chainEnd{kind: endDegraded, text: "cannot move HEAD to commit " + s.Sha + " (git update-ref failed)"}
		}
		c := g.r.GentleAI("review", "assess", "--cwd", g.cwd, "--base-ref", s.Parent, "--committed-only", "--json")
		if w.Signalled() != "" {
			return interrupted
		}
		if c.RC != 0 {
			return chainEnd{kind: endDegraded, text: "commit " + s.Sha + ": " + assessFailWhy(c, g.cwd)}
		}
		if now, _ := g.git("rev-parse", "--verify", "HEAD"); now != s.Sha {
			if now == "" {
				now = "unknown"
			}
			return chainEnd{kind: endDegraded, text: "HEAD moved during the commit-chain walk (" + s.Sha + " -> " + now + "); rerun"}
		}
		due, reason, why := readAssessment(string(c.Stdout))
		if why != "" {
			return chainEnd{kind: endDegraded, text: "commit " + s.Sha + ": " + why}
		}
		if due {
			return chainEnd{kind: endRefuse, text: "refuse: review_due (commit " + s.Sha + " " + s.Subject + ": " + reason + ") (head=" + g.head + " base=" + g.base + " merge_base=" + g.mb + ") — review this commit against its parent before merging"}
		}
		parts = append(parts, s.Sha[:8]+" "+reason)
	}
	return chainEnd{kind: endAllow, text: "commit_chain_reviewed (" + strconv.Itoa(len(parts)) + " commits: " + strings.Join(parts, ", ") + ")"}
}
