package server

import (
	"context"
	"net/http"
	"testing"

	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestReimportingAChangedFileCreatesARevision proves the library keeps one row
// per source when the provider file changes, that the earlier revision stays
// readable, and that deleting the file removes every revision.
func TestReimportingAChangedFileCreatesARevision(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, rawStore, drive, _ := newIntegrationTestServer(t)
	store, ok := rawStore.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T", rawStore)
	}
	alice, aliceID := integrationGuest(t, mux, store)
	connectFakeDrive(t, mux, alice)

	drive.files = []integrations.DriveFile{{ID: "file-1", Name: "syllabus.md", MimeType: "text/markdown", Size: 12}}
	drive.downloadType = "text/markdown"
	drive.downloadBody = "# Week 1\n\nLimits.\n"

	first := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"file-1","name":"syllabus.md"}`)
	if first.Code != http.StatusCreated {
		t.Fatalf("first import: %d %s", first.Code, first.Body.String())
	}

	drive.downloadBody = "# Week 1\n\nLimits and continuity.\n"
	second := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"file-1","name":"syllabus.md"}`)
	if second.Code != http.StatusCreated {
		t.Fatalf("second import: %d %s", second.Code, second.Body.String())
	}

	rows, err := store.Documents().List(context.Background(), aliceID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Revision != 2 {
		t.Fatalf("library rows = %+v, want one revision 2 row", rows)
	}
	if rows[0].PreviousID == "" {
		t.Fatal("the new revision does not name the revision it replaced")
	}
	old, err := store.Documents().Get(context.Background(), aliceID, rows[0].PreviousID)
	if err != nil || old == nil {
		t.Fatalf("previous revision: %+v %v", old, err)
	}
	if old.SupersededBy != rows[0].ID || old.SHA256 == rows[0].SHA256 {
		t.Fatalf("previous revision = %+v", old)
	}

	// Identical bytes are still one file, not a revision.
	again := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"file-1","name":"syllabus.md"}`)
	if again.Code != http.StatusCreated {
		t.Fatalf("repeat import: %d %s", again.Code, again.Body.String())
	}
	rows, err = store.Documents().List(context.Background(), aliceID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Revision != 2 {
		t.Fatalf("repeat import changed the library: %+v", rows)
	}

	if rec := integrationRequest(t, mux, http.MethodDelete, "/api/documents/"+rows[0].ID, alice, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	if remaining, _ := store.Documents().List(context.Background(), aliceID, 10); len(remaining) != 0 {
		t.Fatalf("rows survived delete: %+v", remaining)
	}
}
