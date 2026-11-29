package gate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
)

const (
	cwTail   = " (head=" + hHead + " base=main merge_base=" + hBase + ")"
	cwRange  = " (range-only; not bound to a PR — use --pr N or --merge N)"
	cwDueMsg = "refuse: review_due (high_risk)" + cwTail + " — review this exact head before merging"
)

func cwOut(s string) string { return "merge-gate: " + s + "\n" }

func TestChainAllStepsReviewedAllows(t *testing.T) {
	sc := newChain(t, 3)
	sc.steps[cwSha(2, 3)] = okOut(assessJSON("false", "under_budget"))
	sc.steps[hHead] = okOut(assessJSON("false", "passive"))
	out, errOut, rc := sc.run(mgArgs()...)
	want := cwOut("allow: commit_chain_reviewed (3 commits: c0000001 already_reviewed, c0000002 under_budget, 11111111 passive)" + cwTail + cwRange)
	if out != want || errOut != "" || rc != 0 {
		t.Fatalf("out=%q\nwant=%q err=%q rc=%d", out, want, errOut, rc)
	}
	wantAt := []string{"/repo " + hBase + " " + cwSha(1, 3), "/repo " + cwSha(1, 3) + " " + cwSha(2, 3), "/repo " + cwSha(2, 3) + " " + hHead}
	if strings.Join(sc.assessAt, "|") != strings.Join(wantAt, "|") {
		t.Fatalf("each step must be assessed against its first parent with HEAD at the commit:\n got %q\nwant %q", sc.assessAt, wantAt)
	}
	if !sc.restored() {
		t.Fatalf("HEAD = %s on %q, want %s on %s", sc.head, sc.sym, hHead, cwBranch)
	}
	if len(sc.lockPaths) != 1 || sc.lockPaths[0] != cwLock || sc.released != 1 {
		t.Fatalf("lock paths=%v released=%d", sc.lockPaths, sc.released)
	}
}

func TestChainMovesOnlyTheHeadPointer(t *testing.T) {
	sc := newChain(t, 2)
	sc.run(mgArgs()...)
	want := []string{"update-ref --no-deref HEAD " + cwSha(1, 2), "update-ref --no-deref HEAD " + hHead, "symbolic-ref HEAD " + cwBranch}
	if strings.Join(sc.moves, "|") != strings.Join(want, "|") {
		t.Fatalf("moves=%q want %q", sc.moves, want)
	}
	for _, c := range sc.calls {
		for _, bad := range []string{"git checkout", "git reset", "git switch", "git worktree", "git stash"} {
			if strings.HasPrefix(c, bad) {
				t.Fatalf("the walk moves only the HEAD pointer, saw %q", c)
			}
		}
	}
}

func TestChainFirstDueStepRefuses(t *testing.T) {
	sc := newChain(t, 4)
	sc.steps[cwSha(2, 4)] = okOut(assessJSON("true", "slice_budget_reached"))
	sc.steps[cwSha(3, 4)] = okOut(assessJSON("true", "high_risk"))
	out, errOut, rc := sc.run(mgArgs()...)
	want := cwOut("refuse: review_due (commit " + cwSha(2, 4) + " step 2: slice_budget_reached)" + cwTail + " — review this commit against its parent before merging")
	if out != want || errOut != "" || rc != 1 {
		t.Fatalf("out=%q\nwant=%q err=%q rc=%d", out, want, errOut, rc)
	}
	if len(sc.assessAt) != 2 || !sc.restored() || sc.released != 1 {
		t.Fatalf("the walk stops at the first due step: assessed %d, restored %v, released %d", len(sc.assessAt), sc.restored(), sc.released)
	}
}

