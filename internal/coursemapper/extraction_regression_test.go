package coursemapper

import (
	"strings"
	"testing"
)

// These tests pin the artefact handling that the Stage 2 work package
// requires. Each one reproduces a real document defect rather than testing a
// helper in isolation.

func TestExtractPDFJoinsHyphenatedDescription(t *testing.T) {
	page := newEvalPDFPage()
	page.text("MATH 220 Linear Algebra", 16)
	page.text("Course description", 13)
	page.text("This course covers differen-", 11)
	page.text("tiation and integration in one variable.", 11)
	page.heading("Topics", 13)
	page.text("- Vector spaces", 11)
	page.text("- Linear transformations", 11)
	data := buildEvalPDF(t, []*evalPDFPage{page})

	doc, _, err := Extract(data, 50)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if !strings.Contains(doc.Meta.Description.Value, "differentiation and integration") {
		t.Fatalf("hyphenated word was not joined: %q", doc.Meta.Description.Value)
	}
	if strings.Contains(doc.Meta.Description.Value, "- tiation") {
		t.Fatalf("the hyphen was preserved in the description: %q", doc.Meta.Description.Value)
	}
}

func TestExtractPDFDropsRepeatedCopyrightHeader(t *testing.T) {
	first := newEvalPDFPage()
	first.text("Copyright 2026 Example University", 9)
	first.text("MATH 220 Linear Algebra", 16)
	first.heading("Topics", 13)
	first.text("- Vector spaces", 11)
	first.text("- Eigenvalues", 11)
	second := newEvalPDFPage()
	second.text("Copyright 2026 Example University", 9)
	second.heading("Topics", 13)
	second.text("- Inner products", 11)
	data := buildEvalPDF(t, []*evalPDFPage{first, second})

	doc, _, err := Extract(data, 50)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	for _, section := range doc.Sections {
		if strings.Contains(section.Text, "Copyright 2026") {
			t.Fatalf("repeated header survived filtering: %+v", section)
		}
	}
	if len(doc.Topics) != 3 {
		t.Fatalf("expected 3 topics, got %d: %+v", len(doc.Topics), doc.Topics)
	}
}

func TestExtractDOCXFoldsLigaturesAndRejectsDuplicateTopics(t *testing.T) {
	elems := []evalDOCXElem{
		{Kind: "heading", Text: "Abstract Algebra", Level: 1},
		{Kind: "para", Text: "Course: MATH 350"},
		{Kind: "heading", Text: "Topics", Level: 2},
		{Kind: "bullet", Text: "Classiﬁcation of ﬁnite groups"},
		{Kind: "bullet", Text: "Classiﬁcation of ﬁnite groups"},
		{Kind: "bullet", Text: "Group actions"},
	}
	data := buildEvalDOCX(t, elems)

	doc, _, err := Extract(data, 50)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(doc.Topics) != 2 {
		t.Fatalf("expected 2 deduplicated topics, got %d: %+v", len(doc.Topics), doc.Topics)
	}
	if doc.Topics[0].Name != "Classification of finite groups" {
		t.Fatalf("ligature was not folded: %q", doc.Topics[0].Name)
	}
}

func TestExtractDOCXKeepsScheduleAndAssessmentRowsApart(t *testing.T) {
	elems := []evalDOCXElem{
		{Kind: "heading", Text: "Numerical Analysis", Level: 1},
		{Kind: "para", Text: "Course: MATH 360"},
		{Kind: "heading", Text: "Weekly schedule", Level: 2},
		{Kind: "table", Cells: []string{"Week|Topic", "1|Root finding", "2|Interpolation"}},
		{Kind: "heading", Text: "Assessment", Level: 2},
		{Kind: "table", Cells: []string{"Component|Weight|Date", "Homework|20%|Weekly", "Final exam|40%|December 15, 2026"}},
	}
	data := buildEvalDOCX(t, elems)

	doc, _, err := Extract(data, 50)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	names := map[string]bool{}
	for _, topic := range doc.Topics {
		names[strings.ToLower(topic.Name)] = true
	}
	for _, want := range []string{"root finding", "interpolation"} {
		if !names[want] {
			t.Fatalf("schedule topic %q missing from %+v", want, doc.Topics)
		}
	}
	if names["component"] || names["homework"] || names["final exam"] {
		t.Fatalf("assessment rows leaked into topics: %+v", doc.Topics)
	}
	if len(doc.Meta.AssessmentItems) != 2 {
		t.Fatalf("expected 2 assessment items, got %d: %+v", len(doc.Meta.AssessmentItems), doc.Meta.AssessmentItems)
	}
	if len(doc.Meta.Schedule) != 2 {
		t.Fatalf("expected 2 schedule rows, got %d: %+v", len(doc.Meta.Schedule), doc.Meta.Schedule)
	}
}

func TestExtractEmptyDocumentReturnsNoConcepts(t *testing.T) {
	page := newEvalPDFPage()
	page.text("Office hours: Monday 10:00", 11)
	page.text("Email the instructor for an appointment.", 11)
	data := buildEvalPDF(t, []*evalPDFPage{page})

	doc, _, err := Extract(data, 50)
	if err != nil {
		t.Fatalf("readable PDF without topics must not hard-fail, got: %v", err)
	}
	if len(doc.Topics) != 0 {
		t.Fatalf("expected 0 Direction A topics, got %d", len(doc.Topics))
	}
	mapper := NewMapper(mustLoadDAG(t))
	mapped := mapper.MapDocument(doc)
	if len(mapped) != 0 {
		t.Fatalf("expected 0 mapped topics, got %d", len(mapped))
	}
	if doc.Origin != OriginEmpty || doc.EmptyReason != EmptyReasonNoConcepts {
		t.Fatalf("expected origin=empty empty_reason=no_concepts, got %q/%q", doc.Origin, doc.EmptyReason)
	}
}

func TestExtractScannedPDFReportsNoTextAndNeedsOCR(t *testing.T) {
	data := buildEvalPDF(t, []*evalPDFPage{newEvalPDFPage()})

	doc, _, err := Extract(data, 50)
	if err != nil {
		t.Fatalf("image-only PDF must return empty document instead of error, got: %v", err)
	}
	if doc == nil || !doc.NeedsOCR {
		t.Fatalf("the document must carry NeedsOCR, got %+v", doc)
	}
	if doc.Origin != OriginEmpty || doc.EmptyReason != EmptyReasonNoText {
		t.Fatalf("expected origin=empty empty_reason=no_text, got %q/%q", doc.Origin, doc.EmptyReason)
	}
}

func TestNormaliseUnicodeFoldsLigaturesAndDashes(t *testing.T) {
	cases := map[string]string{
		"ﬁnal ﬂow":           "final flow",
		"diﬀerent ﬃcient":    "different fficient",
		"a\u00a0b":           "a b",
		"1\u20132":           "1-2",
		"\u2212x":            "-x",
		"\u201cquoted\u201d": "\"quoted\"",
	}
	for in, want := range cases {
		if got := normaliseUnicode(in); got != want {
			t.Errorf("normaliseUnicode(%q) = %q, want %q", in, got, want)
		}
	}
}
