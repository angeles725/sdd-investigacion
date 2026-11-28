package net

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// mkdirP is `mkdir -p path` as GNU coreutils runs it, down to the diagnostics: every missing ancestor is created in
// turn, an existing directory (a symlink to one counts) is fine, and the first failure prints
// "mkdir: cannot create directory 'p': <strerror>" and stops. An ancestor that exists but is not a directory reads
// "Not a directory"; a last component that exists but is not a directory reads "File exists", also for a dangling
// symlink. Unlike the script, a path starting with "-" is a name, not an option (declared divergence D3).
func mkdirP(s cli.Stdio, path string) bool {
	fail := func(at string, err error) bool {
		fmt.Fprintf(s.Err, "mkdir: cannot create directory %s: %s\n", quote(s, at), strerror(err))
		return false
	}
	// Each pass takes one component and the run of slashes after it; the loop always ends at the last component.
	for i := 0; ; {
		for i < len(path) && path[i] == '/' {
			i++
		}
		j := i
		for j < len(path) && path[j] != '/' {
			j++
		}
		k := j
		for k < len(path) && path[k] == '/' {
			k++
		}
		if k >= len(path) { // the last component: the whole string, trailing slashes included
			break
		}
		if err := mkdirOne(abs(s, path[:j]), true); err != nil {
			return fail(path[:j], err)
		}
		i = k
	}
	if err := mkdirOne(abs(s, path), false); err != nil {
		return fail(path, err)
	}
	return true
}

// abs anchors a relative path at the command's working directory: the script ran in it, and a test runs in the
// process's own.
func abs(s cli.Stdio, p string) string {
	if p == "" || strings.HasPrefix(p, "/") || s.Cwd == "" {
		return p
	}
	return s.Cwd + "/" + p
}

// mkdirOne creates dir (0777 under the umask). An ancestor also gets u+wx, as mkdir -p gives the directories it
// makes on the way. An existing directory is no error; an existing non-directory is ENOTDIR for an ancestor and
// the mkdir errno (EEXIST) for the last component.
func mkdirOne(dir string, ancestor bool) error {
	err := os.Mkdir(dir, 0o777)
	if err == nil {
		if fi, serr := os.Lstat(dir); ancestor && serr == nil && fi.Mode().Perm()&0o300 != 0o300 {
			return os.Chmod(dir, fi.Mode().Perm()|0o300)
		}
		return nil
	}
	if !errors.Is(err, syscall.EEXIST) {
		return err
	}
	if fi, serr := os.Stat(dir); serr == nil && fi.IsDir() {
		return nil
	}
	if ancestor {
		return syscall.ENOTDIR
	}
	return syscall.EEXIST
}

// strerror is the libc text for the errno behind err: Go's message with an upper-case first letter, which is how
// glibc spells the errnos mkdir and find report.
func strerror(err error) string {
	var en syscall.Errno
	text := err.Error()
	if errors.As(err, &en) {
		text = en.Error()
	}
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// quote is how GNU tools quote a file name in a diagnostic: ‘name’ in a UTF-8 locale, 'name' otherwise (the
// locale is the first of LC_ALL, LC_CTYPE, LANG that is set).
func quote(s cli.Stdio, name string) string {
	environ := s.Environment()
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := envGet(environ, k); v != "" {
			if _, charset, ok := strings.Cut(strings.ToLower(v), "."); ok && (strings.HasPrefix(charset, "utf-8") || strings.HasPrefix(charset, "utf8")) {
				return "‘" + name + "’"
			}
			break
		}
	}
	return "'" + name + "'"
}