func TestChainSubjectIsOneBoundedLine(t *testing.T) {
	long := strings.Repeat("é", 100)
	sc := newChain(t, 2)
	sc.commits[0].subject = "tab\there\x1b[31m " + long
	sc.steps[cwSha(1, 2)] = okOut(assessJSON("true", "high_risk"))
	out, _, rc := sc.run(mgArgs()...)
	want := "(commit " + cwSha(1, 2) + " tab here [31m " + strings.Repeat("é", 58) + ": high_risk)"
	if rc != 1 || !strings.Contains(out, want) {
		t.Fatalf("rc=%d out=%q want to contain %q", rc, out, want)
	}
}

func TestChainStepDegrades(t *testing.T) {
	bad := func(s string) mgCmd { return okOut(s + "\n") }
	cases := []struct {
		name string
		ans  mgCmd
		why  string
	}{
		{"assess failure", failWith(2, "boom\nmore"), "gentle-ai review assess failed (exit 2): boom"},
		{"assess failure with untracked files", failWith(1, "Error: untracked files"), "gentle-ai review assess failed (exit 1): Error: untracked files — clean or ignore untracked files in /repo and retry"},
		{"assess failure without a message", failWith(9, ""), "gentle-ai review assess failed (exit 9)"},
		{"unparseable", bad("not json"), "assess output is unparseable JSON"},
		{"wrong schema", bad(`{"schema":"other/v9","review_due":false,"review_due_reason":"passive"}`), "unexpected assess schema: other/v9"},
		{"review_due not a boolean", bad(`{"schema":"gentle-ai.review-assessment/v1","review_due":"no","review_due_reason":"passive"}`), "assess review_due is missing or not a boolean"},
		{"reason missing", bad(`{"schema":"gentle-ai.review-assessment/v1","review_due":false}`), "assess review_due_reason is missing"},
		{"unknown not-due reason", bad(assessJSON("false", "weird")), "unknown not-due reason from gentle-ai: weird (refusing to guess)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newChain(t, 3)
			sc.steps[cwSha(2, 3)] = tc.ans
			out, errOut, rc := sc.run(mgArgs()...)
			why := "commit " + cwSha(2, 3) + ": " + tc.why
			if out != cwOut("degraded: "+why) || errOut != "DEGRADED: "+why+"\n" || rc != 3 {
				t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
			}
			if len(sc.assessAt) != 2 || !sc.restored() || sc.released != 1 {
				t.Fatalf("assessed %d, restored %v, released %d", len(sc.assessAt), sc.restored(), sc.released)
			}
		})
	}
}

func TestChainMergeCommitIsAssessedAgainstItsFirstParent(t *testing.T) {
	for _, due := range []bool{false, true} {
		t.Run(fmt.Sprintf("due=%v", due), func(t *testing.T) {
			sc := newChain(t, 3)
			merge := &sc.commits[1]
			merge.parents = cwSha(1, 3) + " " + strings.Repeat("9", 40)
			merge.subject = "Merge branch 'main' into lane"
			if due {
				sc.steps[merge.sha] = okOut(assessJSON("true", "high_risk"))
			}
			out, _, rc := sc.run(mgArgs()...)
			if len(sc.assessAt) < 2 || sc.assessAt[1] != "/repo "+cwSha(1, 3)+" "+merge.sha {
				t.Fatalf("the merge is assessed against its first parent: %q", sc.assessAt)
			}
			if due {
				want := cwOut("refuse: review_due (commit " + merge.sha + " Merge branch 'main' into lane: high_risk)" + cwTail + " — review this commit against its parent before merging")
				if out != want || rc != 1 {
					t.Fatalf("out=%q rc=%d", out, rc)
				}
			} else if rc != 0 || !strings.Contains(out, "allow: commit_chain_reviewed (3 commits:") {
				t.Fatalf("out=%q rc=%d", out, rc)
			}
		})
	}
}

