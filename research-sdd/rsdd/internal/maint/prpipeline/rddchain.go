package prpipeline

import (
	"fmt"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
)

// The per-commit review (kit issue #2948, opt-in `--per-commit`). A range the provider refuses for its size
// (rdd-start exit 16) is reviewed one first-parent commit at a time, each against its first parent, with HEAD of the
// PR worktree at that commit: a review's authority is bound to the worktree it ran in (#2213) and assess names no
// head, so the walk moves only the HEAD pointer (core/gitwalk, the machinery the merge gate walks with, #2506) and
// puts it back before the gate step. The merge gate then reads the same chain as acknowledged.

const (
	exitChainNotWalkable = 27
	chainMoveMsg         = "rsdd-pr-pipeline-per-commit-walk"
	sizeCommit           = "the native review refused this commit for its size (kit-rdd-start.sh exited %d); split it into smaller commits, a retry of the same commit cannot succeed"
)

// walkDeps are what the per-commit walk takes from the process; tests replace them. A zero value is the real thing:
// the pipeline's own git runner, flock(2), os/signal and os.Exit.
type walkDeps struct {
	env gitwalk.Env
	git gitwalk.Git
}

func (p *pipeline) walkEnv() gitwalk.Env {
	if p.d.walk.env != nil {
		return p.d.walk.env
	}
	return gitwalk.OS{}
}

func (p *pipeline) walkGit(dir string, args ...string) gitwalk.Result {
	if p.d.walk.git != nil {
		return p.d.walk.git(dir, args...)
	}
	r := p.kr.Git(dir, args...)
	return gitwalk.Result{RC: r.RC, Out: r.Out}
}

// notWalkable is the typed state of a chain that cannot be (or could not safely be) walked.
func (p *pipeline) notWalkable(why string) int {
	return p.fail(exitChainNotWalkable, "rdd-chain-not-walkable", "#%s: %s", p.o.pr, why)
}

// rddChain is step 4 for a range refused for its size: every guard first (nothing moves when one refuses), then the
// walk, then HEAD back as it was before anything else runs.
func (p *pipeline) rddChain(s cli.Stdio) (int, bool) {
	o := p.o
	h := p.walkGit(p.wt, "rev-parse", "--verify", "HEAD")
	head := strings.TrimRight(h.Out, "\n")
	if h.RC != 0 || head == "" {
		return p.notWalkable("cannot read HEAD of " + p.wt), true
	}
	mb := p.walkGit(p.wt, "merge-base", o.base, head)
	if mb.RC != 0 || strings.TrimRight(mb.Out, "\n") == "" {
		return p.notWalkable("cannot find the merge base of " + o.base + " and " + head), true
	}
	env := p.walkEnv()
	c, ref := gitwalk.Prepare(p.walkGit, env, gitwalk.Opts{Tool: tool, Runner: "the pipeline", Msg: chainMoveMsg, Err: p.s.Err},
		p.wt, strings.TrimRight(mb.Out, "\n"), head)
	if ref != nil {
		if ref.Kind == gitwalk.Single { // one commit is the whole range: there is nothing smaller to review
			return p.startFailed(rddTooLarge, "#"+o.pr, sizeWhole)
		}
		return p.notWalkable(ref.Why), true
	}
	defer c.Release()
	defer c.Walk.Begin(env)()
	p.say("rdd-chain: #%s: the whole range was refused for its size; reviewing its %d first-parent commits one by one (HEAD of the worktree moves and is restored)", o.pr, len(c.Steps))
	done, code, stop := p.reviewSteps(c.Walk, c.Steps, s)
	if why := c.Walk.Restore(); why != "" {
		return p.notWalkable(why), true
	}
	if sig := c.Walk.Signalled(); sig != "" {
		return p.notWalkable("interrupted (" + sig + ") during the commit-chain review; HEAD restored"), true
	}
	if stop {
		return code, true
	}
	p.say("rdd-chain: %d commits: %s", len(done), strings.Join(done, ", "))
	p.say("rdd-chain: HEAD restored to %s; every commit is reviewed or needs no review against its parent, "+
		"a commit added later needs its own review before the merge gate allows it", c.Walk.Orig.Name())
	return 0, false
}

// reviewSteps runs rdd-start (and rdd-drive when it started a review) for every commit against its first parent. It
// returns what each commit came to ("<sha8> reviewed|not-due") and, when it stopped early, the exit code.
func (p *pipeline) reviewSteps(w *gitwalk.Walk, steps []gitwalk.Step, s cli.Stdio) (done []string, code int, stop bool) {
	pr := p.o.pr
	for i, st := range steps {
		short := st.Sha[:8]
		if w.Signalled() != "" { // the handler is restoring HEAD and ending the process
			return done, 0, true
		}
		if !w.Move(st.Sha) {
			if w.Signalled() != "" {
				return done, 0, true
			}
			return done, p.notWalkable("cannot move HEAD to commit " + st.Sha + " (git update-ref failed)"), true
		}
		p.say("rdd-chain: commit %d/%d %s %s", i+1, len(steps), short, st.Subject)
		what := fmt.Sprintf("#%s commit %s %s", pr, short, st.Subject)
		doc := fmt.Sprintf("%s/rdd-%s-%s.json", p.state, pr, short)
		rc := p.start(append(p.startArgs(st.Parent), p.wt, doc), s)
		if c, bad := p.stepMoved(w, st); bad {
			return done, c, true
		}
		switch rc {
		case 0:
			if c, bad := p.drive(doc, fmt.Sprintf("%s/rdd-drive-%s-%s.log", p.state, pr, short), what, s); bad {
				return done, c, true
			}
			if c, bad := p.stepMoved(w, st); bad {
				return done, c, true
			}
			done = append(done, short+" reviewed")
		case rddNotDue:
			done = append(done, short+" not-due")
		default:
			c, _ := p.startFailed(rc, what, sizeCommit)
			return done, c, true
		}
	}
	return done, 0, false
}

// stepMoved is a stop when HEAD is no longer at the commit under review (something else moved it, or a signal
// arrived): the review it just ran is not of that commit.
func (p *pipeline) stepMoved(w *gitwalk.Walk, st gitwalk.Step) (int, bool) {
	if w.Signalled() != "" {
		return 0, true
	}
	if now := w.Head(); now != st.Sha {
		if now == "" {
			now = "unknown"
		}
		return p.notWalkable("HEAD moved during the commit-chain review (" + st.Sha + " -> " + now + "); rerun"), true
	}
	return 0, false
}
