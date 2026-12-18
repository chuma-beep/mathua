// Package metering owns Mathua's resource-usage accounting.
//
// The hot path only increments in-memory sharded counters. A background flusher
// writes bounded batches to the usage tables every flush interval, so a normal
// request never pays a database write for metering. Every metering failure is
// isolated from the request: the learner's answer, practice or lesson must not
// fail because the meter is unavailable.
package metering

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash/fnv"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

// Metric names are stable, bounded labels. Never put a route, student id or
// free-form string into a metric name; use a small set of dimensions.
const (
	MetricAPIRequests       = "api_requests"
	MetricDBQueries         = "db_queries"
	MetricDBQueryMS         = "db_query_ms"
	MetricDBQueryUS         = "db_query_us"
	MetricAIRequests        = "ai_requests"
	MetricAITokens          = "ai_tokens"
	MetricAIPromptTokens    = "ai_prompt_tokens"
	MetricAIOutputTokens    = "ai_output_tokens"
	MetricAIReasoningTokens = "ai_reasoning_tokens"
	MetricAICostMicros      = "ai_cost_micros_est"
	MetricBackgroundJobs    = "background_jobs"
	MetricBackgroundJobMS   = "background_job_ms"
	MetricStorageBytes      = "storage_bytes"
	MetricBandwidthBytes    = "bandwidth_bytes"
	MetricSympyGrades       = "sympy_grades"
	MetricSympyMS           = "sympy_ms"
	MetricSympyUS           = "sympy_us"
	MetricExpensiveOps      = "expensive_ops"
	MetricQuotaDenials      = "quota_denials"
	MetricAbuseFlags        = "abuse_flags"
	MetricCourseUploads     = "course_uploads"
	MetricCourseExtractions = "course_extractions"
	MetricCourseAIMaps      = "course_ai_maps"
	MetricExports           = "exports"
)

// Subject kinds match storage.UsageSubject*.
const (
	SubjectUser      = storage.UsageSubjectUser
	SubjectAnonymous = storage.UsageSubjectAnonymous
	SubjectSystem    = storage.UsageSubjectSystem
)

const (
	PlanFree      = "free"
	PlanPlus      = "plus"
	PlanAnonymous = "anonymous"
	PlanSystem    = "system"
)

// Subject is a pseudonymous metering identity. Hash is a keyed digest, never a
// raw student id, IP address or email address.
type Subject struct {
	Kind string
	Hash string
	Plan string
}

// SystemSubject is the application-wide total. The meter adds a system row
// alongside every subject row so dashboards can show both without scanning
// every user row.
func SystemSubject() Subject {
	return Subject{Kind: SubjectSystem, Hash: "", Plan: PlanSystem}
}

// HashID derives a stable keyed digest for a subject id. The secret should be
// derived from the server secret; an empty secret falls back to an unkeyed
// digest so tests and single-process tools still work, but deployments must
// pass a keyed secret.
func HashID(secret []byte, kind, id string) string {
	kind = strings.TrimSpace(kind)
	id = strings.TrimSpace(id)
	if len(secret) == 0 {
		sum := sha256.Sum256([]byte(kind + "\x00" + id))
		return hex.EncodeToString(sum[:16])
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(kind))
	mac.Write([]byte{0})
	mac.Write([]byte(id))
	return hex.EncodeToString(mac.Sum(nil)[:16])
}

const shardCount = 64

type counterKey struct {
	Day         string
	Month       string
	SubjectKind string
	SubjectHash string
	Plan        string
	Metric      string
}

type gaugeKey struct {
	Day         string
	SubjectKind string
	SubjectHash string
	Plan        string
	Metric      string
}

type shard struct {
	mu       sync.Mutex
	counters map[counterKey]int64
	gauges   map[gaugeKey]int64
}

// Options configures a Meter.
type Options struct {
	FlushInterval time.Duration
	MaxKeys       int
	Now           func() time.Time
	OnError       func(error)
}

