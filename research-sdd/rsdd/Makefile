# rsdd - Go port of the research-sdd toolbelt. Run from research-sdd/rsdd
# (or `make -C research-sdd/rsdd <target>`).
#
# Tool versions are pinned via `go run tool@vX`; bump them here, in one place.
STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GREMLINS    := github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0

BIN_DIR := ../bin
# Link-time stamp read by `rsdd version --source-hash`; the value comes from
# cmd/rsdd-srchash (the same code the tests pin against the fixture).
SOURCE_HASH_SYM := github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/commands.sourceHash
export CGO_ENABLED := 0

# Every test binary that `make test` or `make teeth` starts runs under a memory cap and a timeout, so a
# runaway (a gremlins mutant that allocated without bound OOM-killed the 7 GB CI runner) dies as a test
# FAILURE - KILLED for gremlins - instead of starving the host. The cap is RLIMIT_AS (ulimit -v, KiB) set
# by a generated `go test -exec` wrapper: only test binaries and what they spawn are capped, never the
# compiler or linker, so the cap cannot turn into a build failure. The Go runtime alone reserves ~512 MiB
# of address space at start and the largest clean test binary peaks at ~70 MB RSS. TEST_MEM_KB=unlimited
# opts out explicitly (for a platform without ulimit -v); a cap that cannot be set fails the target.
TEST_MEM_KB  ?= 1048576
TEST_TIMEOUT ?= 5m
TESTFLAGS    ?=
# Packages `make test` runs (space-separated import paths or patterns); the CI Go shards pass their share.
PKGS         ?= ./...
define CAPPED
d="$$(mktemp -d)" && trap 'rm -rf "$$d"' EXIT && case "$$d" in *[[:space:]]*) echo "temp dir path has whitespace: $$d" >&2; exit 2 ;; esac && \
( ulimit -v $(TEST_MEM_KB) ) || { echo "cannot set ulimit -v $(TEST_MEM_KB) (set TEST_MEM_KB=unlimited to opt out)" >&2; exit 2; } && \
printf '#!/bin/sh\nulimit -v %s || exit 97\nexec "$$@"\n' '$(TEST_MEM_KB)' >"$$d/capexec" && chmod +x "$$d/capexec" && \
GOFLAGS="$$GOFLAGS -exec=$$d/capexec"
endef

.PHONY: check fmt-check vet test norace retrogrammar-live race lint teeth cross parity build clean

check: fmt-check vet test

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...

test:
	@$(CAPPED) go test -timeout $(TEST_TIMEOUT) $(TESTFLAGS) $(PKGS)

# Live bash differential of internal/core/retrogrammar: runs the real toolbelt/lib/retro-grammar.sh per case
# (minutes) and compares it with the Go port and with the frozen goldens `make test` replays. Opt-in because the
# default package test must stay far under the CI timeout. After an intended bash or fixture change, refresh the
# goldens with: RETROGRAMMAR_UPDATE=1 go test -count=1 ./internal/core/retrogrammar (no -run, no -short).
# retrogrammar-live runs the live bash differential; with RETROGRAMMAR_UPDATE=1 it also rewrites the frozen goldens.
retrogrammar-live:
	@RSDD_LIVE_DIFF=1 $(CAPPED) go test -count=1 -timeout 30m $(TESTFLAGS) ./internal/core/retrogrammar

# -race needs cgo, so this target overrides the CGO_ENABLED=0 default. It runs under the same CAPPED
# wrapper as `test`, with its own knobs because a -race run uses several times the memory and time:
# RACE_MEM_KB (default 8 GiB, KiB units) is the address-space cap and RACE_TIMEOUT the per-binary timeout.
# A race binary was checked to start under the 8 GiB cap. RACE_MEM_KB=unlimited opts out. The cap is a
# target-specific TEST_MEM_KB, so `test` and `teeth` keep their own; a TEST_MEM_KB given on the make
# command line still wins over it (GNU make precedence), so set RACE_MEM_KB, not TEST_MEM_KB, for race.
RACE_MEM_KB  ?= 8388608
RACE_TIMEOUT ?= 30m
race: TEST_MEM_KB = $(RACE_MEM_KB)
race:
	@export CGO_ENABLED=1; $(CAPPED) go test -timeout $(RACE_TIMEOUT) $(TESTFLAGS) -race ./...

