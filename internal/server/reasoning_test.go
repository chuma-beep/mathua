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

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/storage"
)

func reasoningServer(t *testing.T) (*Server, string) {
	t.Helper()
	s := testServer(t)
	student, err := s.repo.CreateUser("Reasoner", "reasoner_lab", "Engine!n1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.repo.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
		StudentID:  student.ID,
		Plan:       "premium",
		Status:     "active",
		Source:     "test",
		ValidUntil: time.Now().Add(24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	return s, student.ID
}

func reasoningRequest(s *Server, studentID, method, path string, body any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req = req.WithContext(context.WithValue(req.Context(), authStudentKey{}, studentID))
	rec := httptest.NewRecorder()
	if strings.HasPrefix(path, "/api/reasoning/exercises") {
		s.handleReasoningExercises(rec, req)
	} else {
		s.handleReasoningAttempts(rec, req)
	}
	return rec
}

func reasoningAuthMux(t *testing.T) (*Server, *http.ServeMux, string, string) {
	t.Helper()
	s := testServer(t)
	s.auth = auth.New(s.repo)
	s.writeLimiter = newRateLimiter(100000, 100000, 1, "")
	mux := http.NewServeMux()
	s.Register(mux)
	tokenA, a, err := s.auth.Signup("Ada", "ada_reasoning", "Engine!n1")
	if err != nil {
		t.Fatal(err)
	}
	tokenB, b, err := s.auth.Signup("Grace", "grace_reasoning", "Engine!n1")
	if err != nil {
		t.Fatal(err)
	}
	// Reasoning Lab is a Plus capability. The mux tests exercise attempt
	// semantics, not entitlement denial, so both accounts need an active plan.
	for _, id := range []string{a.ID, b.ID} {
		if _, err := s.repo.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
			StudentID:  id,
			Plan:       "premium",
			Status:     "active",
			Source:     "test",
			ValidUntil: time.Now().Add(24 * time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}
	return s, mux, tokenA + "|" + a.ID, tokenB + "|" + b.ID
}

func splitToken(t *testing.T, pair string) (string, string) {
	t.Helper()
	parts := strings.SplitN(pair, "|", 2)
	if len(parts) != 2 {
		t.Fatalf("malformed token pair %q", pair)
	}
	return parts[0], parts[1]
}

func muxJSON(t *testing.T, mux *http.ServeMux, method, path, token string, body any) (int, map[string]any, string) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var res map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return rec.Code, res, rec.Body.String()
}

func TestReasoningExercisesArePublicButKeyless(t *testing.T) {
	s, studentID := reasoningServer(t)
	rec := reasoningRequest(s, studentID, "GET", "/api/reasoning/exercises", nil)
	if rec.Code != 200 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Exercises []map[string]any `json:"exercises"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Exercises) != 150 {
		t.Fatalf("got %d exercises, want 150", len(res.Exercises))
	}
	body := rec.Body.String()
	for _, forbidden := range []string{"assumption_roles", "counterexample_answer", "counterexample_verdicts", "dependencies", "sufficient_unnecessary"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("public list contains %q", forbidden)
		}
	}
	for _, exercise := range res.Exercises {
		if _, ok := exercise["kp_ordinal"]; !ok {
			t.Errorf("public exercise %v has no kp_ordinal", exercise["id"])
		}
		if _, ok := exercise["kp_label"]; !ok {
			t.Errorf("public exercise %v has no kp_label", exercise["id"])
		}
	}
}

func TestReasoningProofOrderGradesAndRecords(t *testing.T) {
	s, studentID := reasoningServer(t)
	before, err := s.repo.GetStudent(studentID)
	if err != nil {
		t.Fatal(err)
	}
	ex, ok := reasoning.Lookup("reason.proof.binary_search")
	if !ok {
		t.Fatal("missing binary-search exercise")
	}
	order := []string{"s1", "s2", "s3", "s4", "s5"}
	for i, id := range order {
		order[i] = ex.PublicStepID(id)
	}
	rec := reasoningRequest(s, studentID, "POST", "/api/reasoning/attempts", map[string]any{
		"exercise_id": "reason.proof.binary_search",
		"submission": map[string]any{
			"v": 1, "kind": "proof_order",
			"order": order,
		},
	})
	if rec.Code != 200 {
		t.Fatalf("submit: %d %s", rec.Code, rec.Body.String())
	}
	var res map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res["correct"] != true || res["score"] != float64(100) {
		t.Fatalf("verdict = %v", res)
	}
	if _, leaked := res["dependencies"]; leaked {
		t.Fatal("grade response contains dependencies")
	}
	if strings.Contains(rec.Body.String(), "required_steps") {
		t.Fatal("grade response contains the answer key")
	}

	history := reasoningRequest(s, studentID, "GET", "/api/reasoning/attempts", nil)
	if history.Code != 200 {
		t.Fatalf("history: %d", history.Code)
	}
	var hr struct {
		Attempts []storage.ReasoningAttempt `json:"attempts"`
		Summary  []storage.ReasoningSummary `json:"summary"`
	}
	if err := json.Unmarshal(history.Body.Bytes(), &hr); err != nil {
		t.Fatal(err)
	}
	if len(hr.Attempts) != 1 || hr.Attempts[0].ExerciseID != "reason.proof.binary_search" || hr.Attempts[0].Score != 100 {
		t.Fatalf("history = %+v", hr.Attempts)
	}
	if len(hr.Summary) != 1 || hr.Summary[0].ConceptID != "dsa.search.binary" || hr.Summary[0].BestScore != 100 {
		t.Fatalf("summary = %+v", hr.Summary)
	}
	after, err := s.repo.GetStudent(studentID)
	if err != nil {
		t.Fatal(err)
	}
	if after.XPTotal != before.XPTotal {
		t.Fatalf("reasoning attempt changed XP from %d to %d", before.XPTotal, after.XPTotal)
	}
	if progress, err := s.repo.GetProgress(studentID, "dsa.search.binary"); err != nil {
		t.Fatal(err)
	} else if progress != nil {
		t.Fatalf("reasoning attempt wrote progress: %+v", progress)
	}
}

func TestReasoningInvalidAttemptScoresZeroAndIsRecorded(t *testing.T) {
	s, studentID := reasoningServer(t)
	ex, ok := reasoning.Lookup("reason.proof.binary_search")
	if !ok {
		t.Fatal("missing binary-search exercise")
	}
	order := []string{"s1", "s2", "s2", "s3", "s4"}
	for i, id := range order {
		order[i] = ex.PublicStepID(id)
	}
	rec := reasoningRequest(s, studentID, "POST", "/api/reasoning/attempts", map[string]any{
		"exercise_id": "reason.proof.binary_search",
		"submission": map[string]any{
			"v": 1, "kind": "proof_order",
			"order": order,
		},
	})
	if rec.Code != 200 {
		t.Fatalf("submit: %d %s", rec.Code, rec.Body.String())
	}
	var res map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res["score"] != float64(0) || res["correct"] != false {
		t.Fatalf("duplicate order scored %v", res)
	}
}

func TestReasoningBareOptionIDsScoreZero(t *testing.T) {
	s, studentID := reasoningServer(t)
	for _, id := range []string{"c1", "c2", "c3", "c4"} {
		rec := reasoningRequest(s, studentID, "POST", "/api/reasoning/attempts", map[string]any{
			"exercise_id": "reason.counterexample.stable_sort",
			"submission":  map[string]any{"kind": "counterexample", "candidate_id": id},
		})
		if rec.Code != 200 {
			t.Fatalf("submit %s: %d %s", id, rec.Code, rec.Body.String())
		}
		var res map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res["score"] != float64(0) || res["correct"] != false {
			t.Fatalf("bare id %s scored %v", id, res)
		}
	}
}

func TestReasoningUnknownExerciseIsNotFound(t *testing.T) {
	s, studentID := reasoningServer(t)
	rec := reasoningRequest(s, studentID, "POST", "/api/reasoning/attempts", map[string]any{
		"exercise_id": "reason.nope",
		"submission":  map[string]any{"kind": "proof_order", "order": []string{"s1"}},
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown exercise: %d", rec.Code)
	}
}

func TestReasoningRejectsGuestAccounts(t *testing.T) {
	s, _ := reasoningServer(t)
	if rec := reasoningRequest(s, "guest_test", "GET", "/api/reasoning/exercises", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("guest exercises: %d %s", rec.Code, rec.Body.String())
	}
	if rec := reasoningRequest(s, "guest_test", "POST", "/api/reasoning/attempts", map[string]any{
		"exercise_id": "reason.proof.binary_search",
		"submission":  map[string]any{"kind": "proof_order", "order": []string{"s1"}},
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("guest attempt: %d %s", rec.Code, rec.Body.String())
	}
}

func TestReasoningRequiresAuthentication(t *testing.T) {
	s, _ := reasoningServer(t)
	req := httptest.NewRequest("GET", "/api/reasoning/attempts", nil)
	rec := httptest.NewRecorder()
	s.handleReasoningAttempts(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: %d", rec.Code)
	}
}

func TestReasoningHistoryIsScopedThroughTheRealRoute(t *testing.T) {
	_, mux, a, b := reasoningAuthMux(t)
	tokenA, studentA := splitToken(t, a)
	tokenB, studentB := splitToken(t, b)
	ex, _ := reasoning.Lookup("reason.proof.binary_search")
	order := []string{"s1", "s2", "s3", "s4", "s5"}
	for i, id := range order {
		order[i] = ex.PublicStepID(id)
	}
	code, res, body := muxJSON(t, mux, "POST", "/api/reasoning/attempts", tokenA, map[string]any{
		"exercise_id": "reason.proof.binary_search",
		"submission":  map[string]any{"kind": "proof_order", "order": order},
	})
	if code != 200 || res["correct"] != true {
		t.Fatalf("A submit: %d %s", code, body)
	}
	code, res, body = muxJSON(t, mux, "GET", "/api/reasoning/attempts", tokenA, nil)
	if code != 200 {
		t.Fatalf("A history: %d %s", code, body)
	}
	if attempts, _ := res["attempts"].([]any); len(attempts) != 1 {
		t.Fatalf("A sees %d attempts, want 1", len(attempts))
	}
	code, res, body = muxJSON(t, mux, "GET", "/api/reasoning/attempts", tokenB, nil)
	if code != 200 {
		t.Fatalf("B history: %d %s", code, body)
	}
	if attempts, _ := res["attempts"].([]any); len(attempts) != 0 {
		t.Fatalf("B sees %d attempts, want 0", len(attempts))
	}
	if strings.Contains(body, studentA) || strings.Contains(body, studentB) {
		t.Fatal("history response exposed a student id")
	}
}

func TestReasoningAttemptKeyIsIdempotent(t *testing.T) {
	_, mux, a, _ := reasoningAuthMux(t)
	token, _ := splitToken(t, a)
	ex, _ := reasoning.Lookup("reason.proof.binary_search")
	order := []string{"s1", "s2", "s3", "s4", "s5"}
	for i, id := range order {
		order[i] = ex.PublicStepID(id)
	}
	body := map[string]any{
		"exercise_id": "reason.proof.binary_search",
		"attempt_key": "client-key-1",
		"submission":  map[string]any{"kind": "proof_order", "order": order},
	}
	code, first, raw := muxJSON(t, mux, "POST", "/api/reasoning/attempts", token, body)
	if code != 200 {
		t.Fatalf("first submit: %d %s", code, raw)
	}
	code, second, raw := muxJSON(t, mux, "POST", "/api/reasoning/attempts", token, body)
	if code != 200 {
		t.Fatalf("retry submit: %d %s", code, raw)
	}
	if first["attempt_id"] != second["attempt_id"] {
		t.Fatalf("retry created a new attempt: %v then %v", first["attempt_id"], second["attempt_id"])
	}
	code, res, raw := muxJSON(t, mux, "GET", "/api/reasoning/attempts", token, nil)
	if code != 200 {
		t.Fatalf("history: %d %s", code, raw)
	}
	if attempts, _ := res["attempts"].([]any); len(attempts) != 1 {
		t.Fatalf("idempotent retry produced %d rows", len(attempts))
	}
}

func TestReasoningAttemptKeyCannotBeReusedAcrossExercises(t *testing.T) {
	_, mux, a, _ := reasoningAuthMux(t)
	token, _ := splitToken(t, a)
	ex, _ := reasoning.Lookup("reason.proof.binary_search")
	order := []string{"s1", "s2", "s3", "s4", "s5"}
	for i, id := range order {
		order[i] = ex.PublicStepID(id)
	}
	code, _, raw := muxJSON(t, mux, "POST", "/api/reasoning/attempts", token, map[string]any{
		"exercise_id": "reason.proof.binary_search",
		"attempt_key": "shared-key",
		"submission":  map[string]any{"kind": "proof_order", "order": order},
	})
	if code != 200 {
		t.Fatalf("first submit: %d %s", code, raw)
	}
	code, _, raw = muxJSON(t, mux, "POST", "/api/reasoning/attempts", token, map[string]any{
		"exercise_id": "reason.proof.merge_sort",
		"attempt_key": "shared-key",
		"submission":  map[string]any{"kind": "proof_order", "order": []string{"s1"}},
	})
	if code != http.StatusConflict {
		t.Fatalf("cross-exercise key: %d %s", code, raw)
	}
	if strings.Contains(raw, "attempt_id") {
		t.Fatalf("conflict returned a stored attempt: %s", raw)
	}
}

func TestReasoningRouteIsRateLimited(t *testing.T) {
	s, mux, a, _ := reasoningAuthMux(t)
	token, _ := splitToken(t, a)
	s.writeLimiter = newRateLimiter(2, 2, time.Hour, "")
	// Re-register after changing the limiter so the new closure is used.
	mux = http.NewServeMux()
	s.Register(mux)
	body := map[string]any{
		"exercise_id": "reason.nope",
		"submission":  map[string]any{"kind": "proof_order", "order": []string{"s1"}},
	}
	for i := 0; i < 2; i++ {
		code, _, raw := muxJSON(t, mux, "POST", "/api/reasoning/attempts", token, body)
		if code == http.StatusTooManyRequests {
			t.Fatalf("request %d was limited early: %s", i+1, raw)
		}
	}
	if code, _, _ := muxJSON(t, mux, "POST", "/api/reasoning/attempts", token, body); code != http.StatusTooManyRequests {
		t.Fatalf("third request code %d, want 429", code)
	}
}
