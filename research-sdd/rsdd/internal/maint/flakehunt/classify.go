package flakehunt

import (
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/textlog"
)

// Statuses of one suite run, as results.tsv records them.
const (
	statPass    = "PASS"
	statFail    = "FAIL"
	statSkip    = "SKIP"
	statTimeout = "TIMEOUT"
)

var (
	summaryRE   = regexp.MustCompile(`^== ([0-9]+) passed · ([0-9]+) failed ==$`)
	malformedRE = regexp.MustCompile(`(?i)passed.*failed|failed.*passed`)
)

// timeoutRC is what timeout(1) exits with when it had to stop its command.
const timeoutRC = 124

// suiteRun is how one suite ended: its shell exit code (128+N for a signal), whether the suite bound stopped it, and
// the signal that interrupted the hunt while it ran (nil when none did).
type suiteRun struct {
	rc          int
	timedOut    bool
	interrupted os.Signal
}

// logFacts is what the hunt reads from a suite log: the lines grep found in the bash tool.
type logFacts struct {
	skip         bool   // a line starts with `SKIP:`
	summary      string // the last `== N passed · M failed ==` line
	malformed    bool   // a line names both "passed" and "failed", in any case
	firstFail    string // the first line starting with two spaces, FAIL and two spaces
	hasFirstFail bool
}

// readLog reads the facts of a log. A log holding a NUL byte is binary to grep: `grep -q` still matches in it, but
// the greps that print a line print none, so no summary and no FAIL line are found (core/textlog).
func readLog(path string) logFacts {
	b, _ := os.ReadFile(path)
	binary := textlog.Binary(b)
	var f logFacts
	for _, l := range shellx.RecordLines(string(b)) {
		f.skip = f.skip || strings.HasPrefix(l, "SKIP:")
		f.malformed = f.malformed || malformedRE.MatchString(l)
		if binary {
			continue
		}
		if summaryRE.MatchString(l) {
			f.summary = l
		}
		if !f.hasFirstFail && strings.HasPrefix(l, "  FAIL  ") {
			f.firstFail, f.hasFirstFail = l, true
		}
	}
	return f
}

// problem is why an exit-0 log is not a PASS (run-all's rules), or "" when it is one.
func (f logFacts) problem(log string) string {
	m := summaryRE.FindStringSubmatch(f.summary)
	if m == nil {
		if f.malformed {
			return "exit 0 but malformed summary line (want '== N passed · M failed ==') in " + log
		}
		return "exit 0 but no '== N passed · M failed ==' summary line in " + log
	}
	if strings.Trim(m[2], "0") != "" {
		return "exit 0 but the summary reports " + m[2] + " failed"
	}
	if strings.Trim(m[1], "0") == "" {
		return "exit 0 but the summary reports zero test cases"
	}
	return ""
}

// verdict is the status of one finished suite and, for a failure, its first failing line (tabs read as spaces).
func verdict(r suiteRun, f logFacts, log string) (status, first string) {
	status = statFail
	if r.rc == timeoutRC {
		status = statTimeout
	} else if r.rc == 0 {
		if f.skip {
			return statSkip, ""
		}
		if first = f.problem(log); first == "" {
			return statPass, ""
		}
	}
	if first == "" && f.hasFirstFail {
		first = strings.TrimLeft(f.firstFail, shellx.WsClass)
	}
	if first == "" {
		first = "exit=" + strconv.Itoa(r.rc) + ", no '  FAIL  ' line in " + log
	}
	return status, strings.ReplaceAll(first, "\t", " ")
}
