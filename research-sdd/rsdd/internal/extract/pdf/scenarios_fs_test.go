package pdf

import "os"

// fsScenarios are the output-exists and refusal paths, the path arithmetic (names with spaces, dots, links) and
// the filesystem failures the script reports.
func fsScenarios() []scenario {
	txt := "pdftotext"
	return []scenario{
		// idempotency: an existing extract is skipped unless -f
		{name: "cached-output-is-skipped", setup: existing("work/o.md", "old\n"), args: A("-o", "{work}/o.md", "in/a.pdf")},
		{name: "cached-output-quiet", setup: existing("work/o.md", "old\n"), args: A("-q", "-o", "{work}/o.md", "in/a.pdf")},
		{name: "cached-output-empty-file-still-counts", setup: existing("work/o.md", ""), args: A("-o", "{work}/o.md", "in/a.pdf")},
		{name: "cached-output-through-a-symlink", setup: func(w *world) {
			w.write("work/real.md", "old\n")
			symlink("real.md", "o.md")(w)
		}, args: A("-o", "{work}/o.md", "in/a.pdf")},
		{name: "cached-output-is-not-checked-for-the-engine", setup: existing("work/o.md", "old\n"), args: A("--engine", "no-such-engine", "-o", "{work}/o.md", "in/a.pdf")},
		{name: "force-redoes-an-existing-output", setup: existing("work/o.md", "old\n"), args: eng(txt)},
		{name: "force-redoes-an-existing-output-quiet", setup: existing("work/o.md", "old\n"), args: eng(txt, "-q")},
		{name: "long-force-flag", setup: existing("work/o.md", "old\n"), args: A("--force", "--engine", txt, "-o", "{work}/o.md", "in/a.pdf")},
		{name: "force-with-a-failing-engine-removes-the-stale-output", setup: existing("work/o.md", "old\n"), args: eng("marker")},
		{name: "unknown-engine-with-force-removes-the-stale-output", setup: existing("work/o.md", "old\n"), args: eng("no-such-engine")},
		{name: "unknown-engine", args: A("--engine", "no-such-engine", "-o", "{work}/o.md", "in/a.pdf")},
		{name: "output-is-a-directory-claims-success", setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/o.md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: A("--engine", txt, "-o", "{work}/o.md", "in/a.pdf")},
		{name: "output-is-a-directory-auto-route", stubs: []string{"python"}, setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/o.md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: A("-o", "{work}/o.md", "in/a.pdf")},
		{name: "output-is-a-directory-with-force-cannot-be-removed", setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/o.md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: eng(txt)},
		{name: "output-parent-is-a-file", setup: existing("work/file", "x"), args: A("--engine", txt, "-o", "{work}/file/sub/o.md", "in/a.pdf")},
		{name: "output-parent-is-a-file-directly", setup: existing("work/file", "x"), args: A("--engine", txt, "-o", "{work}/file/o.md", "in/a.pdf")},
		{name: "output-parent-is-a-file-in-a-utf8-locale", env: []string{"LC_ALL=C.UTF-8"}, setup: existing("work/file", "x"), args: A("--engine", txt, "-o", "{work}/file/sub/o.md", "in/a.pdf")},
		{name: "output-is-a-directory-with-force-in-a-utf8-locale", env: []string{"LC_ALL=C.UTF-8"}, setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/o.md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: eng(txt)},
		{name: "output-parent-is-a-file-found-through-dotdot", setup: existing("work/file", "x"), args: A("--engine", txt, "-o", "{work}/in/../file/o.md", "in/a.pdf")},
		{name: "output-relative-parent-is-a-file", setup: existing("work/file", "x"), args: A("--engine", txt, "-o", "file/sub/o.md", "in/a.pdf")},
		{name: "output-is-a-directory-with-force-name-with-a-quote-and-a-space", setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/it's here.md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: A("--engine", txt, "-f", "-o", "{work}/it's here.md", "in/a.pdf")},
		{name: "output-is-a-directory-with-force-name-with-quotes-of-both-kinds", setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/it's \"x\".md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: A("--engine", txt, "-f", "-o", "{work}/it's \"x\".md", "in/a.pdf")},
		{name: "output-is-a-directory-with-force-name-with-a-dollar", setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/it's $x.md", 0o755); err != nil {
				w.t.Fatal(err)
			}
		}, args: A("--engine", txt, "-f", "-o", "{work}/it's $x.md", "in/a.pdf")},
		{name: "output-in-new-nested-directories", args: A("--engine", txt, "-o", "{work}/x/y/z/o.md", "in/a.pdf")},
		{name: "output-relative-to-the-working-directory", args: A("--engine", txt, "-o", "rel/o.md", "in/a.pdf")},
		{name: "output-relative-quiet", args: A("-q", "--engine", txt, "-o", "rel/o.md", "in/a.pdf")},
		{name: "output-bare-file-name", args: A("--engine", txt, "-o", "o.md", "in/a.pdf")},
		{name: "output-with-spaces", args: A("--engine", txt, "-o", "{work}/out dir/my out.md", "in/a.pdf")},
		{name: "output-directory-not-writable", skipRoot: true, stubs: []string{"python"}, setup: func(w *world) {
			if err := os.MkdirAll(w.work+"/ro", 0o555); err != nil {
				w.t.Fatal(err)
			}
		}, args: A("-o", "{work}/ro/o.md", "in/a.pdf")},
		{name: "output-file-not-writable-with-force", skipRoot: true, setup: func(w *world) {
			w.write("work/o.md", "old\n")
			if err := os.Chmod(w.work+"/o.md", 0o444); err != nil {
				w.t.Fatal(err)
			}
		}, args: eng(txt)},
		{name: "output-follows-an-existing-writable-file-mode", setup: func(w *world) {
			w.write("work/o.md", "old\n")
			if err := os.Chmod(w.work+"/o.md", 0o600); err != nil {
				w.t.Fatal(err)
			}
		}, args: eng(txt)},
		// the default output path: <pdf-dir>/../extracted/<name>.md, from the resolved input
		{name: "default-output-path", args: A("--engine", txt, "in/a.pdf")},
		{name: "default-output-path-quiet", args: A("-q", "--engine", txt, "in/a.pdf")},
		{name: "default-output-path-cached", setup: existing("work/extracted/a.md", "old\n"), args: A("in/a.pdf")},
		{name: "default-output-path-absolute-input", args: A("--engine", txt, "{work}/in/a.pdf")},
		{name: "input-name-with-spaces", setup: existing("work/in/my paper.pdf", "%PDF spaced\n"), args: A("--engine", txt, "in/my paper.pdf")},
		{name: "input-directory-with-spaces", setup: existing("work/in dir/a b.pdf", "%PDF spaced dir\n"), args: A("--engine", txt, "in dir/a b.pdf")},
		{name: "input-name-with-several-dots", setup: existing("work/in/a.b.c.pdf", "%PDF dots\n"), args: A("--engine", txt, "in/a.b.c.pdf")},
		{name: "input-name-without-extension", setup: existing("work/in/plain", "%PDF plain\n"), args: A("--engine", txt, "in/plain")},
		{name: "input-without-extension-in-a-dotted-directory", setup: existing("work/in.d/plain", "%PDF plain\n"), args: A("--engine", txt, "in.d/plain")},
		{name: "input-named-only-an-extension", setup: existing("work/in/.pdf", "%PDF dot\n"), args: A("--engine", txt, "in/.pdf")},
		{name: "input-name-with-a-backslash-keeps-the-bare-digest", setup: existing("work/in/we\\ird.pdf", "%PDF backslash\n"), args: A("--engine", txt, "in/we\\ird.pdf")},
		{name: "input-name-starting-with-a-dash-after-dot-slash", setup: existing("work/in/-x.pdf", "%PDF dash\n"), args: A("--engine", txt, "./in/-x.pdf")},
		{name: "input-name-with-a-pipe-and-quotes", setup: existing("work/in/a|b 'c' \"d\".pdf", "%PDF odd\n"), args: A("--engine", txt, "in/a|b 'c' \"d\".pdf")},
		{name: "input-name-with-unicode", setup: existing("work/in/informe-año.pdf", "%PDF unicode\n"), args: A("--engine", txt, "in/informe-año.pdf")},
		{name: "input-through-a-symlink-is-resolved", setup: symlink("a.pdf", "in/link.pdf"), args: A("--engine", txt, "in/link.pdf")},
		{name: "input-through-a-symlinked-directory-and-dotdot", setup: func(w *world) {
			w.write("work/real/sub/deep.pdf", "%PDF deep\n")
			symlink("../real/sub", "lnk")(w)
		}, args: A("--engine", txt, "lnk/../sub/deep.pdf")},
		{name: "input-with-dot-segments", args: A("--engine", txt, "in/../in/./a.pdf")},
		{name: "relative-input-resolved-against-the-working-directory", args: A("--engine", txt, "-o", "{work}/o.md", "./in/a.pdf")},
	}
}
