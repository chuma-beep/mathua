package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/cache"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestLeaderboardCachingWarmAndEntitlementInvalidation(t *testing.T) {
	mem := cache.NewMemoryStore(256)
	rawStore, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() { rawStore.Close() })
	srv, mux, _, _, sid := courseMapperServerOn(t, rawStore, "cache_alice", "StrongPass!9", WithCache(mem))

	// 1. Entitlement cache caches Free, and instant invalidation reflects Plus immediately.
	ent1 := srv.entitlementForStudent(sid)
	if ent1.Premium {
		t.Fatalf("expected Free initially")
	}
	seedPremium(t, srv.repo, sid)
	// Without invalidation it is served from 30s cache; invalidation clears it immediately.
	srv.invalidateEntitlementCache(sid)
	ent2 := srv.entitlementForStudent(sid)
	if !ent2.Premium {
		t.Fatalf("expected Plus immediately after invalidateEntitlementCache")
	}

	// 2. Worker warmer pre-populates leaderboard cache and GET /api/leaderboard hits it.
	srv.WarmLeaderboardCache(context.Background())
	beforeHits := mem.Stats().Hits

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/leaderboard?view=weekly&page=1&page_size=25", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/leaderboard = %d: %s", rec.Code, rec.Body.String())
	}
	if mem.Stats().Hits <= beforeHits {
		t.Fatalf("expected leaderboard cache hit after WarmLeaderboardCache (hits=%d before=%d)", mem.Stats().Hits, beforeHits)
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "public") {
		t.Fatalf("expected public Cache-Control on cached leaderboard, got %q", rec.Header().Get("Cache-Control"))
	}
}

func TestLoadShedMiddlewareProtectsHealthAndShedsExcess(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" {
			w.WriteHeader(http.StatusOK)
			return
		}
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		w.WriteHeader(http.StatusOK)
	})
	h := LoadShedMiddleware(1, inner)

	var wg sync.WaitGroup
	wg.Add(1)
	rec1 := httptest.NewRecorder()
	go func() {
		defer wg.Done()
		h.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/api/slow", nil))
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatalf("slow request did not start")
	}

	// Second concurrent API request exceeds cap=1 and must shed fast with 503 + Retry-After.
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/slow", nil))
	if rec2.Code != http.StatusServiceUnavailable || rec2.Header().Get("Retry-After") != "2" {
		t.Fatalf("shed request = %d retry-after=%q, want 503 and 2", rec2.Code, rec2.Header().Get("Retry-After"))
	}

	// /api/health stays exempt even while saturated.
	recHealth := httptest.NewRecorder()
	h.ServeHTTP(recHealth, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if recHealth.Code != http.StatusOK {
		t.Fatalf("health probe should never be shed, got %d", recHealth.Code)
	}

	close(release)
	wg.Wait()
	if rec1.Code != http.StatusOK {
		t.Fatalf("first request = %d, want 200", rec1.Code)
	}
}
