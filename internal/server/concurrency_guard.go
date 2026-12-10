package server

import (
	"net/http"
	"sync"
)

// userConcurrencyGuard bounds the number of simultaneous slow in-flight
// requests (such as Socratic Tutor LLM turns or syllabus uploads) per
// authenticated learner so one caller cannot starve shared web goroutines.
type userConcurrencyGuard struct {
	mu       sync.Mutex
	maxInFly int
	active   map[string]int
}

func newUserConcurrencyGuard(maxPerUser int) *userConcurrencyGuard {
	if maxPerUser < 1 {
		maxPerUser = 3
	}
	return &userConcurrencyGuard{
		maxInFly: maxPerUser,
		active:   make(map[string]int),
	}
}

func (g *userConcurrencyGuard) acquire(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active[key] >= g.maxInFly {
		return false
	}
	g.active[key]++
	return true
}

func (g *userConcurrencyGuard) release(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n := g.active[key]; n <= 1 {
		delete(g.active, key)
	} else {
		g.active[key] = n - 1
	}
}

func (g *userConcurrencyGuard) middleware(ipHeader string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, _ := r.Context().Value(authStudentKey{}).(string)
		if key == "" {
			key = "ip:" + clientIP(r, ipHeader)
		}
		if !g.acquire(key) {
			w.Header().Set("Retry-After", "2")
			writeError(w, "too many concurrent requests in flight; wait for one to finish", http.StatusTooManyRequests)
			return
		}
		defer g.release(key)
		next(w, r)
	}
}

// middlewareForPaths applies per-user concurrency bounds to non-GET requests
// whose URL path ends with one of the listed slow suffixes (such as OCR
// uploads, URL fetches or AI calls), leaving fast idempotent DB writes and GET
// reads unthrottled.
func (g *userConcurrencyGuard) middlewareForPaths(ipHeader string, suffixes []string, next http.HandlerFunc) http.HandlerFunc {
	guarded := g.middleware(ipHeader, next)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		for _, suffix := range suffixes {
			if len(r.URL.Path) >= len(suffix) && r.URL.Path[len(r.URL.Path)-len(suffix):] == suffix {
				guarded(w, r)
				return
			}
		}
		next(w, r)
	}
}
