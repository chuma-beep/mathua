package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/storage"
)

func grantReasoningPlus(t *testing.T, store storage.Repository, studentID string) {
	t.Helper()
	if _, err := store.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
		StudentID:  studentID,
		Plan:       "premium",
		Status:     "active",
		Source:     "test",
		ValidUntil: time.Now().UTC().Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("grant plus: %v", err)
	}
}

func reasoningGet(t *testing.T, mux *http.ServeMux, token, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestFreeAccountCanAttemptASamplerAndNothingElse(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)

	all, err := reasoning.Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	var sampler, locked *reasoning.Exercise
	for i := range all {
		if all[i].IsSampler && sampler == nil {
			sampler = &all[i]
		}
		if !all[i].IsSampler && locked == nil {
			locked = &all[i]
		}
	}
	if sampler == nil || locked == nil {
		t.Fatal("catalogue is missing a sampler or a locked exercise")
	}

	body := `{"exercise_id":"` + sampler.ID + `","submission":{}}`
	req := httptest.NewRequest(http.MethodPost, "/api/reasoning/attempts", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sampler attempt = %d: %s", rec.Code, rec.Body.String())
	}

	body = `{"exercise_id":"` + locked.ID + `","submission":{}}`
	req = httptest.NewRequest(http.MethodPost, "/api/reasoning/attempts", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("locked attempt = %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestPlusAccountSeesEveryDomainAndFilters(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	grantReasoningPlus(t, store, studentID)

	rec := reasoningGet(t, mux, token, "/api/reasoning/exercises")
	if rec.Code != http.StatusOK {
		t.Fatalf("exercises = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Exercises    []reasoning.PublicExercise `json:"exercises"`
		DomainCounts map[string]int             `json:"domain_counts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Exercises) != 150 || len(payload.DomainCounts) != 8 {
		t.Fatalf("catalogue = %d exercises across %d domains", len(payload.Exercises), len(payload.DomainCounts))
	}

	rec = reasoningGet(t, mux, token, "/api/reasoning/exercises?domain=linear_algebra")
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Exercises) != 18 {
		t.Fatalf("linear algebra filter returned %d exercises, want 18", len(payload.Exercises))
	}
	for _, e := range payload.Exercises {
		if e.Domain != "linear_algebra" {
			t.Fatalf("filter leaked domain %q", e.Domain)
		}
	}

	rec = reasoningGet(t, mux, token, "/api/reasoning/exercises?concept_id=calc.deriv.mvt")
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Exercises) == 0 {
		t.Fatal("concept filter returned nothing")
	}
	for _, e := range payload.Exercises {
		if e.ConceptID != "calc.deriv.mvt" {
			t.Fatalf("concept filter leaked %q", e.ConceptID)
		}
	}
}

func TestRecommendedQueuePutsAMissedExerciseFirst(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	grantReasoningPlus(t, store, studentID)

	all, err := reasoning.Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	target := all[len(all)-1]
	if _, _, err := store.(storage.ReasoningStore).RecordReasoningAttempt(storage.ReasoningAttempt{
		StudentID:  studentID,
		ExerciseID: target.ID,
		Kind:       string(target.Kind),
		ConceptID:  target.ConceptID,
		Score:      0,
		Correct:    false,
		Feedback:   "not yet",
		CreatedAt:  time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed attempt: %v", err)
	}

	rec := reasoningGet(t, mux, token, "/api/reasoning/exercises?mode=recommended")
	if rec.Code != http.StatusOK {
		t.Fatalf("recommended = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Exercises []reasoning.PublicExercise `json:"exercises"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Exercises) != 150 {
		t.Fatalf("recommended returned %d exercises", len(payload.Exercises))
	}
	if payload.Exercises[0].ID != target.ID {
		t.Fatalf("recommended first = %q, want the missed %q", payload.Exercises[0].ID, target.ID)
	}
}

func TestReasoningIndexCountsWithoutKeys(t *testing.T) {
	_, mux, _, _, _ := courseMapperServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/reasoning/index", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("index = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, forbidden := range []string{"explanation", "assumption_roles", "counterexample_answer", "dependencies"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("public index leaked %q: %s", forbidden, body)
		}
	}
	var payload struct {
		Total     int            `json:"total"`
		ByDomain  map[string]int `json:"by_domain"`
		ByConcept map[string]int `json:"by_concept"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Total != 150 || len(payload.ByDomain) != 8 || len(payload.ByConcept) == 0 {
		t.Fatalf("index payload = %d total, %d domains, %d concepts", payload.Total, len(payload.ByDomain), len(payload.ByConcept))
	}
}

func TestReasoningHistoryExposesTheRollup(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	grantReasoningPlus(t, store, studentID)
	all, err := reasoning.Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	target := all[0]
	if _, _, err := store.(storage.ReasoningStore).RecordReasoningAttempt(storage.ReasoningAttempt{
		StudentID:  studentID,
		ExerciseID: target.ID,
		Kind:       string(target.Kind),
		ConceptID:  target.ConceptID,
		Score:      100,
		Correct:    true,
		Feedback:   "complete",
		CreatedAt:  time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	rec := reasoningGet(t, mux, token, "/api/reasoning/attempts")
	if rec.Code != http.StatusOK {
		t.Fatalf("history = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		ByExercise map[string]struct {
			Attempts    int  `json:"attempts"`
			Solved      bool `json:"solved"`
			NeedsReview bool `json:"needs_review"`
		} `json:"by_exercise"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	row, ok := payload.ByExercise[target.ID]
	if !ok || row.Attempts != 1 || !row.Solved || row.NeedsReview {
		t.Fatalf("rollup = %+v, want one solved and not due", payload.ByExercise)
	}
}

func TestActiveConceptsIgnoresUntouchedDiagnosticRows(t *testing.T) {
	srv, _, store, _, studentID := courseMapperServer(t)
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID: studentID, ConceptID: "calc.deriv.mvt", Status: "UNSEEN",
	}); err != nil {
		t.Fatalf("seed unseen: %v", err)
	}
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID: studentID, ConceptID: "calc.limits.def", Status: "PRACTICING", Streak: 1,
	}); err != nil {
		t.Fatalf("seed practicing: %v", err)
	}
	active := srv.activeConcepts(studentID)
	if active["calc.deriv.mvt"] {
		t.Fatalf("an untouched UNSEEN row counts as active: %v", active)
	}
	if !active["calc.limits.def"] {
		t.Fatalf("a PRACTICING row is missing: %v", active)
	}
}

