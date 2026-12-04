package coursemapper

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/scheduler"
)

func docxBytes(t *testing.T, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	add("[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"></Types>`)
	add("word/document.xml", body)
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestExtractDOCXPReservesHeadingsAndTables(t *testing.T) {
	body := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Linear Algebra</w:t></w:r></w:p>
<w:p><w:r><w:t>Example University</w:t></w:r></w:p>
<w:p><w:r><w:t>Course: MATH 201</w:t></w:r></w:p>
<w:p><w:r><w:t>Final exam: December 15, 2026</w:t></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="Heading2"/></w:pPr><w:r><w:t>Topics</w:t></w:r></w:p>
<w:p><w:r><w:t>- Vector spaces</w:t></w:r></w:p>
<w:p><w:r><w:t>- Eigenvalues and eigenvectors</w:t></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="Heading2"/></w:pPr><w:r><w:t>Learning outcomes</w:t></w:r></w:p>
<w:p><w:r><w:t>Compute with matrices.</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>Assessment</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>40% final</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`
	doc, ct, err := Extract(docxBytes(t, body), 200)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if !strings.Contains(ct, "wordprocessingml") {
		t.Fatalf("content type = %q", ct)
	}
	if doc.Meta.Title.Value != "Linear Algebra" || doc.Meta.Title.Status != StatusInferred {
		t.Fatalf("title = %+v", doc.Meta.Title)
	}
	if doc.Meta.CourseCode.Value != "MATH 201" || doc.Meta.CourseCode.Status != StatusExplicit {
		t.Fatalf("course code = %+v", doc.Meta.CourseCode)
	}
	if doc.Meta.ExamDate.Value == "" || doc.Meta.ExamDate.Status != StatusExplicit {
		t.Fatalf("exam date = %+v", doc.Meta.ExamDate)
	}
	if doc.Meta.Institution.Status != StatusExplicit {
		t.Fatalf("institution = %+v", doc.Meta.Institution)
	}
	names := map[string]bool{}
	for _, topic := range doc.Topics {
		names[topic.Name] = true
	}
	if !names["Vector spaces"] || !names["Eigenvalues and eigenvectors"] {
		t.Fatalf("topics = %+v", doc.Topics)
	}
	if names["Topics"] || names["Learning outcomes"] {
		t.Fatalf("administrative heading became a topic: %+v", doc.Topics)
	}
	foundTable := false
	for _, s := range doc.Sections {
		if strings.Contains(s.Text, "Assessment") && strings.Contains(s.Text, "40% final") {
			foundTable = true
		}
	}
	if !foundTable {
		t.Fatalf("table row was not preserved: %+v", doc.Sections)
	}
}

func TestExtractRejectsMacroAndUnsupported(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("word/vbaProject.bin")
	_, _ = w.Write([]byte("macro"))
	_ = zw.Close()
	if _, _, err := Extract(buf.Bytes(), 200); err == nil {
		t.Fatal("macro-enabled DOCX was accepted")
	}
	if _, _, err := Extract([]byte{0x00, 0x01, 0x02, 0x03, 0xFF}, 200); err == nil {
		t.Fatal("unsupported binary bytes were accepted")
	}
}

func testDAG(t *testing.T) *concepts.DAG {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "linalg.vector.space", Label: "Vector spaces", Domain: "linear_algebra", Subdomain: "linear_algebra.vector_spaces", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
			KnowledgePoints: []concepts.KnowledgePoint{{Ordinal: 1, Title: "Definition of a vector space", Subgoals: []string{"closure under addition", "scalar multiplication"}}}},
		{ID: "linalg.matrix", Label: "Matrix operations", Domain: "linear_algebra", Subdomain: "linear_algebra.matrices", GradingType: "numeric", Prerequisites: []string{"linalg.vector.space"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
			KnowledgePoints: []concepts.KnowledgePoint{{Ordinal: 1, Title: "Matrix addition", Subgoals: []string{"add entrywise"}}}},
	})
	if err != nil {
		t.Fatalf("build DAG: %v", err)
	}
	return d
}

func TestMapperMapsExactTopicAndLeavesUnknownUnmatched(t *testing.T) {
	mapper := NewMapper(testDAG(t))
	topics := mapper.MapDocument(&ExtractedDocument{Topics: []ExtractedTopic{
		{ID: "t1", Name: "Vector spaces", SourceLocation: "page 1"},
		{ID: "t2", Name: "Underwater basket weaving", SourceLocation: "page 2"},
	}})
	if len(topics) != 2 {
		t.Fatalf("topics = %+v", topics)
	}
	if topics[0].ConceptID != "linalg.vector.space" || topics[0].Confidence == ConfidenceUnmatched {
		t.Fatalf("vector spaces mapping = %+v", topics[0])
	}
	if topics[1].ConceptID != "" || topics[1].Confidence != ConfidenceUnmatched || topics[1].Status != TopicUnmatched {
		t.Fatalf("unknown topic was forced: %+v", topics[1])
	}
}

