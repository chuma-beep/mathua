package coursemapper

import (
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/extract"
)

func TestFromExtractionCitesEveryPageWithItsVersion(t *testing.T) {
	pages := []extract.Page{
		{Number: 1, Ordinal: 1, Heading: "Week 1", Text: "Limits and continuity.", SHA256: strings.Repeat("a", 64)},
		{Number: 2, Ordinal: 2, Text: "Derivatives.\n\nRules of differentiation.", SHA256: strings.Repeat("b", 64)},
	}
	doc, err := FromExtraction(Source{
		DocumentID:        "doc-1",
		DocumentName:      "syllabus.pdf",
		ContentType:       "application/pdf",
		ExtractionVersion: 3,
		Algorithm:         "mathua-extract/1",
	}, pages)
	if err != nil {
		t.Fatal(err)
	}
	if doc.PageCount != 2 || len(doc.Topics) != 2 || len(doc.Sections) != 2 {
		t.Fatalf("document: %+v", doc)
	}
	if got := doc.Topics[0].SourceLocation; got != "p.1 \u00b7 Week 1 \u00b7 v3" {
		t.Fatalf("first citation = %q", got)
	}
	if got := doc.Topics[1].SourceLocation; got != "p.2 \u00b7 v3" {
		t.Fatalf("second citation = %q", got)
	}
	if doc.Topics[1].Name != "Derivatives." {
		t.Fatalf("second topic name = %q", doc.Topics[1].Name)
	}
	if doc.Meta.Title.Value != "Week 1" {
		t.Fatalf("title = %q", doc.Meta.Title.Value)
	}
	if doc.Sections[0].Page != 1 || doc.Sections[0].Level != 1 {
		t.Fatalf("section = %+v", doc.Sections[0])
	}
}

func TestFromExtractionWithoutHeadingsUsesSectionsAndVersion(t *testing.T) {
	pages := []extract.Page{
		{Ordinal: 1, Text: "Limits"},
		{Ordinal: 2, Text: "Derivatives"},
	}
	doc, err := FromExtraction(Source{DocumentName: "notes.md", ExtractionVersion: 1}, pages)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Topics[0].SourceLocation; got != "section 1 \u00b7 v1" {
		t.Fatalf("citation = %q", got)
	}
	if doc.Meta.Title.Value != "notes" {
		t.Fatalf("title = %q", doc.Meta.Title.Value)
	}
}

func TestFromExtractionWithoutVersionOmitsTheSuffix(t *testing.T) {
	doc, err := FromExtraction(Source{DocumentName: "notes.md"}, []extract.Page{{Number: 4, Ordinal: 1, Text: "Vectors"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Topics[0].SourceLocation; got != "p.4" {
		t.Fatalf("citation = %q", got)
	}
}

func TestFromExtractionRejectsAnEmptyExtraction(t *testing.T) {
	if _, err := FromExtraction(Source{DocumentName: "empty.pdf"}, nil); err != ErrNoTopics {
		t.Fatalf("error = %v, want ErrNoTopics", err)
	}
	if _, err := FromExtraction(Source{DocumentName: "blank.pdf"}, []extract.Page{{Number: 1, Ordinal: 1, Text: "   "}}); err != ErrNoTopics {
		t.Fatalf("blank extraction = %v, want ErrNoTopics", err)
	}
}

func TestFromExtractionMultiPageBookFallsThroughToMentionsAndRejectsWeakOverlaps(t *testing.T) {
	pages := []extract.Page{
		{Number: 1, Ordinal: 1, Text: "MTH 103\nELEMENTARY MATHEMATICS III\nNational Open University of Nigeria"},
		{Number: 2, Ordinal: 2, Text: "Course Developer/Writers Dr. Ajibola S.O National Open University of Nigeria Lagos"},
		{Number: 3, Ordinal: 3, Text: "UNIT 1\nWe study vector addition and scalar multiplication in three dimensions. Vector addition satisfies commutativity and associativity."},
		{Number: 4, Ordinal: 4, Text: "UNIT 2\nThe dot product of two vectors measures projection and angle. We compute the dot product in worked examples."},
		{Number: 5, Ordinal: 5, Text: "UNIT 3\nThe cross product produces a vector orthogonal to both factors. Practice computing the cross product in R^3."},
		{Number: 6, Ordinal: 6, Text: "UNIT 4\nWe evaluate definite integrals and derivatives of vector functions. Definite integrals give displacement from velocity."},
	}
	doc, err := FromExtraction(Source{
		DocumentID:        "doc-mth103",
		DocumentName:      "MTH103.pdf",
		ContentType:       "application/pdf",
		ExtractionVersion: 1,
		Algorithm:         "mathua-extract/1",
	}, pages)
	if err != nil {
		t.Fatalf("FromExtraction: %v", err)
	}
	if doc.Origin != "" || len(doc.Topics) != 0 {
		t.Fatalf("expected multi-page book without outline to defer to Direction B, got origin=%q topics=%d", doc.Origin, len(doc.Topics))
	}

	m := NewMapper(mustLoadDAG(t))
	// Direct regression checks for single weak-word false positives.
	authorTopic := m.MapTopic(ExtractedTopic{
		ID:   "a1",
		Name: "Course Developer/Writers Dr. Ajibola S.O National Open University of Nigeria",
	})
	if authorTopic.ConceptID != "" {
		t.Fatalf("author block falsely matched %q (%s)", authorTopic.ConceptLabel, authorTopic.Rationale)
	}
	unitTopic := m.MapTopic(ExtractedTopic{ID: "u1", Name: "UNIT 1"})
	if unitTopic.ConceptID != "" {
		t.Fatalf("UNIT 1 falsely matched %q (%s)", unitTopic.ConceptLabel, unitTopic.Rationale)
	}
	// Legitimate exact titles must still match at high confidence.
	realUnitVec := m.MapTopic(ExtractedTopic{ID: "u2", Name: "Unit vectors"})
	if realUnitVec.ConceptID == "" {
		t.Fatalf("expected 'Unit vectors' to still match a canonical concept")
	}

	mapped := m.MapDocument(doc)
	if doc.Origin != OriginMentions {
		t.Fatalf("expected OriginMentions after MapDocument, got %q", doc.Origin)
	}
	if len(mapped) < 2 {
		t.Fatalf("expected real concepts from Direction B, got %+v", mapped)
	}
	for _, topic := range mapped {
		if strings.EqualFold(topic.ConceptLabel, "Open balls") {
			t.Fatalf("unexpected false positive 'Open balls' in mapped topics: %+v", mapped)
		}
	}
}
