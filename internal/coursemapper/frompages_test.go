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
