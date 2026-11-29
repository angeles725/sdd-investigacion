package parity

import (
	"bytes"
	"sort"
)

func isHex(b byte) bool { return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F' }

func lower(b byte) byte {
	if b >= 'A' && b <= 'F' {
		return b + 'a' - 'A'
	}
	return b
}

// tokens adds the canonical lowercase #rrggbb of every plain hex colour token of src to set. It is
// `grep -oiE '#[0-9a-f]{3,8}'` followed by the script's norm: a run of exactly 3 digits is expanded by doubling each one,
// a run of exactly 6 is kept, any other length is not a plain colour and is dropped (grep takes at most 8 digits per
// match, but a run of 7 or more is dropped either way, so the cut is not modelled).
//
// A file holding a NUL byte is binary to grep, which then prints only a notice on a stream the script discarded, so it
// yields no token (the divergence for a NUL beyond grep's first buffer is declared in the registry row).
func tokens(src []byte, set map[string]struct{}) {
	if bytes.IndexByte(src, 0) >= 0 {
		return
	}
	for i := 0; i < len(src); i++ {
		if src[i] != '#' {
			continue
		}
		start := i + 1
		end := start
		for end < len(src) && isHex(src[end]) {
			end++
		}
		i = end - 1
		switch n := end - start; n {
		case 3:
			a, b, c := lower(src[start]), lower(src[start+1]), lower(src[start+2])
			set[string([]byte{'#', a, a, b, b, c, c})] = struct{}{}
		case 6:
			t := make([]byte, 7)
			t[0] = '#'
			for k := 0; k < 6; k++ {
				t[k+1] = lower(src[start+k])
			}
			set[string(t)] = struct{}{}
		}
	}
}

// sorted is the set as a bytewise-sorted list (`sort -u`; the tokens are ASCII, so every locale agrees).
func sorted(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
