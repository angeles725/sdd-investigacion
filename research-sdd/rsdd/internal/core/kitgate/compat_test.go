package kitgate

import "testing"

// A lock timeout too long for an int is waited for as long as a lock can be.
func TestLockSecondsOverflow(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"30", 30}, {"0", 0},
		{"99999999999999999999", maxLockSeconds},
		{"2147483648", maxLockSeconds},
	} {
		if got := lockSeconds(c.in); got != c.want {
			t.Errorf("lockSeconds(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}
