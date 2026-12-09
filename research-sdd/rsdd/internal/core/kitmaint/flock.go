package kitmaint

import "errors"

// ErrLockHeld is what FlockWait returns when the lock stayed held for the whole wait, as opposed to a system error
// that made the lock impossible to ask for (a descriptor that is not open, a filesystem without locks).
var ErrLockHeld = errors.New("lock is held by another process")
