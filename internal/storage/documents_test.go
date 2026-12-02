package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/documents"
)

func newDocumentService(t *testing.T, store *SQLiteStore) (*documents.Service, *Student) {
	t.Helper()
	student, err := store.CreateStudent("document owner")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	blobStore, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{MaxSize: 1 << 20})
	if err != nil {
		t.Fatalf("blob store: %v", err)
	}
	service, err := documents.NewService(blobStore, store.Documents(), documents.Limits{})
	if err != nil {
		t.Fatalf("documents service: %v", err)
	}
	return service, student
}

func TestDocumentStoreImportsAndScopesByStudent(t *testing.T) {
	store := newSQLiteStore(t)
	service, owner := newDocumentService(t, store)
	ctx := context.Background()
	body := []byte("%PDF-1.7 imported outline")
	source := documents.Source{Provider: "google", ExternalID: "drive-file-1", Name: "syllabus.pdf", ModifiedAt: time.Now().UTC()}

	document, err := service.Import(ctx, documents.ImportRequest{
		StudentID: owner.ID,
		Source:    source,
		Body:      io.NopCloser(bytes.NewReader(body)),
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if document.State != documents.StateLibrary || document.ContentType != "application/pdf" {
		t.Fatalf("unexpected document: %+v", document)
	}
	if len(document.SHA256) != 64 {
		t.Fatalf("digest = %q", document.SHA256)
	}
	if document.ExtractionVersion != "" {
		t.Fatalf("extraction version should be empty before extraction: %q", document.ExtractionVersion)
	}

	again, err := service.Import(ctx, documents.ImportRequest{
		StudentID: owner.ID,
		Source:    source,
		Body:      io.NopCloser(bytes.NewReader(body)),
	})
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if again.ID != document.ID {
		t.Fatalf("re-import created a second record: %s vs %s", again.ID, document.ID)
	}
	stored, err := store.Documents().List(ctx, owner.ID, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(stored) != 1 {
		t.Fatalf("stored %d documents, want 1", len(stored))
	}
	if !stored[0].CreatedAt.Equal(document.CreatedAt) {
		t.Fatalf("created at round trip: %s vs %s", stored[0].CreatedAt, document.CreatedAt)
	}
	if stored[0].SourceModifiedAt.IsZero() {
		t.Fatal("source modified time was not stored")
	}

	other, err := store.CreateStudent("document stranger")
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	if _, err := service.Get(ctx, other.ID, document.ID); !errors.Is(err, documents.ErrNotFound) {
		t.Fatalf("cross-student get: %v, want ErrNotFound", err)
	}
	if _, err := service.Get(ctx, owner.ID, document.ID); err != nil {
		t.Fatalf("owner get: %v", err)
	}
	if otherDocs, err := service.List(ctx, other.ID, 10); err != nil || len(otherDocs) != 0 {
		t.Fatalf("cross-student list = %v, %v", otherDocs, err)
	}
}
