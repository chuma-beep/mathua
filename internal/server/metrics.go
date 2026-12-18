package server

import (
	"crypto/subtle"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/grader"
)

var httpLatencyBuckets = []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5}

type routeHistogram struct {
	buckets []uint64
	count   uint64
	sumSec  float64
}

type metricKey struct {
	method      string
	route       string
	statusClass string
}

type httpMetricsStore struct {
	mu       sync.Mutex
	requests map[metricKey]uint64
	latency  map[string]*routeHistogram
}

var globalHTTPMetrics = &httpMetricsStore{
	requests: make(map[metricKey]uint64),
	latency:  make(map[string]*routeHistogram),
}

// normalizeMetricRoute collapses dynamic path segments (UUIDs, student IDs,
// concept IDs, share tokens) into a bounded template so Prometheus label
// cardinality stays flat under 100k concurrent learners.
func normalizeMetricRoute(rawPath string) string {
	switch {
	case rawPath == "/api/health" || rawPath == "/metrics" || rawPath == "/api/graph" ||
		rawPath == "/api/leaderboard" || rawPath == "/api/mcp" || rawPath == "/api/next" ||
		rawPath == "/api/study/answer" || rawPath == "/api/socratic/turn" ||
		rawPath == "/api/reasoning/index" || rawPath == "/api/reasoning/attempts" ||
		rawPath == "/api/reasoning/exercises" || rawPath == "/api/tokens":
		return rawPath
	case strings.HasPrefix(rawPath, "/.well-known/oauth-") || rawPath == "/.well-known/openid-configuration":
		return "/.well-known/oauth-*"
	case strings.HasPrefix(rawPath, "/api/mcp/oauth/"):
		return "/api/mcp/oauth/*"
	case strings.HasPrefix(rawPath, "/api/auth/"):
		return rawPath
	case strings.HasPrefix(rawPath, "/api/quiz/"):
		return rawPath
	case strings.HasPrefix(rawPath, "/api/goal/"):
		return rawPath
	case strings.HasPrefix(rawPath, "/api/reviews/"):
		return rawPath
	case strings.HasPrefix(rawPath, "/api/course-mapper"):
		return "/api/course-mapper/*"
	case strings.HasPrefix(rawPath, "/api/lessons"):
		return "/api/lessons/*"
	case strings.HasPrefix(rawPath, "/api/curriculum/domains"):
		return "/api/curriculum/domains/*"
	case strings.HasPrefix(rawPath, "/api/progress/"):
		return "/api/progress/:id"
	case strings.HasPrefix(rawPath, "/api/scores/"):
		return "/api/scores/:id"
	case strings.HasPrefix(rawPath, "/api/share/"):
		return "/api/share/:token"
	case strings.HasPrefix(rawPath, "/api/tokens/"):
		return "/api/tokens/:id"
	case strings.HasPrefix(rawPath, "/api/ai/"):
		return "/api/ai/*"
	case strings.HasPrefix(rawPath, "/api/admin/"):
		return "/api/admin/*"
	case strings.HasPrefix(rawPath, "/api/"):
		return "/api/other"
	default:
		return "/static"
	}
}

func recordHTTPMetric(method, rawPath string, status int, dur time.Duration) {
	route := normalizeMetricRoute(rawPath)
	sc := fmt.Sprintf("%dxx", status/100)
	sec := dur.Seconds()

	globalHTTPMetrics.mu.Lock()
	globalHTTPMetrics.requests[metricKey{method: method, route: route, statusClass: sc}]++
	h := globalHTTPMetrics.latency[route]
	if h == nil {
		h = &routeHistogram{buckets: make([]uint64, len(httpLatencyBuckets))}
		globalHTTPMetrics.latency[route] = h
	}
	for i, bound := range httpLatencyBuckets {
		if sec <= bound {
			h.buckets[i]++
		}
	}
	h.count++
	h.sumSec += sec
	globalHTTPMetrics.mu.Unlock()
}

