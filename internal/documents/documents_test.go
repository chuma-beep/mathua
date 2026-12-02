package documents

import (
	"context"
	"errors"
	"io"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/blobs"
)

type memoryStore struct {
	mu        sync.Mutex
	documents map[string]Document
}

func newMemoryStore() *memoryStore {
	return &memoryStore{documents: map[string]Document{}}
}

func storeKey(studentID, id string) string { return studentID + "\x00" + id }

func identityKey(document Document) string {
	return strings.Join([]string{document.StudentID, document.Provider, document.ExternalID, document.SHA256}, "\x00")
}

func (m *memoryStore) Create(_ context.Context, document Document) (Document, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := identityKey(document)
	var head *Document
	for key, existing := range m.documents {
		if identityKey(existing) == want {
			return existing, false, nil
		}
		if existing.StudentID == document.StudentID && existing.Provider == document.Provider &&
			existing.ExternalID == document.ExternalID && existing.SupersededBy == "" {
			copied := existing
			head = &copied
			_ = key
		}
	}
	document.Revision = 1
	if head != nil {
		document.Revision = head.Revision + 1
		document.PreviousID = head.ID
		previous := m.documents[storeKey(head.StudentID, head.ID)]
		previous.SupersededBy = document.ID
		m.documents[storeKey(head.StudentID, head.ID)] = previous
	}
	m.documents[storeKey(document.StudentID, document.ID)] = document
	return document, true, nil
}

func (m *memoryStore) Get(_ context.Context, studentID, id string) (*Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	document, ok := m.documents[storeKey(studentID, id)]
	if !ok {
		return nil, nil
	}
	return &document, nil
}

func (m *memoryStore) List(_ context.Context, studentID string, limit int) ([]Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Document
	for _, document := range m.documents {
		if document.StudentID == studentID && document.SupersededBy == "" {
			out = append(out, document)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *memoryStore) Update(_ context.Context, document Document) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.documents[storeKey(document.StudentID, document.ID)] = document
	return nil
}

func (m *memoryStore) DeleteSource(_ context.Context, studentID, provider, externalID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for key, document := range m.documents {
		if document.StudentID == studentID && document.Provider == provider && document.ExternalID == externalID {
			ids = append(ids, document.ID)
			delete(m.documents, key)
		}
	}
	if len(ids) == 0 {
		return nil, ErrNotFound
	}
	return ids, nil
}

func (m *memoryStore) Delete(_ context.Context, studentID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.documents, storeKey(studentID, id))
	return nil
}

func testService(t *testing.T, limits Limits) (*Service, blobs.Store, *memoryStore) {
	t.Helper()
	store, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{MaxSize: limits.MaxSize})
	if err != nil {
		t.Fatalf("blob store: %v", err)
	}
	records := newMemoryStore()
	service, err := NewService(store, records, limits)
	if err != nil {
		t.Fatalf("service: %v", err)
	}
	return service, store, records
}

func body(text string) io.ReadCloser { return io.NopCloser(strings.NewReader(text)) }

func source(name string) Source {
	return Source{
		Provider:   "google",
		ExternalID: "drive-file-1",
		Name:       name,
		ModifiedAt: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC),
	}
}