func TestPlanRespectsPrerequisitesAndPreservesCompletedWork(t *testing.T) {
	dag := testDAG(t)
	cmap := &CourseMap{
		Topics: []Topic{{ID: "t1", Name: "Matrix operations", ConceptID: "linalg.matrix", Status: TopicConfirmed}},
	}
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	plan := BuildPlan(PlanInput{
		DAG:          dag,
		Map:          cmap,
		Snapshots:    map[string]*scheduler.ConceptSnapshot{},
		Now:          now,
		DailyMinutes: 30,
		ExamDate:     "2026-12-15",
	})
	kinds := map[string]PlanItemKind{}
	for _, item := range plan.Items {
		kinds[item.ConceptID] = item.Kind
	}
	if kinds["linalg.vector.space"] != PlanLearn {
		t.Fatalf("prerequisite was not scheduled first: %+v", plan.Items)
	}
	for _, item := range plan.Items {
		if item.ConceptID == "linalg.matrix" && item.PrerequisiteStatus != "missing_prerequisites" {
			t.Fatalf("dependent concept was not blocked before its prerequisite: %+v", item)
		}
	}
	masteredAt := now.Add(-time.Hour)
	plan = BuildPlan(PlanInput{
		DAG: dag,
		Map: cmap,
		Snapshots: map[string]*scheduler.ConceptSnapshot{
			"linalg.vector.space": {Status: mastery.StatusMastered, MasteredAt: masteredAt, LastAttempted: masteredAt},
			"linalg.matrix":       {Status: mastery.StatusMastered, MasteredAt: masteredAt, LastAttempted: masteredAt},
		},
		Now:          now,
		DailyMinutes: 30,
		ExamDate:     "2026-12-15",
		Previous: []PlanItem{{
			ID: "old", ConceptID: "linalg.matrix", Kind: PlanPractice, CompletedAt: &masteredAt,
		}},
	})
	foundCompleted := false
	for _, item := range plan.Items {
		if item.ConceptID == "linalg.matrix" && item.CompletedAt != nil {
			foundCompleted = true
		}
	}
	if !foundCompleted {
		t.Fatalf("completed work was not preserved: %+v", plan.Items)
	}
}

func TestReadinessNeverInventsEvidence(t *testing.T) {
	dag := testDAG(t)
	cmap := &CourseMap{Topics: []Topic{{ID: "t1", Name: "Vector spaces", ConceptID: "linalg.vector.space", Status: TopicConfirmed}}}
	r := ReadinessFor(PlanInput{DAG: dag, Map: cmap, Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: time.Now()}, nil)
	if r.EvidenceSufficient || r.Level != "insufficient_evidence" {
		t.Fatalf("readiness without evidence = %+v", r)
	}
	if r.CoveragePercent != 100 || r.MasteryPercent != 0 {
		t.Fatalf("coverage and mastery were conflated: %+v", r)
	}
}

func TestMinimalPDFExtractsText(t *testing.T) {
	data := minimalPDF("Linear Algebra|MATH 201|Vector spaces")
	doc, ct, err := Extract(data, 10)
	if !strings.Contains(ct, "pdf") {
		t.Fatalf("content type = %q", ct)
	}
	if err != nil && !errors.Is(err, ErrNoTopics) {
		t.Fatalf("PDF extraction: %v", err)
	}
	if doc == nil || len(doc.Sections) == 0 {
		t.Fatalf("PDF text was not read: %+v", doc)
	}
}

