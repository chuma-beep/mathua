package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/storage"
)

func courseSuggestMap(t *testing.T, store storage.CourseMapperStore, studentID string) (string, string) {
	t.Helper()
	docID := "doc-ai-suggest"
	if err := store.CreateCourseDocument(storage.CourseDocument{
		ID:          docID,
		StudentID:   studentID,
		Filename:    "syllabus.docx",
		ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		SizeBytes:   1,
		SHA256:      "ai-suggest",
		Status:      "extracted",
		Original:    []byte("x"),
	}); err != nil {
		t.Fatalf("create document: %v", err)
	}
	mapID := "map-ai-suggest"
	topicID := mapID + ":t1"
	if err := store.CreateCourseMap(storage.CourseMapRecord{
		ID:           mapID,
		StudentID:    studentID,
		DocumentID:   docID,
		MetaJSON:     `{"title":{"value":"Linear Algebra"},"daily_minutes":30}`,
		DailyMinutes: 30,
		Status:       "draft",
	}, []storage.CourseTopicRecord{{
		ID:           topicID,
		MapID:        mapID,
		Ordinal:      0,
		OriginalName: "Topology",
		Name:         "Topology",
		Status:       "unmatched",
		Confidence:   "unmatched",
		Supporting:   `["linalg.vector.space"]`,
	}}); err != nil {
		t.Fatalf("create map: %v", err)
	}
	return mapID, topicID
}

func courseSuggestPost(t *testing.T, mux *http.ServeMux, token, mapID, body string) (int, courseSuggestResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapID+"/suggest", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out courseSuggestResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestCourseMapperSuggestDisabledKeepsLocalFlow(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	_, mux, _, token, studentID := courseMapperServerOn(t, store, "suggest_disabled", "Engine!n1")
	seedPremium(t, store, studentID)
	mapID, topicID := courseSuggestMap(t, store.CourseMapper(), studentID)
	code, out := courseSuggestPost(t, mux, token, mapID, `{"topic_id":"`+topicID+`"}`)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", code, out.Reason)
	}
	if out.UsedAI || out.Reason != courseSuggestReasonDisabled || len(out.Suggestions) != 0 {
		t.Fatalf("disabled response = %+v", out)
	}
}

func TestCourseMapperSuggestValidatesCandidateAndDoesNotPersist(t *testing.T) {
	stub := &ai.Stub{
		IDValue: "groq",
		Pol:     prodPolicy(),
		Reply:   `{"matches":[{"concept_id":"linalg.vector.space","reason":"A vector space is the closest canonical foundation for this line."}]}`,
	}
	reg, err := ai.NewRegistry([]ai.Provider{stub}, ai.Options{AllowDev: true})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	_, mux, _, token, studentID := courseMapperServerOn(t, store, "suggest_valid", "Engine!n1",
		WithAI(ai.NewChain(reg), ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)
	mapID, topicID := courseSuggestMap(t, store.CourseMapper(), studentID)
	code, out := courseSuggestPost(t, mux, token, mapID, `{"topic_id":"`+topicID+`"}`)
	if code != http.StatusOK {
		t.Fatalf("status = %d: %+v", code, out)
	}
	if !out.UsedAI || len(out.Suggestions) != 1 {
		t.Fatalf("response = %+v", out)
	}
	if out.Suggestions[0].ConceptID != "linalg.vector.space" || out.Suggestions[0].ConceptLabel != "Vector spaces" {
		t.Fatalf("suggestion = %+v", out.Suggestions[0])
	}
	_, topics, err := store.CourseMapper().GetCourseMap(studentID, mapID)
	if err != nil || len(topics) != 1 {
		t.Fatalf("read map: %v, %d topics", err, len(topics))
	}
	if topics[0].ConceptID != "" || topics[0].Status != "unmatched" {
		t.Fatalf("suggestion was persisted: %+v", topics[0])
	}
}

func TestCourseMapperSuggestRejectsAnIDOutsideTheShortlist(t *testing.T) {
	stub := &ai.Stub{
		IDValue: "groq",
		Pol:     prodPolicy(),
		Reply:   `{"matches":[{"concept_id":"made.up.concept","reason":"Not in the candidate list."}]}`,
	}
	reg, err := ai.NewRegistry([]ai.Provider{stub}, ai.Options{AllowDev: true})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	_, mux, _, token, studentID := courseMapperServerOn(t, store, "suggest_invalid", "Engine!n1",
		WithAI(ai.NewChain(reg), ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)
	mapID, topicID := courseSuggestMap(t, store.CourseMapper(), studentID)
	code, out := courseSuggestPost(t, mux, token, mapID, `{"topic_id":"`+topicID+`"}`)
	if code != http.StatusOK {
		t.Fatalf("status = %d: %+v", code, out)
	}
	if out.UsedAI || out.Reason != courseSuggestReasonNoMatch || len(out.Suggestions) != 0 {
		t.Fatalf("invalid suggestion response = %+v", out)
	}
}