# What `make race` cannot cover (kit issue #2932). CI runs the whole module once per PR, under `make race`; the plain
# `make test` over ./... is left to the nightly run. A test file whose build constraint names `race` or `cgo` is compiled
# out of one of the two (race sets -race and CGO_ENABLED=1), and a test reading a constant it defines may skip there
# (internal/core/proc: race_off_test.go, and the address-space-limit test that skips under the race detector).
# NORACE_PKGS lists the packages holding such files and `norace` runs them exactly as `test` runs the module. The CI job
# rsdd-go-test runs it through rsdd-go.test.sh (RSDD_BRIDGE_PART=residue); toolbelt/tests/ci-go-test-coverage.test.sh fails when
# a constrained test file sits in a package missing here, or a listed package has none.
NORACE_PKGS := ./internal/core/proc
norace:
	@$(if $(strip $(NORACE_PKGS)),,$(error NORACE_PKGS is empty: with no package only the module root would be tested))$(CAPPED) go test -timeout $(TEST_TIMEOUT) $(TESTFLAGS) $(NORACE_PKGS)

lint:
	go run $(STATICCHECK) ./...

# Mutation testing over the packages that carry behaviour. The gate is
# "no LIVED mutant among the covered ones", decided by the bridge suite
# (rsdd-go.test.sh --prove-teeth), not by a percentage: this target prints
# gremlins' report and exits 0 whatever the efficacy. Timed-out mutants are
# reported, not failed; the raised timeout coefficient keeps a loaded machine
# from turning kills into timeouts. Each mutant's test binary runs under the CAPPED wrapper (GOFLAGS
# reaches the `go test` gremlins starts); `go run -exec=env` keeps gremlins itself and its builds uncapped.
# TEETHTAGS reaches every mutant's test build: `nodiff` drops the live bash differential files (internal/core/retrogrammar
# forks bash per case, minutes per run; opt-in, see retrogrammar-live); the frozen-oracle replay stays in every mutant run.
TEETHTAGS ?= nodiff
# Gremlins defaults to one mutant worker per CPU, each running `go test` on every core: on a small shared CI runner
# that starves the baseline coverage run (it then prints only `exit status 1`). TEETH_WORKERS bounds the parallel
# mutant workers (gremlins --workers) and TEETH_TEST_CPU the CPUs each mutant's test run may use, exported as
# GOMAXPROCS (gremlins passes its environment to `go test`). Never gremlins --test-cpu: v0.6.0 hands `go test`
# the single argument "-cpu N", the test run then fails to set up, and every mutant reads as KILLED.
# TEETH_PKG scopes the run to one package ("./internal/cli"); the default "." is the whole module, which the
# bridge suite narrows to the packages a PR changed when RSDD_TEETH_BASE is set. Like TEST_MEM_KB, all four
# are overridable on the command line or in the environment.
# TEETH_EXCLUDE is a gremlins --exclude-files regexp matched on the path relative to TEETH_PKG; the bridge passes "/" so a
# changed package mutates only its own files, not its subpackages (a changed subpackage is in the list on its own).
TEETH_WORKERS  ?= 4
TEETH_TEST_CPU ?= 1
TEETH_PKG      ?= .
TEETH_EXCLUDE  ?=
TEETH_EXCLUDE_ARG = $(if $(TEETH_EXCLUDE),--exclude-files '$(TEETH_EXCLUDE)' )
# Out-of-module reads (kit issue #2592): gremlins copies only this module into each mutant's work dir, so an untagged
# test that reads a kit path outside it (../../toolbelt, templates/, install/) fails in every mutant and every mutant reads
# KILLED, a vacuous "Lived: 0". Two defences. 1) Tests are to reach the kit through internal/testkit/kitroot (repointed
# per package by the #2592 slices; the listed packages do not yet), which honours
# RSDD_TEST_RESEARCH_SDD; the recipe exports the absolute research-sdd path for the baseline and for gremlins' mutants.
# 2) Before gremlins runs, the UNMUTATED package is tested in a module-only copy (a temp dir under TMPDIR, removed on
# exit) with the same tags, memory cap and env; if that baseline fails the target prints the typed line
# `teeth: DEGRADED — the unmutated package fails in a module-only copy: <pkg>` and exits 1 WITHOUT running gremlins, so a
# read that bypasses kitroot can never turn into a silent all-KILLED report. TEETH_PKG=. is the whole module (./...).
# The kit shims (verify-state.sh, verify-retro.sh, research-sdd-archive.sh ...) exec the rsdd binary, which a module-only
# copy cannot build into the kit's bin/: unless the caller sets RSDD_BIN (run-all does) the recipe builds one into a temp
# dir, exports it to the baseline and to gremlins' mutants, and removes it on exit.
# Packages whose lived mutants are known debt are listed in teeth-debt.txt and judged by the bridge suite.
TEETH_BASE_PKG = $(if $(filter .,$(TEETH_PKG)),./...,$(TEETH_PKG))
TEETH_KIT      = "$$(cd .. && pwd)"
teeth:
	@export GOFLAGS="$$GOFLAGS -tags=$(TEETHTAGS)" GOMAXPROCS=$(TEETH_TEST_CPU) RSDD_TEST_RESEARCH_SDD=$(TEETH_KIT); \
	if [ -z "$${RSDD_BIN:-}" ]; then rb="$$(mktemp -d)" || exit 2; trap 'rm -rf "$$rb"' EXIT; \
	h="$$(go run ./cmd/rsdd-srchash .)" && go build -ldflags "-s -w -X $(SOURCE_HASH_SYM)=$$h" -o "$$rb/rsdd" ./cmd/rsdd \
	|| { echo "teeth: DEGRADED — cannot build the rsdd binary the kit shims need (RSDD_BIN)"; exit 1; }; export RSDD_BIN="$$rb/rsdd"; fi; \
	( $(CAPPED) sh -c 'w=$$(mktemp -d) || exit 2; trap "rm -rf \"$$w\"" EXIT; mkdir "$$w/rsdd" && cp -R . "$$w/rsdd/" || exit 2; cd "$$w/rsdd" && go test -count=1 $(TEETH_BASE_PKG) >"$$w/baseline.out" 2>&1 || { grep "^FAIL[[:space:]]" "$$w/baseline.out"; tail -n 40 "$$w/baseline.out"; echo "teeth: DEGRADED — the unmutated package fails in a module-only copy: $(TEETH_PKG)"; exit 1; }' ) || exit 1; \
	( $(CAPPED) go run -exec=env $(GREMLINS) unleash --timeout-coefficient 6 --workers $(TEETH_WORKERS) $(TEETH_EXCLUDE_ARG)$(TEETH_PKG) )


cross:
	h=$$(go run ./cmd/rsdd-srchash .) && \
	GOOS=linux  GOARCH=amd64 go build -ldflags "-s -w -X $(SOURCE_HASH_SYM)=$$h" -o /dev/null ./cmd/rsdd && \
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X $(SOURCE_HASH_SYM)=$$h" -o /dev/null ./cmd/rsdd && \
	GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w -X $(SOURCE_HASH_SYM)=$$h" -o /dev/null ./cmd/rsdd

# Legacy-vs-Go differential harness (testkit/parity). The caller sets RSDD_PARITY_LEGACY.
parity:
	$(CAPPED) go test -count=1 -run '^TestParity$$' ./internal/testkit/parity

build:
	mkdir -p $(BIN_DIR)
	h=$$(go run ./cmd/rsdd-srchash .) && go build -ldflags "-s -w -X $(SOURCE_HASH_SYM)=$$h" -o $(BIN_DIR)/rsdd ./cmd/rsdd

# Removes only what this Makefile builds. gremlins has no fixed workdir here, and the Go build and
# module caches (GOCACHE, GOMODCACHE) are deliberately left alone.
clean:
	rm -rf $(BIN_DIR)