// Meter aggregates usage in memory and flushes batches to a UsageStore.
type Meter struct {
	shards      [shardCount]shard
	maxPerShard int
	store       storage.UsageStore
	interval    time.Duration
	now         func() time.Time
	onError     func(error)
	dropped     atomic.Uint64
	flushErrors atomic.Uint64
	lastFlushNS atomic.Int64
	stopOnce    sync.Once
	stop        chan struct{}
	done        chan struct{}
	started     atomic.Bool
	flushMu     sync.Mutex
}

// New builds a meter. A nil store returns a valid no-op meter so a deployment
// without the usage tables still boots; callers can use Enabled to report that
// state.
func New(store storage.UsageStore, opts Options) *Meter {
	interval := opts.FlushInterval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	maxKeys := opts.MaxKeys
	if maxKeys <= 0 {
		if raw := strings.TrimSpace(os.Getenv("MATHUA_METERING_MAX_KEYS")); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n >= shardCount {
				maxKeys = n
			}
		}
	}
	if maxKeys <= 0 {
		maxKeys = 400000
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	m := &Meter{
		maxPerShard: maxKeys / shardCount,
		store:       store,
		interval:    interval,
		now:         now,
		onError:     opts.OnError,
		stop:        make(chan struct{}),
		done:        make(chan struct{}),
	}
	if m.maxPerShard < 1 {
		m.maxPerShard = 1
	}
	for i := range m.shards {
		m.shards[i].counters = make(map[counterKey]int64)
		m.shards[i].gauges = make(map[gaugeKey]int64)
	}
	return m
}

// Enabled reports whether the meter has a persistent sink.
func (m *Meter) Enabled() bool { return m != nil && m.store != nil }

func (m *Meter) shardFor(key string) *shard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &m.shards[h.Sum32()%shardCount]
}

func (m *Meter) report(err error) {
	if err == nil {
		return
	}
	m.flushErrors.Add(1)
	if m.onError != nil {
		m.onError(err)
		return
	}
	log.Printf("metering: %v", err)
}

func normalizeSubject(s Subject) Subject {
	s.Kind = strings.TrimSpace(s.Kind)
	s.Hash = strings.TrimSpace(s.Hash)
	s.Plan = strings.TrimSpace(s.Plan)
	if s.Kind == "" {
		s.Kind = SubjectAnonymous
	}
	if s.Kind == SubjectSystem {
		s.Hash = ""
		s.Plan = PlanSystem
		return s
	}
	if s.Plan == "" {
		if s.Kind == SubjectAnonymous {
			s.Plan = PlanAnonymous
		} else {
			s.Plan = PlanFree
		}
	}
	return s
}

// Record adds delta to a subject counter and to the system total. It never
// blocks on I/O and never panics on a nil receiver.
func (m *Meter) Record(subject Subject, metric string, delta int64) {
	if m == nil || m.store == nil || delta == 0 {
		return
	}
	metric = strings.TrimSpace(metric)
	if metric == "" {
		return
	}
	now := m.now().UTC()
	day := now.Format("2006-01-02")
	month := now.Format("2006-01")
	subject = normalizeSubject(subject)
	m.addCounter(counterKey{Day: day, Month: month, SubjectKind: subject.Kind, SubjectHash: subject.Hash, Plan: subject.Plan, Metric: metric}, delta)
	if subject.Kind != SubjectSystem {
		sys := SystemSubject()
		m.addCounter(counterKey{Day: day, Month: month, SubjectKind: sys.Kind, SubjectHash: sys.Hash, Plan: sys.Plan, Metric: metric}, delta)
	}
}

// RecordSystem adds to the system total only.
func (m *Meter) RecordSystem(metric string, delta int64) {
	if m == nil || m.store == nil || delta == 0 {
		return
	}
	now := m.now().UTC()
	m.addCounter(counterKey{
		Day: now.Format("2006-01-02"), Month: now.Format("2006-01"),
		SubjectKind: SubjectSystem, SubjectHash: "", Plan: PlanSystem, Metric: strings.TrimSpace(metric),
	}, delta)
}