func TestChainBound(t *testing.T) {
	t.Run("60 commits are walked", func(t *testing.T) {
		sc := newChain(t, 60)
		out, _, rc := sc.run(mgArgs()...)
		if rc != 0 || !strings.Contains(out, "allow: commit_chain_reviewed (60 commits: c0000001 already_reviewed, ") || len(sc.assessAt) != 60 {
			t.Fatalf("rc=%d assessed=%d out=%q", rc, len(sc.assessAt), out)
		}
	})
	t.Run("61 commits are refused before anything moves", func(t *testing.T) {
		sc := newChain(t, 61)
		out, errOut, rc := sc.run(mgArgs()...)
		want := cwOut(cwDueMsg + " (commit chain not walked: chain-too-long, more than 60 first-parent commits)")
		if out != want || errOut != "" || rc != 1 {
			t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
		}
		if len(sc.moves) != 0 || len(sc.assessAt) != 0 || len(sc.lockPaths) != 0 {
			t.Fatalf("moves=%v assessed=%v locks=%v", sc.moves, sc.assessAt, sc.lockPaths)
		}
	})
}

func TestChainNotWalked(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(c *chainScn)
		suffix string
	}{
		{"main worktree", func(c *chainScn) { c.gitDir = c.common }, " (commit chain not walked: main-worktree, run the gate from a linked worktree)"},
		{"staged changes", func(c *chainScn) { c.staged = true }, " (commit chain not walked: staged-changes, commit or unstage them)"},
		{"single commit", func(c *chainScn) { c.commits = cwChain(1) }, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newChain(t, 3)
			tc.setup(sc)
			out, errOut, rc := sc.run(mgArgs()...)
			if out != cwOut(cwDueMsg+tc.suffix) || errOut != "" || rc != 1 {
				t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
			}
			if len(sc.moves) != 0 || len(sc.assessAt) != 0 || len(sc.lockPaths) != 0 {
				t.Fatalf("nothing may be touched: moves=%v assessed=%v locks=%v", sc.moves, sc.assessAt, sc.lockPaths)
			}
		})
	}
}

// One commit in the range: the whole range is the step. The gate asks git nothing more and the old line stands.
func TestChainOneCommitRangeKeepsTheOldRefusal(t *testing.T) {
	sc := newChain(t, 1)
	out, errOut, rc := sc.run(mgArgs()...)
	if out != cwOut(cwDueMsg) || errOut != "" || rc != 1 {
		t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
	}
	for _, c := range sc.calls {
		if strings.HasPrefix(c, "git log") || strings.HasPrefix(c, "git update-ref") {
			t.Fatalf("a one-commit range walks nothing: %q", c)
		}
	}
	if len(sc.lockPaths) != 0 {
		t.Fatalf("no lock: %v", sc.lockPaths)
	}
}

func TestChainWholeRangeReviewedKeepsTheOldLine(t *testing.T) {
	sc := newChain(t, 3)
	sc.assess = okOut(assessJSON("false", "already_reviewed"))
	out, errOut, rc := sc.run(mgArgs()...)
	if out != cwOut("allow: already_reviewed"+cwTail+cwRange) || errOut != "" || rc != 0 {
		t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
	}
	for _, c := range sc.calls {
		if strings.HasPrefix(c, "git log") || strings.HasPrefix(c, "git update-ref") || strings.HasPrefix(c, "git symbolic-ref") {
			t.Fatalf("a reviewed range walks nothing: %q", c)
		}
	}
	if len(sc.lockPaths) != 0 {
		t.Fatalf("no lock: %v", sc.lockPaths)
	}
}

