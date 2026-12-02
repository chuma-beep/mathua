package storage

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/extractions"
)

func seedExtractionDocument(t *testing.T, store *SQLiteStore, studentID, id string) {
	t.Helper()
	now := time.Now().UTC()
	_, _, err := store.Documents().Create(context.Background(), documents.Document{
		ID:          id,
		StudentID:   studentID,
		Provider:    "drive",
		ExternalID:  "file-" + id,
		Name:        "syllabus.pdf",
		ContentType: "application/pdf",
		Size:        4,
		SHA256:      "digest-" + id,
		State:       documents.StateLibrary,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("seed document: %v", err)
	}
}

func extractionPages(texts ...string) []extract.Page {
	pages := make([]extract.Page, 0, len(texts))
	for i, text := range texts {
		pages = append(pages, extract.Page{
			Number:  i + 1,
			Ordinal: i + 1,
			Heading: fmt.Sprintf("Heading %d", i+1),
			Text:    text,
			SHA256:  fmt.Sprintf("%064d", i+1),
		})
	}
	return pages
}

func TestExtractionStoreIsAppendOnlyPerVersion(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("extraction owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("extraction other")
	if err != nil {
		t.Fatal(err)
	}
	seedExtractionDocument(t, store, owner.ID, "doc-1")
	ctx := context.Background()
	q := store.Extractions()
	now := time.Now().UTC()

	first := extractions.Extraction{
		ID: "ex-1", StudentID: owner.ID, DocumentID: "doc-1", Version: 1,
		Algorithm: extract.Version, ContentType: "application/pdf",
		SHA256: "digest-v1", CreatedAt: now,
	}
	stored, created, err := q.Insert(ctx, first, extractionPages("page one", "page two"))
	if err != nil {
		t.Fatal(err)
	}
	if !created || stored.Version != 1 || stored.PageCount != 2 {
		t.Fatalf("first insert = %+v created=%v", stored, created)
	}

	// The same version is immutable: a second insert reports the existing row
	// and leaves its pages alone.
	again, created, err := q.Insert(ctx, extractions.Extraction{
		ID: "ex-dup", StudentID: owner.ID, DocumentID: "doc-1", Version: 1,
		Algorithm: extract.Version, ContentType: "application/pdf",
		SHA256: "digest-replaced", CreatedAt: now,
	}, extractionPages("replaced"))
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("a duplicate version was inserted")
	}
	if again.ID != "ex-1" || again.SHA256 != "digest-v1" {
		t.Fatalf("duplicate returned %+v, want the original row", again)
	}
	versionOne, err := q.Get(ctx, owner.ID, "doc-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if versionOne == nil || len(versionOne.Pages) != 2 || versionOne.Pages[0].Text != "page one" {
		t.Fatalf("version 1 was rewritten: %+v", versionOne)
	}

	// A later version is a new row; the earlier one still reads.
	if _, _, err := q.Insert(ctx, extractions.Extraction{
		ID: "ex-2", StudentID: owner.ID, DocumentID: "doc-1", Version: 2,
		Algorithm: extract.Version, ContentType: "application/pdf",
		SHA256: "digest-v2", CreatedAt: now.Add(time.Minute),
	}, extractionPages("page one", "page two", "page three")); err != nil {
		t.Fatal(err)
	}
	latest, err := q.Latest(ctx, owner.ID, "doc-1")
	if err != nil {
		t.Fatal(err)
	}
	if latest == nil || latest.Extraction.Version != 2 || len(latest.Pages) != 3 {
		t.Fatalf("latest = %+v", latest)
	}
	if latest.Pages[2].Number != 3 || latest.Pages[2].Ordinal != 3 {
		t.Fatalf("page numbering = %+v", latest.Pages[2])
	}

	versions, err := q.List(ctx, owner.ID, "doc-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 || versions[0].Version != 2 || versions[1].Version != 1 {
		t.Fatalf("versions = %+v, want newest first", versions)
	}

	// A foreign student sees nothing, and cannot read a version by number.
	if foreign, err := q.Latest(ctx, other.ID, "doc-1"); err != nil || foreign != nil {
		t.Fatalf("foreign latest = %+v, %v", foreign, err)
	}
	if foreign, err := q.Get(ctx, other.ID, "doc-1", 1); err != nil || foreign != nil {
		t.Fatalf("foreign get = %+v, %v", foreign, err)
	}
	foreignVersions, err := q.List(ctx, other.ID, "doc-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(foreignVersions) != 0 {
		t.Fatalf("foreign versions = %+v", foreignVersions)
	}
}

func TestExtractionStoreRejectsIncompleteRows(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("extraction validation")
	if err != nil {
		t.Fatal(err)
	}
	seedExtractionDocument(t, store, owner.ID, "doc-1")
	q := store.Extractions()
	ctx := context.Background()
	base := extractions.Extraction{
		ID: "ex", StudentID: owner.ID, DocumentID: "doc-1", Version: 1,
		Algorithm: extract.Version, SHA256: "digest",
	}
	if _, _, err := q.Insert(ctx, base, nil); err == nil {
		t.Fatal("an extraction with no pages was inserted")
	}
	base.Version = 0
	if _, _, err := q.Insert(ctx, base, extractionPages("page")); err == nil {
		t.Fatal("a zero version was inserted")
	}
}

func TestExtractionStorePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	owner, err := store.CreateStudent(fmt.Sprintf("extraction pg owner %d", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent(fmt.Sprintf("extraction pg other %d", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	documentID := fmt.Sprintf("pg-doc-%d", now.UnixNano())
	_, _, err = store.Documents().Create(context.Background(), documents.Document{
		ID: documentID, StudentID: owner.ID, Provider: "drive", ExternalID: documentID,
		Name: "course.pdf", ContentType: "application/pdf", Size: 4,
		SHA256: "pg-digest", State: documents.StateLibrary, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("seed document: %v", err)
	}
	q := store.Extractions()
	ctx := context.Background()
	if _, _, err := q.Insert(ctx, extractions.Extraction{
		ID: documentID + "-ex1", StudentID: owner.ID, DocumentID: documentID, Version: 1,
		Algorithm: extract.Version, ContentType: "application/pdf", SHA256: "pg-v1", CreatedAt: now,
	}, extractionPages("pg page one")); err != nil {
		t.Fatal(err)
	}
	latest, err := q.Latest(ctx, owner.ID, documentID)
	if err != nil {
		t.Fatal(err)
	}
	if latest == nil || latest.Extraction.Version != 1 || len(latest.Pages) != 1 {
		t.Fatalf("pg latest = %+v", latest)
	}
	if latest.Pages[0].Text != "pg page one" || latest.Pages[0].Number != 1 {
		t.Fatalf("pg page = %+v", latest.Pages[0])
	}
	if foreign, err := q.Latest(ctx, other.ID, documentID); err != nil || foreign != nil {
		t.Fatalf("pg foreign latest = %+v, %v", foreign, err)
	}
}
