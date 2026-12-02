package extractions

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extract"
)

// memoryDocuments is the record half of the library, so a test can drive the
// service without a database.
type memoryDocuments struct {
	rows map[string]documents.Document
}

func newMemoryDocuments() *memoryDocuments {
	return &memoryDocuments{rows: make(map[string]documents.Document)}
}

func (m *memoryDocuments) Create(_ context.Context, document documents.Document) (documents.Document, bool, error) {
	for _, existing := range m.rows {
		if existing.StudentID == document.StudentID && existing.Provider == document.Provider &&
			existing.ExternalID == document.ExternalID && existing.SHA256 == document.SHA256 {
			return existing, false, nil
		}
	}
	m.rows[document.ID] = document
	return document, true, nil
}

func (m *memoryDocuments) Get(_ context.Context, studentID, id string) (*documents.Document, error) {
	document, ok := m.rows[id]
	if !ok || document.StudentID != studentID {
		return nil, nil
	}
	copied := document
	return &copied, nil
}

func (m *memoryDocuments) List(_ context.Context, studentID string, limit int) ([]documents.Document, error) {
	var out []documents.Document
	for _, document := range m.rows {
		if document.StudentID == studentID {
			out = append(out, document)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func (m *memoryDocuments) Update(_ context.Context, document documents.Document) error {
	if _, ok := m.rows[document.ID]; !ok {
		return documents.ErrNotFound
	}
	m.rows[document.ID] = document
	return nil
}

func (m *memoryDocuments) DeleteSource(_ context.Context, studentID, provider, externalID string) ([]string, error) {
	var ids []string
	for id, document := range m.rows {
		if document.StudentID == studentID && document.Provider == provider && document.ExternalID == externalID {
			ids = append(ids, id)
			delete(m.rows, id)
		}
	}
	if len(ids) == 0 {
		return nil, documents.ErrNotFound
	}
	return ids, nil
}

func (m *memoryDocuments) Delete(_ context.Context, studentID, id string) error {
	document, ok := m.rows[id]
	if !ok || document.StudentID != studentID {
		return documents.ErrNotFound
	}
	delete(m.rows, id)
	return nil
}

// memoryExtractions mirrors the SQL contract: insert-only, unique per version.
type memoryExtractions struct {
	rows  map[string]Result
	order map[string][]int
}

func newMemoryExtractions() *memoryExtractions {
	return &memoryExtractions{rows: make(map[string]Result), order: make(map[string][]int)}
}

func extractionKey(documentID string, version int) string {
	return documentID + "#" + strconv.Itoa(version)
}

func (m *memoryExtractions) Insert(_ context.Context, extraction Extraction, pages []extract.Page) (Extraction, bool, error) {
	if err := Validate(extraction, pages); err != nil {
		return Extraction{}, false, err
	}
	key := extractionKey(extraction.DocumentID, extraction.Version)
	if existing, ok := m.rows[key]; ok {
		return existing.Extraction, false, nil
	}
	m.rows[key] = Result{Extraction: extraction, Pages: append([]extract.Page(nil), pages...)}
	m.order[extraction.DocumentID] = append(m.order[extraction.DocumentID], extraction.Version)
	return extraction, true, nil
}

func (m *memoryExtractions) Latest(_ context.Context, studentID, documentID string) (*Result, error) {
	versions := m.order[documentID]
	if len(versions) == 0 {
		return nil, nil
	}
	best := 0
	for _, version := range versions {
		if version > best {
			best = version
		}
	}
	if best == 0 {
		return nil, nil
	}
	result, ok := m.rows[extractionKey(documentID, best)]
	if !ok || result.Extraction.StudentID != studentID {
		return nil, nil
	}
	return &result, nil
}

func (m *memoryExtractions) Get(_ context.Context, studentID, documentID string, version int) (*Result, error) {
	result, ok := m.rows[extractionKey(documentID, version)]
	if !ok || result.Extraction.StudentID != studentID {
		return nil, nil
	}
	return &result, nil
}

func (m *memoryExtractions) List(_ context.Context, studentID, documentID string) ([]Extraction, error) {
	var out []Extraction
	for _, version := range m.order[documentID] {
		result, ok := m.rows[extractionKey(documentID, version)]
		if ok && result.Extraction.StudentID == studentID {
			out = append(out, result.Extraction)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

type fixture struct {
	library  *documents.Service
	records  *memoryDocuments
	store    *memoryExtractions
	service  *Service
	students map[string]string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	blobStore, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	records := newMemoryDocuments()
	library, err := documents.NewService(blobStore, records, documents.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	store := newMemoryExtractions()
	service, err := NewService(library, store)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{library: library, records: records, store: store, service: service, students: map[string]string{}}
}

func (f *fixture) importDocument(t *testing.T, studentID, name, body string) documents.Document {
	t.Helper()
	document, err := f.library.Import(context.Background(), documents.ImportRequest{
		StudentID: studentID,
		Source: documents.Source{
			Provider:   "drive",
			ExternalID: "file-" + name,
			Name:       name,
			ModifiedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		},
		Body: io.NopCloser(strings.NewReader(body)),
	})
	if err != nil {
		t.Fatalf("import %s: %v", name, err)
	}
	return document
}

const syllabusMarkdown = `# Syllabus

Read chapter one.

## Week 1

Limits and continuity.
`

func TestExtractRecordsACitableVersion(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)

	result, err := f.service.Extract(context.Background(), "student-a", document.ID, extract.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Extraction.Version != 1 {
		t.Fatalf("version = %d, want 1", result.Extraction.Version)
	}
	if result.Extraction.Algorithm != extract.Version {
		t.Fatalf("algorithm = %q, want %q", result.Extraction.Algorithm, extract.Version)
	}
	if result.Extraction.PageCount != 2 || len(result.Pages) != 2 {
		t.Fatalf("pages = %d/%d, want 2", result.Extraction.PageCount, len(result.Pages))
	}
	if result.Pages[0].Number != 0 {
		t.Fatalf("markdown page number = %d, want 0", result.Pages[0].Number)
	}
	if result.Pages[1].Heading != "Week 1" {
		t.Fatalf("heading = %q, want Week 1", result.Pages[1].Heading)
	}
	if result.Pages[1].Ordinal != 2 {
		t.Fatalf("ordinal = %d, want 2", result.Pages[1].Ordinal)
	}
	for _, page := range result.Pages {
		if len(page.SHA256) != 64 {
			t.Fatalf("page %d digest = %q, want 64 hex characters", page.Ordinal, page.SHA256)
		}
	}
	if len(result.Extraction.SHA256) != 64 {
		t.Fatalf("extraction digest = %q", result.Extraction.SHA256)
	}

	updated := f.records.rows[document.ID]
	if updated.ExtractionVersion != "v1" {
		t.Fatalf("document extraction version = %q, want v1", updated.ExtractionVersion)
	}
}

func TestReextractingTheSameBytesIsANoOp(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)

	first, err := f.service.Extract(context.Background(), "student-a", document.ID, extract.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.service.Extract(context.Background(), "student-a", document.ID, extract.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Extraction.ID != first.Extraction.ID {
		t.Fatalf("repeat extraction created %s, want the existing %s", second.Extraction.ID, first.Extraction.ID)
	}
	versions, err := f.service.Versions(context.Background(), "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 1 {
		t.Fatalf("versions = %d, want 1", len(versions))
	}
}

func TestANewAlgorithmAddsAVersionAndKeepsTheOldOne(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	ctx := context.Background()

	first, err := f.service.Extract(ctx, "student-a", document.ID, extract.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	// Pretend the extractor version moved on. The next run must add a version
	// rather than editing the row the first run wrote.
	key := extractionKey(document.ID, 1)
	stale := f.store.rows[key]
	stale.Extraction.Algorithm = "mathua-extract/0"
	f.store.rows[key] = stale

	second, err := f.service.Extract(ctx, "student-a", document.ID, extract.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Extraction.Version != 2 {
		t.Fatalf("second version = %d, want 2", second.Extraction.Version)
	}
	if second.Extraction.ID == first.Extraction.ID {
		t.Fatal("the second version reused the first extraction id")
	}

	original, err := f.service.Version(ctx, "student-a", document.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if original.Extraction.Algorithm != "mathua-extract/0" {
		t.Fatalf("version 1 was rewritten: algorithm = %q", original.Extraction.Algorithm)
	}
	if original.Pages[1].Text != first.Pages[1].Text {
		t.Fatal("version 1 page text changed after a second extraction")
	}

	versions, err := f.service.Versions(ctx, "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 || versions[0].Version != 2 || versions[1].Version != 1 {
		t.Fatalf("versions = %+v, want newest first [2 1]", versions)
	}

	updated := f.records.rows[document.ID]
	if updated.ExtractionVersion != "v2" {
		t.Fatalf("document points at %q, want v2", updated.ExtractionVersion)
	}
}

func TestExtractIsOwnerScoped(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	ctx := context.Background()

	if _, err := f.service.Extract(ctx, "student-b", document.ID, extract.Limits{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign extract = %v, want ErrNotFound", err)
	}
	if _, err := f.service.Extract(ctx, "student-a", "missing", extract.Limits{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing extract = %v, want ErrNotFound", err)
	}
	if _, err := f.service.Extract(ctx, "", document.ID, extract.Limits{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty student = %v, want ErrInvalid", err)
	}

	if _, err := f.service.Extract(ctx, "student-a", document.ID, extract.Limits{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Latest(ctx, "student-b", document.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign latest = %v, want ErrNotFound", err)
	}
	if _, err := f.service.Version(ctx, "student-b", document.ID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign version = %v, want ErrNotFound", err)
	}
	foreignVersions, err := f.service.Versions(ctx, "student-b", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(foreignVersions) != 0 {
		t.Fatalf("foreign versions = %+v, want none", foreignVersions)
	}
}

func TestQuarantinedBytesAreNotExtractable(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	held := f.records.rows[document.ID]
	held.State = documents.StateQuarantine
	f.records.rows[document.ID] = held

	if _, err := f.service.Extract(context.Background(), "student-a", document.ID, extract.Limits{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("quarantined extract = %v, want ErrNotFound", err)
	}
	if len(f.store.rows) != 0 {
		t.Fatalf("a quarantined document produced %d extractions", len(f.store.rows))
	}
}

func TestValidateRejectsIncompleteRows(t *testing.T) {
	pages := []extract.Page{{Ordinal: 1, SHA256: strings.Repeat("a", 64), Text: "x"}}
	cases := []Extraction{
		{StudentID: "s", DocumentID: "d", Version: 1, Algorithm: "a", SHA256: "x"},
		{ID: "i", StudentID: "s", DocumentID: "d", Version: 0, Algorithm: "a", SHA256: "x"},
		{ID: "i", StudentID: "s", DocumentID: "d", Version: 1, Algorithm: "", SHA256: "x"},
		{ID: "i", StudentID: "s", DocumentID: "d", Version: 1, Algorithm: "a", SHA256: ""},
	}
	for i, extraction := range cases {
		if err := Validate(extraction, pages); !errors.Is(err, ErrInvalid) {
			t.Errorf("validate case %d = %v, want ErrInvalid", i, err)
		}
	}
	if err := Validate(Extraction{
		ID: "i", StudentID: "s", DocumentID: "d", Version: 1, Algorithm: "a", SHA256: "x",
	}, nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("an extraction with no pages = %v, want ErrInvalid", err)
	}
	if err := Validate(Extraction{
		ID: "i", StudentID: "s", DocumentID: "d", Version: 1, Algorithm: "a", SHA256: "x",
	}, []extract.Page{{Ordinal: 0, SHA256: "x"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a page without an ordinal = %v, want ErrInvalid", err)
	}
}
