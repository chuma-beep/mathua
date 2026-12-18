package grader

import (
	"sync"
	"time"
)

var (
	symPyObserverMu sync.RWMutex
	symPyObserver   func(time.Duration)
)

// SetSymPyObserver installs a process-wide observer for symbolic grading
// attempts that leave the exact/fast numeric paths. It must never block or
// panic. Passing nil removes the observer.
func SetSymPyObserver(fn func(time.Duration)) {
	symPyObserverMu.Lock()
	symPyObserver = fn
	symPyObserverMu.Unlock()
}

func observeSymPy(d time.Duration) {
	symPyObserverMu.RLock()
	fn := symPyObserver
	symPyObserverMu.RUnlock()
	if fn != nil {
		fn(d)
	}
}
