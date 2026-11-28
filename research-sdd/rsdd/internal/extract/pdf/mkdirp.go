package pdf

import (
	"errors"
	"os"
	"strings"
	"syscall"
)

// mkdirP is `mkdir -p dir` with GNU mkdir's reports: it walks the path one component at a time, and the first one
// that cannot be made is named as written ("cannot create directory 'a/b': Permission denied"). An existing
// component that is not a directory is "Not a directory" when more components follow and "File exists" when it
// is the last one. It returns the message ("" when the directory exists at the end).
func (j *job) mkdirP(dir string) string {
	parts := strings.Split(dir, "/")
	prefix := ""
	for i, p := range parts {
		if p == "" { // the root of an absolute path is there, and a doubled slash adds nothing
			continue
		}
		if prefix == "" && !strings.HasPrefix(dir, "/") {
			prefix = p
		} else {
			prefix += "/" + p
		}
		if err := os.Mkdir(j.abs(prefix), 0o777); err != nil {
			if !errors.Is(err, os.ErrExist) {
				return j.mkdirFailed(prefix, errText(err))
			}
			if fi, serr := os.Stat(j.abs(prefix)); serr == nil && fi.IsDir() {
				continue
			}
			if i < len(parts)-1 {
				return j.mkdirFailed(prefix, errText(syscall.ENOTDIR))
			}
			return j.mkdirFailed(prefix, errText(syscall.EEXIST))
		}
	}
	return ""
}

func (j *job) mkdirFailed(dir, why string) string {
	return "mkdir: cannot create directory " + j.quote(dir) + ": " + why
}

// quote is how GNU tools quote a name: 'name' in the C locale and ‘name’ in a UTF-8 one (the locale is the
// effective one of LC_ALL, LC_MESSAGES, LANG).
func (j *job) quote(s string) string {
	loc := j.d.Env("LC_ALL")
	if loc == "" {
		loc = j.d.Env("LC_MESSAGES")
	}
	if loc == "" {
		loc = j.d.Env("LANG")
	}
	if l := strings.ToLower(loc); strings.Contains(l, "utf-8") || strings.Contains(l, "utf8") {
		return "‘" + s + "’"
	}
	return "'" + s + "'"
}

// rmForce is `rm -f path`: a missing path is fine, anything else that cannot be removed is reported on stderr (a
// directory is "Is a directory").
func (j *job) rmForce(path string) {
	abs := j.abs(path)
	fi, err := os.Lstat(abs)
	if err != nil {
		return
	}
	if fi.IsDir() {
		j.rawf("rm: cannot remove %s: %s\n", shellQuote(path), errText(syscall.EISDIR))
		return
	}
	if err := os.Remove(abs); err != nil && !errors.Is(err, os.ErrNotExist) {
		j.rawf("rm: cannot remove %s: %s\n", shellQuote(path), errText(err))
	}
}

// shellQuote is how rm quotes a name, whatever the locale: 'name', or "name" when it holds a single quote and
// nothing a double-quoted shell word would act on, else 'name' with each quote inside written as quote, backslash, quote, quote.
func shellQuote(s string) string {
	if strings.Contains(s, "'") && !strings.ContainsAny(s, "\"$`\\") {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
