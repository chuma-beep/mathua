package storage

import (
	"context"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/documents"
)

func revisionDoc(t *testing.T, studentID, id, digest string) documents.Document {
	t.Helper()
	now := time.Now().UTC()
	return documents.Document{
		ID: id, StudentID: studentID, Provider: "google", ExternalID: "file-1",
		Name: "syllabus.pdf", ContentType: "application/pdf", Size: 8,
		SHA256: digest, State: documents.StateLibrary, CreatedAt: now, UpdatedAt: now,
	}
}

// TestDocumentRevisionsLinkOneSource proves a changed source becomes the next
// revision of the same file: the library shows one current row, the earlier row
// stays readable and points forward, and deleting the file removes the chain.
func TestDocumentRevisionsLinkOneSource(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("revision owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("revision other")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	docs := store.Documents()

	first, created, err := docs.Create(ctx, revisionDoc(t, owner.ID, "rev-doc-1", "digest-a"))
	if err != nil {
		t.Fatal(err)
	}
	if !created || first.Revision != 1 || first.PreviousID != "" {
		t.Fatalf("first revision = %+v", first)
	}
	same, created, err := docs.Create(ctx, revisionDoc(t, owner.ID, "rev-doc-same", "digest-a"))
	if err != nil {
		t.Fatal(err)
	}
	if created || same.ID != first.ID {
		t.Fatalf("identical bytes = %+v created=%v", same, created)
	}

	second, created, err := docs.Create(ctx, revisionDoc(t, owner.ID, "rev-doc-2", "digest-b"))
	if err != nil {
		t.Fatal(err)
	}
	if !created || second.Revision != 2 || second.PreviousID != first.ID {
		t.Fatalf("second revision = %+v", second)
	}
	list, err := docs.List(ctx, owner.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != second.ID || list[0].Revision != 2 {
		t.Fatalf("library = %+v", list)
	}
	stored, err := docs.Get(ctx, owner.ID, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored == nil || stored.SupersededBy != second.ID || stored.SHA256 != "digest-a" {
		t.Fatalf("previous revision = %+v", stored)
	}

	// The chain is per learner: another learner importing the same provider id
	// starts at revision 1 and sees only their own row.
	mine, created, err := docs.Create(ctx, revisionDoc(t, other.ID, "rev-doc-other", "digest-z"))
	if err != nil {
		t.Fatal(err)
	}
	if !created || mine.Revision != 1 {
		t.Fatalf("other learner = %+v", mine)
	}
	others, err := docs.List(ctx, other.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(others) != 1 || others[0].ID != mine.ID {
		t.Fatalf("other library = %+v", others)
	}

	removed, err := docs.DeleteSource(ctx, owner.ID, "google", "file-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 2 {
		t.Fatalf("removed %d rows, want 2: %v", len(removed), removed)
	}
	if list, _ := docs.List(ctx, owner.ID, 10); len(list) != 0 {
		t.Fatalf("rows survived delete: %+v", list)
	}
}

func TestDocumentRevisionsPostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	suffix := time.Now().UTC().Format("20060102150405.000000000")
	owner, err := store.CreateStudent("revision pg owner " + suffix)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	docs := store.Documents()
	first, created, err := docs.Create(ctx, revisionDoc(t, owner.ID, "pg-rev-1-"+suffix, "digest-a"))
	if err != nil {
		t.Fatal(err)
	}
	if !created || first.Revision != 1 {
		t.Fatalf("first = %+v", first)
	}
	second, created, err := docs.Create(ctx, revisionDoc(t, owner.ID, "pg-rev-2-"+suffix, "digest-b"))
	if err != nil {
		t.Fatal(err)
	}
	if !created || second.Revision != 2 || second.PreviousID != first.ID {
		t.Fatalf("second = %+v", second)
	}
	list, err := docs.List(ctx, owner.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != second.ID {
		t.Fatalf("list = %+v", list)
	}
	stored, err := docs.Get(ctx, owner.ID, first.ID)
	if err != nil || stored == nil || stored.SupersededBy != second.ID {
		t.Fatalf("previous = %+v, %v", stored, err)
	}
	if _, err := docs.DeleteSource(ctx, owner.ID, "google", "file-1"); err != nil {
		t.Fatal(err)
	}
}
