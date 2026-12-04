package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/planning"
	"github.com/chuma-beep/mathua/internal/storage"
)

func courseMapperServer(t *testing.T) (*Server, *http.ServeMux, storage.Repository, string, string) {
	t.Helper()
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return courseMapperServerOn(t, store, "ada", "Engine!n1")
}

func courseMapperServerOn(t *testing.T, store storage.Repository, username, password string, opts ...Option) (*Server, *http.ServeMux, storage.Repository, string, string) {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "linalg.vector.space", Label: "Vector spaces", Domain: "linear_algebra", Subdomain: "linear_algebra.vector_spaces", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
			KnowledgePoints: []concepts.KnowledgePoint{{Ordinal: 1, Title: "Definition of a vector space", Subgoals: []string{"closure under addition"}}}},
		{ID: "linalg.matrix", Label: "Matrix operations", Domain: "linear_algebra", Subdomain: "linear_algebra.matrices", GradingType: "numeric", Prerequisites: []string{"linalg.vector.space"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
			KnowledgePoints: []concepts.KnowledgePoint{{Ordinal: 1, Title: "Matrix addition", Subgoals: []string{"add entrywise"}}}},
	})
	if err != nil {
		t.Fatalf("build DAG: %v", err)
	}
	reg := generator.NewRegistry()
	reg.Register("linalg.vector.space", &testGen{})
	reg.Register("linalg.matrix", &testGen{})
	authSvc := auth.New(store)
	s := New(engine.New(store, d, reg, nil, planning.New(d)), store, authSvc, opts...)
	mux := http.NewServeMux()
	s.Register(mux)
	token, student, err := authSvc.Signup("Course Mapper "+username, username, password)
	if err != nil {
		t.Fatalf("signup: %v", err)
	}
	return s, mux, store, token, student.ID
}

