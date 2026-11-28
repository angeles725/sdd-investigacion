package flakehunt

import (
	"fmt"
	"os"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// hunter is the state of one hunt: the plan, the load, the results file and the per-suite counters. The counters are
// keyed by suite text, as the bash arrays were, so a suite listed twice is counted into the same entry.
type hunter struct {
	p       *plan
	s       cli.Stdio
	env     []string
	d       deps
	sig     <-chan os.Signal
	load    *loader
	results *os.File
	fails   map[string]int
	skips   map[string]int
	first   map[string]string
}

// outcome is how the passes ended: normally, with the load expired at a run, or interrupted by a signal.
type outcome struct {
	expired     int64
	interrupted os.Signal
}

// pending is a signal that arrived while no suite was running (the bash trap runs once the foreground command ends).
func (h *hunter) pending() os.Signal {
	select {
	case s := <-h.sig:
		return s
	default:
		return nil
	}
}

// passes runs every suite K times, in order, recording each run in results.tsv.
func (h *hunter) passes() outcome {
	p := h.p
	for run := int64(1); run <= p.runs; run++ {
		for i, suite := range p.suites {
			// A suite that ran without its load would read as stable.
			if !h.load.alive() {
				h.cleanTmp()
				return outcome{expired: run}
			}
			if sig := h.pending(); sig != nil {
				return outcome{interrupted: sig}
			}
			if o := h.one(run, i+1, suite); o.interrupted != nil {
				return o
			}
		}
	}
	h.cleanTmp()
	return outcome{}
}

// cleanTmp is `rmdir <out>/tmp`: the directory goes only when it is empty.
func (h *hunter) cleanTmp() { _ = os.Remove(h.p.out + "/tmp") }

// one runs one suite in one pass and records it.
func (h *hunter) one(run int64, idx int, suite string) outcome {
	p := h.p
	log := fmt.Sprintf("%s/logs/%d-%d.log", p.out, run, idx)
	tmp := fmt.Sprintf("%s/tmp/%d-%d", p.out, run, idx)
	_ = os.MkdirAll(tmp, 0o755)
	r := execSuite(p.command(suite, p.suitePath(suite)), suiteEnv(h.env, tmp, run, suite), p.repo, log, bound(p.suiteTimeout), h.sig, h.d.grace)
	_ = os.RemoveAll(tmp)
	if r.interrupted != nil {
		return outcome{interrupted: r.interrupted}
	}
	status, first := verdict(r, readLog(log), log)
	if status == statFail || status == statTimeout {
		h.fails[suite]++
		if h.first[suite] == "" {
			h.first[suite] = first
		}
	}
	if status == statSkip {
		h.skips[suite]++
	}
	fmt.Fprintf(h.results, "%d\t%s\t%s\t%s\n", run, suite, status, first)
	return outcome{}
}