func minimalPDF(text string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, 6)
	obj := func(n int, body string) {
		offsets[n] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", n, body)
	}
	obj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	obj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	obj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>")
	lines := strings.Split(text, "|")
	var streamText strings.Builder
	streamText.WriteString("BT /F1 12 Tf 72 720 Td ")
	for i, line := range lines {
		if i > 0 {
			streamText.WriteString(" T* ")
		}
		streamText.WriteString(fmt.Sprintf("(%s) Tj", line))
	}
	streamText.WriteString(" ET")
	stream := streamText.String()
	obj(4, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	obj(5, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 6\n0000000000 65535 f \n")
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return b.Bytes()
}

func planDAG(t *testing.T) *concepts.DAG {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "a", Label: "Concept A", Domain: "d", Subdomain: "d.a", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "b", Label: "Concept B", Domain: "d", Subdomain: "d.b", Prerequisites: []string{"a"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "c", Label: "Concept C", Domain: "d", Subdomain: "d.c", Prerequisites: []string{"b"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatalf("build plan DAG: %v", err)
	}
	return d
}

func flatPlanDAG(t *testing.T) *concepts.DAG {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "a", Label: "Concept A", Domain: "d", Subdomain: "d.a", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "b", Label: "Concept B", Domain: "d", Subdomain: "d.b", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "c", Label: "Concept C", Domain: "d", Subdomain: "d.c", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatalf("build flat plan DAG: %v", err)
	}
	return d
}

func fixedPlanNow() time.Time {
	return time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
}

func confirmedTopic(id, conceptID string) Topic {
	return Topic{ID: id, Name: conceptID, ConceptID: conceptID, Status: TopicConfirmed}
}

func TestPlanSplitsOversizedItemsInsteadOfLooping(t *testing.T) {
	dag := planDAG(t)
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: fixedPlanNow(),
		DailyMinutes: 15, ExamDate: "2026-12-15",
	})
	var parts []PlanItem
	for _, item := range plan.Items {
		if item.ConceptID == "a" {
			parts = append(parts, item)
		}
	}
	if len(parts) != 2 || parts[0].Part != 1 || parts[0].Parts != 2 || parts[0].Minutes != 15 || parts[1].Part != 2 || parts[1].Minutes != 10 {
		t.Fatalf("oversized split = %+v", parts)
	}
	if plan.Feasibility.Status != "feasible" && plan.Feasibility.Status != "feasible_with_warnings" {
		t.Fatalf("unexpected feasibility: %+v", plan.Feasibility)
	}
}

func TestPlanExactBudgetAndShorterWorkStayInOnePart(t *testing.T) {
	dag := planDAG(t)
	now := fixedPlanNow()
	due := now.Add(-time.Hour)
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{
			"a": {Status: mastery.StatusMastered, LastReviewed: now.Add(-24 * time.Hour), NextReviewDue: &due},
		},
		Now: now, DailyMinutes: 12, ExamDate: "2026-12-15",
	})
	var review *PlanItem
	for i := range plan.Items {
		if plan.Items[i].Kind == PlanReview {
			review = &plan.Items[i]
		}
	}
	if review == nil || review.Parts != 1 || review.Minutes != 12 {
		t.Fatalf("review item = %+v", review)
	}
}

func TestPlanMultipleOversizedItemsAndLargeItemCount(t *testing.T) {
	dag := flatPlanDAG(t)
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a"), confirmedTopic("t2", "b"), confirmedTopic("t3", "c")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: fixedPlanNow(),
		DailyMinutes: 15, ExamDate: "2026-12-31",
	})
	if plan.Summary.TotalItems < 3 {
		t.Fatalf("large plan = %+v", plan.Summary)
	}
	for _, item := range plan.Items {
		if item.Minutes > 15 {
			t.Fatalf("part exceeds daily budget: %+v", item)
		}
	}
}

func TestPlanDeadlineFeasibilityReservesExamDay(t *testing.T) {
	dag := flatPlanDAG(t)
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a"), confirmedTopic("t2", "b"), confirmedTopic("t3", "c")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: fixedPlanNow(),
		DailyMinutes: 30, ExamDate: "2026-11-29",
	})
	if plan.Feasibility.Status != "infeasible" {
		t.Fatalf("feasibility = %+v", plan.Feasibility)
	}
	for _, item := range plan.Items {
		if item.TargetDate == "2026-11-29" {
			t.Fatalf("new acquisition scheduled on exam day: %+v", item)
		}
	}
	unscheduled := 0
	for _, item := range plan.Items {
		if item.TargetDate == "" && item.PrerequisiteStatus != "missing_prerequisites" {
			unscheduled++
			if item.UnscheduledReason == "" {
				t.Fatalf("unscheduled item has no reason: %+v", item)
			}
		}
	}
	if unscheduled == 0 {
		t.Fatalf("no unscheduled workload in an infeasible plan: %+v", plan.Items)
	}
}

func TestPlanNoDeadlineAndExamToday(t *testing.T) {
	dag := planDAG(t)
	noDeadline := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: fixedPlanNow(), DailyMinutes: 30,
	})
	if noDeadline.Feasibility.Status != "no_deadline" {
		t.Fatalf("no deadline = %+v", noDeadline.Feasibility)
	}
	today := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: fixedPlanNow(), DailyMinutes: 30, ExamDate: "2026-11-28",
	})
	if today.Feasibility.Status != "infeasible" {
		t.Fatalf("exam today = %+v", today.Feasibility)
	}
}