func (s *Server) metricsAuthorized(r *http.Request) bool {
	if secret := strings.TrimSpace(os.Getenv("MATHUA_METRICS_TOKEN")); secret != "" {
		got := extractBearerToken(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare([]byte(got), []byte(secret)) == 1 {
			return true
		}
	}
	// Also allow an authenticated admin/owner session.
	if s.auth != nil {
		if tok := extractBearerToken(r.Header.Get("Authorization")); tok != "" {
			if sid, err := s.auth.ValidateToken(tok); err == nil && sid != "" {
				if role, rerr := s.repo.GetStudentRole(sid); rerr == nil && (role == "owner" || role == "admin") {
					return true
				}
			}
		}
	}
	return false
}

// handleMetrics exposes Prometheus text exposition metrics at GET /metrics.
// Access requires either a Bearer MATHUA_METRICS_TOKEN or an admin/owner JWT.
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.metricsAuthorized(r) {
		writeError(w, "metrics authentication required", http.StatusUnauthorized)
		return
	}

	var b strings.Builder
	b.WriteString("# HELP mathua_http_requests_total Total HTTP requests by method, route and status class.\n")
	b.WriteString("# TYPE mathua_http_requests_total counter\n")

	globalHTTPMetrics.mu.Lock()
	reqKeys := make([]metricKey, 0, len(globalHTTPMetrics.requests))
	for k := range globalHTTPMetrics.requests {
		reqKeys = append(reqKeys, k)
	}
	sort.Slice(reqKeys, func(i, j int) bool {
		if reqKeys[i].route != reqKeys[j].route {
			return reqKeys[i].route < reqKeys[j].route
		}
		if reqKeys[i].method != reqKeys[j].method {
			return reqKeys[i].method < reqKeys[j].method
		}
		return reqKeys[i].statusClass < reqKeys[j].statusClass
	})
	for _, k := range reqKeys {
		fmt.Fprintf(&b, "mathua_http_requests_total{method=%q,route=%q,status_class=%q} %d\n",
			k.method, k.route, k.statusClass, globalHTTPMetrics.requests[k])
	}

	b.WriteString("# HELP mathua_http_request_duration_seconds HTTP request duration histogram by route.\n")
	b.WriteString("# TYPE mathua_http_request_duration_seconds histogram\n")
	routes := make([]string, 0, len(globalHTTPMetrics.latency))
	for route := range globalHTTPMetrics.latency {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	for _, route := range routes {
		h := globalHTTPMetrics.latency[route]
		for i, bound := range httpLatencyBuckets {
			fmt.Fprintf(&b, "mathua_http_request_duration_seconds_bucket{route=%q,le=\"%g\"} %d\n", route, bound, h.buckets[i])
		}
		fmt.Fprintf(&b, "mathua_http_request_duration_seconds_bucket{route=%q,le=\"+Inf\"} %d\n", route, h.count)
		fmt.Fprintf(&b, "mathua_http_request_duration_seconds_sum{route=%q} %.6f\n", route, h.sumSec)
		fmt.Fprintf(&b, "mathua_http_request_duration_seconds_count{route=%q} %d\n", route, h.count)
	}
	globalHTTPMetrics.mu.Unlock()

	// Database pool stats (primary and optional read replica).
	writeDBStats := func(poolName string, st sql.DBStats) {
		fmt.Fprintf(&b, "mathua_db_pool_open_connections{pool=%q} %d\n", poolName, st.OpenConnections)
		fmt.Fprintf(&b, "mathua_db_pool_in_use{pool=%q} %d\n", poolName, st.InUse)
		fmt.Fprintf(&b, "mathua_db_pool_idle{pool=%q} %d\n", poolName, st.Idle)
		fmt.Fprintf(&b, "mathua_db_pool_wait_count_total{pool=%q} %d\n", poolName, st.WaitCount)
		fmt.Fprintf(&b, "mathua_db_pool_wait_duration_seconds_total{pool=%q} %.6f\n", poolName, st.WaitDuration.Seconds())
	}
	if p, ok := s.repo.(interface{ DBStats() sql.DBStats }); ok {
		b.WriteString("# HELP mathua_db_pool_open_connections Current open SQL connections.\n")
		b.WriteString("# TYPE mathua_db_pool_open_connections gauge\n")
		writeDBStats("primary", p.DBStats())
	}
	if rp, ok := s.repo.(interface{ ReadDBStats() (sql.DBStats, bool) }); ok {
		if st, hasRead := rp.ReadDBStats(); hasRead {
			writeDBStats("read", st)
		}
	}

	// SymPy grader pool / remote service metrics.
	sym := grader.SymPyStats()
	circuitOpen := 0
	if sym.CircuitOpen {
		circuitOpen = 1
	}
	b.WriteString("# HELP mathua_sympy_graded_total Total symbolic answers graded by SymPy.\n")
	b.WriteString("# TYPE mathua_sympy_graded_total counter\n")
	fmt.Fprintf(&b, "mathua_sympy_graded_total{mode=%q} %d\n", sym.Mode, sym.GradedTotal)
	fmt.Fprintf(&b, "mathua_sympy_unavailable_total{mode=%q} %d\n", sym.Mode, sym.UnavailableTotal)
	fmt.Fprintf(&b, "mathua_sympy_queue_wait_seconds_total{mode=%q} %.6f\n", sym.Mode, float64(sym.QueueWaitNanos)/1e9)
	fmt.Fprintf(&b, "mathua_sympy_pool_size{mode=%q} %d\n", sym.Mode, sym.PoolSize)
	fmt.Fprintf(&b, "mathua_sympy_idle_workers{mode=%q} %d\n", sym.Mode, sym.IdleWorkers)
	fmt.Fprintf(&b, "mathua_sympy_circuit_open{mode=%q} %d\n", sym.Mode, circuitOpen)

	// Rate-limiter cardinality and rejections.
	b.WriteString("# HELP mathua_ratelimit_keys Active keys currently tracked in rate limiter.\n")
	b.WriteString("# TYPE mathua_ratelimit_keys gauge\n")
	limiters := []struct {
		name string
		rl   *rateLimiter
	}{
		{"auth", s.authLimiter},
		{"auth_email", s.authEmailLimiter},
		{"ai", s.aiLimiter},
		{"mcp", s.mcpLimiter},
		{"write", s.writeLimiter},
		{"share", s.shareLimiter},
	}
	for _, entry := range limiters {
		if entry.rl == nil {
			continue
		}
		fmt.Fprintf(&b, "mathua_ratelimit_keys{limiter=%q} %d\n", entry.name, entry.rl.Len())
		fmt.Fprintf(&b, "mathua_ratelimit_rejected_total{limiter=%q} %d\n", entry.name, entry.rl.Rejected())
	}

	// Cache stats (Redis or in-memory TTL store).
	if s.cache != nil {
		cs := s.cache.Stats()
		b.WriteString("# HELP mathua_cache_hits_total Shared cache hits.\n")
		b.WriteString("# TYPE mathua_cache_hits_total counter\n")
		fmt.Fprintf(&b, "mathua_cache_hits_total{mode=%q} %d\n", cs.Mode, cs.Hits)
		fmt.Fprintf(&b, "mathua_cache_misses_total{mode=%q} %d\n", cs.Mode, cs.Misses)
		fmt.Fprintf(&b, "mathua_cache_errors_total{mode=%q} %d\n", cs.Mode, cs.Errors)
	}

	// Load-shedding backpressure metrics.
	inflight, maxInflight, shedTotal := LoadShedStats()
	b.WriteString("# HELP mathua_loadshed_inflight Current in-flight HTTP requests guarded by load shedding.\n")
	b.WriteString("# TYPE mathua_loadshed_inflight gauge\n")
	fmt.Fprintf(&b, "mathua_loadshed_inflight %d\n", inflight)
	fmt.Fprintf(&b, "mathua_loadshed_max %d\n", maxInflight)
	fmt.Fprintf(&b, "mathua_loadshed_rejected_total %d\n", shedTotal)

	// Usage metering diagnostics.
	if s.meter != nil {
		ms := s.meter.Stats()
		b.WriteString("# HELP mathua_metering_pending_keys Buffered usage keys waiting for flush.\n")
		b.WriteString("# TYPE mathua_metering_pending_keys gauge\n")
		fmt.Fprintf(&b, "mathua_metering_pending_keys %d\n", ms.PendingKeys)
		b.WriteString("# HELP mathua_metering_dropped_total Usage counter increments dropped at the key bound.\n")
		b.WriteString("# TYPE mathua_metering_dropped_total counter\n")
		fmt.Fprintf(&b, "mathua_metering_dropped_total %d\n", ms.Dropped)
		fmt.Fprintf(&b, "mathua_metering_flush_errors_total %d\n", ms.FlushErrors)
		fmt.Fprintf(&b, "mathua_metering_last_flush_timestamp_seconds %d\n", ms.LastFlushUnix)
	}
	if s.abuse != nil {
		b.WriteString("# HELP mathua_abuse_flagged_total Identities crossing the refusal threshold.\n")
		b.WriteString("# TYPE mathua_abuse_flagged_total counter\n")
		fmt.Fprintf(&b, "mathua_abuse_flagged_total %d\n", s.abuse.Flagged())
	}

	// Go runtime metrics.
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	b.WriteString("# HELP mathua_go_goroutines Number of active Go goroutines.\n")
	b.WriteString("# TYPE mathua_go_goroutines gauge\n")
	fmt.Fprintf(&b, "mathua_go_goroutines %d\n", runtime.NumGoroutine())
	fmt.Fprintf(&b, "mathua_go_mem_heap_alloc_bytes %d\n", ms.HeapAlloc)
	fmt.Fprintf(&b, "mathua_go_mem_heap_inuse_bytes %d\n", ms.HeapInuse)
	fmt.Fprintf(&b, "mathua_go_gc_pause_seconds_total %.6f\n", float64(ms.PauseTotalNs)/1e9)
	fmt.Fprintf(&b, "mathua_go_gc_cycles_total %d\n", ms.NumGC)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}
