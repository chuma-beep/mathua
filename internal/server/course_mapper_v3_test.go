package server

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/coursemapper"
)

func uploadNamedCourseMapperDoc(t *testing.T, mux *http.ServeMux, token, filename string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("document", filename)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write multipart: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/documents", &body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCourseMapperV3MarkdownNotesMentionsOrigin(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

	notes := []byte(`# Lecture Notes

We define vector spaces over the real numbers by requiring closure under addition and scalar multiplication.
For example, matrix operations on square arrays satisfy the vector spaces axioms.
In a worked solution we check matrix operations on 2x2 matrices.
`)
	rec := uploadNamedCourseMapperDoc(t, mux, token, "notes.md", notes)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload notes = %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res.Map.Origin != coursemapper.OriginMentions {
		t.Fatalf("origin = %q, want %q (topics=%+v)", res.Map.Origin, coursemapper.OriginMentions, res.Map.Topics)
	}
	if len(res.Map.Topics) < 2 {
		t.Fatalf("expected at least 2 mention topics, got %d: %+v", len(res.Map.Topics), res.Map.Topics)
	}
	for _, tp := range res.Map.Topics {
		if tp.ConceptID == "" || tp.Mentions < 1 || tp.Evidence == "" {
			t.Fatalf("mention topic missing fields: %+v", tp)
		}
	}
}

func TestCourseMapperV3EmptyDocumentAndManualTopicAdd(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

	// Whitespace-only text -> empty / no_text without hard error.
	rec := uploadNamedCourseMapperDoc(t, mux, token, "blank.txt", []byte("   \n\n\t  "))
	if rec.Code != http.StatusOK {
		t.Fatalf("blank text = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var blankRes struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &blankRes); err != nil {
		t.Fatalf("decode blank: %v", err)
	}
	if blankRes.Map.Origin != coursemapper.OriginEmpty || blankRes.Map.EmptyReason != coursemapper.EmptyReasonNoText {
		t.Fatalf("blank map = origin:%q empty_reason:%q", blankRes.Map.Origin, blankRes.Map.EmptyReason)
	}

	// Readable prose with no corpus concepts -> empty / no_concepts.
	proseRec := uploadNamedCourseMapperDoc(t, mux, token, "memo.txt", []byte("Office hours are on Thursday afternoon in Room 12. Please bring a pencil."))
	if proseRec.Code != http.StatusOK {
		t.Fatalf("prose upload = %d, want 200: %s", proseRec.Code, proseRec.Body.String())
	}
	var proseRes struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(proseRec.Body.Bytes(), &proseRes); err != nil {
		t.Fatalf("decode prose: %v", err)
	}
	if proseRes.Map.Origin != coursemapper.OriginEmpty || proseRes.Map.EmptyReason != coursemapper.EmptyReasonNoConcepts {
		t.Fatalf("prose map = origin:%q empty_reason:%q", proseRes.Map.Origin, proseRes.Map.EmptyReason)
	}

	// R10.7: Add a manual topic to the empty map, then confirm it.
	addBody := `{"name":"Vector spaces","concept_id":"linalg.vector.space","status":"suggested"}`
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+proseRes.Map.ID+"/topics", strings.NewReader(addBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	addRec := httptest.NewRecorder()
	mux.ServeHTTP(addRec, req)
	if addRec.Code != http.StatusCreated {
		t.Fatalf("add manual topic = %d, want 201: %s", addRec.Code, addRec.Body.String())
	}
	var added coursemapper.CourseMap
	if err := json.Unmarshal(addRec.Body.Bytes(), &added); err != nil {
		t.Fatalf("decode added: %v", err)
	}
	if len(added.Topics) != 1 || added.Topics[0].ConceptID != "linalg.vector.space" {
		t.Fatalf("unexpected topics after add: %+v", added.Topics)
	}
	if added.EmptyReason != "" {
		t.Fatalf("empty_reason should clear once a topic is added, got %q", added.EmptyReason)
	}

	confirmReq := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+proseRes.Map.ID+"/confirm", nil)
	confirmReq.Header.Set("Authorization", "Bearer "+token)
	confirmRec := httptest.NewRecorder()
	mux.ServeHTTP(confirmRec, confirmReq)
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("confirm after manual add = %d: %s", confirmRec.Code, confirmRec.Body.String())
	}
}

