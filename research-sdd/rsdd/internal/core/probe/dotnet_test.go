//go:build unix

package probe

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeRun records every probe and answers true only for a DOTNET_ROOT in good.
type fakeRun struct {
	good  []string
	calls [][]string // extraEnv joined, then argv
}

func (f *fakeRun) run(extra, argv []string) bool {
	f.calls = append(f.calls, append(slices.Clone(extra), argv...))
	for _, kv := range extra {
		if r, ok := strings.CutPrefix(kv, "DOTNET_ROOT="); ok && slices.Contains(f.good, r) {
			return true
		}
	}
	return false
}

// runtimeDir makes dir/rel a usable-looking runtime root and returns it.
func runtimeDir(t *testing.T, dir, rel string) string {
	t.Helper()
	mkdir(t, dir, rel+"/shared/Microsoft.NETCore.App")
	return filepath.Join(dir, rel)
}

func TestDotnetProbeNeedsTheSharedRuntimeDir(t *testing.T) {
	d := t.TempDir()
	f := &fakeRun{good: []string{d + "/r"}}
	if New(nil, d).DotnetProbe(d+"/r", "/x/ilspycmd", f.run) || len(f.calls) != 0 {
		t.Fatalf("a root without shared/Microsoft.NETCore.App must fail before any run: %v", f.calls)
	}
	put(t, d, "r/shared/Microsoft.NETCore.App", "a file, not a directory", 0o644)
	if New(nil, d).DotnetProbe(d+"/r", "/x/ilspycmd", f.run) || len(f.calls) != 0 {
		t.Fatalf("a file in place of the runtime dir must not pass: %v", f.calls)
	}
}

func TestDotnetProbeArgvAndEnvironment(t *testing.T) {
	d := t.TempDir()
	root := runtimeDir(t, d, "r")
	bin := d + "/bin"
	exe(t, d, "bin/timeout", "exit 0")
	f := &fakeRun{good: []string{root}}
	if !New([]string{"PATH=" + bin}, d).DotnetProbe(root, "rel/ilspycmd", f.run) {
		t.Fatal("a root the run accepts must pass")
	}
	want := []string{"DOTNET_EnableDiagnostics=0", "DOTNET_ROOT=" + root, bin + "/timeout", "10", d + "/rel/ilspycmd", "--version"}
	if len(f.calls) != 1 || !slices.Equal(f.calls[0], want) {
		t.Fatalf("probe = %q, want %q", f.calls, want)
	}
	f.calls = nil
	New([]string{"PATH=" + bin, "RSDD_PROBE_TIMEOUT=0.5"}, d).DotnetProbe(root, "/abs/ilspycmd", f.run)
	if got := f.calls[0][3]; got != "0.5" {
		t.Fatalf("RSDD_PROBE_TIMEOUT not honoured: %q", f.calls[0])
	}
	f.calls = nil
	put(t, d, "bin/timeout", "not a program", 0o644) // found by command -v, rejected by [ -x ]
	New([]string{"PATH=" + bin}, d).DotnetProbe(root, "/abs/ilspycmd", f.run)
	if want := []string{"DOTNET_EnableDiagnostics=0", "DOTNET_ROOT=" + root, "/abs/ilspycmd", "--version"}; !slices.Equal(f.calls[0], want) {
		t.Fatalf("without a usable timeout the tool runs directly: %q", f.calls[0])
	}
}

func TestDotnetRootResolutionOrder(t *testing.T) {
	d := t.TempDir()
	ro, amb, bad := runtimeDir(t, d, "override"), runtimeDir(t, d, "ambient"), runtimeDir(t, d, "bad")
	f := &fakeRun{good: []string{ro, amb}}
	run := func(env ...string) (string, string, bool) {
		f.calls = nil
		return New(append([]string{"PATH=" + d + "/none"}, env...), d).DotnetRoot("/x/ilspycmd", f.run)
	}
	if r, m, ok := run("RSDD_DOTNET_ROOT="+ro, "DOTNET_ROOT="+amb); r != ro || m != "" || !ok {
		t.Fatalf("the override wins: %q %q %v", r, m, ok)
	}
	r, m, ok := run("RSDD_DOTNET_ROOT="+bad, "DOTNET_ROOT="+amb)
	wantMsg := "ERROR: RSDD_DOTNET_ROOT='" + bad + "' is set but ilspycmd --version failed with it (usability probe failed). Fix or unset RSDD_DOTNET_ROOT.\n"
	if r != "" || m != wantMsg || ok || len(f.calls) != 1 {
		t.Fatalf("an unusable override fails closed without trying the ambient root: %q %q %v (%d probes)", r, m, ok, len(f.calls))
	}
	if r, _, ok := run("RSDD_DOTNET_ROOT=", "DOTNET_ROOT="+amb); r != amb || !ok {
		t.Fatalf("an empty override is unset: %q %v", r, ok)
	}
	if r, _, ok := run("DOTNET_ROOT=" + bad); r != "" || ok || len(f.calls) != 1 {
		t.Fatalf("an unusable ambient root with no dotnet on PATH resolves nothing: %q %v", r, ok)
	}
}

func TestDotnetRootDerivesFromTheDotnetBinary(t *testing.T) {
	d := t.TempDir()
	stock := runtimeDir(t, d, "stock")
	exe(t, d, "stock/dotnet", "exit 0")
	brew := runtimeDir(t, d, "brew/libexec")
	exe(t, d, "brew/bin/dotnet", "exit 0")
	mkdir(t, d, "links")
	if err := os.Symlink(stock+"/dotnet", filepath.Join(d, "links/dotnet")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, path, want string }{
		{"binary directory", stock, stock}, {"libexec sibling", d + "/brew/bin", brew}, {"symlink resolved", d + "/links", stock},
	} {
		f := &fakeRun{good: []string{c.want}}
		r, m, ok := New([]string{"PATH=" + c.path, "DOTNET_ROOT=" + d + "/bad"}, d).DotnetRoot("/x/ilspycmd", f.run)
		if r != c.want || m != "" || !ok {
			t.Errorf("%s: got %q %q %v, want %q", c.name, r, m, ok, c.want)
		}
	}
	runtimeDir(t, d, "both/bin")
	runtimeDir(t, d, "both/libexec")
	exe(t, d, "both/bin/dotnet", "exit 0")
	f := &fakeRun{}
	if r, m, ok := New([]string{"PATH=" + d + "/both/bin"}, d).DotnetRoot("/x/ilspycmd", f.run); r != "" || m != "" || ok || len(f.calls) != 2 {
		t.Fatalf("no usable candidate: %q %q %v after %d probes, want both candidates tried", r, m, ok, len(f.calls))
	}
}
