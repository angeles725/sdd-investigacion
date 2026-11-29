//go:build !unix

package parity

// fsCases needs symlinks, FIFOs and modes; a build without them runs the other groups.
func fsCases() []dcase { return nil }
