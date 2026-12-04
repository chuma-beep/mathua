package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/storage"
)

func stage1Map(t *testing.T, mux *http.ServeMux, token string) (string, coursemapper.CourseMap) {
	t.Helper()
	rec := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Document map[string]any         `json:"document"`
		Map      coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"meta": out.Map.Meta, "daily_minutes": 30, "topics": out.Map.Topics})
	req := httptest.NewRequest(http.MethodPut, "/api/course-mapper/maps/"+out.Map.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("save map = %d: %s", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+out.Map.ID+"/confirm", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("confirm = %d: %s", rr.Code, rr.Body.String())
	}
	return out.Document["id"].(string), out.Map
}

func stage1Plan(t *testing.T, mux *http.ServeMux, token, mapID, key string) (*httptest.ResponseRecorder, coursemapper.Plan) {
	return stage1PlanSession(t, mux, token, mapID, key, "")
}

func stage1PlanSession(t *testing.T, mux *http.ServeMux, token, mapID, key, sessionID string) (*httptest.ResponseRecorder, coursemapper.Plan) {
	t.Helper()
	payload := map[string]any{"daily_minutes": 30, "idempotency_key": key}
	if sessionID != "" {
		payload["session_id"] = sessionID
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapID+"/plan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	var plan coursemapper.Plan
	if rr.Code == http.StatusOK {
		if err := json.Unmarshal(rr.Body.Bytes(), &plan); err != nil {
			t.Fatalf("decode plan: %v (%s)", err, rr.Body.String())
		}
	}
	return rr, plan
}

func TestCourseMapperStage1PlanIdempotencyAndHistory(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)
	_, m := stage1Map(t, mux, token)

	var firstID string
	for i := 0; i < 3; i++ {
		rr, plan := stage1Plan(t, mux, token, m.ID, "same-key")
		if rr.Code != http.StatusOK {
			t.Fatalf("same key %d = %d: %s", i, rr.Code, rr.Body.String())
		}
		if plan.Revision != 1 || plan.IdempotencyKey != "same-key" {
			t.Fatalf("same key %d plan = revision %d key %q", i, plan.Revision, plan.IdempotencyKey)
		}
		if i == 0 {
			firstID = plan.ID
		} else if plan.ID != firstID {
			t.Fatalf("same key %d returned plan %s, want %s", i, plan.ID, firstID)
		}
	}

	differentBody := []byte(`{"daily_minutes":60,"exam_date":"2027-01-15","idempotency_key":"same-key"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/plan", bytes.NewReader(differentBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	different := httptest.NewRecorder()
	mux.ServeHTTP(different, req)
	if different.Code != http.StatusConflict {
		t.Fatalf("same key with a different payload = %d, want 409: %s", different.Code, different.Body.String())
	}

	rr, replan := stage1Plan(t, mux, token, m.ID, "intentional-replan")
	if rr.Code != http.StatusOK || replan.Revision != 2 || replan.ID == firstID {
		t.Fatalf("intentional replan = %d revision %d id %s: %s", rr.Code, replan.Revision, replan.ID, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper/maps/"+m.ID+"/revisions", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("revisions = %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Revisions []map[string]any `json:"revisions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Revisions) != 2 {
		t.Fatalf("revision history = %d, want 2: %s", len(out.Revisions), rec.Body.String())
	}
	if out.Revisions[0]["plan_id"] == nil || out.Revisions[0]["created_at"] == nil || out.Revisions[0]["snapshot"] == nil {
		t.Fatalf("revision wire shape is not snake_case with a snapshot: %+v", out.Revisions[0])
	}
}

func TestCourseMapperStage1ConcurrentSameKey(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)
	_, m := stage1Map(t, mux, token)
	const n = 4
	var wg sync.WaitGroup
	plans := make([]coursemapper.Plan, n)
	codes := make([]int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rr, p := stage1Plan(t, mux, token, m.ID, "race-key")
			codes[i] = rr.Code
			plans[i] = p
		}(i)
	}
	wg.Wait()
	for i := range codes {
		if codes[i] != http.StatusOK {
			t.Fatalf("race %d = %d", i, codes[i])
		}
		if plans[i].Revision != 1 {
			t.Fatalf("race %d revision = %d", i, plans[i].Revision)
		}
		if plans[i].ID != plans[0].ID {
			t.Fatalf("race %d id = %s, want %s", i, plans[i].ID, plans[0].ID)
		}
	}
}

