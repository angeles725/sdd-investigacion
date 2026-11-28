//go:build unix

package tool

import "os"

func init() {
	register(jarScenarios)
}

// The three pinned-jar recipes share one shape: DEST = ${RESEARCH_SDD_TOOL_HOME:-$HOME/.local/share/research-sdd-tools}
// /java/<name>.jar; present and sha256-pinned -> already; else mkdir, mktemp, curl (wget as the fallback), sha256
// check, mv; every failure is exit 4.
func jarScenarios() []scenario {
	var out []scenario
	for _, name := range []string{"vineflower", "cfr", "procyon"} {
		n := name
		dest := func(w *world) string { return w.home + "/tools/java/" + n + ".jar" }
		down := func(w *world) { w.stub("curl", 0, writeDest); w.stub("wget", 1) }
		fresh := func(w *world) { down(w); w.checker(0) }
		out = append(out,
			sc(n+"-fresh", 0, "curl,sha256sum", fresh, n),
			sc(n+"-fresh-extra-operand", 0, "curl,sha256sum", fresh, n, "ignored"),
			sc(n+"-already-pinned", 0, "sha256sum", func(w *world) { down(w); w.checker(0); w.put(dest(w), "OLD", 0o644) }, n),
			sc(n+"-already-pinned-via-symlink", 0, "sha256sum", func(w *world) {
				down(w)
				w.checker(0)
				w.put(w.root+"/real.jar", "OLD", 0o644)
				_ = os.MkdirAll(w.home+"/tools/java", 0o755)
				_ = os.Symlink(w.root+"/real.jar", dest(w))
			}, n),
			sc(n+"-present-but-stale-redownloads", 0, "sha256sum,curl,sha256sum", func(w *world) {
				down(w)
				w.checkerSeq(1, 0)
				w.put(dest(w), "STALE", 0o644)
			}, n),
			sc(n+"-present-stale-and-bad-download", 4, "sha256sum,curl,sha256sum", func(w *world) { down(w); w.checker(1); w.put(dest(w), "STALE", 0o644) }, n),
			sc(n+"-curl-fails-wget-ok", 0, "curl,wget,sha256sum", func(w *world) { w.stub("curl", 22); w.stub("wget", 0, writeDest); w.checker(0) }, n),
			sc(n+"-both-downloads-fail", 4, "curl,wget", func(w *world) { w.stub("curl", 22); w.stub("wget", 8); w.checker(0) }, n),
			sc(n+"-no-curl-wget-ok", 0, "wget,sha256sum", func(w *world) { w.stub("wget", 0, writeDest); w.checker(0) }, n),
			sc(n+"-no-curl-no-wget", 4, "", func(w *world) { w.checker(0) }, n),
			sc(n+"-sha-mismatch", 4, "curl,sha256sum", func(w *world) { down(w); w.checker(1) }, n),
			sc(n+"-no-sha256sum-fresh", 4, "curl", func(w *world) { down(w) }, n),
			sc(n+"-no-sha256sum-present", 4, "curl", func(w *world) { down(w); w.put(dest(w), "OLD", 0o644) }, n),
			sc(n+"-curl-noise-is-forwarded", 0, "curl,sha256sum", func(w *world) {
				w.stub("curl", 0, "echo to-stdout; echo to-stderr >&2; "+writeDest)
				w.checker(0)
			}, n),
			sc(n+"-dest-is-a-directory-mv-moves-into-it", 0, "curl,sha256sum", func(w *world) { fresh(w); _ = os.MkdirAll(dest(w), 0o755) }, n),
			sc(n+"-tool-home-from-home", 0, "curl,sha256sum", func(w *world) { fresh(w); w.unsetenv("RESEARCH_SDD_TOOL_HOME") }, n),
			sc(n+"-tool-home-empty-falls-back-to-home", 0, "curl,sha256sum", func(w *world) { fresh(w); w.setenv("RESEARCH_SDD_TOOL_HOME", "") }, n),
			sc(n+"-tool-home-odd-name", 0, "curl,sha256sum", func(w *world) { fresh(w); w.setenv("RESEARCH_SDD_TOOL_HOME", w.root+"/odd dir/it's $x `y`") }, n),
			sc(n+"-home-unset-tool-home-unset", 1, "", func(w *world) { fresh(w); w.unsetenv("HOME"); w.unsetenv("RESEARCH_SDD_TOOL_HOME") }, n),
			sc(n+"-home-unset-tool-home-set", 0, "curl,sha256sum", func(w *world) { fresh(w); w.unsetenv("HOME") }, n),
			sc(n+"-tool-home-relative", 0, "curl,sha256sum", func(w *world) { fresh(w); w.setenv("RESEARCH_SDD_TOOL_HOME", "rel/tools") }, n),
		)
		out = append(out, scenario{name: n + "-tmpdir-missing", args: []string{n}, rc: 4, calls: "curl,sha256sum", loose: "mktemp prints its own error (locale quotes)",
			setup: func(w *world) { fresh(w); w.setenv("TMPDIR", w.root+"/no-such-tmp") }},
			scenario{name: n + "-tool-home-is-a-file-mkdir-fails", args: []string{n}, rc: 4, calls: "", loose: "mkdir prints its own error (locale quotes)",
				setup: func(w *world) { fresh(w); w.setenv("RESEARCH_SDD_TOOL_HOME", w.put(w.root+"/afile2", "x", 0o644)) }})
	}
	return out
}
