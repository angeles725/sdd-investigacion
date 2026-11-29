package cdphysical

import (
	"regexp"
	"strings"
	"sync"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// assignRE is the shape of a `[f(){ ][local|export|declare|readonly [-flags] ]VAR=` statement; group 6 is VAR. The
// script's bash =~ is POSIX leftmost-longest; VAR is the identifier that stands directly before the first `=`
// whichever way the optional groups are matched, so the leftmost-first engine finds the same one.
var assignRE = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[[:space:]]*([A-Za-z_][A-Za-z0-9_]*[[:space:]]*\([[:space:]]*\)[[:space:]]*)?(\{[[:space:]]*)?((local|export|declare|readonly)([[:space:]]+-[A-Za-z]+)*[[:space:]]+)?([A-Za-z_][A-Za-z0-9_]*)=`)
})

// markerRE is the allow-marker as grep -oE reads it: the leftmost `#`, spaces, the token and the rest of the line.
var markerRE = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`# *LINT-CD-PHYSICAL-OK:.*`)
})

// rootedLiterals are the texts that make a derivation script-location-rooted: dirname of $0 in its four spellings,
// BASH_SOURCE, and the symlink-followed BASH_SOURCE of the shared RSDD-SELF-DIR idiom (kit #1675).
var rootedLiterals = []string{
	`dirname "$0"`, `dirname -- "$0"`, `dirname "${0}"`, `dirname -- "${0}"`,
	"BASH_SOURCE", `"$_rsdd_s"`,
}

func isRooted(code string) bool {
	for _, l := range rootedLiterals {
		if strings.Contains(code, l) {
			return true
		}
	}
	return false
}

func isIdent(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// refersTo is `[[ code =~ \$\{?NAME([^A-Za-z0-9_]|$) ]]`: NAME at a word boundary, so $KIT never matches a tainted K.
func refersTo(code, name string) bool {
	for i := 0; i < len(code); i++ {
		if code[i] != '$' {
			continue
		}
		j := i + 1
		if j < len(code) && code[j] == '{' {
			j++
		}
		if strings.HasPrefix(code[j:], name) {
			if end := j + len(name); end == len(code) || !isIdent(code[end]) {
				return true
			}
		}
	}
	return false
}

func isSpace(c byte) bool { return strings.IndexByte(shellx.WsClass, c) >= 0 }

// eachCD calls fn with the index just after every `cd` of s (overlapping ones too) until fn answers true.
func eachCD(s string, fn func(after int) bool) bool {
	for off := 0; ; {
		k := strings.Index(s[off:], "cd")
		if k < 0 {
			return false
		}
		if fn(off + k + 2) {
			return true
		}
		off += k + 1
	}
}

// hasCD is `[[ s =~ cd[[:space:]] || s == *'cd"'* || s == *'cd-P'* ]]`.
func hasCD(s string) bool {
	return strings.Contains(s, `cd"`) || strings.Contains(s, "cd-P") ||
		eachCD(s, func(after int) bool { return after < len(s) && isSpace(s[after]) })
}

// hasCDP is `[[ s =~ cd[[:space:]]+-P([[:space:]]|\") ]]`: a cd that carries its own -P.
func hasCDP(s string) bool {
	return eachCD(s, func(after int) bool {
		j := after
		for j < len(s) && isSpace(s[j]) {
			j++
		}
		return j > after && strings.HasPrefix(s[j:], "-P") && j+2 < len(s) && (s[j+2] == '"' || isSpace(s[j+2]))
	})
}
