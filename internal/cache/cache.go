package cache

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Stats snapshots cache performance for Prometheus /metrics.
type Stats struct {
	Mode   string
	Hits   uint64
	Misses uint64
	Errors uint64
}

// Store is Mathua's shared ephemeral cache interface (Redis in multi-replica
// deployments, bounded in-memory TTL store in single-node or dev deployments).
type Store interface {
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration)
	Delete(ctx context.Context, key string)
	Redis() *RedisClient
	Stats() Stats
	Close() error
}

// RedisPrefix returns the key prefix shared by cache entries and distributed
// rate limiters. MATHUA_REDIS_PREFIX lets a staging deployment share one Redis
// instance without sharing buckets or cache keys with production.
func RedisPrefix() string {
	prefix := strings.TrimSpace(os.Getenv("MATHUA_REDIS_PREFIX"))
	if prefix == "" {
		prefix = "mathua:"
	}
	if !strings.HasSuffix(prefix, ":") {
		prefix += ":"
	}
	return prefix
}

type memEntry struct {
	value     []byte
	expiresAt time.Time
}

// MemoryStore is a bounded in-process TTL cache used when REDIS_URL is unset
// and as a safe local fallback.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]memEntry
	maxKeys int
	hits    atomic.Uint64
	misses  atomic.Uint64
}

func NewMemoryStore(maxKeys int) *MemoryStore {
	if maxKeys < 64 {
		maxKeys = 4096
	}
	return &MemoryStore{
		entries: make(map[string]memEntry),
		maxKeys: maxKeys,
	}
}

func (m *MemoryStore) Get(_ context.Context, key string) ([]byte, bool) {
	now := time.Now()
	m.mu.Lock()
	e, ok := m.entries[key]
	if !ok {
		m.mu.Unlock()
		m.misses.Add(1)
		return nil, false
	}
	if now.After(e.expiresAt) {
		delete(m.entries, key)
		m.mu.Unlock()
		m.misses.Add(1)
		return nil, false
	}
	out := append([]byte(nil), e.value...)
	m.mu.Unlock()
	m.hits.Add(1)
	return out, true
}

func (m *MemoryStore) Set(_ context.Context, key string, value []byte, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	now := time.Now()
	m.mu.Lock()
	if len(m.entries) >= m.maxKeys {
		var oldestKey string
		var oldestExp time.Time
		for k, v := range m.entries {
			if now.After(v.expiresAt) {
				delete(m.entries, k)
				continue
			}
			if oldestKey == "" || v.expiresAt.Before(oldestExp) {
				oldestKey = k
				oldestExp = v.expiresAt
			}
		}
		if len(m.entries) >= m.maxKeys && oldestKey != "" {
			delete(m.entries, oldestKey)
		}
	}
	m.entries[key] = memEntry{
		value:     append([]byte(nil), value...),
		expiresAt: now.Add(ttl),
	}
	m.mu.Unlock()
}

func (m *MemoryStore) Delete(_ context.Context, key string) {
	m.mu.Lock()
	delete(m.entries, key)
	m.mu.Unlock()
}

func (m *MemoryStore) Redis() *RedisClient { return nil }
func (m *MemoryStore) Close() error        { return nil }
func (m *MemoryStore) Stats() Stats {
	return Stats{
		Mode:   "memory",
		Hits:   m.hits.Load(),
		Misses: m.misses.Load(),
	}
}

// RedisStore wraps a pooled RedisClient with non-fatal error counting so a
// transient Redis outage degrades gracefully to database reads instead of 500s.
type RedisStore struct {
	client *RedisClient
	prefix string
	hits   atomic.Uint64
	misses atomic.Uint64
	errs   atomic.Uint64
}

func NewRedisStore(client *RedisClient, prefix string) *RedisStore {
	if prefix == "" {
		prefix = "mathua:"
	}
	return &RedisStore{client: client, prefix: prefix}
}

func (r *RedisStore) Get(ctx context.Context, key string) ([]byte, bool) {
	val, err := r.client.Get(ctx, r.prefix+key)
	if err != nil {
		if errors.Is(err, ErrMiss) {
			r.misses.Add(1)
		} else {
			r.errs.Add(1)
		}
		return nil, false
	}
	r.hits.Add(1)
	return val, true
}

func (r *RedisStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) {
	if err := r.client.Set(ctx, r.prefix+key, value, ttl); err != nil {
		r.errs.Add(1)
	}
}

func (r *RedisStore) Delete(ctx context.Context, key string) {
	if err := r.client.Delete(ctx, r.prefix+key); err != nil {
		r.errs.Add(1)
	}
}

func (r *RedisStore) Redis() *RedisClient { return r.client }
func (r *RedisStore) Close() error        { return r.client.Close() }
func (r *RedisStore) Stats() Stats {
	return Stats{
		Mode:   "redis",
		Hits:   r.hits.Load(),
		Misses: r.misses.Load(),
		Errors: r.errs.Load(),
	}
}
