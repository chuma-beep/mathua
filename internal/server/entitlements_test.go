package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/storage"
)

type failingEntitlementRepo struct {
	storage.Repository
}

func (failingEntitlementRepo) GetEntitlement(string) (*storage.EntitlementRecord, error) {
	return nil, errors.New("database unavailable")
}

func (failingEntitlementRepo) SetEntitlement(record storage.EntitlementRecord) (storage.EntitlementRecord, error) {
	return record, nil
}

func entitlementServer(t *testing.T, repo storage.Repository) (*Server, *http.ServeMux) {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "a", Label: "A", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatalf("build DAG: %v", err)
	}
	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})
	s := New(engine.New(repo, d, reg, nil, nil), repo, auth.New(repo))
	mux := http.NewServeMux()
	s.Register(mux)
	return s, mux
}

func getEntitlements(t *testing.T, mux *http.ServeMux, token string) entitlements.Entitlement {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/entitlements", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/entitlements = %d: %s", rec.Code, rec.Body.String())
	}
	var out entitlements.Entitlement
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode entitlements: %v (%s)", err, rec.Body.String())
	}
	return out
}

func seedPremium(t *testing.T, repo storage.Repository, studentID string) {
	t.Helper()
	store, ok := repo.(storage.EntitlementStore)
	if !ok {
		t.Fatalf("%T does not implement EntitlementStore", repo)
	}
	if _, err := store.SetEntitlement(storage.EntitlementRecord{
		StudentID:  studentID,
		Plan:       "premium",
		Status:     "active",
		Source:     "test",
		ValidUntil: time.Now().UTC().Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed premium: %v", err)
	}
}

func listProductEvents(t *testing.T, repo storage.Repository, studentID string) []storage.ProductEvent {
	t.Helper()
	store, ok := repo.(storage.ProductEventStore)
	if !ok {
		t.Fatalf("%T does not implement ProductEventStore", repo)
	}
	events, err := store.ListProductEvents(studentID, 100)
	if err != nil {
		t.Fatalf("list product events: %v", err)
	}
	return events
}

func countProductEvents(events []storage.ProductEvent, name string) int {
	n := 0
	for _, event := range events {
		if event.Name == name {
			n++
		}
	}
	return n
}

func TestEntitlementsEndpointResolvesAnonymousAndFree(t *testing.T) {
	_, mux, _ := guestServer(t)

	anonymous := getEntitlements(t, mux, "")
	if anonymous.Plan != entitlements.PlanFree || anonymous.Premium {
		t.Fatalf("anonymous plan = %q premium=%v, want free", anonymous.Plan, anonymous.Premium)
	}
	if !anonymous.Allows(entitlements.CapabilityDiagnostic) {
		t.Fatal("anonymous lost the diagnostic capability")
	}
	if anonymous.Allows(entitlements.CapabilityAdvancedAnalytics) {
		t.Fatal("anonymous gained a premium capability")
	}

	token, _ := quizGuest(t, mux)
	guest := getEntitlements(t, mux, token)
	if guest.Plan != entitlements.PlanFree || guest.Premium {
		t.Fatalf("guest plan = %q premium=%v, want free", guest.Plan, guest.Premium)
	}
}

func TestEntitlementsEndpointInvalidPlanIsFree(t *testing.T) {
	_, mux, store := guestServer(t)
	token, sid := quizGuest(t, mux)

	entitlementStore := store.(storage.EntitlementStore)
	if _, err := entitlementStore.SetEntitlement(storage.EntitlementRecord{
		StudentID:  sid,
		Plan:       "platinum",
		Status:     "active",
		Source:     "test",
		ValidUntil: time.Now().UTC().Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed invalid plan: %v", err)
	}
	if got := getEntitlements(t, mux, token); got.Plan != entitlements.PlanFree || got.Premium {
		t.Fatalf("invalid plan = %q premium=%v, want free", got.Plan, got.Premium)
	}

	seedPremium(t, store, sid)
	premium := getEntitlements(t, mux, token)
	if premium.Plan != entitlements.PlanPremium || !premium.Premium {
		t.Fatalf("valid plan = %q premium=%v, want premium", premium.Plan, premium.Premium)
	}
	if !premium.Allows(entitlements.CapabilityAdvancedAnalytics) {
		t.Fatal("premium plan does not carry the premium capability seam")
	}
	if !premium.Allows(entitlements.CapabilityCoreLearning) {
		t.Fatal("premium plan lost the learning loop")
	}
}

func TestEntitlementUnavailableStoreResolvesFree(t *testing.T) {
	base, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { base.Close() })
	repo := failingEntitlementRepo{Repository: base}
	_, mux := entitlementServer(t, repo)

	token, _ := quizGuest(t, mux)
	got := getEntitlements(t, mux, token)
	if got.Plan != entitlements.PlanFree || got.Premium {
		t.Fatalf("unreadable plan = %q premium=%v, want free", got.Plan, got.Premium)
	}
}

func TestRequireCapabilityDeniesFreeServerSide(t *testing.T) {
	s, mux, store := guestServer(t)
	token, sid := quizGuest(t, mux)

	mux.HandleFunc("/api/test/premium-only", s.optionalAuthMiddleware(s.requireCapability(
		entitlements.CapabilityAdvancedAnalytics,
		func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, map[string]string{"ok": "yes"}) },
	)))
	mux.HandleFunc("/api/test/core", s.optionalAuthMiddleware(s.requireCapability(
		entitlements.CapabilityCoreLearning,
		func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, map[string]string{"ok": "yes"}) },
	)))

	// Free is refused before the handler runs.
	rec := authedGet(t, mux, "/api/test/premium-only", token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("free premium route = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("capability not available")) {
		t.Fatalf("denial body = %s, want a capability error", rec.Body.String())
	}

	// The same route opens for an active premium plan.
	seedPremium(t, store, sid)
	if rec := authedGet(t, mux, "/api/test/premium-only", token); rec.Code != http.StatusOK {
		t.Fatalf("premium route = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	// Free capabilities stay open, including for an anonymous caller.
	if rec := authedGet(t, mux, "/api/test/core", token); rec.Code != http.StatusOK {
		t.Fatalf("free route = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	anon := httptest.NewRecorder()
	mux.ServeHTTP(anon, httptest.NewRequest(http.MethodGet, "/api/test/core", nil))
	if anon.Code != http.StatusOK {
		t.Fatalf("anonymous free route = %d, want 200: %s", anon.Code, anon.Body.String())
	}
}

func TestProductEventEmissionIsIdempotent(t *testing.T) {
	s, mux, store := guestServer(t)
	_, sid := quizGuest(t, mux)

	s.emitDiagnosticCompleted(sid, "diag-1")
	s.emitDiagnosticCompleted(sid, "diag-1")
	s.emitFirstMastery(sid, "a", "study")
	s.emitFirstMastery(sid, "a", "study")
	s.emitReturnReview(sid, "review-1")
	s.emitReturnReview(sid, "review-1")
	s.emitLearningProgression(sid, "sub-1", "a", 4)
	s.emitLearningProgression(sid, "sub-1", "a", 4)
	s.emitQuizProgression(sid, "quiz-1", "a", 3)
	s.emitQuizProgression(sid, "quiz-1", "a", 3)

	events := listProductEvents(t, store, sid)
	want := map[string]int{
		productEventDiagnosticCompleted: 1,
		productEventFirstMastery:        1,
		productEventReturnReview:        1,
		// Two distinct sources, each recorded twice with the same key.
		productEventLearningProgression: 2,
	}
	for name, wantCount := range want {
		if got := countProductEvents(events, name); got != wantCount {
			t.Errorf("%s events = %d, want %d", name, got, wantCount)
		}
	}
	seen := map[string]bool{}
	for _, event := range events {
		if event.StudentID != sid {
			t.Errorf("event %s belongs to %q, want %q", event.Name, event.StudentID, sid)
		}
		if seen[event.DedupKey] {
			t.Errorf("duplicate dedup key %q survived the upsert", event.DedupKey)
		}
		seen[event.DedupKey] = true
	}
}

func TestStudyAnswerEmitsProgressionAndFirstMastery(t *testing.T) {
	_, mux, store := guestServer(t)
	token, sid := quizGuest(t, mux)

	mastered := false
	for i := 0; i < 14 && !mastered; i++ {
		rec := authedGet(t, mux, "/api/lessons/a/practice?count=1", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("practice %d: %d %s", i, rec.Code, rec.Body.String())
		}
		var served struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &served); err != nil {
			t.Fatalf("decode practice %d: %v", i, err)
		}
		if len(served.Questions) == 0 {
			t.Fatalf("practice %d served no question", i)
		}
		body, _ := json.Marshal(map[string]interface{}{
			"concept_id":    "a",
			"answer":        "4",
			"elapsed":       5.0,
			"question":      served.Questions[0].Question,
			"submission_id": fmt.Sprintf("event-sub-%d", i),
		})
		answerRec := httptest.NewRecorder()
		answerReq := httptest.NewRequest(http.MethodPost, "/api/study/answer", bytes.NewReader(body))
		answerReq.Header.Set("Authorization", "Bearer "+token)
		answerReq.Header.Set("Content-Type", "application/json")
		mux.ServeHTTP(answerRec, answerReq)
		if answerRec.Code != http.StatusOK {
			t.Fatalf("study answer %d: %d %s", i, answerRec.Code, answerRec.Body.String())
		}
		var answer struct {
			NewStatus string `json:"new_status"`
		}
		_ = json.Unmarshal(answerRec.Body.Bytes(), &answer)
		mastered = answer.NewStatus == "MASTERED"
	}

	events := listProductEvents(t, store, sid)
	if got := countProductEvents(events, productEventLearningProgression); got == 0 {
		t.Fatal("a study answer emitted no learning_progression event")
	}
	if got := countProductEvents(events, productEventFirstMastery); got != 1 {
		t.Fatalf("first_mastery events = %d, want 1", got)
	}
}

func TestReviewSessionDoesNotEmitBeforeCompletion(t *testing.T) {
	_, mux, store := guestServer(t)
	token, sid := quizGuest(t, mux)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/reviews/session", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("review session = %d: %s", rec.Code, rec.Body.String())
	}

	events := listProductEvents(t, store, sid)
	if got := countProductEvents(events, productEventReturnReview); got != 0 {
		t.Fatalf("starting a review emitted %d return_review events, want 0", got)
	}
}

func TestDiagnosticCompletionEmitsProductEvent(t *testing.T) {
	mux, store := journeyAuthedServer(t)
	token, sid := guestTokenAndID(t, mux)

	code, start := journeyPost(t, mux, token, "/api/goal/diagnostic", `{"concept_ids":["a","b"]}`)
	if code != http.StatusOK {
		t.Fatalf("diagnostic start: %d %v", code, start)
	}
	sessionID, _ := start["session_id"].(string)
	conceptID, _ := start["concept_id"].(string)
	done := false
	for i := 0; i < 60 && !done; i++ {
		code, answer := journeyPost(t, mux, token, "/api/goal/diagnostic/answer",
			fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"answer":"4","elapsed":1.0}`, sessionID, conceptID))
		if code != http.StatusOK {
			t.Fatalf("diagnostic answer %d: %d %v", i, code, answer)
		}
		done, _ = answer["done"].(bool)
		conceptID, _ = answer["concept_id"].(string)
	}
	if !done {
		t.Fatal("diagnostic did not finish")
	}
	code, plan := journeyPost(t, mux, token, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, sessionID))
	if code != http.StatusOK {
		t.Fatalf("diagnostic plan: %d %v", code, plan)
	}

	events := listProductEvents(t, store, sid)
	if got := countProductEvents(events, productEventDiagnosticCompleted); got != 1 {
		t.Fatalf("diagnostic_completed events = %d, want 1", got)
	}
}

func TestFirstMasteryRequiresATransition(t *testing.T) {
	_, mux, store := guestServer(t)
	token, sid := quizGuest(t, mux)

	now := time.Now().UTC()
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID: sid, ConceptID: "a", Status: "MASTERED", Streak: 3, MasteredAt: &now,
	}); err != nil {
		t.Fatal(err)
	}

	rec := authedGet(t, mux, "/api/lessons/a/practice?count=1", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("practice: %d %s", rec.Code, rec.Body.String())
	}
	var served struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &served); err != nil || len(served.Questions) == 0 {
		t.Fatalf("decode practice: %v %q", err, rec.Body.String())
	}
	body, _ := json.Marshal(map[string]interface{}{
		"concept_id": "a", "answer": "999", "elapsed": 5.0,
		"question": served.Questions[0].Question, "submission_id": "already-mastered",
	})
	answerRec := httptest.NewRecorder()
	answerReq := httptest.NewRequest(http.MethodPost, "/api/study/answer", bytes.NewReader(body))
	answerReq.Header.Set("Authorization", "Bearer "+token)
	answerReq.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(answerRec, answerReq)
	if answerRec.Code != http.StatusOK {
		t.Fatalf("study answer: %d %s", answerRec.Code, answerRec.Body.String())
	}

	events := listProductEvents(t, store, sid)
	if got := countProductEvents(events, productEventFirstMastery); got != 0 {
		t.Fatalf("already-mastered concept emitted %d first_mastery events", got)
	}
}

func TestResetKeepsLifetimeFirstMastery(t *testing.T) {
	srv, mux, store := guestServer(t)
	token, sid := quizGuest(t, mux)
	srv.emitFirstMastery(sid, "a", "study")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/account/reset", bytes.NewReader([]byte(`{"phrase":"reset my progress"}`)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reset: %d %s", rec.Code, rec.Body.String())
	}
	events := listProductEvents(t, store, sid)
	if got := countProductEvents(events, productEventFirstMastery); got != 1 {
		t.Fatalf("reset left %d first_mastery events, want the lifetime event preserved", got)
	}
}