func courseMapperDocx(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create: %v", err)
		}
		_, _ = w.Write([]byte(content))
	}
	add("[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"></Types>`)
	add("word/document.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Linear Algebra</w:t></w:r></w:p>
<w:p><w:r><w:t>Example University</w:t></w:r></w:p>
<w:p><w:r><w:t>Course: MATH 201</w:t></w:r></w:p>
<w:p><w:r><w:t>Final exam: December 15, 2026</w:t></w:r></w:p>
<w:p><w:r><w:t>- Vector spaces</w:t></w:r></w:p>
<w:p><w:r><w:t>- Eigenvalues and eigenvectors</w:t></w:r></w:p>
</w:body></w:document>`)
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func uploadCourseMapperDoc(t *testing.T, mux *http.ServeMux, token string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("document", "syllabus.docx")
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	_, _ = part.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/documents", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCourseMapperRequiresTheCapability(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/course-mapper", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("free user course mapper = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t)); rec.Code != http.StatusForbidden {
		t.Fatalf("free user upload = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	// The entitlement is the only change; the ordinary learning loop stays free.
}

func TestCourseMapperMapCanBeDeletedWithoutTheDocument(t *testing.T) {
	_, mux, store, token, _ := courseMapperServer(t)
	seedPremium(t, store, mustStudentID(t, store, "ada"))
	upload := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	if upload.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", upload.Code, upload.Body.String())
	}
	var uploaded struct {
		Document map[string]any `json:"document"`
		Map      struct {
			ID string `json:"id"`
		} `json:"map"`
	}
	if err := json.Unmarshal(upload.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if uploaded.Map.ID == "" {
		t.Fatalf("upload did not create a map: %s", upload.Body.String())
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/course-mapper/maps/"+uploaded.Map.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete map = %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper/maps/"+uploaded.Map.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("map survived deletion: %d", rec.Code)
	}

	docID, _ := uploaded.Document["id"].(string)
	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper/documents/"+docID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("deleting the map deleted the document: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCourseMapperUploadMapPlanAndOwnerIsolation(t *testing.T) {
	_, mux, store, token, _ := courseMapperServer(t)
	seedPremium(t, store, mustStudentID(t, store, "ada"))
	// A malformed or unsupported binary upload is kept as a failed document so
	// the learner can delete it or retry. It never creates a map.
	bad := uploadCourseMapperDoc(t, mux, token, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00})
	if bad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad upload = %d, want 422: %s", bad.Code, bad.Body.String())
	}
	var failed struct {
		Document map[string]any `json:"document"`
	}
	if err := json.Unmarshal(bad.Body.Bytes(), &failed); err != nil {
		t.Fatalf("decode failed upload: %v", err)
	}
	if failed.Document["status"] != "failed" || failed.Document["error"] == "" {
		t.Fatalf("failed document = %+v", failed.Document)
	}

	upload := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	if upload.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", upload.Code, upload.Body.String())
	}
	var uploaded struct {
		Document map[string]any         `json:"document"`
		Map      coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(upload.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("decode upload: %v (%s)", err, upload.Body.String())
	}
	if uploaded.Document["original"] != nil {
		t.Fatal("upload response exposed the original bytes")
	}
	if uploaded.Document["filename"] != "syllabus.docx" {
		t.Fatalf("document = %+v", uploaded.Document)
	}
	if uploaded.Map.ID == "" || len(uploaded.Map.Topics) == 0 {
		t.Fatalf("map = %+v", uploaded.Map)
	}
	found := false
	for _, topic := range uploaded.Map.Topics {
		if topic.ConceptID == "linalg.vector.space" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Vector spaces was not mapped: %+v", uploaded.Map.Topics)
	}

	// The failed document is deletable and does not affect the good map.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/course-mapper/documents/"+failed.Document["id"].(string), nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete failed upload = %d: %s", delRec.Code, delRec.Body.String())
	}

	// A second upload by the same learner must not collide on course_topics.id.
	secondUpload := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	if secondUpload.Code != http.StatusOK {
		t.Fatalf("second upload = %d: %s", secondUpload.Code, secondUpload.Body.String())
	}
	var second struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(secondUpload.Body.Bytes(), &second); err != nil {
		t.Fatalf("decode second upload: %v", err)
	}
	if second.Map.ID == uploaded.Map.ID || second.Map.Topics[0].ID == uploaded.Map.Topics[0].ID {
		t.Fatalf("two uploads reused ids: %+v %+v", uploaded.Map, second.Map)
	}

	// A second premium learner cannot read or mutate the first learner's map.
	otherToken, other, err := auth.New(store).Signup("Grace Hopper", "grace", "Engine!n2")
	if err != nil {
		t.Fatalf("second signup: %v", err)
	}
	seedPremium(t, store, other.ID)
	req := httptest.NewRequest(http.MethodGet, "/api/course-mapper/documents/"+uploaded.Document["id"].(string), nil)
	req.Header.Set("Authorization", "Bearer "+otherToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-owner document read = %d, want 404: %s", rec.Code, rec.Body.String())
	}

	// Save the map, confirm it, build a prerequisite-aware plan and read the dashboard.
	body, _ := json.Marshal(map[string]any{"meta": uploaded.Map.Meta, "daily_minutes": 30, "topics": uploaded.Map.Topics})
	req = httptest.NewRequest(http.MethodPut, "/api/course-mapper/maps/"+uploaded.Map.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("save map = %d: %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/confirm", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm = %d: %s", rec.Code, rec.Body.String())
	}

	// Starting the course diagnostic is the existing CAT behind the course_mapper
	// capability. Upload and confirmation wrote no mastery or XP.
	if progress, err := store.GetAllProgress(mustStudentID(t, store, "ada")); err != nil || len(progress) != 0 {
		t.Fatalf("upload or confirmation wrote progress: %+v %v", progress, err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/diagnostic", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("diagnostic start = %d: %s", rec.Code, rec.Body.String())
	}
	var diag map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &diag); err != nil {
		t.Fatalf("decode diagnostic: %v", err)
	}
	if diag["session_id"] == nil || diag["concept_id"] == nil {
		t.Fatalf("diagnostic start payload = %+v", diag)
	}

	planBody := `{"daily_minutes":30,"exam_date":"2026-12-15"}`
	req = httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/plan", bytes.NewReader([]byte(planBody)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("plan = %d: %s", rec.Code, rec.Body.String())
	}
	var plan coursemapper.Plan
	if err := json.Unmarshal(rec.Body.Bytes(), &plan); err != nil {
		t.Fatalf("decode plan: %v", err)
	}
	if len(plan.Items) == 0 {
		t.Fatalf("plan has no items: %s", rec.Body.String())
	}
	if plan.Items[0].ConceptID != "linalg.vector.space" {
		t.Fatalf("plan did not put the prerequisite first: %+v", plan.Items)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper/maps/"+uploaded.Map.ID+"/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dashboard = %d: %s", rec.Code, rec.Body.String())
	}
	var dash coursemapper.Dashboard
	if err := json.Unmarshal(rec.Body.Bytes(), &dash); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if dash.Map.ID != uploaded.Map.ID || dash.Readiness.Evidence == "" {
		t.Fatalf("dashboard = %+v", dash)
	}

	// Delete is owner-scoped and removes the document and derived records.
	req = httptest.NewRequest(http.MethodDelete, "/api/course-mapper/documents/"+uploaded.Document["id"].(string), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete = %d: %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/course-mapper/maps/"+uploaded.Map.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("map survived deletion: %d", rec.Code)
	}
}

