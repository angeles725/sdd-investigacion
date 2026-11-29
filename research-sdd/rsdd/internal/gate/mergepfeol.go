package gate

import "strings"

// pfNoteEOL is the typed note of a workflow whose line endings the reader cannot trust (kit issue #2859, shape 7).
const pfNoteEOL = "line endings are not consistently CRLF"

// pfMixedEnds reports whether src has a CR that is not the CR of a CRLF line break on every line: some lines end
// with LF only (the last line may have no ending), or a CR sits inside a line. The reader then cannot tell a value
// from its trailing CR, nor a blank line from `\r`, so the workflow is unknown. A file with no CR is not mixed. A
// file that ends every line with CRLF is not mixed either, and it is deliberately NOT decoded: its `jobs:\r` line
// already makes it unknown ("jobs is not a block mapping"), as the frozen bash original does, and it stays so.
func pfMixedEnds(src string) bool {
	if !strings.Contains(src, "\r") {
		return false
	}
	ls := strings.Split(src, "\n")
	for i, l := range ls {
		if !strings.HasSuffix(l, "\r") {
			if i < len(ls)-1 {
				return true
			}
		} else {
			l = l[:len(l)-1]
		}
		if strings.Contains(l, "\r") {
			return true
		}
	}
	return false
}
