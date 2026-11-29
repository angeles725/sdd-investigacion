//go:build !unix

package proc

// Identity says nothing off unix: no process is reported alive, so a record is always read as stale.
func Identity(int) (start uint64, alive bool) { return 0, false }
