package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/storage"
)

// TestCourseMapImportUsesTheRecordedExtraction proves a library file becomes a
// course map without being parsed a second time, that every topic carries the
// page citation and extraction version it came from, and that a second import
// refuses to replace the map a learner may already have edited.
func courseImport(t *testing.T, srv *Server, studentID, documentID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/import", strings.NewReader(`{"document_id":"`+documentID+`"}`))
	req = req.WithContext(context.WithValue(req.Context(), authStudentKey{}, studentID))
	rec := httptest.NewRecorder()
	srv.handleCourseMapperImport(rec, req)
	return rec
}

func TestCourseMapImportUsesTheRecordedExtraction(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, drive, srv := newIntegrationTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	sqlite, ok := store.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T, want *storage.SQLiteStore", store)
	}
	connectFakeDrive(t, mux, alice)

	drive.downloadBody = "# Week 1\n\nLimits and continuity.\n\n# Week 2\n\nDerivatives.\n"
	drive.downloadType = "text/markdown"
	imported := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"drive-file-1","name":"syllabus.md"}`)
	if imported.Code != http.StatusCreated {
		t.Fatalf("import = %d %s", imported.Code, imported.Body.String())
	}
	var document documentResponse
	if err := json.Unmarshal(imported.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}

	notYet := courseImport(t, srv, aliceID, document.ID)
	if notYet.Code != http.StatusConflict {
		t.Fatalf("import before extraction = %d %s", notYet.Code, notYet.Body.String())
	}

	extract := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+document.ID+"/extract", alice, "")
	if extract.Code != http.StatusCreated {
		t.Fatalf("extract = %d %s", extract.Code, extract.Body.String())
	}

	created := courseImport(t, srv, aliceID, document.ID)
	if created.Code != http.StatusCreated {
		t.Fatalf("course import = %d %s", created.Code, created.Body.String())
	}
	var courseMap struct {
		ID         string `json:"id"`
		DocumentID string `json:"document_id"`
		Status     string `json:"status"`
		Meta       struct {
			Title struct {
				Value string `json:"Value"`
			} `json:"Title"`
		} `json:"meta"`
		Topics []struct {
			Name           string `json:"name"`
			SourceLocation string `json:"source_location"`
		} `json:"topics"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &courseMap); err != nil {
		t.Fatal(err)
	}
	if courseMap.ID == "" || courseMap.DocumentID != document.ID || courseMap.Status != "draft" {
		t.Fatalf("unexpected map: %+v", courseMap)
	}
	if len(courseMap.Topics) != 2 {
		t.Fatalf("topics = %d, want 2: %+v", len(courseMap.Topics), courseMap.Topics)
	}
	for _, topic := range courseMap.Topics {
		if !strings.Contains(topic.SourceLocation, "\u00b7 v1") {
			t.Fatalf("topic %q lost its extraction version: %q", topic.Name, topic.SourceLocation)
		}
	}
	// Markdown does not paginate, so the citation is a section locator. A PDF
	// would carry p.<n> here instead.
	if !strings.Contains(courseMap.Topics[0].SourceLocation, "section 1") {
		t.Fatalf("first topic has no section citation: %q", courseMap.Topics[0].SourceLocation)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(created.Body.String(), secret) {
			t.Fatalf("course import leaked %q", secret)
		}
	}

	// A learner correction must survive a second attempt to import the file.
	rec, topics, err := sqlite.CourseMapper().GetCourseMap(aliceID, courseMap.ID)
	if err != nil || rec == nil {
		t.Fatalf("read map: %v", err)
	}
	if len(topics) == 0 {
		t.Fatal("stored map has no topics")
	}
	topics[0].Status = "confirmed"
	topics[0].Name = "Week 1: limits"
	if err := sqlite.CourseMapper().UpdateCourseMap(*rec, topics); err != nil {
		t.Fatalf("update map: %v", err)
	}

	again := courseImport(t, srv, aliceID, document.ID)
	if again.Code != http.StatusConflict {
		t.Fatalf("second course import = %d %s", again.Code, again.Body.String())
	}
	var refusal struct {
		MapID       string `json:"map_id"`
		NoOverwrite bool   `json:"no_overwrite"`
	}
	if err := json.Unmarshal(again.Body.Bytes(), &refusal); err != nil {
		t.Fatal(err)
	}
	if refusal.MapID != courseMap.ID || !refusal.NoOverwrite {
		t.Fatalf("unexpected refusal: %+v", refusal)
	}

	_, after, err := sqlite.CourseMapper().GetCourseMap(aliceID, courseMap.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after[0].Name != "Week 1: limits" || after[0].Status != "confirmed" {
		t.Fatalf("the learner correction was overwritten: %+v", after[0])
	}

	_, bobID := integrationGuest(t, mux, store)
	foreign := courseImport(t, srv, bobID, document.ID)
	if foreign.Code != http.StatusNotFound {
		t.Fatalf("cross-learner import = %d %s", foreign.Code, foreign.Body.String())
	}
}
