package flakehunt

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kit"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/probe"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

const tool = "kit-flake-hunt"

// Exit codes.
const (
	exitOK       = 0
	exitFindings = 1
	exitDegraded = 2
)

// deps is what the command takes from outside: the INT/TERM source, the process id of the default output name, and
// how long a stopped process group gets between TERM and KILL. Tests replace them.
type deps struct {
	notify func() (<-chan os.Signal, func())
	pid    func() int
	grace  time.Duration
}

// plan is a validated hunt: the options turned into numbers, the resolved repository, the suites and the output
// directory, everything the hunt needs and nothing it has to re-check.
type plan struct {
	o            options
	runs         int64
	load         string // as printed in the totals line
	loadN        int64  // how many workers start (a count beyond int64 starts none: `[ -lt ]` errors in the bash)
	loadTimeout  string // as handed to timeout(1)
	suiteTimeout int64
	repo, out    string
	suites       []string
	tools        map[string]string // bash, timeout, node (when needed): resolved on the run's PATH
}

// die is the typed degraded state: the hunt could not look, and says so instead of reporting a clean pass.
func die(s cli.Stdio, why string) int {
	fmt.Fprintf(s.Err, "degraded: %s: %s\n", tool, why)
	return exitDegraded
}

// refuse prints a usage refusal (no `degraded:` prefix) and returns the usage exit code.
func refuse(s cli.Stdio, why string) int {
	fmt.Fprintf(s.Err, "%s: %s\n", tool, why)
	return exitDegraded
}

// prepare runs the checks of the bash tool in its order. A nil plan means "stop with this exit code".
func prepare(o options, s cli.Stdio, env []string, d deps) (*plan, int) {
	p := &plan{o: o, tools: map[string]string{}}
	pr := probe.New(env, s.Cwd)
	for _, dep := range []string{"bash", "timeout", "nproc"} {
		path, err := pr.LookPath(dep)
		if err != nil {
			return nil, die(s, "required tool '"+dep+"' not found on PATH; the hunt cannot run")
		}
		p.tools[dep] = path
	}
	var ok bool
	if p.runs, ok = integer(o.runs, 1); !ok {
		return nil, refuse(s, "--runs must be an integer >= 1 (got '"+o.runs+"')")
	}
	if p.load = o.load; p.load == "" {
		n, code := defaultLoad(s, env, p.tools["nproc"])
		if code != 0 {
			return nil, code
		}
		p.load = fmt.Sprint(n)
	}
	if !isDigits(p.load) {
		return nil, refuse(s, "--load must be an integer >= 0 (got '"+p.load+"')")
	}
	if p.loadN, ok = loadCount(p.load); !ok {
		return nil, refuse(s, fmt.Sprintf("--load must be at most %d (got '%s')", maxLoad, p.load))
	}
	if o.loadTimeout != "" && !validPositive(o.loadTimeout) {
		return nil, refuse(s, "--load-timeout must be an integer >= 1")
	}
	if p.suiteTimeout, ok = integer(o.suiteTimeout, 1); !ok {
		return nil, refuse(s, "--suite-timeout must be an integer >= 1")
	}
	if o.tier != "core" && o.tier != "all" {
		return nil, refuse(s, "--tier must be core or all (got '"+o.tier+"')")
	}
	if !evidenceOK(o.evidence) {
		return nil, refuse(s, evidenceMessage(o.evidence))
	}
	if o.suitesFile != "" && len(o.suiteArgs) > 0 {
		return nil, refuse(s, "--suites and --suite are mutually exclusive")
	}
	return p.resolve(s, env, d)
}

// loadCount is a --load of digits as a count of workers; false when it is beyond maxLoad (or beyond int64).
func loadCount(digits string) (int64, bool) {
	n, ok := shellx.Decimal(digits)
	return n, ok && n <= maxLoad
}

// defaultLoad is nproc/2, at least 1 (the default of --load).
func defaultLoad(s cli.Stdio, env []string, nproc string) (int64, int) {
	res, err := proc.Run(proc.Spec{Argv: []string{nproc}, Dir: s.Cwd, Env: env, Timeout: kitmaint.ChildCeiling, MaxBytes: 1 << 16})
	n, ok := int64(0), err == nil && res.ReturnCode == 0
	if ok {
		n, ok = integer(strings.TrimRight(string(res.Stdout), "\n"), 1)
	}
	if !ok {
		return 0, die(s, "nproc gave no usable CPU count; pass --load N explicitly")
	}
	return max(n/2, 1), 0
}

// resolve finishes the plan: the repository, the suites, the node probe, the default load bound and the output
// directory, in the order of the bash tool.
func (p *plan) resolve(s cli.Stdio, env []string, d deps) (*plan, int) {
	repo := p.o.repo
	if repo == "" {
		var err error
		if repo, err = defaultRepo(s); err != nil {
			return nil, die(s, "repo directory not found: no --repo given and the kit checkout is unresolved ("+err.Error()+")")
		}
	}
	if !kitmaint.IsDir(kitmaint.Abs(s.Cwd, repo)) {
		return nil, die(s, "repo directory not found: "+repo)
	}
	var err error
	if p.repo, err = kitmaint.ResolveDir(s.Cwd, repo); err != nil {
		return nil, die(s, "repo directory not found: "+repo)
	}
	suites, why := selectSuites(p, s, env)
	if why != "" {
		return nil, die(s, why)
	}
	p.suites = suites
	if why := p.checkSuites(env, s.Cwd); why != "" {
		return nil, die(s, why)
	}
	if p.o.loadTimeout != "" {
		p.loadTimeout = p.o.loadTimeout
	} else {
		p.loadTimeout = fmt.Sprint(p.runs*int64(len(p.suites))*p.suiteTimeout + 300)
	}
	out, why := resolveOut(p, s, d)
	if why != "" {
		return nil, die(s, why)
	}
	p.out = out
	return p, 0
}

// checkSuites verifies every selected suite exists and probes node when a *.test.mjs suite is selected.
func (p *plan) checkSuites(env []string, cwd string) string {
	needNode := false
	for _, st := range p.suites {
		if fi, err := os.Stat(p.suitePath(st)); err != nil || !fi.Mode().IsRegular() {
			return "suite not found: " + st
		}
		needNode = needNode || strings.HasSuffix(st, ".test.mjs")
	}
	if needNode {
		path, err := probe.New(env, cwd).LookPath("node")
		if err != nil {
			return "required tool 'node' not found on PATH; the selected *.test.mjs suites cannot run"
		}
		p.tools["node"] = path
	}
	return ""
}

// suitePath is the file of a suite: an absolute path as given, anything else below the repo.
func (p *plan) suitePath(suite string) string {
	if strings.HasPrefix(suite, "/") {
		return suite
	}
	return p.repo + "/" + suite
}

// defaultRepo is the checkout this tool belongs to when --repo is not given: the parent of the kit's research-sdd
// directory (the bash resolved its own script's directory; the shim passes --repo for that, a direct call resolves
// the kit like the portable hooks do).
func defaultRepo(s cli.Stdio) (string, error) {
	script, _, err := kit.ResolveKitScript("toolbelt/maint/kit-flake-hunt.sh", s.Env)
	if err != nil {
		return "", err
	}
	return shellx.DirName(shellx.DirName(shellx.DirName(shellx.DirName(script)))), nil
}
