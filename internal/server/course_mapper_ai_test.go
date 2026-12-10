package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/coursemapper"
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

func TestCourseMapperResolveUnplacedBatchesOnlyUnplacedAndNeverAutoConfirms(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	var receivedTopicIDs []string
	chain := stubChain(t, func(_ context.Context, req ai.Request) (ai.Response, error) {
		user := req.Messages[len(req.Messages)-1].Content
		var payload struct {
			Topics []struct {
				TopicID    string `json:"topic_id"`
				Candidates []struct {
					ID string `json:"id"`
				} `json:"candidates"`
			} `json:"topics"`
		}
		if err := json.Unmarshal([]byte(user), &payload); err != nil {
			return ai.Response{}, err
		}
		var mappings []map[string]any
		for _, item := range payload.Topics {
			receivedTopicIDs = append(receivedTopicIDs, item.TopicID)
			if len(item.Candidates) == 0 {
				continue
			}
			mappings = append(mappings, map[string]any{
				"topic_id":   item.TopicID,
				"concept_id": item.Candidates[0].ID,
				"confidence": "high",
				"rationale":  "Matches the matrix concept in the shortlist.",
			})
		}
		raw, _ := json.Marshal(map[string]any{"mappings": mappings})
		return ai.Response{Text: string(raw), Model: "deepseek-chat"}, nil
	})

	s, mux, _, token, studentID := courseMapperServerOn(t, store, "resolve_batch", "Engine!n1",
		WithAI(chain, ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)

	cmStore := store.CourseMapper()
	docID := "doc-resolve-batch"
	if err := cmStore.CreateCourseDocument(storage.CourseDocument{
		ID:          docID,
		StudentID:   studentID,
		Filename:    "linalg.md",
		ContentType: "text/markdown",
		SizeBytes:   120,
		SHA256:      "resolve-batch-sha",
		Status:      "extracted",
		Original:    []byte("# Linear Algebra\n- Eigenvalues\n- Matrix inverses\n"),
	}); err != nil {
		t.Fatalf("create doc: %v", err)
	}
	mapID := "map-resolve-batch"
	// Pick a real DAG concept for the already-confirmed row.
	confirmedConcept := s.eng.GetDAG().Concept("linalg.vector.space")
	if confirmedConcept == nil {
		t.Fatal("missing linalg.vector.space in DAG")
	}
	confirmedConceptID, confirmedLabel := confirmedConcept.ID, confirmedConcept.Label
	if err := cmStore.CreateCourseMap(storage.CourseMapRecord{
		ID:           mapID,
		DocumentID:   docID,
		StudentID:    studentID,
		MetaJSON:     `{"title":{"value":"Linear Algebra"},"daily_minutes":30}`,
		DailyMinutes: 30,
		Status:       "draft",
	}, []storage.CourseTopicRecord{
		{
			ID:               mapID + ":t1",
			MapID:            mapID,
			Ordinal:          1,
			Name:             confirmedLabel,
			OriginalName:     confirmedLabel,
			ConceptID:        confirmedConceptID,
			ConceptLabel:     confirmedLabel,
			Confidence:       "high",
			Status:           "confirmed",
			StudentConfirmed: true,
		},
		{
			ID:           mapID + ":t2",
			MapID:        mapID,
			Ordinal:      2,
			Name:         "Characteristic polynomials and eigenvalues",
			OriginalName: "Characteristic polynomials and eigenvalues",
			Confidence:   "unmatched",
			Status:       "unmatched",
		},
		{
			ID:           mapID + ":t3",
			MapID:        mapID,
			Ordinal:      3,
			Name:         "Office hours and grading rubric",
			OriginalName: "Office hours and grading rubric",
			Confidence:   "unmatched",
			Status:       "rejected",
		},
	}); err != nil {
		t.Fatalf("create map: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapID+"/resolve-unplaced", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		UsedAI         bool   `json:"used_ai"`
		ResolvedCount  int    `json:"resolved_count"`
		AttemptedCount int    `json:"attempted_count"`
		Provider       string `json:"provider"`
		Model          string `json:"model"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.UsedAI || resp.ResolvedCount != 1 || resp.AttemptedCount != 1 {
		t.Fatalf("unexpected resolve response: %+v", resp)
	}
	if len(receivedTopicIDs) != 1 || receivedTopicIDs[0] != mapID+":t2" {
		t.Fatalf("expected only unplaced t2 sent to AI, got %v", receivedTopicIDs)
	}

	_, storedTopics, err := cmStore.GetCourseMap(studentID, mapID)
	if err != nil {
		t.Fatalf("get map: %v", err)
	}
	for _, tr := range storedTopics {
		switch tr.ID {
		case mapID + ":t1":
			if !tr.StudentConfirmed || tr.Status != "confirmed" || tr.ConceptID != confirmedConceptID {
				t.Fatalf("confirmed topic was altered: %+v", tr)
			}
		case mapID + ":t2":
			if tr.ConceptID == "" {
				t.Fatalf("unplaced topic t2 was not placed: %+v", tr)
			}
			if tr.StudentConfirmed || tr.Status != "suggested" {
				t.Fatalf("AI-resolved topic must land as suggested and unconfirmed: %+v", tr)
			}
		case mapID + ":t3":
			if tr.Status != "rejected" || tr.ConceptID != "" {
				t.Fatalf("rejected topic was altered: %+v", tr)
			}
		}
	}
}

func TestCourseMapperReanalyzePreservesConfirmedTopics(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	chain := stubChain(t, pipelineChat(
		`{"raw_title":"Matrix Operations","unit":"Unit 1","normalized_math":"matrix operations","domains":["linear_algebra"],"source_page":1}`,
		`{"raw_title":"Vector Spaces","unit":"Unit 2","normalized_math":"vector spaces","domains":["linear_algebra"],"source_page":1}`,
	))
	s, mux, _, token, studentID := courseMapperServerOn(t, store, "reanalyze_preserve", "Engine!n1",
		WithAI(chain, ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)

	cmStore := store.CourseMapper()
	docID := "doc-reanalyze"
	if err := cmStore.CreateCourseDocument(storage.CourseDocument{
		ID:          docID,
		StudentID:   studentID,
		Filename:    "linalg.md",
		ContentType: "text/markdown",
		SizeBytes:   120,
		SHA256:      "reanalyze-sha",
		Status:      "extracted",
		Original:    []byte("# Linear Algebra\n\n## Unit 1\n- Matrix Operations\n- Vector Spaces\n"),
	}); err != nil {
		t.Fatalf("create doc: %v", err)
	}

	order := s.eng.GetDAG().Order()
	if len(order) == 0 {
		t.Fatal("empty test DAG")
	}
	keptConceptID, keptLabel := order[len(order)-1].ID, order[len(order)-1].Label
	mapID := "map-reanalyze"
	if err := cmStore.CreateCourseMap(storage.CourseMapRecord{
		ID:           mapID,
		DocumentID:   docID,
		StudentID:    studentID,
		MetaJSON:     `{"title":{"value":"Linear Algebra"},"daily_minutes":30}`,
		DailyMinutes: 30,
		Status:       "draft",
	}, []storage.CourseTopicRecord{
		{
			ID:               mapID + ":c1",
			MapID:            mapID,
			Ordinal:          1,
			Name:             "My Confirmed Topic",
			OriginalName:     "My Confirmed Topic",
			ConceptID:        keptConceptID,
			ConceptLabel:     keptLabel,
			Confidence:       "high",
			Status:           "confirmed",
			StudentConfirmed: true,
		},
	}); err != nil {
		t.Fatalf("create map: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapID+"/reanalyze", strings.NewReader(`{"preserve_confirmed":true}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		UsedAI         bool   `json:"used_ai"`
		Provider       string `json:"provider"`
		PreservedCount int    `json:"preserved_count"`
		TopicCount     int    `json:"topic_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.UsedAI || resp.PreservedCount != 1 || resp.TopicCount < 2 {
		t.Fatalf("unexpected reanalyze response: %+v", resp)
	}

	_, storedTopics, err := cmStore.GetCourseMap(studentID, mapID)
	if err != nil {
		t.Fatalf("get map: %v", err)
	}
	foundPreserved := false
	for _, tr := range storedTopics {
		if tr.Name == "My Confirmed Topic" && tr.StudentConfirmed && tr.ConceptID == keptConceptID {
			foundPreserved = true
		}
	}
	if !foundPreserved {
		t.Fatalf("confirmed topic was not preserved across reanalyze: %+v", storedTopics)
	}
}

func TestCourseMapperAuditAIRemovesNoiseMapsAndFlagsOutOfCurriculum(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	chain := stubChain(t, func(_ context.Context, req ai.Request) (ai.Response, error) {
		user := req.Messages[len(req.Messages)-1].Content
		if strings.Contains(user, `"items"`) {
			return ai.Response{
				Model: "deepseek-chat",
				Text: `{"decisions":[
					{"topic_id":"map-audit:t2","action":"remove_noise","reason":"Administrative attendance policy."},
					{"topic_id":"map-audit:t3","action":"map","normalized_math":"Vector spaces and linear independence","domains":["linear_algebra"]},
					{"topic_id":"map-audit:t4","action":"out_of_curriculum","reason":"Graduate research topic outside curriculum."}
				]}`,
			}, nil
		}
		var payload struct {
			Topics []struct {
				TopicID    string `json:"topic_id"`
				Candidates []struct {
					ID string `json:"id"`
				} `json:"candidates"`
			} `json:"topics"`
		}
		if err := json.Unmarshal([]byte(user), &payload); err != nil {
			return ai.Response{}, err
		}
		var mappings []map[string]any
		for _, item := range payload.Topics {
			if len(item.Candidates) == 0 {
				continue
			}
			mappings = append(mappings, map[string]any{
				"topic_id":   item.TopicID,
				"concept_id": item.Candidates[0].ID,
				"confidence": "high",
				"rationale":  "Normalized vector space match.",
			})
		}
		raw, _ := json.Marshal(map[string]any{"mappings": mappings})
		return ai.Response{Text: string(raw), Model: "deepseek-chat"}, nil
	})

	s, mux, _, token, studentID := courseMapperServerOn(t, store, "audit_ai", "Engine!n1",
		WithAI(chain, ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)

	cmStore := store.CourseMapper()
	docID := "doc-audit-ai"
	if err := cmStore.CreateCourseDocument(storage.CourseDocument{
		ID:          docID,
		StudentID:   studentID,
		Filename:    "linalg.md",
		ContentType: "text/markdown",
		SizeBytes:   64,
		SHA256:      "audit-ai-sha",
		Status:      "extracted",
		Original:    []byte("# Linear Algebra\n"),
	}); err != nil {
		t.Fatalf("create doc: %v", err)
	}
	confirmedConcept := s.eng.GetDAG().Concept("linalg.vector.space")
	if confirmedConcept == nil {
		t.Fatal("missing linalg.vector.space")
	}
	mapID := "map-audit"
	if err := cmStore.CreateCourseMap(storage.CourseMapRecord{
		ID:           mapID,
		DocumentID:   docID,
		StudentID:    studentID,
		MetaJSON:     `{"title":{"value":"Linear Algebra"},"daily_minutes":30}`,
		DailyMinutes: 30,
		Status:       "draft",
	}, []storage.CourseTopicRecord{
		{
			ID:               mapID + ":t1",
			MapID:            mapID,
			Ordinal:          1,
			Name:             confirmedConcept.Label,
			OriginalName:     confirmedConcept.Label,
			ConceptID:        confirmedConcept.ID,
			ConceptLabel:     confirmedConcept.Label,
			Confidence:       "high",
			Status:           "confirmed",
			StudentConfirmed: true,
		},
		{
			ID:           mapID + ":t2",
			MapID:        mapID,
			Ordinal:      2,
			Name:         "Attendance Policy and Office Hours",
			OriginalName: "Attendance Policy and Office Hours",
			ConceptID:    confirmedConcept.ID,
			ConceptLabel: confirmedConcept.Label,
			Confidence:   "low",
			Status:       "suggested",
		},
		{
			ID:           mapID + ":t3",
			MapID:        mapID,
			Ordinal:      3,
			Name:         "Espacios vectoriales",
			OriginalName: "Espacios vectoriales",
			Confidence:   "unmatched",
			Status:       "unmatched",
		},
		{
			ID:           mapID + ":t4",
			MapID:        mapID,
			Ordinal:      4,
			Name:         "Sheaf Cohomology",
			OriginalName: "Sheaf Cohomology",
			Confidence:   "unmatched",
			Status:       "unmatched",
		},
	}); err != nil {
		t.Fatalf("create map: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/"+mapID+"/audit-ai", strings.NewReader(`{"only_unplaced":false}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		UsedAI               bool `json:"used_ai"`
		RemovedCount         int  `json:"removed_count"`
		MappedCount          int  `json:"mapped_count"`
		OutOfCurriculumCount int  `json:"out_of_curriculum_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.UsedAI || resp.RemovedCount != 1 || resp.MappedCount != 1 || resp.OutOfCurriculumCount != 1 {
		t.Fatalf("unexpected audit-ai response: %+v", resp)
	}

	_, storedTopics, err := cmStore.GetCourseMap(studentID, mapID)
	if err != nil {
		t.Fatalf("get map: %v", err)
	}
	var sawRemoved, sawMapped, sawOOC, sawConfirmed bool
	for _, tr := range storedTopics {
		switch tr.OriginalName {
		case confirmedConcept.Label:
			sawConfirmed = tr.StudentConfirmed && tr.Status == "confirmed"
		case "Attendance Policy and Office Hours":
			sawRemoved = tr.Status == "rejected" && strings.HasPrefix(tr.Rationale, "AI cleanup: ")
		case "Espacios vectoriales":
			sawMapped = tr.ConceptID != "" && tr.Status == "suggested" && !tr.StudentConfirmed
		case "Sheaf Cohomology":
			sawOOC = tr.ConceptID == "" && tr.Status == "unmatched" && strings.HasPrefix(tr.Rationale, "Outside Mathua curriculum: ")
		}
	}
	if !sawConfirmed || !sawRemoved || !sawMapped || !sawOOC {
		t.Fatalf("post-audit state mismatch: confirmed=%v removed=%v mapped=%v ooc=%v", sawConfirmed, sawRemoved, sawMapped, sawOOC)
	}
}

func TestCourseMapperSuggestFlagsNonSyllabusNoise(t *testing.T) {
	stub := &ai.Stub{
		IDValue: "deepseek",
		Pol:     prodPolicy(),
		Reply:   `{"disposition":"remove_noise","reason":"Grading policy line, not a teachable math topic.","matches":[]}`,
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
	_, mux, _, token, studentID := courseMapperServerOn(t, store, "suggest_noise", "Engine!n1",
		WithAI(ai.NewChain(reg), ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)
	mapID, topicID := courseSuggestMap(t, store.CourseMapper(), studentID)
	code, out := courseSuggestPost(t, mux, token, mapID, `{"topic_id":"`+topicID+`"}`)
	if code != http.StatusOK {
		t.Fatalf("status = %d: %+v", code, out)
	}
	if !out.UsedAI || out.Disposition != "remove_noise" || !strings.Contains(out.DispositionReason, "Grading policy") {
		t.Fatalf("unexpected noise suggest response: %+v", out)
	}
}

func TestCourseMapperReanalyzeUsesExtractedJSONWhenOriginalOmitted(t *testing.T) {
	if got := courseMapperMaxBytes(); got != 64<<20 {
		t.Fatalf("default courseMapperMaxBytes() = %d, want 64 MiB", got)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	call := 0
	chain := stubChain(t, func(_ context.Context, req ai.Request) (ai.Response, error) {
		call++
		if call == 1 {
			return ai.Response{
				Model: "deepseek-chat",
				Text:  `{"course_title":"Advanced Engineering Mathematics","topics":[{"raw_title":"Laplace transforms","unit":"Programme 1","normalized_math":"Laplace transforms","domains":["differential_equations"],"source_page":5},{"raw_title":"Fourier series","unit":"Programme 6","normalized_math":"Fourier series","domains":["calc2"],"source_page":7}]}`,
			}, nil
		}
		var payload struct {
			Topics []struct {
				Index      int `json:"index"`
				Candidates []struct {
					ID string `json:"id"`
				} `json:"candidates"`
			} `json:"topics"`
		}
		user := req.Messages[len(req.Messages)-1].Content
		if err := json.Unmarshal([]byte(user), &payload); err != nil {
			return ai.Response{}, err
		}
		var mappings []map[string]any
		for _, item := range payload.Topics {
			if len(item.Candidates) == 0 {
				continue
			}
			mappings = append(mappings, map[string]any{
				"index":      item.Index,
				"concept_id": item.Candidates[0].ID,
				"confidence": "high",
				"rationale":  "Direct match.",
			})
		}
		raw, _ := json.Marshal(map[string]any{"mappings": mappings})
		return ai.Response{Model: "deepseek-chat", Text: string(raw)}, nil
	})
	_, mux, _, token, studentID := courseMapperServerOn(t, store, "reanalyze_cached", "Engine!n1",
		WithAI(chain, ai.NewQuota(ai.NewMemUsageStore(), 5, 0), AILimits{GoalMaxTokens: 500}))
	seedPremium(t, store, studentID)

	extracted := coursemapper.ExtractedDocument{
		PageCount: 1057,
		Digest:    "=== PAGE 5 ===\nContents\nLaplace transforms 48\nInverse transforms 61\n",
		Origin:    coursemapper.OriginMentions,
	}
	extractedBytes, _ := json.Marshal(extracted)
	now := time.Now().UTC()
	cmStore := store.CourseMapper()
	if err := cmStore.CreateCourseDocument(storage.CourseDocument{
		ID:            "doc-big-textbook",
		StudentID:     studentID,
		Filename:      "stroud.pdf",
		ContentType:   "application/pdf",
		SizeBytes:     54 << 20,
		SHA256:        "deadbeef",
		PageCount:     1057,
		Status:        "extracted",
		Original:      nil,
		ExtractedJSON: string(extractedBytes),
		CreatedAt:     now,
		UpdatedAt:     now,
	}); err != nil {
		t.Fatalf("create doc: %v", err)
	}
	if err := cmStore.CreateCourseMap(storage.CourseMapRecord{
		ID:           "map-big-textbook",
		DocumentID:   "doc-big-textbook",
		StudentID:    studentID,
		Status:       "draft",
		DailyMinutes: 30,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil); err != nil {
		t.Fatalf("create map: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/maps/map-big-textbook/reanalyze", strings.NewReader(`{"preserve_confirmed":true}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reanalyze status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var res struct {
		UsedAI     bool `json:"used_ai"`
		TopicCount int  `json:"topic_count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode reanalyze: %v", err)
	}
	if !res.UsedAI || res.TopicCount == 0 {
		t.Fatalf("expected reanalyze to succeed using cached ExtractedJSON, got %+v", res)
	}
}
