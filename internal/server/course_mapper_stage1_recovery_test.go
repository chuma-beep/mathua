package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/planning"
	"github.com/chuma-beep/mathua/internal/storage"
)

func stage1FileServer(t *testing.T) (*http.ServeMux, *storage.SQLiteStore, string, string, string) {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "linalg.vector.space", Label: "Vector spaces", Domain: "linear_algebra", Subdomain: "linear_algebra.vector_spaces", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}, KnowledgePoints: []concepts.KnowledgePoint{{Ordinal: 1, Title: "Vector spaces"}}},
		{ID: "linalg.matrix", Label: "Matrix operations", Domain: "linear_algebra", Subdomain: "linear_algebra.matrices", GradingType: "numeric", Prerequisites: []string{"linalg.vector.space"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}, KnowledgePoints: []concepts.KnowledgePoint{{Ordinal: 1, Title: "Matrix addition"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "stage1-recovery.db")
	store, err := storage.NewSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	reg.Register("linalg.vector.space", &testGen{})
	reg.Register("linalg.matrix", &testGen{})
	authSvc := auth.New(store)
	s := New(engine.New(store, d, reg, nil, planning.New(d)), store, authSvc)
	mux := http.NewServeMux()
	s.Register(mux)
	token, student, err := authSvc.Signup("Stage One Recovery", "stage1_recovery", "Engine!n5")
	if err != nil {
		t.Fatal(err)
	}
	return mux, store, token, student.ID, path
}

func TestCourseMapperStage1DiagnosticRecoveryAfterPlanFailure(t *testing.T) {
	mux, store, token, sid, path := stage1FileServer(t)
	seedPremium(t, store, sid)
	_, m := stage1Map(t, mux, token)

	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/diagnostic", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("diagnostic start = %d: %s", rr.Code, rr.Body.String())
	}
	var diag map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &diag); err != nil {
		t.Fatal(err)
	}
	sessionID, _ := diag["session_id"].(string)
	if sessionID == "" {
		t.Fatalf("no diagnostic session: %s", rr.Body.String())
	}

	for i := 0; i < 20; i++ {
		conceptID, _ := diag["concept_id"].(string)
		if conceptID == "" {
			break
		}
		body, _ := json.Marshal(map[string]any{"session_id": sessionID, "concept_id": conceptID, "answer": "4", "elapsed": 10})
		req = httptest.NewRequest(http.MethodPost, "/api/goal/diagnostic/answer", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rr = httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("diagnostic answer = %d: %s", rr.Code, rr.Body.String())
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &diag); err != nil {
			t.Fatal(err)
		}
		if done, _ := diag["done"].(bool); done {
			break
		}
	}
	if done, _ := diag["done"].(bool); !done {
		t.Fatalf("diagnostic did not complete: %+v", diag)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER fail_plan BEFORE INSERT ON course_plans BEGIN SELECT RAISE(ABORT, 'forced plan failure'); END`); err != nil {
		t.Fatal(err)
	}
	planBody := []byte(`{"daily_minutes":30,"session_id":"` + sessionID + `","idempotency_key":"recovery-key"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/plan", bytes.NewReader(planBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code == http.StatusOK {
		t.Fatalf("forced plan failure returned 200: %s", rr.Body.String())
	}
	progressAfterFailure, err := store.GetAllProgress(sid)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`DROP TRIGGER fail_plan`); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/plan", bytes.NewReader(planBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("retry after plan failure = %d: %s", rr.Code, rr.Body.String())
	}
	progressAfterRetry, err := store.GetAllProgress(sid)
	if err != nil {
		t.Fatal(err)
	}
	if len(progressAfterRetry) != len(progressAfterFailure) {
		t.Fatalf("retry applied diagnostic again: before=%d after=%d", len(progressAfterFailure), len(progressAfterRetry))
	}
	ref, err := store.CourseMapper().GetCourseDiagnostic(sid, m.ID)
	if err != nil || ref == nil || ref.Status != "completed" {
		t.Fatalf("diagnostic reference after retry: %+v %v", ref, err)
	}
}
