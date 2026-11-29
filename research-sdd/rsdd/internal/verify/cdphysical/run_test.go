package cdphysical

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	must(t, os.MkdirAll(filepath.Dir(p), 0o755))
	must(t, os.WriteFile(p, []byte(body), 0o644))
}

func TestRunStates(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir, "empty/readme.txt", "x")
	write(t, dir, "plain/p.sh", lines(pad))
	write(t, dir, "hit/h.sh", lines(pad, bad))
	write(t, dir, "ok/o.sh", lines(good))
	write(t, dir, "allowed/a.sh", lines(bad+"  # LINT-CD-PHYSICAL-OK: why"))
	for _, c := range []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"absent input", []string{dir + "/nope", dir + "/nope2"}, 2, "",
			"verify-cd-physical: absent-input: no scan directory found among: " + dir + "/nope " + dir + "/nope2\n"},
		{"absent input, an empty argument", []string{""}, 2, "", "verify-cd-physical: absent-input: no scan directory found among: \n"},
		{"empty input", []string{dir + "/empty"}, 2, "", "verify-cd-physical: empty-input: no *.sh files found under: " + dir + "/empty\n"},
		{"no-match", []string{dir + "/plain"}, 0, "verify-cd-physical: scanned=1 files hit=0 allowed=0 unclassifiable=0\n",
			"verify-cd-physical: no-match: no climbing dirname($0)/BASH_SOURCE-derived cd/pwd construct found under: " + dir + "/plain\n"},
		{"a compliant climb is not no-match", []string{dir + "/ok"}, 0, "verify-cd-physical: scanned=1 files hit=0 allowed=0 unclassifiable=0\n", ""},
		{"a HIT", []string{dir + "/hit"}, 1, "verify-cd-physical: scanned=1 files hit=1 allowed=0 unclassifiable=0\n",
			"HIT      " + dir + "/hit/h.sh:2  climbing derivation lacks cd -P  (add \"# LINT-CD-PHYSICAL-OK: <reason>\" on this line or the one before it if intentional)\n"},
		{"an allowed exception", []string{dir + "/allowed"}, 0,
			"ALLOWED  " + dir + "/allowed/a.sh:1  climbing derivation lacks cd -P  — reason: why\nverify-cd-physical: scanned=1 files hit=0 allowed=1 unclassifiable=0\n", ""},
		{"a present and an absent directory", []string{dir + "/nope", dir + "/ok"}, 0, "verify-cd-physical: scanned=1 files hit=0 allowed=0 unclassifiable=0\n", ""},
		{"an option is a directory name", []string{"--help"}, 2, "", "verify-cd-physical: absent-input: no scan directory found among: --help\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := runGo(dir, c.args...)
			if got != (observed{c.stdout, c.stderr, c.code}) {
				t.Errorf("Run(%q) = exit %d stdout %q stderr %q\nwant exit %d stdout %q stderr %q", c.args, got.code, got.stdout, got.stderr, c.code, c.stdout, c.stderr)
			}
		})
	}
}

func TestRunReportsEachStreamOnItsOwn(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir, "a.sh", lines(bad, "echo it's cd pwd", bad+" # LINT-CD-PHYSICAL-OK: why"))
	got := runGo(dir, dir)
	if got.code != 1 || !strings.Contains(got.stdout, "ALLOWED  ") || strings.Contains(got.stdout, "HIT") || strings.Contains(got.stdout, "UNCLASSIFIABLE") {
		t.Errorf("stdout carries ALLOWED and the summary only: %+v", got)
	}
	if !strings.Contains(got.stderr, "HIT      ") || !strings.Contains(got.stderr, "UNCLASSIFIABLE "+dir+"/a.sh:2  quote/substitution context did not balance") || strings.Contains(got.stderr, "ALLOWED") {
		t.Errorf("stderr carries HIT and UNCLASSIFIABLE only: %+v", got)
	}
}

func TestRunUnreadableFileIsNamedAndStillCounted(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode 000 file is still readable")
	}
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir, "a.sh", lines(bad))
	write(t, dir, "b.sh", lines(bad))
	lock(t, dir+"/a.sh")
	got := runGo(dir, dir)
	wantErr := "verify-cd-physical: cannot read " + dir + "/a.sh: permission denied\n"
	if !strings.HasPrefix(got.stderr, wantErr) || !strings.Contains(got.stdout, "scanned=2 files hit=1 ") || got.code != 1 {
		t.Errorf("got %+v, want the cannot-read line first, scanned=2 and one HIT", got)
	}
}

