package gate

import "github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"

// A commit-chain walk moves only the HEAD pointer of the checked-out linked worktree (`git update-ref --no-deref
// HEAD <commit>`: no file, index or branch changes; assess runs --committed-only), because a review's authority is
// bound to the worktree it ran in. The record of the original form, the move, the restore and its verification, the
// signal handler and the walk lock live in core/gitwalk, shared with `rsdd maint pr-pipeline --per-commit`.

const chainMoveMsg = "rsdd-merge-gate-commit-chain-walk"

// walkGit is the gate's git as the walk machinery runs it.
func (g *mergeGate) walkGit(dir string, args ...string) gitwalk.Result {
	c := g.r.Git(dir, args...)
	return gitwalk.Result{RC: c.RC, Out: string(c.Stdout)}
}
