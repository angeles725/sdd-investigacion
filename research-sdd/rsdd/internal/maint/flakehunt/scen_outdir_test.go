package flakehunt

import "os"

// The output directory: its default, its resolution, and the guard that keeps the tool from touching anything it did
// not create.

// noOut is a hunt of the stable suite with no --out given.
func noOut(extra ...string) func(*world) []string {
	return func(w *world) []string {
		return append([]string{"--repo", w.repo, "--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"}, extra...)
	}
}

// outAt is a hunt of the stable suite whose --out is path(w).
func outAt(path func(w *world) string) func(*world) []string {
	return func(w *world) []string {
		return []string{"--repo", w.repo, "--runs", "1", "--load", "0", "--suite", "s/stable.test.sh", "--out", path(w)}
	}
}

func lit(s string) func(*world) string { return func(*world) string { return s } }

func under(rel string) func(*world) string { return func(w *world) string { return w.dir + rel } }

func mkdirs(paths ...string) func(*world) {
	return func(w *world) {
		for _, p := range paths {
			if err := os.MkdirAll(w.dir+p, 0o755); err != nil {
				w.t.Fatal(err)
			}
		}
	}
}

func link(from, to string) func(*world) {
	return func(w *world) {
		if err := os.Symlink(w.dir+to, w.dir+from); err != nil {
			w.t.Fatal(err)
		}
	}
}

func outDirScenarios() []scenario {
	guard := func(name string, build func(*world), out func(*world) string, inRepo bool) scenario {
		return scenario{name: "out-refused-" + name, build: chain(std, put("repo/keep.txt", "keep\n"), mkdirs("/repo/research-sdd", "/ext"),
			put("repo/research-sdd/x", "keep\n"), put("ext/old.txt", "keep\n"), link("/lnk", "/repo"), build), args: outAt(out), inRepo: inRepo, want: 2}
	}
	return []scenario{
		{name: "out-default-under-xdg-state-home", build: std, env: []string{"XDG_STATE_HOME=@W@/xdg"}, args: noOut(), want: 0},
		{name: "out-default-under-home", build: std, args: noOut(), want: 0},
		{name: "out-default-empty-xdg-falls-back-to-home", build: std, env: []string{"XDG_STATE_HOME="}, args: noOut(), want: 0},
		{name: "out-relative-to-the-cwd", build: std, args: outAt(lit("rel/out")), want: 0},
		{name: "out-created-deep", build: std, args: outAt(under("/a/b/c")), want: 0},
		{name: "out-trailing-slash", build: std, args: outAt(under("/fresh/")), want: 0},
		{name: "out-existing-empty-is-accepted", build: chain(std, mkdirs("/emptyout")), args: outAt(under("/emptyout")), want: 0},
		{name: "out-dotdot-through-an-existing-dir", build: std, args: outAt(under("/cwd/../viaparent")), want: 0},
		{name: "out-through-a-symlink-outside-the-repo", build: chain(std, mkdirs("/ext"), link("/lnkext", "/ext")), args: outAt(under("/lnkext/new")), want: 0},
		{name: "out-is-a-file", build: chain(std, put("afile", "x\n")), args: outAt(under("/afile")), want: 2},
		{name: "out-under-a-file", build: chain(std, put("afile", "x\n")), args: outAt(under("/afile/sub")), want: 2},
		{name: "out-dotdot-below-the-first-missing-dir", build: std, args: outAt(under("/missing/../x")), want: 2},
		{name: "out-dot-below-the-first-missing-dir", build: std, args: outAt(under("/missing/./x")), want: 2},
		{name: "out-existing-nonempty-is-refused", build: chain(std, put("ext/old.txt", "keep\n")), args: outAt(under("/ext")), want: 2},
		{name: "out-existing-with-only-a-dotfile-is-refused", build: chain(std, put("ext/.hidden", "keep\n")), args: outAt(under("/ext")), want: 2},
		guard("repo-root", nothing, func(w *world) string { return w.repo }, false),
		guard("dot-from-inside-the-repo", nothing, lit("."), true),
		guard("existing-repo-subdir", nothing, under("/repo/research-sdd"), false),
		guard("new-repo-subdir", nothing, under("/repo/newdir"), false),
		guard("dotdot-back-into-the-repo", nothing, under("/repo/../repo/newdir2"), false),
		guard("symlink-to-the-repo", nothing, under("/lnk"), false),
		guard("through-a-symlink-into-the-repo", nothing, under("/lnk/newdir3"), false),
		guard("preexisting-nonempty-outside", nothing, under("/ext"), false),
		{name: "repo-given-as-a-symlink-guards-the-real-repo", build: chain(std, link("/lnk", "/repo")),
			args: func(w *world) []string {
				return []string{"--repo", w.dir + "/lnk", "--runs", "1", "--load", "0", "--suite", "s/stable.test.sh", "--out", w.repo + "/inside"}
			}, want: 2},
		{name: "repo-relative-to-the-cwd", build: std, args: func(w *world) []string {
			return []string{"--repo", "../repo", "--runs", "1", "--load", "0", "--suite", "s/stable.test.sh", "--out", w.out()}
		}, want: 0},
		{name: "repo-missing", build: std, args: raw("--repo", "/nonexistent-repo-dir", "--suite", "s/stable.test.sh"), want: 2},
		{name: "repo-is-a-file", build: chain(std, put("afile", "x\n")), args: huntArgs(func(w *world) []string { return []string{"--repo", w.dir + "/afile", "--suite", "s/stable.test.sh"} }), want: 2},
	}
}
