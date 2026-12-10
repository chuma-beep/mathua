package coursemapper

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
)

type auditStubCompleter struct {
	triageReply string
	mapFn       func(topics []AIMappingTopic) string
	calls       int
}

func (a *auditStubCompleter) Enabled() bool { return true }

func (a *auditStubCompleter) Complete(_ context.Context, _ ai.DataClass, req ai.Request) (ai.Result, error) {
	a.calls++
	user := req.Messages[len(req.Messages)-1].Content
	if strings.Contains(user, `"items"`) {
		return ai.Result{Provider: "deepseek", Response: ai.Response{Text: a.triageReply, Model: "deepseek-chat"}}, nil
	}
	var payload struct {
		Topics []AIMappingTopic `json:"topics"`
	}
	if err := json.Unmarshal([]byte(user), &payload); err != nil {
		return ai.Result{}, err
	}
	return ai.Result{Provider: "deepseek", Response: ai.Response{Text: a.mapFn(payload.Topics), Model: "deepseek-chat"}}, nil
}

func TestAIAuditCourseTopicsRemovesNoiseSplitsNormalizesAndLabelsOutOfCurriculum(t *testing.T) {
	dag := mustLoadDAG(t)
	confirmedConcept := dag.Concept("calc.deriv.power_rule")
	if confirmedConcept == nil {
		for _, c := range dag.Order() {
			if c.Domain == "calc1" {
				confirmedConcept = c
				break
			}
		}
	}
	if confirmedConcept == nil {
		t.Fatal("missing calc1 concept in DAG")
	}

	topics := []Topic{
		{
			ID:               "t-confirmed",
			Name:             confirmedConcept.Label,
			OriginalName:     confirmedConcept.Label,
			ConceptID:        confirmedConcept.ID,
			ConceptLabel:     confirmedConcept.Label,
			Confidence:       ConfidenceHigh,
			Status:           TopicConfirmed,
			StudentConfirmed: true,
		},
		{
			ID:           "t-noise-false-pos",
			Name:         "Grading Policy: 20% Homework and Attendance",
			OriginalName: "Grading Policy: 20% Homework and Attendance",
			ConceptID:    confirmedConcept.ID,
			ConceptLabel: confirmedConcept.Label,
			Confidence:   ConfidenceLow,
			Status:       TopicSuggested,
		},
		{
			ID:           "t-shorthand",
			Name:         "IBP and trig sub",
			OriginalName: "IBP and trig sub",
			Confidence:   ConfidenceUnmatched,
			Status:       TopicUnmatched,
		},
		{
			ID:           "t-compound",
			Name:         "Product, Quotient and Chain Rules",
			OriginalName: "Product, Quotient and Chain Rules",
			Confidence:   ConfidenceUnmatched,
			Status:       TopicUnmatched,
		},
		{
			ID:           "t-ooc",
			Name:         "Sheaf Cohomology on Grothendieck Topoi",
			OriginalName: "Sheaf Cohomology on Grothendieck Topoi",
			Confidence:   ConfidenceUnmatched,
			Status:       TopicUnmatched,
		},
	}

	triageJSON := `{"decisions":[
		{"topic_id":"t-noise-false-pos","action":"remove_noise","reason":"Administrative grading and attendance policy, not a math topic."},
		{"topic_id":"t-shorthand","action":"map","normalized_math":"Integration by parts","domains":["calc2"],"reason":"Standard calculus abbreviation."},
		{"topic_id":"t-compound","action":"split","subtopics":[
			{"title":"Product Rule","normalized_math":"Product rule for derivatives","domains":["calc1"]},
			{"title":"Quotient Rule","normalized_math":"Quotient rule for derivatives","domains":["calc1"]}
		],"reason":"Compound syllabus line covering multiple derivative rules."},
		{"topic_id":"t-ooc","action":"out_of_curriculum","reason":"Graduate algebraic geometry topic outside Mathua's curriculum."}
	]}`

	stub := &auditStubCompleter{
		triageReply: triageJSON,
		mapFn: func(reqTopics []AIMappingTopic) string {
			var mappings []AIMapping
			for _, item := range reqTopics {
				if len(item.Candidates) == 0 {
					continue
				}
				// Pick distinct candidates for split children when available.
				choice := item.Candidates[0].ID
				if strings.Contains(strings.ToLower(item.NormalizedMath), "quotient") {
					for _, c := range item.Candidates {
						if strings.Contains(strings.ToLower(c.Label), "quotient") || strings.Contains(c.ID, "quotient") {
							choice = c.ID
							break
						}
					}
				} else if strings.Contains(strings.ToLower(item.NormalizedMath), "product") {
					for _, c := range item.Candidates {
						if strings.Contains(strings.ToLower(c.Label), "product") || strings.Contains(c.ID, "product") {
							choice = c.ID
							break
						}
					}
				}
				mappings = append(mappings, AIMapping{
					TopicID:    item.TopicID,
					ConceptID:  choice,
					Confidence: "high",
					Rationale:  "Matched via normalized math phrasing.",
				})
			}
			raw, _ := json.Marshal(map[string]any{"mappings": mappings})
			return string(raw)
		},
	}

	res, err := AIAuditCourseTopics(context.Background(), stub, stub, dag, "Calculus I & II", topics, AIAuditOptions{OnlyUnplaced: false})
	if err != nil {
		t.Fatalf("AIAuditCourseTopics: %v", err)
	}
	if res.RemovedCount != 1 || res.MappedCount != 1 || res.SplitCount != 1 || res.SplitCreatedCount != 2 || res.OutOfCurriculumCount != 1 {
		t.Fatalf("unexpected audit counts: %+v", res)
	}
	if len(res.Topics) != 6 {
		t.Fatalf("expected 6 topics after splitting 1 into 2, got %d", len(res.Topics))
	}

	var confirmedOK, noiseRemoved, shorthandMapped, oocLabeled bool
	splitChildren := 0
	for _, topic := range res.Topics {
		switch {
		case topic.ID == "t-confirmed":
			confirmedOK = topic.StudentConfirmed && topic.Status == TopicConfirmed
		case topic.ID == "t-noise-false-pos":
			noiseRemoved = topic.Status == TopicRejected && strings.HasPrefix(topic.Rationale, AICleanupRationalePrefix)
		case topic.ID == "t-shorthand":
			shorthandMapped = topic.ConceptID != "" && topic.Status == TopicSuggested && !topic.StudentConfirmed
		case topic.ID == "t-ooc":
			oocLabeled = topic.ConceptID == "" && topic.Status == TopicUnmatched && strings.HasPrefix(topic.Rationale, OutOfCurriculumPrefix)
		case strings.HasPrefix(topic.Evidence, "Split from: Product, Quotient"):
			if topic.ConceptID != "" && topic.Status == TopicSuggested && !topic.StudentConfirmed {
				splitChildren++
			}
		}
	}
	if !confirmedOK || !noiseRemoved || !shorthandMapped || !oocLabeled || splitChildren != 2 {
		t.Fatalf("verification failed: confirmed=%v noise=%v shorthand=%v ooc=%v split=%d topics=%+v",
			confirmedOK, noiseRemoved, shorthandMapped, oocLabeled, splitChildren, res.Topics)
	}
}

