package gitwalk

import (
	"strings"
	"testing"
)

func TestStepsAreTheFirstParentCommitsOldestFirst(t *testing.T) {
	r := newRepo(t, 3)
	run(t, r.wt, "checkout", "-q", "-b", "side", r.shas[0])
	r.commit(t, "s1", "on the side")
	side := r.tip()
	run(t, r.wt, "checkout", "-q", "lane")
	run(t, r.wt, "merge", "-q", "--no-ff", "-m", "merge side", "side")
	merge := run(t, r.wt, "rev-parse", "HEAD")
	steps, ok := Steps(git, r.wt, r.mb+".."+merge)
	if !ok || len(steps) != 4 {
		t.Fatalf("steps=%v ok=%v", steps, ok)
	}
	for i, want := range append(append([]string{}, r.shas[:3]...), merge) {
		if steps[i].Sha != want {
			t.Errorf("step %d = %s, want %s", i, steps[i].Sha, want)
		}
	}
	if steps[0].Parent != r.mb || steps[1].Parent != r.shas[0] || steps[3].Parent != r.shas[2] {
		t.Errorf("each step names its FIRST parent (the merge's is not the side commit %s): %+v", side, steps)
	}
	if steps[0].Subject != "step 1" || steps[3].Subject != "merge side" {
		t.Errorf("subjects %q %q", steps[0].Subject, steps[3].Subject)
	}
}

func TestStepsAskForAtMostOneMoreThanTheBound(t *testing.T) {
	var asked []string
	g := func(dir string, args ...string) Result {
		asked = args
		return Result{Out: strings.Repeat("a", 40) + "\t" + strings.Repeat("b", 40) + "\ts\n"}
	}
	if _, ok := Steps(g, "/wt", "x..y"); !ok {
		t.Fatal("not ok")
	}
	want := "log --first-parent --reverse --format=%H%x09%P%x09%s --max-count=61 x..y"
	if got := strings.Join(asked, " "); got != want {
		t.Errorf("git %s\nwant git %s", got, want)
	}
}

func TestStepsRefuseWhatGitDidNotFormat(t *testing.T) {
	line := func(f ...string) string { return strings.Join(f, "\t") + "\n" }
	for name, res := range map[string]Result{
		"git fails":     {RC: 128},
		"empty":         {Out: ""},
		"two fields":    {Out: line("abcdef0123", "parent")},
		"short id":      {Out: line("abc", "p", "s")},
		"good then bad": {Out: line("abcdef0123", "p", "s") + line("abcdef0124", "p")},
	} {
		if steps, ok := Steps(func(string, ...string) Result { return res }, "/wt", "x..y"); ok || steps != nil {
			t.Errorf("%s: steps=%v ok=%v", name, steps, ok)
		}
	}
	steps, ok := Steps(func(string, ...string) Result { return Result{Out: line("abcdef01", "p1 p2", "a\tb\tc")} }, "/wt", "x..y")
	if !ok || len(steps) != 1 || steps[0] != (Step{Sha: "abcdef01", Parent: "p1", Subject: "a b c"}) {
		t.Errorf("an 8-character id, the first of two parents, a tab inside the subject: %+v %v", steps, ok)
	}
	if steps, ok = Steps(func(string, ...string) Result { return Result{Out: line("abcdef0123", "", "root")} }, "/wt", "x..y"); !ok || steps[0].Parent != "" {
		t.Errorf("a commit without a parent is reported with an empty parent: %+v %v", steps, ok)
	}
}

func TestSubjectBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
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
	} {
		if got := Subject(tc.in); got != tc.want {
			t.Errorf("%s: Subject(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestDirsTellALinkedWorktreeFromTheMainOne(t *testing.T) {
	r := newRepo(t, 1)
	gd, common, ok := Dirs(git, r.wt)
	if !ok || gd == common || !strings.HasSuffix(gd, "/.git/worktrees/lane") || !strings.HasSuffix(common, "/main/.git") {
		t.Errorf("linked: %q %q %v", gd, common, ok)
	}
	gd, common, ok = Dirs(git, r.main)
	if !ok || gd != common {
		t.Errorf("main: %q %q %v", gd, common, ok)
	}
	if _, _, ok = Dirs(git, t.TempDir()); ok {
		t.Error("outside a repository there are no git directories")
	}
}

func TestStagedReadsTheIndex(t *testing.T) {
	r := newRepo(t, 1)
	if s, ok := Staged(git, r.wt); s || !ok {
		t.Fatalf("clean: staged=%v ok=%v", s, ok)
	}
	run(t, r.wt, "commit", "-q", "--allow-empty", "-m", "x")
	if err := writeFile(r.wt+"/new", "x"); err != nil {
		t.Fatal(err)
	}
	if s, ok := Staged(git, r.wt); s || !ok {
		t.Fatalf("an untracked file is not staged: staged=%v ok=%v", s, ok)
	}
	run(t, r.wt, "add", "new")
	if s, ok := Staged(git, r.wt); !s || !ok {
		t.Fatalf("staged: staged=%v ok=%v", s, ok)
	}
	if _, ok := Staged(git, t.TempDir()); ok {
		t.Fatal("outside a repository the index cannot be judged")
	}
}
