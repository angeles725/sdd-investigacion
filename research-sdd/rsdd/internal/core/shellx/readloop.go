package shellx

import "strings"

// ReadLoopLines is what `while IFS= read -r line; do ...; done < file` runs its body for. read returns false at
// end of input even when it filled the variable, so a final line without "\n" never reaches the body; a NUL byte
// is dropped from the line it sits in. An empty input has no lines. (awk and grep see that last line; use
// RecordLines for them.)
func ReadLoopLines(src []byte) []string {
	s := string(src)
	i := strings.LastIndexByte(s, '\n')
	if i < 0 {
		return nil
	}
	lines := strings.Split(s[:i], "\n")
	for k, l := range lines {
		if strings.IndexByte(l, 0) >= 0 {
			lines[k] = strings.ReplaceAll(l, "\x00", "")
		}
	}
	return lines
}
