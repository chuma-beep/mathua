package server

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
)

const defaultMaxInFlightRequests = 1000

var (
	loadShedInFlight atomic.Int64
	loadShedMax      atomic.Int64
	loadShedRejected atomic.Uint64
)

func resolveMaxInFlight() int64 {
	raw := strings.TrimSpace(os.Getenv("MATHUA_MAX_INFLIGHT"))
	if raw == "" {
		return defaultMaxInFlightRequests
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 10 {
		return defaultMaxInFlightRequests
	}
	return v
}

// LoadShedMiddleware caps simultaneous in-flight API requests per web replica
// and fails fast with 503 + Retry-After when saturated, protecting tail latency
// and preventing cascading timeouts under extreme bursts. Health probes and
// Prometheus scrapes are always exempt.
func LoadShedMiddleware(maxInFlight int64, next http.Handler) http.Handler {
	if maxInFlight <= 0 {
		maxInFlight = resolveMaxInFlight()
	}
	loadShedMax.Store(maxInFlight)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		cur := loadShedInFlight.Add(1)
		defer loadShedInFlight.Add(-1)
		if cur > maxInFlight {
			loadShedRejected.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"server busy, retry shortly"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LoadShedStats returns current in-flight count, configured cap and total shed requests.
func LoadShedStats() (inflight, max int64, rejected uint64) {
	return loadShedInFlight.Load(), loadShedMax.Load(), loadShedRejected.Load()
}