func TestDigestTruncatesOversizedPageInsteadOfSkippingPage2(t *testing.T) {
	p1 := PageText{Page: 1, Text: "COURSE COVER\n" + strings.Repeat("Introductory blurb line.\n", 260)}
	p2 := PageText{Page: 2, Text: "Weekly Schedule\nWeek 1: Limits and Continuity\nWeek 2: Derivatives\n" + strings.Repeat("Topic details.\n", 200)}
	digest := BuildStructuralDigest([]PageText{p1, p2}, DigestMaxChars)
	if !strings.Contains(digest, "=== PAGE 1 ===") || !strings.Contains(digest, "=== PAGE 2 ===") {
		t.Fatalf("expected both PAGE 1 and PAGE 2 in digest, got len=%d pages=%v", len(digest), digestPageOrder(digest))
	}
	if !strings.Contains(digest, "Weekly Schedule") {
		t.Fatalf("expected PAGE 2 Weekly Schedule to survive truncation")
	}
}

func TestMergeAIExtractionMetaReplacesGarbledOCRAndCopyrightNoise(t *testing.T) {
	meta := CourseMeta{
		Title:       Field{Value: "EFNGINFERING", Status: StatusInferred, Source: "p.1"},
		CourseCode:  Field{Value: "RG21", Status: StatusExplicit, Source: "p.3"},
		Description: Field{Value: "may be liable to criminal prosecution and civil claims for damages.", Status: StatusInferred, Source: "p.3"},
	}
	mergeAIExtractionMeta(&meta, AIExtraction{
		CourseTitle: "Advanced Engineering Mathematics",
		CourseCode:  "",
		Institution: "Coventry University",
	})
	if meta.Title.Value != "Advanced Engineering Mathematics" {
		t.Fatalf("Title = %q, want Advanced Engineering Mathematics", meta.Title.Value)
	}
	if meta.CourseCode.Value != "" || meta.CourseCode.Status != StatusMissing {
		t.Fatalf("false postal code RG21 should be cleared, got %+v", meta.CourseCode)
	}
	if meta.Description.Value != "" {
		t.Fatalf("copyright boilerplate description should be cleared, got %+v", meta.Description)
	}
	if meta.Institution.Value != "Coventry University" {
		t.Fatalf("Institution = %q, want Coventry University", meta.Institution.Value)
	}
}

