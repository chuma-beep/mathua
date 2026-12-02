package integrations

import (
	"errors"
	"io/fs"
	"os"
	"sync"
	"time"
)

// KillSwitch is the runtime gate for provider access. It is separate from the
// deployment flag: the flag decides whether the feature exists in this build,
// the switch decides whether it may act right now. An operator flips it while
// the process keeps running, which is what a deployment flag cannot do.
//
// The state is a file's existence. That is deliberate. A file needs no admin
// screen, no session and no schema, it is visible in the same place the secrets
// are mounted, and removing it restores service without a restart. In-memory
// forcing exists for tests and for a caller that already has a control plane.
type KillSwitch struct {
	path string
	now  func() time.Time

	mu        sync.Mutex
	forced    *bool
	checkedAt time.Time
	engaged   bool
	lastErr   error
}

// switchCache is how long one stat answer is reused. Short enough that flipping
// the file takes effect immediately in human terms, long enough that a busy
// browse loop does not stat on every request.
const switchCache = time.Second

// NewKillSwitch returns a switch that engages while path exists. An empty path
// returns nil, which every method treats as "not engaged", so a deployment
// without a switch is not a special case at the call sites.
func NewKillSwitch(path string) *KillSwitch {
	if path == "" {
		return nil
	}
	return &KillSwitch{path: path, now: time.Now}
}

// Engaged reports whether provider access is paused. A stat error other than
// "not found" is returned and treated as engaged: a switch that cannot be read
// must not be assumed open.
func (k *KillSwitch) Engaged() (bool, error) {
	if k == nil {
		return false, nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.forced != nil {
		return *k.forced, nil
	}
	now := k.now()
	if !k.checkedAt.IsZero() && now.Sub(k.checkedAt) < switchCache {
		return k.engaged, k.lastErr
	}
	k.checkedAt = now
	_, err := os.Stat(k.path)
	switch {
	case err == nil:
		k.engaged, k.lastErr = true, nil
	case errors.Is(err, fs.ErrNotExist):
		k.engaged, k.lastErr = false, nil
	default:
		// Fail closed. The switch exists to stop egress; an unreadable switch is
		// not evidence that egress is safe.
		k.engaged, k.lastErr = true, err
	}
	return k.engaged, k.lastErr
}

// Force pins the switch in memory until released. It is for tests and for a
// control plane that already has an authoritative state.
func (k *KillSwitch) Force(engaged bool) {
	if k == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	pinned := engaged
	k.forced = &pinned
}

// Release drops any in-memory pin and returns to the file's state.
func (k *KillSwitch) Release() {
	if k == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.forced = nil
	k.checkedAt = time.Time{}
}
