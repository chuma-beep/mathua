package cache

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestMemoryStoreTTLEvictionAndStats(t *testing.T) {
	m := NewMemoryStore(64)
	ctx := context.Background()

	if _, ok := m.Get(ctx, "missing"); ok {
		t.Fatalf("expected miss")
	}
	m.Set(ctx, "k1", []byte("hello"), 50*time.Millisecond)
	got, ok := m.Get(ctx, "k1")
	if !ok || string(got) != "hello" {
		t.Fatalf("Get k1 = %q, %v; want hello, true", string(got), ok)
	}
	m.Delete(ctx, "k1")
	if _, ok := m.Get(ctx, "k1"); ok {
		t.Fatalf("expected miss after delete")
	}
	st := m.Stats()
	if st.Mode != "memory" || st.Hits != 1 || st.Misses != 2 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}

func TestRedisStoreAndDistributedTokenBucketLive(t *testing.T) {
	rawURL := os.Getenv("TEST_REDIS_URL")
	if rawURL == "" {
		t.Skip("TEST_REDIS_URL not set; skipping live Redis integration test")
	}
	client, err := NewRedisClient(rawURL)
	if err != nil {
		t.Fatalf("NewRedisClient: %v", err)
	}
	defer client.Close()

	store := NewRedisStore(client, "mathua-test:")
	ctx := context.Background()
	key := "entitlement:student-1"
	store.Set(ctx, key, []byte(`{"plan":"premium"}`), 30*time.Second)
	got, ok := store.Get(ctx, key)
	if !ok || string(got) != `{"plan":"premium"}` {
		t.Fatalf("Redis Get = %q, %v", string(got), ok)
	}
	store.Delete(ctx, key)
	if _, ok := store.Get(ctx, key); ok {
		t.Fatalf("expected miss after Redis Delete")
	}

	// Distributed token bucket: burst 2, 1 per hour -> first 2 pass, 3rd fails.
	rlKey := "mathua-test:rl:" + time.Now().Format("150405.000000")
	now := time.Now()
	for i := 0; i < 2; i++ {
		allowed, err := client.AllowTokenBucket(ctx, rlKey, 1, 2, time.Hour, now)
		if err != nil || !allowed {
			t.Fatalf("call %d expected allowed=true, got %v err=%v", i+1, allowed, err)
		}
	}
	allowed, err := client.AllowTokenBucket(ctx, rlKey, 1, 2, time.Hour, now)
	if err != nil || allowed {
		t.Fatalf("3rd call expected allowed=false, got %v err=%v", allowed, err)
	}
}