func (m *Meter) addCounter(key counterKey, delta int64) {
	if key.Metric == "" {
		return
	}
	sh := m.shardFor(key.SubjectKind + "|" + key.SubjectHash + "|" + key.Plan + "|" + key.Metric)
	sh.mu.Lock()
	if _, ok := sh.counters[key]; !ok && len(sh.counters) >= m.maxPerShard {
		m.dropped.Add(1)
		sh.mu.Unlock()
		return
	}
	sh.counters[key] += delta
	sh.mu.Unlock()
}

// SetGauge records a point-in-time value for a subject and the system total.
func (m *Meter) SetGauge(subject Subject, metric string, value int64) {
	if m == nil || m.store == nil || strings.TrimSpace(metric) == "" {
		return
	}
	now := m.now().UTC()
	day := now.Format("2006-01-02")
	subject = normalizeSubject(subject)
	m.setGauge(gaugeKey{Day: day, SubjectKind: subject.Kind, SubjectHash: subject.Hash, Plan: subject.Plan, Metric: metric}, value)
	if subject.Kind != SubjectSystem {
		sys := SystemSubject()
		m.setGauge(gaugeKey{Day: day, SubjectKind: sys.Kind, SubjectHash: sys.Hash, Plan: sys.Plan, Metric: metric}, value)
	}
}

func (m *Meter) setGauge(key gaugeKey, value int64) {
	sh := m.shardFor("g|" + key.SubjectKind + "|" + key.SubjectHash + "|" + key.Plan + "|" + key.Metric)
	sh.mu.Lock()
	if _, ok := sh.gauges[key]; !ok && len(sh.gauges) >= m.maxPerShard {
		m.dropped.Add(1)
		sh.mu.Unlock()
		return
	}
	sh.gauges[key] = value
	sh.mu.Unlock()
}

func (m *Meter) drain() ([]storage.UsageDelta, []storage.UsageGauge) {
	var deltas []storage.UsageDelta
	var gauges []storage.UsageGauge
	for i := range m.shards {
		sh := &m.shards[i]
		sh.mu.Lock()
		for k, v := range sh.counters {
			if v != 0 {
				deltas = append(deltas, storage.UsageDelta{
					Day: k.Day, Month: k.Month, SubjectKind: k.SubjectKind,
					SubjectHash: k.SubjectHash, Plan: k.Plan, Metric: k.Metric, Value: v,
				})
			}
		}
		for k, v := range sh.gauges {
			gauges = append(gauges, storage.UsageGauge{
				Day: k.Day, SubjectKind: k.SubjectKind, SubjectHash: k.SubjectHash,
				Plan: k.Plan, Metric: k.Metric, Value: v,
			})
		}
		sh.counters = make(map[counterKey]int64)
		sh.gauges = make(map[gaugeKey]int64)
		sh.mu.Unlock()
	}
	return deltas, gauges
}

func (m *Meter) restore(deltas []storage.UsageDelta, gauges []storage.UsageGauge) {
	for _, d := range deltas {
		m.addCounter(counterKey{Day: d.Day, Month: d.Month, SubjectKind: d.SubjectKind, SubjectHash: d.SubjectHash, Plan: d.Plan, Metric: d.Metric}, d.Value)
	}
	for _, g := range gauges {
		m.setGauge(gaugeKey{Day: g.Day, SubjectKind: g.SubjectKind, SubjectHash: g.SubjectHash, Plan: g.Plan, Metric: g.Metric}, g.Value)
	}
}

// Flush writes all buffered counters and gauges to the store. On a store error
// the uncommitted values are restored so the next flush retries them.
func (m *Meter) Flush(ctx context.Context) error {
	if m == nil || m.store == nil {
		return nil
	}
	m.flushMu.Lock()
	defer m.flushMu.Unlock()
	deltas, gauges := m.drain()
	if len(deltas) == 0 && len(gauges) == 0 {
		return nil
	}
	if len(deltas) > 0 {
		if err := m.store.AddUsage(ctx, deltas); err != nil {
			m.restore(deltas, nil)
			m.report(err)
			return err
		}
	}
	if len(gauges) > 0 {
		if err := m.store.SetGauges(ctx, gauges); err != nil {
			m.restore(nil, gauges)
			m.report(err)
			return err
		}
	}
	m.lastFlushNS.Store(time.Now().UnixNano())
	return nil
}