func TestRunDefaultScopeFromTheToolbeltFlag(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir, "kit/toolbelt/a.sh", lines(bad))
	write(t, dir, "kit/install/b.sh", lines(good))
	write(t, dir, "kit/other/c.sh", lines(bad))
	write(t, dir, "kit/toolbelt/tests/s.test.sh", lines(bad))
	got := runGo(dir, "--toolbelt", dir+"/kit/toolbelt")
	if got.code != 1 || !strings.Contains(got.stdout, "scanned=2 files hit=1 ") || !strings.Contains(got.stderr, "HIT      "+dir+"/kit/toolbelt/a.sh:1") {
		t.Errorf("default scope: %+v", got)
	}
	// A relative toolbelt resolves against the working directory; a symlink to it resolves to the real kit.
	must(t, os.Symlink(dir+"/kit/toolbelt", dir+"/lnk"))
	for _, tb := range []string{"kit/toolbelt", "lnk", "kit/toolbelt/", "kit/toolbelt/../toolbelt"} {
		if r := runGo(dir, "--toolbelt", tb); r.stdout != got.stdout || r.stderr != got.stderr || r.code != got.code {
			t.Errorf("--toolbelt %s differs from the absolute run: %+v", tb, r)
		}
	}
}

func TestRunToolbeltFlagIsOnlyTheFirstArgument(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir, "box/a.sh", lines(bad))
	write(t, dir, "--toolbelt/b.sh", lines(bad))
	if r := runGo(dir, "box", "--toolbelt"); !strings.Contains(r.stdout, "scanned=2 files hit=2 ") {
		t.Errorf("a later --toolbelt is a directory name: %+v", r)
	}
	if r := runGo(dir, "--toolbelt"); !strings.Contains(r.stdout, "scanned=1 files hit=1 ") {
		t.Errorf("a lone --toolbelt is a directory name: %+v", r)
	}
	if r := runGo(dir, "--toolbelt", "nowhere", "box"); r.code != 1 || !strings.Contains(r.stdout, "scanned=1 files hit=1 ") {
		t.Errorf("--toolbelt <dir> plus a directory scans that directory only, with no default scope: %+v", r)
	}
}

func TestRunToolbeltThatIsGoneLeavesTheScriptsRootlessDirs(t *testing.T) {
	t.Parallel()
	r := runGo(t.TempDir(), "--toolbelt", "/nonexistent-cdphysical-toolbelt")
	want := "verify-cd-physical: absent-input: no scan directory found among: /toolbelt /install\n"
	if r.code != 2 || r.stderr != want {
		t.Errorf("got %+v, want exit 2 and %q", r, want)
	}
}

func TestRunWithoutToolbeltResolvesTheKit(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, dir, "kit/toolbelt/verify-cd-physical.sh", lines(bad))
	write(t, dir, "kit/install/i.sh", lines(good))
	r := runGoEnv(dir, map[string]string{"RESEARCH_SDD_KIT": dir + "/kit", "HOME": dir + "/home"})
	if r.code != 1 || !strings.Contains(r.stdout, "scanned=2 files hit=1 ") {
		t.Errorf("the kit from RESEARCH_SDD_KIT: %+v", r)
	}
	r = runGoEnv(dir, map[string]string{"HOME": dir + "/home"})
	if r.code != 2 || !strings.HasPrefix(r.stderr, "verify-cd-physical: absent-input: no scan directory found among: (") || r.stdout != "" {
		t.Errorf("an unresolvable kit is the typed absent-input: %+v", r)
	}
}

func TestRunSeesCharactersAsBytesAndSpaceAsASCII(t *testing.T) {
	t.Parallel()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	// divergence 4: U+2003 is [[:space:]] to bash in a UTF-8 locale, so there a # after it starts a comment; here it
	// does not, and the second statement is read.
	write(t, dir, "a.sh", lines(`A=1 `+" "+`# ; `+bad))
	if r := runGo(dir, dir); r.code != 1 {
		t.Errorf("a # after a non-ASCII space is not a comment: %+v", r)
	}
	// divergence 7: a line ending in an incomplete UTF-8 sequence is a line of its own (bash's read in a UTF-8 locale
	// joined it with the next line).
	write(t, dir, "a.sh", "echo \xc3\n"+lines(bad))
	if r := runGo(dir, dir); !strings.Contains(r.stderr, "a.sh:2 ") {
		t.Errorf("the line after an incomplete sequence keeps its number: %+v", r)
	}
}
