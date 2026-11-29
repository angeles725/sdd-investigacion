package gitwalk

import (
	"strconv"
	"strings"
)

// Limits of a walk.
const (
	MaxChain = 60                     // longest chain walked; a longer one is refused, never sampled
	LockName = "rsdd-merge-walk.lock" // the lock file in the worktree's own git directory
)

// Step is one first-parent commit of a range with its first parent.
type Step struct{ Sha, Parent, Subject string }

// Steps lists the first-parent commits of rng, oldest first, at most MaxChain+1 of them (the newest ones when there
// are more, which only the count needs). It is false when git cannot answer, answers nothing or answers a line that
// does not have the three fields.
func Steps(git Git, dir, rng string) ([]Step, bool) {
	c := git(dir, "log", "--first-parent", "--reverse", "--format=%H%x09%P%x09%s", "--max-count="+strconv.Itoa(MaxChain+1), rng)
	if c.RC != 0 {
		return nil, false
	}
	var steps []Step
	for _, l := range strings.Split(strings.TrimRight(c.Out, "\n"), "\n") {
		f := strings.SplitN(l, "\t", 3)
		if len(f) != 3 || len(f[0]) < 8 {
			return nil, false
		}
		parent, _, _ := strings.Cut(f[1], " ")
		steps = append(steps, Step{Sha: f[0], Parent: parent, Subject: Subject(f[2])})
	}
	return steps, true
}

// Dirs is the git directory of dir and the common git directory; they are equal in the main worktree.
func Dirs(git Git, dir string) (gitDir, common string, ok bool) {
	c := git(dir, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	if c.RC != 0 {
		return "", "", false
	}
	l := strings.Split(strings.TrimRight(c.Out, "\n"), "\n")
	if len(l) != 2 || l[0] == "" || l[1] == "" {
		return "", "", false
	}
	return l[0], l[1], true
}

// Staged reports whether the index of dir differs from HEAD; ok is false when git cannot say.
func Staged(git Git, dir string) (staged, ok bool) {
	switch git(dir, "diff", "--cached", "--quiet").RC {
	case 0:
		return false, true
	case 1:
		return true, true
	}
	return false, false
}

// Subject is a commit subject as one bounded printable line: control characters become spaces, at most 72 runes.
func Subject(s string) string {
	r := []rune(s)
	for i, c := range r {
		if c < 0x20 || c == 0x7f || (c >= 0x80 && c < 0xa0) {
			r[i] = ' '
		}
	}
	if len(r) > 72 {
		r = r[:72]
	}
	return string(r)
}
