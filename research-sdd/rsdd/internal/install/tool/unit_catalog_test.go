package tool

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// legacyArms returns the labels of the `case "$RECIPE"` arms of the frozen script, and the ones --list would show
// (the arm line has text after the label).
func legacyArms(t *testing.T) (all, listed []string) {
	t.Helper()
	b, err := os.ReadFile(frozenPath)
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	start := strings.Index(src, `case "$RECIPE" in`)
	if start < 0 {
		t.Fatal("the frozen script has no recipe case")
	}
	arm := regexp.MustCompile(`^  ([a-z0-9_-]+|\*)\)(\s.*)?$`)
	for _, line := range strings.Split(src[start:], "\n") {
		if m := arm.FindStringSubmatch(line); m != nil && m[1] != "*" {
			all = append(all, m[1])
			if m[2] != "" {
				listed = append(listed, m[1])
			}
		}
	}
	return all, listed
}

// The catalog is the table of the script's arms: a recipe added to one and not the other is caught here, and a name
// listed by the script is listed by --list (the differential compares the text, this names the cause).
func TestCatalogIsTheScriptsRecipeArms(t *testing.T) {
	all, listed := legacyArms(t)
	var names, shown []string
	for _, r := range catalog() {
		names = append(names, r.name)
		if r.listed {
			shown = append(shown, r.name)
		}
	}
	if len(names) < 20 || len(slices.Compact(slices.Sorted(slices.Values(names)))) != len(names) {
		t.Errorf("catalog has %d names, with duplicates or too few: %v", len(names), names)
	}
	slices.Sort(all)
	slices.Sort(names)
	if !slices.Equal(all, names) {
		t.Errorf("recipe arms of the script %v\ncatalog %v", all, names)
	}
	slices.Sort(listed)
	slices.Sort(shown)
	if !slices.Equal(listed, shown) {
		t.Errorf("listed arms of the script %v\ncatalog listed %v", listed, shown)
	}
	for _, unlisted := range []string{"blutter", "pycdc"} {
		if slices.Contains(shown, unlisted) || !slices.Contains(names, unlisted) {
			t.Errorf("%s must be a recipe that --list does not show (the script's arm label ends its line)", unlisted)
		}
	}
}

func TestListIsSortedUniqueAndIncludesTheOptionArms(t *testing.T) {
	s, out, _ := stdio(t, map[string]string{}, "/w")
	if rc := run([]string{"--list"}, s, options{}); rc != 0 {
		t.Fatalf("exit %d", rc)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if !slices.IsSorted(lines) || len(slices.Compact(slices.Clone(lines))) != len(lines) {
		t.Errorf("--list is not sorted and unique: %q", lines)
	}
	for _, want := range []string{"--check", "--list", "--log", "jadx", "yara", "diec"} {
		if !slices.Contains(lines, want) {
			t.Errorf("--list lacks %q (first %q last %q)", want, lines[0], lines[len(lines)-1])
		}
	}
	if slices.Contains(lines, "blutter") || slices.Contains(lines, "pycdc") {
		t.Errorf("--list shows a recipe the script did not: %q", lines)
	}
}

func TestShellWordTablesHaveNoDuplicates(t *testing.T) {
	all := slices.Concat(shellBuiltins, shellKeywords, scriptFunctions)
	if len(slices.Compact(slices.Sorted(slices.Values(all)))) != len(all) {
		t.Errorf("a name is listed twice in the shell word tables")
	}
	if isShellWord("brew_install") || isShellWord("") || !isShellWord("sudo_n") || !isShellWord("[[") {
		t.Error("isShellWord: brew_install is defined after the --check arm, the empty name is nothing, sudo_n and [[ are known")
	}
}

func TestCommandEntryKeepsItsContract(t *testing.T) {
	if Command.Group != "install" || Command.Name != "tool" || Command.Run == nil || Command.Summary == "" {
		t.Errorf("registry entry %+v", Command)
	}
	if !Command.PlainExit3 {
		t.Error("exit 3 is needs-approval, not degraded: the entry must be PlainExit3 or the table appends a DEGRADED line")
	}
	if err := cli.Validate([]cli.Command{Command}); err != nil {
		t.Error(err)
	}
}
