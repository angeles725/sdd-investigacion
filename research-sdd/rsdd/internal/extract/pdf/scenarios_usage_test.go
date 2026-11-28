package pdf

// usageScenarios are the command line: every flag, every usage error, the input states of CLAUDE.md section 7
// and the dependency check that comes first.
func usageScenarios() []scenario {
	return []scenario{
		{name: "help-short", args: A("-h")},
		{name: "help-long", args: A("--help")},
		{name: "help-after-flags", args: A("-q", "-f", "-h")},
		{name: "help-wins-over-a-missing-input", args: A("-h", "in/missing.pdf")},
		{name: "help-stops-the-parse", args: A("-h", "--bogus")},
		{name: "help-without-pdfinfo", args: A("-h"), without: []string{"bin/pdfinfo"}},
		{name: "unknown-option", args: A("--bogus")},
		{name: "unknown-short-option", args: A("-x", "in/a.pdf")},
		{name: "unknown-option-before-help", args: A("--bogus", "-h")},
		{name: "dash-alone-is-an-unknown-option", args: A("-")},
		{name: "double-dash-is-an-unknown-option", args: A("--", "in/a.pdf")},
		{name: "no-arguments", args: A()},
		{name: "empty-input-argument", args: A("")},
		{name: "only-flags-no-input", args: A("-q", "-f", "--premium")},
		// absent-input: the input is not there, or is not a file
		{name: "absent-input-file-not-found", args: A("in/missing.pdf")},
		{name: "absent-input-directory", args: A("in")},
		{name: "absent-input-dangling-symlink", setup: symlink("nowhere.pdf", "in/dangling.pdf"), args: A("in/dangling.pdf")},
		// empty-input: a file with no bytes is found and read as empty
		{name: "empty-input-zero-byte-pdf", setup: existing("work/in/empty.pdf", ""), stubs: []string{"pdfinfo-empty"}, args: eng("pdftotext", "-q", "in/empty.pdf")},
		{name: "empty-input-zero-byte-pdf-report", setup: existing("work/in/empty.pdf", ""), stubs: []string{"pdfinfo-empty"}, args: A("-f", "-o", "{work}/o.md", "--engine", "pdftotext", "in/empty.pdf")},
		{name: "options-after-the-input", args: A("in/a.pdf", "-q", "-f", "--engine", "pdftotext", "-o", "{work}/o.md")},
		{name: "last-positional-wins", args: A("-f", "--engine", "pdftotext", "-o", "{work}/o.md", "in/missing.pdf", "in/a.pdf")},
		{name: "first-positional-is-replaced-even-when-missing", args: A("in/a.pdf", "in/missing.pdf")},
		{name: "option-value-that-looks-like-a-flag", args: A("--lang", "-q", "-f", "--engine", "pdftotext", "-o", "{work}/o.md", "in/a.pdf")},
		{name: "empty-output-value-takes-the-default-path", args: A("-o", "", "-f", "--engine", "pdftotext", "in/a.pdf")},
		{name: "empty-range-value-is-no-range", args: A("-p", "", "-f", "--engine", "pdftotext", "-o", "{work}/o.md", "in/a.pdf")},
		{name: "empty-engine-value-is-no-engine", args: A("--engine", "", "-f", "-o", "{work}/o.md", "in/a.pdf"), stubs: []string{"python"}},
		{name: "empty-lang-value", args: A("--lang", "", "-f", "--engine", "tesseract", "-o", "{work}/o.md", "in/a.pdf"), stubs: []string{"pdftoppm1", "tesseract"}},
		{name: "repeated-flags-last-value-wins", args: A("-o", "{work}/first.md", "-o", "{work}/o.md", "-f", "--engine", "ocrmypdf", "--engine", "pdftotext", "in/a.pdf")},
		{name: "all-flags-together", args: A("-f", "-q", "--premium", "--lang", "eng", "-p", "1-2", "--engine", "pdftotext", "-o", "{work}/o.md", "in/a.pdf")},
		// the dependency check comes before the idempotency check
		{name: "pdfinfo-missing", without: []string{"bin/pdfinfo"}, args: A("in/a.pdf")},
		{name: "pdfinfo-missing-wins-over-a-cached-output", without: []string{"bin/pdfinfo"}, setup: existing("work/o.md", "old\n"), args: A("-o", "{work}/o.md", "in/a.pdf")},
	}
}