func TestImportStoresLibraryBytesWithDigest(t *testing.T) {
	service, store, _ := testService(t, Limits{})
	document, err := service.Import(context.Background(), ImportRequest{
		StudentID: "student-a",
		Source:    source("outline.pdf"),
		Body:      body("%PDF-1.7 course outline"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if document.State != StateLibrary {
		t.Fatalf("state = %q, want library", document.State)
	}
	if document.ContentType != "application/pdf" {
		t.Fatalf("content type = %q", document.ContentType)
	}
	if len(document.SHA256) != 64 {
		t.Fatalf("digest = %q", document.SHA256)
	}
	if document.ExtractionVersion != "" {
		t.Fatalf("extraction version should be empty before extraction: %q", document.ExtractionVersion)
	}

	reader, info, err := store.Open(context.Background(), blobs.Key{
		TenantID: "student-a", State: blobs.StateLibrary, ID: document.ID,
	})
	if err != nil {
		t.Fatalf("open library object: %v", err)
	}
	defer reader.Close()
	raw, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "%PDF-1.7 course outline" {
		t.Fatalf("stored bytes = %q", raw)
	}
	if info.SHA256 != document.SHA256 {
		t.Fatalf("object digest %q does not match record %q", info.SHA256, document.SHA256)
	}

	// The owner can read the metadata but never another learner.
	if _, err := service.Get(context.Background(), "student-a", document.ID); err != nil {
		t.Fatalf("owner get: %v", err)
	}
	if _, err := service.Get(context.Background(), "student-b", document.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-learner get = %v, want ErrNotFound", err)
	}
}

func TestReimportIsIdempotentAndChangedSourceIsANewRecord(t *testing.T) {
	service, _, records := testService(t, Limits{})
	ctx := context.Background()
	first, err := service.Import(ctx, ImportRequest{StudentID: "student-a", Source: source("outline.pdf"), Body: body("%PDF first")})
	if err != nil {
		t.Fatal(err)
	}
	again, err := service.Import(ctx, ImportRequest{StudentID: "student-a", Source: source("outline.pdf"), Body: body("%PDF first")})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID {
		t.Fatalf("identical bytes produced a second record: %s vs %s", again.ID, first.ID)
	}
	if len(records.documents) != 1 {
		t.Fatalf("identical import wrote %d records, want 1", len(records.documents))
	}

	// A changed source must not overwrite the earlier record, because a learner
	// may already have corrected it.
	second, err := service.Import(ctx, ImportRequest{StudentID: "student-a", Source: source("outline.pdf"), Body: body("%PDF second")})
	if err != nil {
		t.Fatal(err)
	}
	if second.ID == first.ID {
		t.Fatal("changed bytes reused the original document id")
	}
	if second.SHA256 == first.SHA256 {
		t.Fatal("changed bytes kept the original digest")
	}
	list, err := service.List(ctx, "student-a", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("library shows %d rows, want one current file", len(list))
	}
	if list[0].ID != second.ID || list[0].Revision != 2 {
		t.Fatalf("current row = %+v, want revision 2 of the new bytes", list[0])
	}
	kept, err := service.Get(ctx, "student-a", first.ID)
	if err != nil {
		t.Fatalf("original document was replaced: %v", err)
	}
	if kept.SHA256 != first.SHA256 {
		t.Fatal("original document digest changed")
	}
	if kept.Revision != 1 || kept.SupersededBy != second.ID {
		t.Fatalf("original revision = %+v, want revision 1 superseded by %s", kept, second.ID)
	}
	if second.PreviousID != first.ID {
		t.Fatalf("new revision previous id = %q, want %q", second.PreviousID, first.ID)
	}
	// Deleting the file removes the whole chain, not only the current row.
	if err := service.Delete(ctx, "student-a", second.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if len(records.documents) != 0 {
		t.Fatalf("%d records survived a delete", len(records.documents))
	}
}

func TestImportRejectsUnsupportedAndOversizedDocuments(t *testing.T) {
	service, store, records := testService(t, Limits{MaxSize: 32})
	ctx := context.Background()
	if _, err := service.Import(ctx, ImportRequest{
		StudentID: "student-a",
		Source:    source("page.html"),
		Body:      body("<html></html>"),
	}); err == nil {
		t.Fatal("an unsupported extension was accepted")
	}
	if len(records.documents) != 0 {
		t.Fatal("a rejected document left a record")
	}
	if _, err := service.Import(ctx, ImportRequest{
		StudentID: "student-a",
		Source:    source("outline.txt"),
		Body:      body(strings.Repeat("x", 64)),
	}); !errors.Is(err, blobs.ErrTooLarge) {
		t.Fatalf("oversized import = %v, want ErrTooLarge", err)
	}
	if len(records.documents) != 0 {
		t.Fatal("an oversized import left a record")
	}
	if _, err := service.Import(ctx, ImportRequest{StudentID: "", Source: source("outline.txt"), Body: body("x")}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing student = %v, want ErrInvalid", err)
	}
	if _, err := service.Import(ctx, ImportRequest{StudentID: "student-a", Source: source("outline.txt"), Body: nil}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing body = %v, want ErrInvalid", err)
	}
	if _, err := store.Stat(ctx, blobs.Key{TenantID: "student-a", State: blobs.StateLibrary, ID: "missing"}); !errors.Is(err, blobs.ErrNotFound) {
		t.Fatalf("unexpected object after rejected imports: %v", err)
	}
}

func TestImportNamesLegacyWordInsteadOfAGenericRejection(t *testing.T) {
	service, _, records := testService(t, Limits{})
	ctx := context.Background()
	for _, name := range []string{"syllabus.doc", "SYLLABUS.DOC"} {
		_, err := service.Import(ctx, ImportRequest{
			StudentID: "student-a",
			Source:    source(name),
			Body:      body("\xd0\xcf\x11\xe0 binary word"),
		})
		if !errors.Is(err, ErrLegacyWord) {
			t.Fatalf("%s = %v, want ErrLegacyWord", name, err)
		}
	}
	if len(records.documents) != 0 {
		t.Fatal("a legacy Word file left a record")
	}
}

func TestDeleteRemovesRecordAndBytes(t *testing.T) {
	service, store, _ := testService(t, Limits{})
	ctx := context.Background()
	document, err := service.Import(ctx, ImportRequest{StudentID: "student-a", Source: source("notes.md"), Body: body("# Notes")})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(ctx, "student-b", document.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-learner delete = %v, want ErrNotFound", err)
	}
	if err := service.Delete(ctx, "student-a", document.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := service.Get(ctx, "student-a", document.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("record survived delete: %v", err)
	}
	if _, err := store.Stat(ctx, blobs.Key{TenantID: "student-a", State: blobs.StateLibrary, ID: document.ID}); !errors.Is(err, blobs.ErrNotFound) {
		t.Fatalf("bytes survived delete: %v", err)
	}
}

func TestListExcludesOtherLearners(t *testing.T) {
	service, _, _ := testService(t, Limits{})
	ctx := context.Background()
	if _, err := service.Import(ctx, ImportRequest{StudentID: "student-a", Source: source("a.pdf"), Body: body("%PDF a")}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Import(ctx, ImportRequest{StudentID: "student-b", Source: source("b.pdf"), Body: body("%PDF b")}); err != nil {
		t.Fatal(err)
	}
	for _, student := range []string{"student-a", "student-b"} {
		list, err := service.List(ctx, student, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 1 {
			t.Fatalf("%s sees %d documents, want 1", student, len(list))
		}
		if list[0].StudentID != student {
			t.Fatalf("%s sees %s's document", student, list[0].StudentID)
		}
	}
}

func TestNormaliseTypeIsExtensionDriven(t *testing.T) {
	cases := map[string]string{
		"a.pdf":        "application/pdf",
		"a.PDF":        "application/pdf",
		"b.docx":       "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"c.md":         "text/markdown",
		"d.markdown":   "text/markdown",
		"e.txt":        "text/plain",
		"f.html":       "",
		"no-extension": "",
	}
	for name, want := range cases {
		if got := normaliseType(name); got != want {
			t.Errorf("normaliseType(%q) = %q, want %q", name, got, want)
		}
	}
}