func TestCourseMapperV3UnsupportedFormatNamesType(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}
	rec := uploadNamedCourseMapperDoc(t, mux, token, "photo.jpg", jpeg)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("jpeg upload = %d, want 422: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "JPEG") {
		t.Fatalf("expected JPEG in error response, got %s", rec.Body.String())
	}
}

func TestCourseMapperV3AcceptSuggestionInvariantsAndIsolation(t *testing.T) {
	s, mux, store, tokenA, sidA := courseMapperServer(t)
	seedPremium(t, store, sidA)
	tokenB, studentB, err := s.auth.Signup("Other Learner", "bob", "Engine!n2")
	if err != nil {
		t.Fatalf("signup bob: %v", err)
	}
	seedPremium(t, store, studentB.ID)

	// Upload a document with an unplaced topic.
	upload := uploadCourseMapperDoc(t, mux, tokenA, courseMapperDocx(t))
	if upload.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", upload.Code, upload.Body.String())
	}
	var uploaded struct {
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(upload.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("decode upload: %v", err)
	}
	var unplacedID string
	for _, tp := range uploaded.Map.Topics {
		if tp.ConceptID == "" {
			unplacedID = tp.ID
			break
		}
	}
	if unplacedID == "" {
		t.Fatalf("expected an unplaced topic in fixture: %+v", uploaded.Map.Topics)
	}

	// Unknown concept_id must be rejected with 400 (Invariant I1).
	badReq := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/topics/"+unplacedID+"/suggestion", strings.NewReader(`{"concept_id":"does.not.exist"}`))
	badReq.Header.Set("Authorization", "Bearer "+tokenA)
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("unknown concept = %d, want 400: %s", badRec.Code, badRec.Body.String())
	}

	// Another student must get 404 (owner isolation).
	otherReq := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/topics/"+unplacedID+"/suggestion", strings.NewReader(`{"concept_id":"linalg.matrix"}`))
	otherReq.Header.Set("Authorization", "Bearer "+tokenB)
	otherReq.Header.Set("Content-Type", "application/json")
	otherRec := httptest.NewRecorder()
	mux.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusNotFound {
		t.Fatalf("other owner suggestion = %d, want 404: %s", otherRec.Code, otherRec.Body.String())
	}

	// Owner accepts valid suggestion: concept applied, suggested cleared, student_confirmed stays false (Invariant I2).
	okReq := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+uploaded.Map.ID+"/topics/"+unplacedID+"/suggestion", strings.NewReader(`{"concept_id":"linalg.matrix"}`))
	okReq.Header.Set("Authorization", "Bearer "+tokenA)
	okReq.Header.Set("Content-Type", "application/json")
	okRec := httptest.NewRecorder()
	mux.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("accept suggestion = %d, want 200: %s", okRec.Code, okRec.Body.String())
	}
	var updated coursemapper.CourseMap
	if err := json.Unmarshal(okRec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated: %v", err)
	}
	var checked bool
	for _, tp := range updated.Topics {
		if tp.ID == unplacedID {
			checked = true
			if tp.ConceptID != "linalg.matrix" {
				t.Fatalf("concept_id = %q, want linalg.matrix", tp.ConceptID)
			}
			if tp.StudentConfirmed {
				t.Fatal("student_confirmed must remain false after accepting a suggestion")
			}
			if tp.Status != coursemapper.TopicSuggested {
				t.Fatalf("status = %q, want suggested", tp.Status)
			}
			if len(tp.Suggested) != 0 {
				t.Fatalf("suggested candidates should be cleared, got %+v", tp.Suggested)
			}
		}
	}
	if !checked {
		t.Fatalf("topic %s not found in response", unplacedID)
	}
}
