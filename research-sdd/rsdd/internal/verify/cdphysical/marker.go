package cdphysical

import "strings"

// allowReason is the reason of the allow-marker `# LINT-CD-PHYSICAL-OK: <reason>` that covers line n (1-based): on
// the line itself or the one before it, the one on the line itself winning. The script ran
// `grep -oE '# *LINT-CD-PHYSICAL-OK:.*' | tail -1` over the two lines and cut the prefix and the spaces after the
// colon with sed. A marker with no text after the colon (spaces do not count) is not an exception: ok is false.
func allowReason(lines []string, n int) (reason string, ok bool) {
	re := markerRE()
	text := re.FindString(lines[n-1])
	if text == "" && n > 1 {
		text = re.FindString(lines[n-2])
	}
	if text == "" {
		return "", false
	}
	reason = strings.TrimLeft(text[strings.Index(text, ":")+1:], " ")
	return reason, reason != ""
}
