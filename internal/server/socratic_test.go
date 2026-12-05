package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/socratic"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestSocraticTurnGatingFallbackAndAI(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	s, mux, _, aliceToken, aliceID := courseMapperServerOn(t, store, "alicesoc", "Engine!n1")
	bobToken, bobUser, err := s.auth.Signup("Bob Soc", "bobsoc", "Engine!n1")
	if err != nil {
		t.Fatalf("signup bob: %v", err)
	}
	bobID := bobUser.ID

	all, err := reasoning.Catalogue()
	if err != nil || len(all) == 0 {
		t.Fatalf("reasoning.Catalogue: %v", err)
	}
	ex := all[0]

	postTurn := func(token string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/socratic/turn", bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. Free user (Bob) gets 403.
	rec := postTurn(bobToken, map[string]any{
		"surface":     socratic.SurfaceReasoning,
		"exercise_id": ex.ID,
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for free user, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Grant Alice Plus entitlement and verify deterministic fallback when AI chain is nil.
	seedPremium(t, store, aliceID)
	rec = postTurn(aliceToken, map[string]any{
		"surface":     socratic.SurfaceReasoning,
		"exercise_id": ex.ID,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for reasoning fallback, got %d (%s)", rec.Code, rec.Body.String())
	}
	var resp socraticTurnResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.UsedAI {
		t.Fatalf("expected used_ai=false without AI chain")
	}
	if resp.Reply == "" || resp.Turn != 1 || resp.MaxTurns != socratic.MaxTurns {
		t.Fatalf("unexpected fallback response: %+v", resp)
	}
	if resp.SuggestedAction == nil || !strings.HasPrefix(resp.SuggestedAction.Href, "/learn?concept=") {
		t.Fatalf("expected allowlisted /learn suggested_action, got %+v", resp.SuggestedAction)
	}

	// 3. Attach a stub AI chain and confirm AI reply + turn cap enforcement.
	s.aiChain = stubChain(t, func(_ context.Context, req ai.Request) (ai.Response, error) {
		if len(req.Messages) == 0 || !strings.Contains(req.Messages[0].Content, "Socratic") {
			t.Errorf("expected Socratic system prompt, got %q", req.Messages[0].Content)
		}
		return ai.Response{Text: "What happens if that assumption is dropped on a boundary example?"}, nil
	})
	rec = postTurn(aliceToken, map[string]any{
		"surface":     socratic.SurfaceReasoning,
		"exercise_id": ex.ID,
		"message":     "I think continuity alone is enough.",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with AI chain, got %d (%s)", rec.Code, rec.Body.String())
	}
	resp = socraticTurnResponse{}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.UsedAI || !strings.Contains(resp.Reply, "boundary example") {
		t.Fatalf("expected AI reply, got %+v", resp)
	}

	// Exceeding MaxTurns is rejected with 400.
	var fullHistory []socratic.Turn
	for i := 0; i < socratic.MaxTurns; i++ {
		fullHistory = append(fullHistory,
			socratic.Turn{Role: "user", Content: "question"},
			socratic.Turn{Role: "assistant", Content: "nudge"},
		)
	}
	rec = postTurn(aliceToken, map[string]any{
		"surface":     socratic.SurfaceReasoning,
		"exercise_id": ex.ID,
		"message":     "one more",
		"history":     fullHistory,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when exceeding MaxTurns, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Course topic mode enforces map ownership isolation.
	cmStore := s.courseMapperStore()
	now := time.Now().UTC()
	if err := cmStore.CreateCourseDocument(storage.CourseDocument{
		ID: "doc-soc-1", StudentID: aliceID, Filename: "calc.md", ContentType: "text/markdown",
		SizeBytes: 26, SHA256: "abc", Original: []byte("# Calculus I\n- Chain Rule\n"),
		Status: "extracted", CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("CreateCourseDocument: %v", err)
	}
	if err := cmStore.CreateCourseMap(storage.CourseMapRecord{
		ID: "map-soc-1", StudentID: aliceID, DocumentID: "doc-soc-1", Status: "confirmed",
		MetaJSON: `{"title":{"value":"Calculus I"}}`, DailyMinutes: 30, CreatedAt: now, UpdatedAt: now,
	}, []storage.CourseTopicRecord{
		{
			ID: "map-soc-1:t1", MapID: "map-soc-1", Ordinal: 0, Name: "Chain Rule",
			ConceptID: "calc.deriv.chain_rule", ConceptLabel: "Chain Rule", Status: "confirmed",
		},
	}); err != nil {
		t.Fatalf("CreateCourseMap: %v", err)
	}

	rec = postTurn(aliceToken, map[string]any{
		"surface":  socratic.SurfaceCourseTopic,
		"map_id":   "map-soc-1",
		"topic_id": "map-soc-1:t1",
		"message":  "Why do I need derivative rules first?",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for Alice's course topic, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Give Bob Plus too, then verify Bob cannot query Alice's map_id.
	seedPremium(t, store, bobID)
	rec = postTurn(bobToken, map[string]any{
		"surface":  socratic.SurfaceCourseTopic,
		"map_id":   "map-soc-1",
		"topic_id": "map-soc-1:t1",
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when Bob requests Alice's course map, got %d (%s)", rec.Code, rec.Body.String())
	}
}
