package findx

import "strings"

// NameGlob is the one find name test the kit scripts use: `-name '*<mid>*<tail>'` / `-iname`, i.e. a name that
// contains mid and, after it, ends with tail. fold is -iname (ASCII case folding; find folds with the locale, which
// differs only for letters outside ASCII that no kit marker uses).
func NameGlob(name, mid, tail string, fold bool) bool {
	if fold {
		name, mid, tail = asciiLower(name), asciiLower(mid), asciiLower(tail)
	}
	if !strings.HasSuffix(name, tail) {
		return false
	}
	return strings.Contains(name[:len(name)-len(tail)], mid)
}

// NameSuffix is `-name '*<tail>'` (-iname with fold).
func NameSuffix(name, tail string, fold bool) bool { return NameGlob(name, "", tail, fold) }

func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}