func TestCourseMapperStage1DiagnosticBinding(t *testing.T) {
	s, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)
	_, mapA := stage1Map(t, mux, token)
	_, mapB := stage1Map(t, mux, token)

	// The two-concept fixture gives the diagnostic more than a single probe, so
	// an incomplete session is distinguishable from a completed one.
	extra := mapA.Topics
	extra = append(extra, coursemapper.Topic{ID: mapA.ID + ":extra", Name: "Matrix operations", OriginalName: "Matrix operations", ConceptID: "linalg.matrix", ConceptLabel: "Matrix operations", KPOrdinals: []int{1}, Confidence: coursemapper.ConfidenceHigh, Status: coursemapper.TopicConfirmed, StudentConfirmed: true})
	body, _ := json.Marshal(map[string]any{"meta": mapA.Meta, "daily_minutes": 30, "topics": extra})
	req := httptest.NewRequest(http.MethodPut, "/api/course-mapper/maps/"+mapA.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("add diagnostic topic = %d: %s", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapA.ID+"/confirm", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("reconfirm diagnostic map = %d: %s", rr.Code, rr.Body.String())
	}

	start := func(mapID string) string {
		req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapID+"/diagnostic", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("diagnostic %s = %d: %s", mapID, rr.Code, rr.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		id, _ := out["session_id"].(string)
		if id == "" {
			t.Fatalf("diagnostic %s has no session: %s", mapID, rr.Body.String())
		}
		return id
	}
	sessionA := start(mapA.ID)
	if second := start(mapA.ID); second != sessionA {
		t.Fatalf("diagnostic start was not idempotent: %s then %s", sessionA, second)
	}

	// Incomplete session on its own map is rejected.
	if rr, _ := stage1PlanSession(t, mux, token, mapA.ID, "diag-a", sessionA); rr.Code != http.StatusConflict {
		t.Fatalf("incomplete diagnostic plan = %d, want 409: %s", rr.Code, rr.Body.String())
	}
	// The same session on another map is rejected.
	if rr, _ := stage1PlanSession(t, mux, token, mapB.ID, "diag-b", sessionA); rr.Code != http.StatusConflict {
		t.Fatalf("cross-map diagnostic plan = %d, want 409: %s", rr.Code, rr.Body.String())
	}
	// A missing or invalid session is rejected.
	body = []byte(`{"daily_minutes":30,"idempotency_key":"missing","session_id":"not-a-session"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapA.ID+"/plan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("invalid diagnostic = %d, want 409: %s", rr.Code, rr.Body.String())
	}

	// Another learner cannot use the session.
	otherToken, other, err := auth.New(store).Signup("Other Diagnostic", "other_diag", "Engine!n3")
	if err != nil {
		t.Fatal(err)
	}
	seedPremium(t, store, other.ID)
	body = []byte(`{"daily_minutes":30,"idempotency_key":"other","session_id":"` + sessionA + `"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapA.ID+"/plan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+otherToken)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code == http.StatusOK {
		t.Fatalf("wrong learner used the diagnostic: %s", rr.Body.String())
	}

	// Mark the stored reference complete; the plan path accepts it without a live session.
	if err := store.(*storage.SQLiteStore).CourseMapper().CompleteCourseDiagnostic(sid, mapA.ID, sessionA, `{}`, time.Now().UTC()); err != nil {
		t.Fatalf("complete diagnostic: %v", err)
	}
	if rr, plan := stage1PlanSession(t, mux, token, mapA.ID, "complete-a", sessionA); rr.Code != http.StatusOK {
		t.Fatalf("completed diagnostic plan = %d: %s", rr.Code, rr.Body.String())
	} else if plan.IdempotencyKey != "complete-a" {
		t.Fatalf("plan key = %q", plan.IdempotencyKey)
	}
	if rr, _ := stage1PlanSession(t, mux, token, mapA.ID, "complete-a", sessionA); rr.Code != http.StatusOK {
		t.Fatalf("repeated completed diagnostic plan = %d: %s", rr.Code, rr.Body.String())
	}

	// A different diagnostic session changes placement, so reusing the key with
	// it must not silently return the old plan.
	sessionB := start(mapA.ID)
	if sessionB == sessionA {
		t.Fatal("a new diagnostic reused the completed session")
	}
	if rr, _ := stage1PlanSession(t, mux, token, mapA.ID, "complete-a", sessionB); rr.Code != http.StatusConflict {
		t.Fatalf("same key with a different diagnostic session = %d, want 409: %s", rr.Code, rr.Body.String())
	}
	_ = s
}

func TestCourseMapperStage1RejectedTopicCacheAndRetryGuard(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)
	docID, m := stage1Map(t, mux, token)

	var rejectedID string
	topics := m.Topics
	for i := range topics {
		if topics[i].ConceptID == "" {
			topics[i].Status = coursemapper.TopicRejected
			rejectedID = topics[i].ID
			break
		}
	}
	if rejectedID == "" {
		t.Fatal("test document has no unmatched topic")
	}
	body, _ := json.Marshal(map[string]any{"meta": m.Meta, "daily_minutes": 30, "topics": topics})
	req := httptest.NewRequest(http.MethodPut, "/api/course-mapper/maps/"+m.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("save rejected = %d: %s", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper/maps/"+m.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	var got coursemapper.CourseMap
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, topic := range got.Topics {
		if topic.ID == rejectedID {
			found = true
			if topic.Status != coursemapper.TopicRejected {
				t.Fatalf("rejected topic became %q", topic.Status)
			}
		}
	}
	if !found {
		t.Fatal("rejected topic missing")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("cache-control = %q", rr.Header().Get("Cache-Control"))
	}

	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/documents/"+docID+"/retry", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("retry of a successful document = %d, want 409: %s", rr.Code, rr.Body.String())
	}
}

func TestCourseMapperStage1UploadErrorsAreBounded(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)
	rec := uploadCourseMapperDoc(t, mux, token, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad upload = %d: %s", rec.Code, rec.Body.String())
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("word/document.xml")) || bytes.Contains(rec.Body.Bytes(), []byte("zip")) {
		t.Fatalf("parser internals leaked: %s", rec.Body.String())
	}
}