func TestAIAuditAssignsUnitsAndRepairsMetadata(t *testing.T) {
	dag := mustLoadDAG(t)
	meta := CourseMeta{
		Title:       Field{Value: "EFNGINFERING", Status: StatusInferred, Source: "p.1"},
		CourseCode:  Field{Value: "RG21", Status: StatusExplicit, Source: "p.3"},
		Description: Field{Value: "All rights reserved. No reproduction without written permission.", Status: StatusInferred, Source: "p.3"},
	}
	topics := []Topic{
		{ID: "t1", Name: "The Fundamental Theorem of Algebra", ConceptID: "alg.poly.fundamental_theorem", ConceptLabel: "The fundamental theorem of algebra", Confidence: ConfidenceHigh, Status: TopicSuggested},
		{ID: "t2", Name: "Laplace transforms", ConceptID: "ode.transforms.laplace", ConceptLabel: "Laplace transforms", Confidence: ConfidenceHigh, Status: TopicSuggested},
	}
	stub := &auditStubCompleter{
		triageReply: `{
			"meta_fixes": {
				"course_title": "Advanced Engineering Mathematics",
				"clear_course_code": true,
				"institution": "Coventry University"
			},
			"decisions": [
				{"topic_id": "t1", "action": "keep", "unit": "Unit 1: Polynomial Equations"},
				{"topic_id": "t2", "action": "keep", "unit": "Unit 2: Laplace Transforms"}
			]
		}`,
	}

	res, err := AIAuditCourseTopics(context.Background(), stub, stub, dag, meta.Title.Value, topics, AIAuditOptions{
		CurrentMeta:      &meta,
		DocumentFilename: "advanced-engineering-mathematics-stroud.pdf",
	})
	if err != nil {
		t.Fatalf("AIAuditCourseTopics: %v", err)
	}
	if res.UnitsAssignedCount != 2 {
		t.Fatalf("UnitsAssignedCount = %d, want 2", res.UnitsAssignedCount)
	}
	if res.Topics[0].Parent != "Unit 1: Polynomial Equations" || res.Topics[1].Parent != "Unit 2: Laplace Transforms" {
		t.Fatalf("unexpected assigned units: %+v", res.Topics)
	}
	if !ApplyAIAuditMetaFixes(&meta, res.MetaFixes) {
		t.Fatal("expected ApplyAIAuditMetaFixes to report meta changes")
	}
	if meta.Title.Value != "Advanced Engineering Mathematics" || meta.CourseCode.Value != "" || meta.Description.Value != "" {
		t.Fatalf("unexpected repaired meta: %+v", meta)
	}
}
