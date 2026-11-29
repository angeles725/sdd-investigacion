package gitwalk

import (
	"io"
	"strconv"
)

// Kind is why a chain cannot be walked.
type Kind int

const (
	// Degraded: git cannot answer a question or the state is not what the caller pinned; Why says it.
	Degraded Kind = iota
	// Single: the range holds one first-parent commit, so the whole range is the only step (Why is empty).
	Single
	// Guard: the chain must not be walked here; Why is "<code>, <advice>".
	Guard
)

// Refusal is a chain that cannot be walked.
type Refusal struct {
	Kind Kind
	Why  string
}

// Opts names the caller in the texts and carries what the walk takes from it.
type Opts struct {
	Tool   string    // "merge-gate": the interrupt notice and the lock refusal name it
	Runner string    // "the gate": the advice for the main worktree, "run <Runner> from a linked worktree"
	Msg    string    // the reflog message of every move
	Err    io.Writer // the interrupt notice
}

// Chain is a chain that may be walked: Walk is ready (original form recorded, nothing moved) and the lock is held
// until Release.
type Chain struct {
	Steps   []Step
	Walk    *Walk
	Release func()
}

// Prepare answers, before HEAD moves, every question a walk of mb..head in dir depends on: the commits can be
// listed, there are 2..MaxChain of them each with a parent, dir is a linked worktree with nothing staged, HEAD is
// still at head and no other walk holds the worktree's lock. The first answer that is not yes is the Refusal.
func Prepare(git Git, env Env, o Opts, dir, mb, head string) (*Chain, *Refusal) {
	rng := mb + ".." + head
	steps, ok := Steps(git, dir, rng)
	if !ok || len(steps) == 0 {
		return nil, &Refusal{Degraded, "cannot list the first-parent commits of " + rng}
	}
	if len(steps) < 2 {
		return nil, &Refusal{Kind: Single}
	}
	if len(steps) > MaxChain {
		return nil, &Refusal{Guard, "chain-too-long, more than " + strconv.Itoa(MaxChain) + " first-parent commits"}
	}
	for _, s := range steps {
		if s.Parent == "" {
			return nil, &Refusal{Degraded, "commit " + s.Sha + " has no parent in " + rng}
		}
	}
	gitDir, common, ok := Dirs(git, dir)
	if !ok {
		return nil, &Refusal{Degraded, "cannot read the git directories of " + dir}
	}
	if gitDir == common {
		return nil, &Refusal{Guard, "main-worktree, run " + o.Runner + " from a linked worktree"}
	}
	staged, ok := Staged(git, dir)
	if !ok {
		return nil, &Refusal{Degraded, "cannot read the index state of " + dir}
	}
	if staged {
		return nil, &Refusal{Guard, "staged-changes, commit or unstage them"}
	}
	w := &Walk{Git: git, Dir: dir, Pinned: head, Msg: o.Msg, Tool: o.Tool, Err: o.Err, Exit: env.Exit}
	if w.Orig, ok = ReadForm(git, dir); !ok {
		return nil, &Refusal{Degraded, "cannot read the HEAD form of " + dir}
	}
	if w.Orig.Sha != head {
		return nil, &Refusal{Degraded, "HEAD moved before the commit-chain walk (" + head + " -> " + w.Orig.Sha + "); rerun"}
	}
	lock := gitDir + "/" + LockName
	release, held, err := env.Lock(lock)
	if err != nil {
		return nil, &Refusal{Degraded, "cannot take the walk lock " + lock + ": " + err.Error()}
	}
	if !held {
		return nil, &Refusal{Degraded, "walk-locked (another " + o.Tool + " commit-chain walk holds " + lock + ")"}
	}
	return &Chain{Steps: steps, Walk: w, Release: release}, nil
}
