package parity

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// drift is the exit code of a deliverable hex that no block carries (the script's `exit 1`).
const drift = 1

const usage = "usage: verify-parity.sh <deliverable-file> <block-file-or-dir>"

// Run is `rsdd verify parity <deliverable-file> <block-file-or-dir>`; further arguments are ignored, as the script did.
//
// Exit: 0 parity (every deliverable hex is in the block set, or the deliverable has none) - 1 drift (each absent hex is
// listed) - 2 bad arguments, a missing file, or a block directory with no canonical block file.
func Run(args []string, s cli.Stdio) int {
	deliverable, block := arg(args, 0), arg(args, 1)
	if deliverable == "" || block == "" {
		fmt.Fprintln(s.Err, usage)
		return cli.ExitUsage
	}
	if !isRegular(deliverable) {
		fmt.Fprintf(s.Err, "verify-parity: deliverable file not found: %s\n", deliverable)
		return cli.ExitUsage
	}
	fi, err := os.Stat(block)
	if err != nil {
		fmt.Fprintf(s.Err, "verify-parity: block file/dir not found: %s\n", block)
		return cli.ExitUsage
	}
	blocks := blockLines(block, fi.IsDir())
	if fi.IsDir() && len(blocks) == 0 {
		fmt.Fprintf(s.Err, "verify-parity: no <prefix>-(block|bloque)<N>.md under %s\n", block)
		return cli.ExitUsage
	}
	deliv, palette := map[string]struct{}{}, map[string]struct{}{}
	collect([]string{deliverable}, deliv)
	collect(blocks, palette)

	var out bytes.Buffer
	fmt.Fprintf(&out, "== verify-parity: %s vs %s ==\n", baseName(deliverable), baseName(block))
	fmt.Fprintf(&out, "-- deliverable load-bearing hexes: %d · block palette hexes: %d (across %d block file(s))\n", len(deliv), len(palette), len(blocks))
	code := report(&out, sorted(deliv), palette)
	fmt.Fprintf(&out, "== exit %d ==\n", code)
	_, _ = s.Out.Write(out.Bytes())
	return code
}

// report writes the verdict lines and returns the exit code: every deliverable hex that is in no block is drift.
func report(out *bytes.Buffer, deliv []string, palette map[string]struct{}) int {
	if len(deliv) == 0 { // nothing load-bearing to check: not a failure
		out.WriteString("   note: deliverable has no extractable hex color tokens — nothing to check.\n")
		return cli.ExitOK
	}
	rc := cli.ExitOK
	for _, h := range deliv {
		if _, ok := palette[h]; !ok {
			fmt.Fprintf(out, "   DRIFT  %s present in the deliverable but in NO certified block value.\n", h)
			rc = drift
		}
	}
	if rc == cli.ExitOK {
		out.WriteString("   ok     every deliverable hex is present in the certified block palette (parity holds).\n")
	} else {
		out.WriteString("          The deliverable has diverged from the block it claims to derive from — re-derive it\n")
		out.WriteString("          from the certified palette (or re-certify the block) before shipping the prototype.\n")
	}
	return rc
}

func arg(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

// baseName is `$(basename path)`: the command substitution drops every trailing newline of the name.
func baseName(p string) string { return strings.TrimRight(shellx.BaseName(p), "\n") }
