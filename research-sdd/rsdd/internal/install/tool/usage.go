package tool

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// usage is the script's usage text, byte for byte (the column padding is the script's own).
func (t *tool) usage(w io.Writer) {
	fmt.Fprint(w, "Usage:\n"+
		"  install-tool.sh <recipe>                               install by known recipe name (idempotent)\n"+
		"  install-tool.sh --check <cmd|path>                    available? exit 0/1 (no install)\n"+
		"  install-tool.sh --list                                list known recipes\n"+
		"  install-tool.sh --log <tool> \"<how>\" <target> <status>  record an external/manual install\n"+
		"  install-tool.sh --help|-h                             show this message\n")
}

// list is `--list`. The script ran sed over its own source for the label of every `case` arm that is indented and
// followed by white space, which also caught its three option arms and skipped blutter and pycdc (their label ends
// the line); sort -u made the names unique. The catalog is compiled in now (a shim has no recipes to read) and
// carries exactly that set, in byte order.
func (t *tool) list() {
	names := []string{"--check", "--list", "--log"}
	for _, r := range catalog() {
		if r.listed {
			names = append(names, r.name)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	fmt.Fprintln(t.s.Out, strings.Join(names, "\n"))
}
