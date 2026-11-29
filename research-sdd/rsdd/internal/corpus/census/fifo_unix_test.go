//go:build unix

package census

import "syscall"

// mkfifo makes a named pipe: a state or target path that is neither a file nor a directory.
func mkfifo(path string) error { return syscall.Mkfifo(path, 0o644) }
