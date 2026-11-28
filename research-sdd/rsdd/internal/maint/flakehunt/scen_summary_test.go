package flakehunt

// A suite passes only on run-all's rule: exit 0 and a `== N passed · M failed ==` line with M=0 and N>0.

func summaryScenarios() []scenario {
	mk := func(w *world) {
		w.fake("nosum.test.sh", `echo '  PASS  a'; exit 0`)
		w.fake("failsum.test.sh", `echo '== 3 passed · 1 failed =='; exit 0`)
		w.fake("malformed.test.sh", `echo '== 3 passed · x failed =='; exit 0`)
		w.fake("zero.test.sh", `echo '== 0 passed · 0 failed =='; exit 0`)
		w.fake("good.test.sh", `echo '== 3 passed · 0 failed =='; exit 0`)
		w.fake("lastwins-good.test.sh", `echo '== 3 passed · 1 failed =='; echo '== 3 passed · 0 failed =='`)
		w.fake("lastwins-bad.test.sh", `echo '== 3 passed · 0 failed =='; echo '== 3 passed · 1 failed =='`)
		w.fake("padded.test.sh", `echo '== 03 passed · 00 failed =='`)
		w.fake("padded-zero.test.sh", `echo '== 000 passed · 0 failed =='`)
		w.fake("upper.test.sh", `echo '== 3 PASSED · 0 FAILED =='`)
		w.fake("crlf.test.sh", `printf '== 3 passed · 0 failed ==\r\n'`)
		w.fake("indented.test.sh", `echo '  == 3 passed · 0 failed =='`)
		w.fake("trailing.test.sh", `echo '== 3 passed · 0 failed == x'`)
		w.fake("ascii-dot.test.sh", `echo '== 3 passed . 0 failed =='`)
		w.fake("nonzero.test.sh", `echo '== 3 passed · 0 failed =='; echo '  FAIL  x'; exit 1`)
		w.fake("reversed.test.sh", `echo 'failed 1 then passed 2'`)
		w.fake("empty.test.sh", `exit 0`)
	}
	return []scenario{
		{name: "summary-forms", build: mk, args: hunt(with(suites("nosum", "failsum", "malformed", "zero", "good", "lastwins-good", "lastwins-bad",
			"padded", "padded-zero", "upper", "crlf", "indented", "trailing", "ascii-dot", "nonzero", "reversed", "empty"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "summary-first-position", build: mk, args: hunt(with(suites("nosum", "good"), "--runs", "1", "--load", "0")...), want: 1},
		{name: "summary-last-position", build: mk, args: hunt(with(suites("good", "nosum"), "--runs", "1", "--load", "0")...), want: 1},
		{name: "summary-all-good", build: mk, args: hunt(with(suites("good", "padded", "lastwins-good"), "--runs", "2", "--load", "0")...), want: 0},
	}
}