func TestChainBoundToPR(t *testing.T) {
	sc := newChain(t, 2)
	out, _, rc := sc.run(mgArgs("--pr", "7")...)
	want := cwOut("allow: commit_chain_reviewed (2 commits: c0000001 already_reviewed, 11111111 already_reviewed)" + cwTail + " (bound to PR #7: head equal, range starts at or before the PR branch point)")
	if out != want || rc != 0 {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
}

func TestChainRestoresBeforeTheMerge(t *testing.T) {
	sc := newChain(t, 2)
	sc.checks = checkRuns(`{"id":5,"name":"shellcheck","status":"completed","conclusion":"success"}`, `{"id":6,"name":"toolbelt-tests","status":"completed","conclusion":"success"}`)
	sc.repoView = ""
	out, _, rc := sc.run(mgArgs("--merge", "7", "--no-closure-evidence")...)
	if rc != 0 || !strings.Contains(out, "merged: PR #7") {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
	restore, merge := -1, -1
	for i, c := range sc.calls {
		if c == "git symbolic-ref HEAD "+cwBranch {
			restore = i
		}
		if strings.HasPrefix(c, "gh pr merge") {
			merge = i
		}
	}
	if restore < 0 || merge < 0 || restore > merge {
		t.Fatalf("HEAD must be restored before gh pr merge: restore=%d merge=%d calls=%v", restore, merge, sc.calls)
	}
}

func TestChainSubjectBoundaries(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"space and ~ stay", "a b~c", "a b~c"},
		{"0x1f becomes a space", "a\x1fb", "a b"},
		{"0x7f becomes a space", "a\x7fb", "a b"},
		{"0x7e stays", "a\x7eb", "a\x7eb"},
		{"C1 0x80 becomes a space", "a\u0080b", "a b"},
		{"C1 0x9f becomes a space", "a\u009fb", "a b"},
		{"0xa0 stays", "a b", "a b"},
		{"72 runes stay", strings.Repeat("x", 72), strings.Repeat("x", 72)},
		{"73 runes are cut to 72", strings.Repeat("x", 73), strings.Repeat("x", 72)},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		if got := gitwalk.Subject(tc.in); got != tc.want {
			t.Errorf("%s: gitwalk.Subject(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// The listing is read as git prints it: a tab inside the subject stays in the subject, and a line git did not
// format as three fields is not a clean walk.
func TestChainListParsing(t *testing.T) {
	t.Run("tabs in a subject", func(t *testing.T) {
		sc := newChain(t, 2)
		sc.commits[0].subject = "a\tb\tc"
		sc.steps[cwSha(1, 2)] = okOut(assessJSON("true", "high_risk"))
		out, _, _ := sc.run(mgArgs()...)
		if !strings.Contains(out, "(commit "+cwSha(1, 2)+" a b c: high_risk)") {
			t.Fatalf("out=%q", out)
		}
	})
	for name, line := range map[string]string{"two fields": "abcdef0123\tparent", "short id": "abc\t" + hBase + "\tx"} {
		t.Run(name, func(t *testing.T) {
			sc := newChain(t, 3)
			sc.failGit["log --first-parent"] = okOut(line + "\n")
			out, _, rc := sc.run(mgArgs()...)
			if rc != 3 || !strings.Contains(out, "degraded: cannot list the first-parent commits of ") {
				t.Fatalf("out=%q rc=%d", out, rc)
			}
		})
	}
	t.Run("a one-line listing is a chain of one", func(t *testing.T) {
		sc := newChain(t, 3)
		sc.failGit["log --first-parent"] = okOut(cwSha(1, 3) + "\t" + hBase + "\tonly\n")
		out, _, rc := sc.run(mgArgs()...)
		if rc != 1 || out != cwOut(cwDueMsg) || len(sc.moves) != 0 {
			t.Fatalf("out=%q rc=%d moves=%v", out, rc, sc.moves)
		}
	})
}

// An id of exactly 8 characters is the shortest the allow line can abbreviate.
func TestChainShortestIdIsAccepted(t *testing.T) {
	sc := newChain(t, 2)
	sc.commits[0].sha = "abcdef01"
	sc.commits[1].parents = "abcdef01"
	out, _, rc := sc.run(mgArgs()...)
	if rc != 0 || !strings.Contains(out, "allow: commit_chain_reviewed (2 commits: abcdef01 already_reviewed, 11111111 already_reviewed)") {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
}
