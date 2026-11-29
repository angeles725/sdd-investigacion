package gate

import (
	"os"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
)

// mgWalkEnv is what the commit-chain walk takes from the process: the lock that keeps two walks off one worktree,
// the INT/TERM source and the exit the signal handler ends the process with. Tests replace all three.
type mgWalkEnv = gitwalk.Env

func (osMgRunner) Lock(path string) (func(), bool, error) { return gitwalk.OS{}.Lock(path) }

func (osMgRunner) Signals() (<-chan os.Signal, func()) { return gitwalk.OS{}.Signals() }

func (osMgRunner) Exit(code int) { gitwalk.OS{}.Exit(code) }
