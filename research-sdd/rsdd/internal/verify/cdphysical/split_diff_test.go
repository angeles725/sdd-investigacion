//go:build !nodiff && unix

package cdphysical

import (
	"bytes"
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The splitter is also compared with the script's own _cdp_split, loaded from the frozen script by cutting the text
// between its `_CDP_PARTS=()` line and the `# _lint_scan_file` comment: thousands of random token strings in one bash
// process, each cut in both modes, compared on the masked parts, the unmasked parts and the open flag.
const splitHarness = `
eval "$(sed -n '/^_CDP_PARTS=()/,/^# _lint_scan_file/p' "$1" | sed '$d')"
while IFS= read -r line; do
  for mode in stmt seg; do
    _cdp_split "$mode" "$line"
    printf '%s\0%s\0%s\0' "$mode" "$_CDP_OPEN" "${#_CDP_PARTS[@]}"
    for i in "${!_CDP_PARTS[@]}"; do printf '%s\0%s\0' "${_CDP_PARTS[i]}" "${_CDP_RAW[i]}"; done
  done
done < "$2"
`

var splitAlphabet = append(strings.Fields(`a b cd pwd -P .. / ; ;; && || | ( ) $( ${ } " ' `+"`"+` \ # = $0 $K dirname é ñ [ ] { ! >`), "\xff", "\xc3")

func randomSplitInputs(n int) []string {
	r := rand.New(rand.NewSource(1921))
	out := make([]string, n)
	for i := range out {
		var b strings.Builder
		for k := 1 + r.Intn(14); k > 0; k-- {
			b.WriteString(splitAlphabet[r.Intn(len(splitAlphabet))])
			if r.Intn(3) == 0 {
				b.WriteByte(' ')
			}
		}
		out[i] = b.String()
		if strings.HasSuffix(out[i], "\xc3") { // bash's `read` in a UTF-8 locale joins a line ending in an incomplete sequence with the next (divergence 7)
			out[i] += ";"
		}
	}
	return out
}

// legacySplits runs the harness over inputs and returns, per input and mode, "open|parts|raws".
func legacySplits(t *testing.T, inputs []string) map[string]string {
	t.Helper()
	requireOracleHost(t)
	dir := t.TempDir()
	in := filepath.Join(dir, "in.txt")
	must(t, os.WriteFile(in, []byte(strings.Join(inputs, "\n")+"\n"), 0o644))
	script, err := filepath.Abs(filepath.Join("testdata", "legacy", "verify-cd-physical.sh"))
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-c", splitHarness, "harness", script, in)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=C.UTF-8"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("splitter harness: %v: %s", err, errb.String())
	}
	f := strings.Split(out.String(), "\x00")
	res := map[string]string{}
	for i, line := 0, 0; line < len(inputs)*2 && i+3 < len(f); line++ {
		mode, open, n := f[i], f[i+1], 0
		fmt.Sscan(f[i+2], &n)
		i += 3
		var parts, raws []string
		for k := 0; k < n; k++ {
			parts, raws = append(parts, f[i]), append(raws, f[i+1])
			i += 2
		}
		res[mode+"\x01"+inputs[line/2]] = fmt.Sprintf("%s|%q|%q", open, parts, raws)
	}
	return res
}

func TestSplitterDifferential(t *testing.T) {
	t.Parallel()
	inputs := append(randomSplitInputs(4000), splitHandInputs()...)
	want := legacySplits(t, inputs)
	if len(want) < len(inputs) { // duplicates collapse; every distinct input must have answered in both modes
		t.Fatalf("the harness answered %d of %d inputs", len(want), len(inputs))
	}
	for _, in := range inputs {
		for _, m := range []struct {
			name string
			mode splitMode
		}{{"stmt", stmtMode}, {"seg", segMode}} {
			got := splitCommands(m.mode, in)
			open := "0"
			if got.open {
				open = "1"
			}
			if g, w := fmt.Sprintf("%s|%q|%q", open, got.parts, got.raw), want[m.name+"\x01"+in]; g != w {
				t.Fatalf("%s split of %q\n go     %s\n script %s", m.name, in, g, w)
			}
		}
	}
}
