package net

import "strings"

// envGet is the value of key in environ (the last entry wins), "" when unset.
func envGet(environ []string, key string) string {
	v := ""
	for _, kv := range environ {
		if rest, ok := strings.CutPrefix(kv, key+"="); ok {
			v = rest
		}
	}
	return v
}

// withEnv is environ with each KEY=value of extra replacing any earlier KEY (the shell's `KEY=v cmd` and export).
func withEnv(environ []string, extra ...string) []string {
	drop := map[string]bool{}
	for _, kv := range extra {
		k, _, _ := strings.Cut(kv, "=")
		drop[k] = true
	}
	var out []string
	for _, kv := range environ {
		if k, _, _ := strings.Cut(kv, "="); !drop[k] {
			out = append(out, kv)
		}
	}
	return append(out, extra...)
}