// Start launches the periodic flusher. It is safe to call once; a second call
// is a no-op.
func (m *Meter) Start(ctx context.Context) {
	if m == nil || m.store == nil || !m.started.CompareAndSwap(false, true) {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		defer close(m.done)
		ticker := time.NewTicker(m.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-m.stop:
				return
			case <-ticker.C:
				fctx, cancel := context.WithTimeout(ctx, 10*time.Second)
				_ = m.Flush(fctx)
				cancel()
			}
		}
	}()
}

// Close stops the periodic flusher and makes one final best-effort flush.
func (m *Meter) Close() error {
	if m == nil || m.store == nil {
		return nil
	}
	m.stopOnce.Do(func() { close(m.stop) })
	if m.started.Load() {
		select {
		case <-m.done:
		case <-time.After(2 * time.Second):
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.Flush(ctx)
}

// Stats returns counters useful for /metrics and tests.
func (m *Meter) Stats() Stats {
	if m == nil {
		return Stats{}
	}
	var keys int
	for i := range m.shards {
		sh := &m.shards[i]
		sh.mu.Lock()
		keys += len(sh.counters) + len(sh.gauges)
		sh.mu.Unlock()
	}
	return Stats{
		Enabled: m.store != nil, PendingKeys: keys,
		Dropped: m.dropped.Load(), FlushErrors: m.flushErrors.Load(),
		LastFlushUnix: m.lastFlushNS.Load() / int64(time.Second),
	}
}

// Stats is a point-in-time meter diagnostic.
type Stats struct {
	Enabled       bool
	PendingKeys   int
	Dropped       uint64
	FlushErrors   uint64
	LastFlushUnix int64
}

// Quota is the atomic reservation service for expensive operations. It uses the
// same usage tables the meter writes to, so the dashboard and the quota check
// share one source of truth.
type Quota struct {
	store storage.UsageStore
	now   func() time.Time
}

// NewQuota builds a quota service. A nil store makes Reserve allow without
// writing, matching a deployment without metering.
func NewQuota(store storage.UsageStore) *Quota {
	return &Quota{store: store, now: time.Now}
}

// WithClock replaces the clock for tests.
func (q *Quota) WithClock(now func() time.Time) *Quota {
	if q != nil && now != nil {
		q.now = now
	}
	return q
}

// Reserve atomically checks the daily, monthly and optional global daily caps
// and increments the counters when every cap passes. A zero or negative cap is
// unlimited. When all caps are unlimited it returns true without a write.
func (q *Quota) Reserve(ctx context.Context, subject Subject, metric string, dailyCap, monthlyCap, globalDailyCap int64) (bool, error) {
	return q.ReserveDelta(ctx, subject, metric, dailyCap, monthlyCap, globalDailyCap, 1)
}

// ReserveDelta is Reserve with an explicit increment. Token budgets reserve an
// estimated request budget before the provider call and reconcile the actual
// count afterwards.
func (q *Quota) ReserveDelta(ctx context.Context, subject Subject, metric string, dailyCap, monthlyCap, globalDailyCap, delta int64) (bool, error) {
	if q == nil || q.store == nil {
		return true, nil
	}
	if dailyCap <= 0 && monthlyCap <= 0 && globalDailyCap <= 0 {
		return true, nil
	}
	if strings.TrimSpace(metric) == "" {
		return false, errors.New("metering: quota metric is required")
	}
	if delta <= 0 {
		delta = 1
	}
	subject = normalizeSubject(subject)
	now := q.now().UTC()
	return q.store.ReserveUsage(ctx, storage.UsageReservation{
		Day: now.Format("2006-01-02"), Month: now.Format("2006-01"),
		SubjectKind: subject.Kind, SubjectHash: subject.Hash, Plan: subject.Plan,
		Metric: metric, DailyCap: dailyCap, MonthlyCap: monthlyCap,
		GlobalDailyCap: globalDailyCap, Delta: delta,
	})
}
