package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/quiz"
)

func TestPreencodedGraphAndReasoningETagAndGzip(t *testing.T) {
	_, mux, _, _, _ := courseMapperServer(t)

	// 1. /api/graph returns ETag, Cache-Control and valid gzip body.
	req := httptest.NewRequest(http.MethodGet, "/api/graph", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/graph = %d", rec.Code)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("missing ETag on /api/graph")
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "public") {
		t.Fatalf("unexpected Cache-Control: %q", rec.Header().Get("Cache-Control"))
	}
	if rec.Header().Get("Content-Encoding") == "gzip" {
		gr, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
		if err != nil {
			t.Fatalf("gzip reader: %v", err)
		}
		raw, err := io.ReadAll(gr)
		_ = gr.Close()
		if err != nil || !strings.Contains(string(raw), `"nodes"`) {
			t.Fatalf("invalid gunzipped /api/graph payload: %v", err)
		}
	}

	// 2. Conditional GET with matching ETag returns 304 Not Modified.
	req304 := httptest.NewRequest(http.MethodGet, "/api/graph", nil)
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	mux.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified || rec304.Body.Len() != 0 {
		t.Fatalf("conditional GET /api/graph = %d len=%d, want 304 empty", rec304.Code, rec304.Body.Len())
	}

	// 3. /api/reasoning/index also emits ETag and responds 304.
	idxRec := httptest.NewRecorder()
	mux.ServeHTTP(idxRec, httptest.NewRequest(http.MethodGet, "/api/reasoning/index", nil))
	if idxRec.Code != http.StatusOK || idxRec.Header().Get("ETag") == "" {
		t.Fatalf("GET /api/reasoning/index = %d etag=%q", idxRec.Code, idxRec.Header().Get("ETag"))
	}
	idx304Req := httptest.NewRequest(http.MethodGet, "/api/reasoning/index", nil)
	idx304Req.Header.Set("If-None-Match", idxRec.Header().Get("ETag"))
	idx304Rec := httptest.NewRecorder()
	mux.ServeHTTP(idx304Rec, idx304Req)
	if idx304Rec.Code != http.StatusNotModified {
		t.Fatalf("conditional GET /api/reasoning/index = %d, want 304", idx304Rec.Code)
	}
}

func TestShardedRateLimiterBoundsMemoryAndCountsRejections(t *testing.T) {
	rl := newRateLimiter(1, 1, time.Hour, "")
	rl.maxPerShard = 2
	for i := 0; i < 400; i++ {
		rl.Allow("ip:" + string(rune('a'+i%26)) + string(rune('0'+i%10)) + "-" + time.Duration(i).String())
	}
	if rl.Len() > rateLimiterShards*2 {
		t.Fatalf("bounded limiter exceeded cap: len=%d max=%d", rl.Len(), rateLimiterShards*2)
	}
	if !rl.Allow("hot-key") {
		t.Fatalf("first call for hot-key should pass")
	}
	if rl.Allow("hot-key") {
		t.Fatalf("second immediate call for hot-key should be rejected")
	}
	if rl.Rejected() < 1 {
		t.Fatalf("expected Rejected() >= 1, got %d", rl.Rejected())
	}
}

func TestStatelessQuizSessionResumesAcrossReplicas(t *testing.T) {
	srv1, _, store, _, sid := courseMapperServer(t)

	// Build a second independent stateless server instance sharing the same store.
	eng2 := engine.New(store, srv1.eng.GetDAG(), srv1.eng.GetGeneratorRegistry(), srv1.eng.GetLessonLoader(), nil)
	srv2 := New(eng2, store, auth.New(store))

	qEng := quiz.NewEngine(srv1.eng.GetDAG(), srv1.eng.GetGeneratorRegistry())
	sess := qEng.Start(srv1.eng.GetDAG().Order()[:2])
	sess.ID = newUUID()
	sess.StudentID = sid
	prob, cid, err := qEng.NextQuestion(sess)
	if err != nil || prob == nil || cid == "" {
		t.Fatalf("NextQuestion: %v", err)
	}
	srv1.persistQuizSession(sess)

	// Replica 2 has an empty in-memory map but must still detect and restore the live quiz.
	if !srv2.quizActive(sid) {
		t.Fatalf("replica 2 did not see active persisted quiz session")
	}
	restored := srv2.loadQuizSession(sess.ID)
	if restored == nil || restored.ID != sess.ID || restored.LastConceptID != cid {
		t.Fatalf("replica 2 restored wrong session: %+v", restored)
	}

	// Ending the quiz on replica 2 removes the durable copy too.
	srv2.endQuizSession(sess.ID, sid)
	if srv2.loadQuizSession(sess.ID) != nil {
		t.Fatalf("ended quiz session still loadable")
	}
}

func TestUserConcurrencyGuardBoundsInFlight(t *testing.T) {
	g := newUserConcurrencyGuard(2)
	if !g.acquire("student-1") || !g.acquire("student-1") {
		t.Fatalf("first two acquisitions should succeed")
	}
	if g.acquire("student-1") {
		t.Fatalf("third concurrent acquisition should be refused")
	}
	g.release("student-1")
	if !g.acquire("student-1") {
		t.Fatalf("acquisition after release should succeed")
	}
}

func TestPrometheusMetricsAuthAndFormat(t *testing.T) {
	t.Setenv("MATHUA_METRICS_TOKEN", "prom-secret-token")
	_, mux, _, _, _ := courseMapperServer(t)

	// Unauthenticated /metrics fails closed.
	unauthRec := httptest.NewRecorder()
	mux.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth GET /metrics = %d, want 401", unauthRec.Code)
	}

	// Hit a route first so HTTP counters & histograms populate.
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/health", nil))

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	req.Header.Set("Authorization", "Bearer prom-secret-token")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authed GET /metrics = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"mathua_http_requests_total",
		"mathua_http_request_duration_seconds_bucket",
		"mathua_db_pool_open_connections",
		"mathua_sympy_graded_total",
		"mathua_ratelimit_keys",
		"mathua_go_goroutines",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/metrics missing %q", want)
		}
	}
	var unused any
	_ = json.Unmarshal([]byte("{}"), &unused)
}
