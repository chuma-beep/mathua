package agent

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/storage"
)

const syllabus = "# Week 1\n\nLimits and continuity.\n\n# Week 2\n\nDerivatives.\n"

func newServiceLibrary(t *testing.T) (*ServiceLibrary, *documents.Service, string) {
	t.Helper()
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	learner, err := store.CreateStudent("Agent Learner")
	if err != nil {
		t.Fatal(err)
	}
	blobStore, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{MaxSize: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	documentService, err := documents.NewService(blobStore, store.Documents(), documents.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	extractionService, err := extractions.NewService(documentService, store.Extractions())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := documentService.Import(context.Background(), documents.ImportRequest{
		StudentID: learner.ID,
		Source: documents.Source{
			Provider:   "google",
			ExternalID: "drive-file-1",
			Name:       "syllabus.md",
		},
		Body: io.NopCloser(strings.NewReader(syllabus)),
	}); err != nil {
		t.Fatal(err)
	}
	listed, err := documentService.List(context.Background(), learner.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 {
		t.Fatalf("imported %d documents", len(listed))
	}
	if _, err := extractionService.Extract(context.Background(), learner.ID, listed[0].ID, extract.Limits{}); err != nil {
		t.Fatal(err)
	}
	library, err := NewServiceLibrary(documentService, extractionService)
	if err != nil {
		t.Fatal(err)
	}
	return library, documentService, learner.ID
}

// TestServiceLibraryScopesAndCites exercises the adapter against the real
// services, so the gateway is not only proven against a fake that agrees with it.
func TestServiceLibraryScopesAndCites(t *testing.T) {
	library, _, studentID := newServiceLibrary(t)
	ctx := context.Background()

	listed, err := library.Documents(ctx, studentID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Name != "syllabus.md" || listed[0].ExtractionVersion != "v1" {
		t.Fatalf("documents = %+v", listed)
	}

	view, err := library.Extraction(ctx, studentID, listed[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if view == nil || view.Version != 1 || len(view.Pages) != 2 {
		t.Fatalf("extraction = %+v", view)
	}
	if view.DocumentName != "syllabus.md" || view.Pages[0].Heading != "Week 1" ||
		!strings.Contains(view.Pages[0].Text, "Limits and continuity.") || len(view.Pages[0].SHA256) != 64 {
		t.Fatalf("page = %+v", view.Pages[0])
	}

	// Another learner cannot see the document, and the distinction between "not
	// yours" and "not read yet" survives the adapter.
	if _, err := library.Extraction(ctx, "someone-else", listed[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-learner read = %v", err)
	}
	foreign, err := library.Documents(ctx, "someone-else", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(foreign) != 0 {
		t.Fatalf("cross-learner list = %+v", foreign)
	}
}

func TestServiceLibraryReportsDocumentWithoutText(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	learner, err := store.CreateStudent("Unread Learner")
	if err != nil {
		t.Fatal(err)
	}
	blobStore, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{MaxSize: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	documentService, err := documents.NewService(blobStore, store.Documents(), documents.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	extractionService, err := extractions.NewService(documentService, store.Extractions())
	if err != nil {
		t.Fatal(err)
	}
	imported, err := documentService.Import(context.Background(), documents.ImportRequest{
		StudentID: learner.ID,
		Source:    documents.Source{Provider: "google", ExternalID: "f2", Name: "unread.md"},
		Body:      io.NopCloser(strings.NewReader(syllabus)),
	})
	if err != nil {
		t.Fatal(err)
	}
	library, err := NewServiceLibrary(documentService, extractionService)
	if err != nil {
		t.Fatal(err)
	}
	view, err := library.Extraction(context.Background(), learner.ID, imported.ID)
	if err != nil {
		t.Fatal(err)
	}
	if view != nil {
		t.Fatalf("an unread document produced text: %+v", view)
	}
}
