package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/storage"
)

// agentTestServer builds a server with the document stack, the audit trail and,
// when providers are given, an AI chain. The model in these tests returns prose
// rather than a tool call, so the runner takes its deterministic no-evidence
// path: the route plumbing is what is under test here, not the tool loop, which
// has its own package tests.
func agentTestServer(t *testing.T, providers ...ai.Provider) (*http.ServeMux, *storage.SQLiteStore) {
	t.Helper()
	return agentTestServerWith(t, nil, providers...)
}

func agentTestServerWith(t *testing.T, extra Option, providers ...ai.Provider) (*http.ServeMux, *storage.SQLiteStore) {
	t.Helper()
	dag, err := concepts.Build([]concepts.Concept{{
		ID: "a", Label: "A", Domain: "d", GradingType: "numeric",
		Prerequisites:    []string{},
		MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
	}})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})

	blobStore, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{MaxSize: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	documentService, err := documents.NewService(blobStore, store.Documents(), documents.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	extractionService, err := extractions.NewService(documentService, store.Extractions())
	if err != nil {
		t.Fatal(err)
	}
	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	opts := []Option{
		WithDocuments(documentService),
		WithExtractions(extractionService),
		WithAudit(recorder),
	}
	if len(providers) > 0 {
		aiReg, err := ai.NewRegistry(providers, ai.Options{AllowDev: true})
		if err != nil {
			t.Fatal(err)
		}
		opts = append(opts, WithAI(ai.NewChain(aiReg), ai.NewQuota(ai.NewMemUsageStore(), 20, 0), AILimits{}))
	}
	if extra != nil {
		opts = append(opts, extra)
	}
	s := New(engine.New(store, dag, reg, nil, nil), store, auth.New(store), opts...)
	mux := http.NewServeMux()
	s.Register(mux)
	return mux, store
}

func agentAsk(t *testing.T, mux *http.ServeMux, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/agent/ask", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func agentGuest(t *testing.T, mux *http.ServeMux, store *storage.SQLiteStore) (string, string) {
	t.Helper()
	rec := postGuest(t, mux, `{}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("guest: %d %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Token     string `json:"token"`
		StudentID string `json:"student_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	grantPlus(t, store, res.StudentID)
	return res.Token, res.StudentID
}

func TestAgentAskIsDarkWithoutAChain(t *testing.T) {
	mux, store := agentTestServer(t)
	token, _ := agentGuest(t, mux, store)
	rec := agentAsk(t, mux, token, `{"question":"What is on week one?"}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestAgentAskRequiresAuthAndAQuestion(t *testing.T) {
	stub := &ai.Stub{IDValue: "groq", Pol: prodPolicy(), Reply: "Nothing in your documents answers that."}
	mux, store := agentTestServer(t, stub)
	token, _ := agentGuest(t, mux, store)

	if rec := agentAsk(t, mux, "", `{"question":"anything"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated = %d, want 401", rec.Code)
	}
	if rec := agentAsk(t, mux, token, `{"question":"   "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank question = %d, want 400", rec.Code)
	}
	long := strings.Repeat("x", 2001)
	if rec := agentAsk(t, mux, token, `{"question":"`+long+`"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("long question = %d, want 400", rec.Code)
	}
	if rec := agentAsk(t, mux, token, `{"question":"hi","student_id":"someone"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field = %d, want 400", rec.Code)
	}
}

func TestAgentAskAnswersWithoutEvidenceAndAuditsIt(t *testing.T) {
	// The stub answers prose to the tool-choice request, so no tool runs and the
	// runner returns its fixed "could not find" sentence without a second call.
	stub := &ai.Stub{IDValue: "groq", Pol: prodPolicy(), Reply: "Not a tool call."}
	mux, store := agentTestServer(t, stub)
	token, studentID := agentGuest(t, mux, store)

	rec := agentAsk(t, mux, token, `{"question":"What does week two cover?"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var out agentAnswerResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Answer, "I could not find that in your documents") {
		t.Fatalf("answer = %q", out.Answer)
	}
	if out.ToolCalls != 0 || len(out.Citations) != 0 {
		t.Fatalf("answer claimed evidence: %+v", out)
	}
	if out.Citations == nil {
		t.Fatal("citations must marshal as an empty list, not null")
	}
	if strings.Contains(rec.Body.String(), "week two") {
		t.Fatal("the response echoed the question")
	}

	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), studentID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Action != "agent.ask" || events[0].Outcome != "ok" {
		t.Fatalf("audit events = %+v", events)
	}
	raw, _ := json.Marshal(events[0])
	if strings.Contains(string(raw), "week two") {
		t.Fatalf("audit stored the question: %s", raw)
	}
}

func TestAgentAskRefusesWhilePaused(t *testing.T) {
	stub := &ai.Stub{IDValue: "groq", Pol: prodPolicy(), Reply: "Nothing."}
	pauseFile := filepath.Join(t.TempDir(), "pause")
	if err := os.WriteFile(pauseFile, []byte("paused\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mux, store := agentTestServerWith(t, WithIntegrationKillSwitch(integrations.NewKillSwitch(pauseFile)), stub)
	token, _ := agentGuest(t, mux, store)

	rec := agentAsk(t, mux, token, `{"question":"anything"}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("paused = %d, want 503", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "Nothing.") {
		t.Fatal("the paused route reached the model")
	}
}