func TestCompletedAcquisitionDoesNotHideDueReview(t *testing.T) {
	dag := planDAG(t)
	now := fixedPlanNow()
	due := now.Add(-time.Hour)
	completed := now.Add(-24 * time.Hour)
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{
			"a": {Status: mastery.StatusMastered, MasteredAt: completed, LastReviewed: completed, NextReviewDue: &due},
		},
		Now: now, DailyMinutes: 30, ExamDate: "2026-12-15",
		Previous: []PlanItem{{ConceptID: "a", Kind: PlanLearn, CompletedAt: &completed}},
	})
	var completedAcq, review int
	for _, item := range plan.Items {
		if item.CompletedAt != nil {
			completedAcq++
		}
		if item.Kind == PlanReview {
			review++
		}
	}
	if completedAcq != 1 || review != 1 {
		t.Fatalf("completed acquisition or review missing: %+v", plan.Items)
	}
}

func TestFutureReviewDoesNotCreateDueReview(t *testing.T) {
	dag := planDAG(t)
	now := fixedPlanNow()
	future := now.Add(72 * time.Hour)
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{
			"a": {Status: mastery.StatusMastered, LastReviewed: now.Add(-time.Hour), NextReviewDue: &future},
		},
		Now: now, DailyMinutes: 30, ExamDate: "2026-12-15",
	})
	if plan.Summary.ReviewItems != 0 {
		t.Fatalf("future review became due: %+v", plan.Items)
	}
}

func TestApplyProgressAddsMasteryAndPrerequisiteReview(t *testing.T) {
	dag := planDAG(t)
	now := fixedPlanNow()
	plan := BuildPlan(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "b")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: now, DailyMinutes: 30, ExamDate: "2026-12-15",
	})
	masteredAt := now.Add(-time.Hour)
	due := now.Add(-time.Minute)
	applied := ApplyProgress(plan, PlanInput{
		DAG: dag,
		Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "b")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{
			"a": {Status: mastery.StatusMastered, MasteredAt: masteredAt, LastReviewed: masteredAt, NextReviewDue: &due},
			"b": {Status: mastery.StatusMastered, MasteredAt: masteredAt, LastReviewed: masteredAt},
		},
		Now: now, Today: "2026-11-28", DailyMinutes: 30, ExamDate: "2026-12-15",
	})
	var completedB, reviewA bool
	for _, item := range applied.Items {
		if item.ConceptID == "b" && item.CompletedAt != nil {
			completedB = true
		}
		if item.ConceptID == "a" && item.Kind == PlanReview {
			reviewA = true
		}
	}
	if !completedB || !reviewA {
		t.Fatalf("progress overlay = %+v", applied.Items)
	}
}

func TestReadinessRetentionWithoutMasteryIsZero(t *testing.T) {
	dag := planDAG(t)
	r := ReadinessFor(PlanInput{
		DAG: dag, Map: &CourseMap{Topics: []Topic{confirmedTopic("t1", "a")}},
		Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: fixedPlanNow(),
	}, nil)
	if r.RetentionPercent != 0 {
		t.Fatalf("retention without mastery = %d", r.RetentionPercent)
	}
}

func TestNormalizeExamDateOrdinalSuffix(t *testing.T) {
	got, err := NormalizeExamDate("December 15th, 2026")
	if err != nil || got != "2026-12-15" {
		t.Fatalf("normalize = %q %v", got, err)
	}
}

func TestApplyProgressCollapsesMasteredSplitParts(t *testing.T) {
	dag := flatPlanDAG(t)
	now := fixedPlanNow()
	plan := BuildPlan(PlanInput{DAG: dag, Map: &CourseMap{Topics: []Topic{{ID: "t1", Name: "A", ConceptID: "a", Status: TopicConfirmed}}}, Snapshots: map[string]*scheduler.ConceptSnapshot{}, Now: now, Today: "2026-11-28", DailyMinutes: 15})
	if len(plan.Items) < 2 || plan.Items[0].Parts < 2 {
		t.Fatalf("expected split plan, got %+v", plan.Items)
	}
	mastered := now.Add(-time.Hour)
	live := ApplyProgress(plan, PlanInput{DAG: dag, Map: &CourseMap{Topics: []Topic{{ID: "t1", Name: "A", ConceptID: "a", Status: TopicConfirmed}}}, Snapshots: map[string]*scheduler.ConceptSnapshot{"a": {Status: mastery.StatusMastered, MasteredAt: mastered, LastReviewed: mastered}}, Now: now, Today: "2026-11-28"})
	count := 0
	for _, item := range live.Items {
		if item.ConceptID != "a" {
			continue
		}
		count++
		if item.CompletedAt == nil || item.Part != 1 || item.Parts != 1 {
			t.Fatalf("mastered split part was not collapsed: %+v", item)
		}
	}
	if count != 1 {
		t.Fatalf("mastered split concept has %d items, want one completed record: %+v", count, live.Items)
	}
}
