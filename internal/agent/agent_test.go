package agent

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeLibrary struct {
	documents []DocumentSummary
	pages     map[string]*ExtractionView
	seen      []string
	err       error
}

func (f *fakeLibrary) Documents(_ context.Context, studentID string, limit int) ([]DocumentSummary, error) {
	f.seen = append(f.seen, "list:"+studentID)
	if f.err != nil {
		return nil, f.err
	}
	if len(f.documents) > limit {
		return f.documents[:limit], nil
	}
	return f.documents, nil
}

func (f *fakeLibrary) Extraction(_ context.Context, studentID, documentID string) (*ExtractionView, error) {
	f.seen = append(f.seen, "read:"+studentID+":"+documentID)
	if f.err != nil {
		return nil, f.err
	}
	return f.pages[documentID], nil
}

func newTestRegistry(t *testing.T, library Library) *Registry {
	t.Helper()
	tools, err := NewLibraryTools(library)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := NewRegistry(tools...)
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func twoPageLibrary() *fakeLibrary {
	return &fakeLibrary{
		documents: []DocumentSummary{
			{ID: "doc-1", Name: "syllabus.pdf", ContentType: "application/pdf", ExtractionVersion: "v1"},
			{ID: "doc-2", Name: "notes.md", ContentType: "text/markdown"},
		},
		pages: map[string]*ExtractionView{
			"doc-1": {
				DocumentID:   "doc-1",
				DocumentName: "syllabus.pdf",
				Version:      1,
				Algorithm:    "mathua-extract/1",
				Pages: []Page{
					{Number: 1, Ordinal: 1, Heading: "Week 1", Text: "Limits and continuity.", SHA256: "a"},
					{Number: 2, Ordinal: 2, Heading: "Week 2", Text: "Derivatives.", SHA256: "b"},
				},
			},
		},
	}
}

// TestRegistryRefusesWhatTheModelInvents is the boundary the whole phase rests
// on: an allowlisted name runs, anything else fails before an implementation is
// reached, and a call without a learner never runs at all.
func TestRegistryRefusesWhatTheModelInvents(t *testing.T) {
	library := twoPageLibrary()
	registry := newTestRegistry(t, library)

	if _, err := registry.Run(context.Background(), "documents.delete", Call{StudentID: "s1"}); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unknown tool = %v", err)
	}
	if _, err := registry.Run(context.Background(), "documents.list", Call{}); !errors.Is(err, ErrUnauthorised) {
		t.Fatalf("missing learner = %v", err)
	}
	if len(library.seen) != 0 {
		t.Fatalf("the library was reached for a refused call: %v", library.seen)
	}

	info := registry.Describe()
	if len(info) != 2 || info[0].Name != "documents.list" || info[1].Name != "documents.pages" {
		t.Fatalf("catalogue = %+v", info)
	}
}

func TestListDocumentsReportsVersionAndUsesTheSessionLearner(t *testing.T) {
	library := twoPageLibrary()
	registry := newTestRegistry(t, library)

	result, err := registry.Run(context.Background(), "documents.list", Call{StudentID: "s1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"syllabus.pdf", "id doc-1", "text read: v1", "notes.md", "not read yet"} {
		if !strings.Contains(result.Content, want) {
			t.Fatalf("content is missing %q:\n%s", want, result.Content)
		}
	}
	if len(result.Citations) != 0 {
		t.Fatalf("a list produced citations: %+v", result.Citations)
	}
	if len(library.seen) != 1 || library.seen[0] != "list:s1" {
		t.Fatalf("library calls = %v", library.seen)
	}
}

func TestReadPagesCarriesACitationPerPage(t *testing.T) {
	library := twoPageLibrary()
	registry := newTestRegistry(t, library)

	result, err := registry.Run(context.Background(), "documents.pages", Call{
		StudentID: "s1",
		Args:      map[string]any{"document_id": "doc-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Content, "Limits and continuity.") || !strings.Contains(result.Content, "Week 2") {
		t.Fatalf("content = %s", result.Content)
	}
	if len(result.Citations) != 2 {
		t.Fatalf("citations = %+v", result.Citations)
	}
	first := result.Citations[0]
	if first.DocumentID != "doc-1" || first.DocumentName != "syllabus.pdf" || first.ExtractionVersion != 1 ||
		first.Page != 1 || first.Ordinal != 1 || first.Heading != "Week 1" || first.SHA256 != "a" {
		t.Fatalf("first citation = %+v", first)
	}
	if len(library.seen) != 1 || library.seen[0] != "read:s1:doc-1" {
		t.Fatalf("library calls = %v", library.seen)
	}
}

func TestReadPagesStartAndBounds(t *testing.T) {
	library := twoPageLibrary()
	registry := newTestRegistry(t, library)

	result, err := registry.Run(context.Background(), "documents.pages", Call{
		StudentID: "s1",
		Args:      map[string]any{"document_id": "doc-1", "start": float64(2)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Citations) != 1 || result.Citations[0].Ordinal != 2 {
		t.Fatalf("start page citations = %+v", result.Citations)
	}
	if strings.Contains(result.Content, "Limits and continuity.") {
		t.Fatalf("start did not skip page 1:\n%s", result.Content)
	}

	for _, args := range []map[string]any{
		{"document_id": "doc-1", "start": 0},
		{"document_id": "doc-1", "start": 9},
		{"document_id": "../../etc/passwd"},
		{"document_id": "doc-1", "page": 1},
		{},
	} {
		if _, err := registry.Run(context.Background(), "documents.pages", Call{StudentID: "s1", Args: args}); !errors.Is(err, ErrInvalidArgs) {
			t.Errorf("args %+v = %v, want ErrInvalidArgs", args, err)
		}
	}
}

func TestReadPagesWithoutTextSaysSoInsteadOfEmpty(t *testing.T) {
	library := twoPageLibrary()
	registry := newTestRegistry(t, library)

	result, err := registry.Run(context.Background(), "documents.pages", Call{
		StudentID: "s1",
		Args:      map[string]any{"document_id": "doc-2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Citations) != 0 || !strings.Contains(result.Content, "no recorded text") {
		t.Fatalf("result = %+v", result)
	}
}

func TestReadPagesTruncatesLongPagesAndSaysSo(t *testing.T) {
	library := twoPageLibrary()
	library.pages["doc-1"].Pages[0].Text = strings.Repeat("x", maxPageChars+50)
	registry := newTestRegistry(t, library)

	result, err := registry.Run(context.Background(), "documents.pages", Call{
		StudentID: "s1",
		Args:      map[string]any{"document_id": "doc-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Truncated {
		t.Fatal("a truncated page was not reported")
	}
	// The header line contains the word "extraction", so count the repeated
	// filler rather than every letter x.
	if strings.Count(result.Content, "x") > maxPageChars+8 {
		t.Fatalf("the tool returned more than the page cap: %d", strings.Count(result.Content, "x"))
	}
}

func TestNewRegistryRejectsDuplicatesAndNil(t *testing.T) {
	library := twoPageLibrary()
	tools, err := NewLibraryTools(library)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewRegistry(tools[0], tools[0]); err == nil {
		t.Fatal("a duplicate tool was accepted")
	}
	if _, err := NewRegistry(nil); err == nil {
		t.Fatal("a nil tool was accepted")
	}
}