func mustStudentID(t *testing.T, store storage.Repository, username string) string {
	t.Helper()
	st, err := store.FindByUsername(username)
	if err != nil || st == nil {
		t.Fatalf("find %s: %v", username, err)
	}
	return st.ID
}

func courseMapperJSON(t *testing.T, mux *http.ServeMux, token, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body *bytes.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	} else {
		body = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCourseMapperCorrectionsSurviveReloadLoginAndResave(t *testing.T) {
	_, mux, store, token, _ := courseMapperServer(t)
	seedPremium(t, store, mustStudentID(t, store, "ada"))

	upload := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	if upload.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", upload.Code, upload.Body.String())
	}
	var uploaded struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(upload.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("decode upload: %v", err)
	}
	if len(uploaded.Map.Warnings) == 0 {
		t.Fatalf("expected extraction warnings in the upload response: %+v", uploaded.Map)
	}
	if len(uploaded.Map.Topics) < 2 {
		t.Fatalf("need at least two topics, got %+v", uploaded.Map.Topics)
	}

	topics := uploaded.Map.Topics
	topics[0].Name = "Edited by the learner"
	topics[0].ConceptID = "linalg.vector.space"
	topics[0].Confidence = "high"
	topics[0].Status = "confirmed"
	topics[0].StudentConfirmed = true
	topics[1].Status = "rejected"
	topics[1].StudentConfirmed = false

	saved := courseMapperJSON(t, mux, token, http.MethodPut, "/api/course-mapper/maps/"+uploaded.Map.ID, map[string]any{
		"meta": uploaded.Map.Meta, "daily_minutes": 30, "topics": topics,
	})
	if saved.Code != http.StatusOK {
		t.Fatalf("save = %d: %s", saved.Code, saved.Body.String())
	}

	assertCorrections := func(label string, rec *httptest.ResponseRecorder) {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d: %s", label, rec.Code, rec.Body.String())
		}
		var got coursemapper.CourseMap
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s decode: %v", label, err)
		}
		if got.Topics[0].Name != "Edited by the learner" || got.Topics[0].Status != "confirmed" || !got.Topics[0].StudentConfirmed {
			t.Fatalf("%s lost the confirmed correction: %+v", label, got.Topics[0])
		}
		if got.Topics[1].Status != "rejected" || got.Topics[1].StudentConfirmed {
			t.Fatalf("%s resurrected a rejected topic: %+v", label, got.Topics[1])
		}
	}

	// Reload in the same session.
	assertCorrections("reload", courseMapperJSON(t, mux, token, http.MethodGet, "/api/course-mapper/maps/"+uploaded.Map.ID, nil))

	// A fresh login is the same learner and the same stored corrections.
	loginToken, _, err := auth.New(store).Login("ada", "Engine!n1")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	assertCorrections("login", courseMapperJSON(t, mux, loginToken, http.MethodGet, "/api/course-mapper/maps/"+uploaded.Map.ID, nil))

	// Saving again must not overwrite the approved correction or resurrect the
	// rejected topic.
	resave := courseMapperJSON(t, mux, loginToken, http.MethodPut, "/api/course-mapper/maps/"+uploaded.Map.ID, map[string]any{
		"meta": uploaded.Map.Meta, "daily_minutes": 45, "topics": topics,
	})
	assertCorrections("resave", resave)
}