func TestRecommendedResponseCarriesItsOwnOrder(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	grantReasoningPlus(t, store, studentID)

	rec := reasoningGet(t, mux, token, "/api/reasoning/exercises?mode=recommended")
	if rec.Code != http.StatusOK {
		t.Fatalf("recommended = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Exercises     []reasoning.PublicExercise `json:"exercises"`
		RecommendedID []string                   `json:"recommended_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.RecommendedID) != len(payload.Exercises) {
		t.Fatalf("recommended_ids has %d ids for %d exercises", len(payload.RecommendedID), len(payload.Exercises))
	}
	for i := range payload.Exercises {
		if payload.RecommendedID[i] != payload.Exercises[i].ID {
			t.Fatalf("recommended_ids[%d] = %q, exercises[%d] = %q", i, payload.RecommendedID[i], i, payload.Exercises[i].ID)
		}
	}
}

func TestRetryRevealsTheExplanationAfterTwoMisses(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	grantReasoningPlus(t, store, studentID)

	rec := reasoningGet(t, mux, token, "/api/reasoning/exercises")
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Exercises []reasoning.PublicExercise `json:"exercises"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	var target reasoning.PublicExercise
	var wrongID string
	if all, err := reasoning.Catalogue(); err == nil {
		for _, e := range list.Exercises {
			if e.Kind != reasoning.KindAssumption {
				continue
			}
			var private *reasoning.Exercise
			for i := range all {
				if all[i].Title == e.Title {
					private = &all[i]
					break
				}
			}
			if private == nil {
				continue
			}
			for _, o := range e.Options {
				role, known := private.AssumptionRoles[optionIDByText(private, o.Text)]
				if known && role != reasoning.RoleNecessary {
					target, wrongID = e, o.ID
					break
				}
			}
			if wrongID != "" {
				break
			}
		}
	}
	if wrongID == "" {
		t.Fatal("no assumption exercise with an unnecessary option")
	}

	post := func(key string) map[string]any {
		body := `{"exercise_id":"` + target.ID + `","attempt_key":"` + key + `","submission":{"kind":"assumption","selected":["` + wrongID + `"]}}`
		req := httptest.NewRequest(http.MethodPost, "/api/reasoning/attempts", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("post %s = %d: %s", key, rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	post("")
	post("")
	third := post("retry-key-1")
	if third["explanation"] == "" || third["explanation"] == nil {
		t.Fatalf("the third attempt should reveal the explanation: %v", third)
	}
	retry := post("retry-key-1")
	if retry["explanation"] == "" || retry["explanation"] == nil {
		t.Fatalf("the retry should reveal the explanation too: %v", retry)
	}
}

// optionIDByText resolves a public option's text to its private id.
func optionIDByText(e *reasoning.Exercise, text string) string {
	for _, o := range e.Options {
		if o.Text == text {
			return o.ID
		}
	}
	return ""
}
