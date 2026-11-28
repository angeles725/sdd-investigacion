package gapdrift

import "strings"

// mayBeBlockFile is a cheap necessary condition for the block-file pattern of filesFor: a name that holds neither
// "block"+num nor "bloque"+num cannot match it, so the regexp runs only on the names that hold one (kit issue #2686).
func mayBeBlockFile(name, num string) bool {
	return strings.Contains(name, "block"+num) || strings.Contains(name, "bloque"+num)
}