func TestCourseMapperConfirmLeavesALowConfidenceSuggestionUnconfirmed(t *testing.T) {
	_, mux, store, token, _ := courseMapperServer(t)
	seedPremium(t, store, mustStudentID(t, store, "ada"))

	upload := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	if upload.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", upload.Code, upload.Body.String())
	}
	var uploaded struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(upload.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("decode upload: %v", err)
	}
	topics := uploaded.Map.Topics
	for i := range topics {
		topics[i].Status = "confirmed"
		topics[i].StudentConfirmed = true
	}
	topics[0].ConceptID = "linalg.vector.space"
	topics[0].Confidence = "low"
	topics[0].Status = "suggested"
	topics[0].StudentConfirmed = false

	saved := courseMapperJSON(t, mux, token, http.MethodPut, "/api/course-mapper/maps/"+uploaded.Map.ID, map[string]any{
		"meta": uploaded.Map.Meta, "daily_minutes": 30, "topics": topics,
	})
	if saved.Code != http.StatusOK {
		t.Fatalf("save = %d: %s", saved.Code, saved.Body.String())
	}
	confirm := courseMapperJSON(t, mux, token, http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/confirm", nil)
	if confirm.Code != http.StatusOK {
		t.Fatalf("confirm with a low-confidence suggestion = %d: %s", confirm.Code, confirm.Body.String())
	}
	var partial coursemapper.CourseMap
	if err := json.Unmarshal(confirm.Body.Bytes(), &partial); err != nil {
		t.Fatalf("decode confirm: %v", err)
	}
	if partial.Status != "confirmed" {
		t.Fatalf("map status = %q, want confirmed", partial.Status)
	}
	if partial.Topics[0].Status != "suggested" || partial.Topics[0].StudentConfirmed {
		t.Fatalf("low-confidence suggestion was silently confirmed: %+v", partial.Topics[0])
	}

	// An explicit confirmation by the learner is allowed.
	topics[0].Status = "confirmed"
	topics[0].StudentConfirmed = true
	if rec := courseMapperJSON(t, mux, token, http.MethodPut, "/api/course-mapper/maps/"+uploaded.Map.ID, map[string]any{
		"meta": uploaded.Map.Meta, "daily_minutes": 30, "topics": topics,
	}); rec.Code != http.StatusOK {
		t.Fatalf("save explicit confirmation = %d: %s", rec.Code, rec.Body.String())
	}
	confirm = courseMapperJSON(t, mux, token, http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/confirm", nil)
	if confirm.Code != http.StatusOK {
		t.Fatalf("confirm after explicit confirmation = %d: %s", confirm.Code, confirm.Body.String())
	}
	var confirmed coursemapper.CourseMap
	if err := json.Unmarshal(confirm.Body.Bytes(), &confirmed); err != nil {
		t.Fatalf("decode confirm: %v", err)
	}
	if confirmed.Topics[0].Status != "confirmed" || !confirmed.Topics[0].StudentConfirmed {
		t.Fatalf("explicit confirmation was lost: %+v", confirmed.Topics[0])
	}
}
