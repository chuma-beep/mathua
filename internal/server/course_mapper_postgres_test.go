package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/chuma-beep/mathua/internal/storage"
)

func postgresCourseMapperServer(t *testing.T) (*http.ServeMux, storage.Repository, string, string, string) {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres Course Mapper acceptance")
	}
	store, err := storage.NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	username := fmt.Sprintf("pg%09d", time.Now().UnixNano()%1_000_000_000)
	_, mux, repo, token, sid := courseMapperServerOn(t, store, username, "Engine!n9")
	return mux, repo, token, sid, dsn
}

func progressSignature(progress map[string]*storage.ConceptProgress) string {
	ids := make([]string, 0, len(progress))
	for id := range progress {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	for _, id := range ids {
		p := progress[id]
		fmt.Fprintf(&b, "%s:%s:%.4f;", id, p.Status, p.WeaknessScore)
	}
	return b.String()
}

func TestCourseMapperPostgresStage1IdempotencyAndDifferentPayload(t *testing.T) {
	mux, store, token, sid, _ := postgresCourseMapperServer(t)
	seedPremium(t, store, sid)
	_, m := stage1Map(t, mux, token)

	var firstID string
	for i := 0; i < 3; i++ {
		rr, plan := stage1Plan(t, mux, token, m.ID, "pg-same-key")
		if rr.Code != http.StatusOK {
			t.Fatalf("same key %d = %d: %s", i, rr.Code, rr.Body.String())
		}
		if i == 0 {
			firstID = plan.ID
		} else if plan.ID != firstID || plan.Revision != 1 {
			t.Fatalf("same key %d returned %s revision %d, want %s revision 1", i, plan.ID, plan.Revision, firstID)
		}
	}
	body := []byte(`{"daily_minutes":60,"exam_date":"2027-01-15","idempotency_key":"pg-same-key"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/plan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("different payload = %d, want 409: %s", rr.Code, rr.Body.String())
	}

	// Diagnostic sessions are part of the request identity because placement
	// changes learner progress.
	start := func() string {
		r := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/diagnostic", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK {
			t.Fatalf("diagnostic start = %d: %s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out["session_id"].(string)
	}
	sessionA := start()
	if rr, _ := stage1PlanSession(t, mux, token, m.ID, "pg-diag-key", sessionA); rr.Code != http.StatusConflict {
		t.Fatalf("incomplete diagnostic = %d, want 409: %s", rr.Code, rr.Body.String())
	}
}

func TestCourseMapperPostgresStage1DiagnosticRecoveryAfterPlanFailure(t *testing.T) {
	mux, store, token, sid, dsn := postgresCourseMapperServer(t)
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

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE OR REPLACE FUNCTION stage1_fail_plan() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'forced plan failure'; END; $$ LANGUAGE plpgsql`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TRIGGER IF EXISTS stage1_fail_plan ON course_plans`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER stage1_fail_plan BEFORE INSERT ON course_plans FOR EACH ROW EXECUTE FUNCTION stage1_fail_plan()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DROP TRIGGER IF EXISTS stage1_fail_plan ON course_plans`) })

	planBody := []byte(`{"daily_minutes":30,"session_id":"` + sessionID + `","idempotency_key":"pg-recovery-key"}`)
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
	if _, err := db.Exec(`DROP TRIGGER IF EXISTS stage1_fail_plan ON course_plans`); err != nil {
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
	if len(progressAfterRetry) != len(progressAfterFailure) || progressSignature(progressAfterRetry) != progressSignature(progressAfterFailure) {
		t.Fatalf("retry changed diagnostic progress: before=%d after=%d", len(progressAfterFailure), len(progressAfterRetry))
	}
	cm := store.(interface {
		CourseMapper() storage.CourseMapperStore
	}).CourseMapper()
	ref, err := cm.GetCourseDiagnostic(sid, m.ID)
	if err != nil || ref == nil || ref.Status != "completed" {
		t.Fatalf("diagnostic reference after retry: %+v %v", ref, err)
	}

	// A different diagnostic session changes placement and is part of the
	// idempotent request identity.
	differentBody := []byte(`{"daily_minutes":30,"session_id":"different-session","idempotency_key":"pg-recovery-key"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+m.ID+"/plan", bytes.NewReader(differentBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("same key with a different diagnostic session = %d, want 409: %s", rr.Code, rr.Body.String())
	}
}
