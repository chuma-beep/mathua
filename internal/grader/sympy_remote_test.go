package grader

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestRemoteSymPyHTTPGraderAndCircuitBreaker(t *testing.T) {
	var hits atomic.Int32
	var failMode atomic.Bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Authorization") != "Bearer test-sympy-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if failMode.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var req sympyRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sympyResponse{
			ID:      req.ID,
			Correct: req.Expected == "x^2 + 2*x + 1" && req.Answer == "(x+1)^2",
		})
	}))
	defer ts.Close()

	t.Setenv("SYMPY_SERVICE_URL", ts.URL)
	t.Setenv("SYMPY_AUTH_TOKEN", "test-sympy-secret")
	// Reset cached remote client after test so other tests use local mode.
	t.Cleanup(func() {
		remoteSymPyMu.Lock()
		remoteSymPyInst = nil
		remoteSymPyCachedURL = ""
		remoteSymPyMu.Unlock()
	})

	// 1. Successful remote equivalence check.
	res := gradeSymPy("x^2 + 2*x + 1", "(x+1)^2")
	if !res.Correct || res.Unavailable {
		t.Fatalf("expected remote SymPy correct, got %+v", res)
	}
	if stats := SymPyStats(); stats.Mode != "remote" || stats.CircuitOpen {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// 2. Five consecutive failures open the circuit and return Unavailable (ADR-006).
	failMode.Store(true)
	rc := getRemoteSymPyClient()
	for i := 0; i < remoteSymPyFailureThreshold; i++ {
		r := rc.Grade(context.Background(), "x^2 + 1", "x^2 + 2")
		if !r.Unavailable || r.Correct {
			t.Fatalf("attempt %d: expected Unavailable=true, got %+v", i, r)
		}
	}
	beforeOpenHits := hits.Load()
	openRes := rc.Grade(context.Background(), "x^2 + 1", "x^2 + 2")
	if !openRes.Unavailable {
		t.Fatalf("open circuit must return Unavailable=true: %+v", openRes)
	}
	if hits.Load() != beforeOpenHits {
		t.Fatalf("open circuit should short-circuit without calling upstream (hits=%d before=%d)", hits.Load(), beforeOpenHits)
	}
	if stats := SymPyStats(); !stats.CircuitOpen {
		t.Fatalf("expected CircuitOpen=true in stats")
	}
}
