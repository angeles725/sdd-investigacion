//go:build !unix

package tool

import "github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"

// RunStdin is not available off unix: core/proc cannot bound a process group there either.
func (procRunner) RunStdin(proc.Spec, string) (proc.Result, error) {
	return proc.Result{}, proc.ErrUnsupported
}
