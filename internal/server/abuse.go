package server

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// abuseTracker counts repeated refusals per identity in a short window. It is
// a lightweight signal, not a second authorization system: it records a metric
// and lets an operator see a spike without blocking ordinary learning.
type abuseTracker struct {
	mu        sync.Mutex
	entries   map[string]abuseEntry
	maxKeys   int
	threshold int
	window    time.Duration
	flagged   atomic.Uint64
	now       func() time.Time
}

type abuseEntry struct {
	count int
	until time.Time
}

func envIntDefault(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

func newAbuseTracker() *abuseTracker {
	windowSec := envIntDefault("MATHUA_ABUSE_WINDOW_SECONDS", 300)
	return &abuseTracker{
		entries:   make(map[string]abuseEntry),
		maxKeys:   10000,
		threshold: envIntDefault("MATHUA_ABUSE_THRESHOLD", 20),
		window:    time.Duration(windowSec) * time.Second,
		now:       time.Now,
	}
}

// Observe records one refusal for key and reports whether the key crossed the
// threshold. It is bounded and never blocks for long.
func (a *abuseTracker) Observe(key string) bool {
	if a == nil || key == "" {
		return false
	}
	now := a.now()
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.entries) >= a.maxKeys {
		for k, e := range a.entries {
			if now.After(e.until) {
				delete(a.entries, k)
			}
		}
		if len(a.entries) >= a.maxKeys {
			// Bound memory under a key flood: drop an arbitrary expired/old
			// entry rather than growing forever.
			for k := range a.entries {
				delete(a.entries, k)
				break
			}
		}
	}
	e := a.entries[key]
	if now.After(e.until) {
		e = abuseEntry{count: 0, until: now.Add(a.window)}
	}
	e.count++
	a.entries[key] = e
	if e.count == a.threshold {
		a.flagged.Add(1)
		return true
	}
	return false
}

func (a *abuseTracker) Flagged() uint64 {
	if a == nil {
		return 0
	}
	return a.flagged.Load()
}
