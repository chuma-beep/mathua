package blobs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
)

// runIsolationMatrix is the storage acceptance test every adapter must pass.
// The point is that the two-learner rule is a property of the boundary, not of
// one filesystem, so an S3 adapter cannot quietly be more permissive than the
// local one.
func runIsolationMatrix(t *testing.T, newStore func(t *testing.T) Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("round trip keeps bytes and digest", func(t *testing.T) {
		store := newStore(t)
		body := []byte("course outline, page one")
		key := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-1"}
		info, err := store.Put(ctx, key, bytes.NewReader(body), "application/pdf")
		if err != nil {
			t.Fatalf("put: %v", err)
		}
		sum := sha256.Sum256(body)
		if info.SHA256 != hex.EncodeToString(sum[:]) || info.Size != int64(len(body)) {
			t.Fatalf("info = %+v", info)
		}
		reader, got, err := store.Open(ctx, key)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer reader.Close()
		read, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if !bytes.Equal(read, body) {
			t.Fatalf("body = %q, want %q", read, body)
		}
		if got.ContentType != "application/pdf" {
			t.Fatalf("content type = %q", got.ContentType)
		}
	})

	t.Run("another tenant cannot read or delete the object", func(t *testing.T) {
		store := newStore(t)
		owner := Key{TenantID: "student-a", State: StateLibrary, ID: "doc-2"}
		if _, err := store.Put(ctx, owner, strings.NewReader("private"), "text/plain"); err != nil {
			t.Fatalf("put: %v", err)
		}
		other := Key{TenantID: "student-b", State: StateLibrary, ID: "doc-2"}
		if _, _, err := store.Open(ctx, other); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-tenant open = %v, want ErrNotFound", err)
		}
		if _, err := store.Stat(ctx, other); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-tenant stat = %v, want ErrNotFound", err)
		}
		if err := store.Delete(ctx, other); err != nil && !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-tenant delete = %v", err)
		}
		reader, _, err := store.Open(ctx, owner)
		if err != nil {
			t.Fatalf("owner lost the object: %v", err)
		}
		reader.Close()
	})

	t.Run("quarantine and library are separate objects", func(t *testing.T) {
		store := newStore(t)
		quarantined := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-3"}
		library := Key{TenantID: "student-a", State: StateLibrary, ID: "doc-3"}
		if _, err := store.Put(ctx, quarantined, strings.NewReader("pending"), "text/plain"); err != nil {
			t.Fatalf("put: %v", err)
		}
		if _, _, err := store.Open(ctx, library); !errors.Is(err, ErrNotFound) {
			t.Fatalf("library key resolved before promotion: %v", err)
		}
		if err := store.Move(ctx, quarantined, library); err != nil {
			t.Fatalf("move: %v", err)
		}
		if _, _, err := store.Open(ctx, quarantined); !errors.Is(err, ErrNotFound) {
			t.Fatalf("quarantine copy survived the move: %v", err)
		}
		reader, info, err := store.Open(ctx, library)
		if err != nil {
			t.Fatalf("open promoted: %v", err)
		}
		defer reader.Close()
		body, _ := io.ReadAll(reader)
		if string(body) != "pending" || info.Size != int64(len("pending")) {
			t.Fatalf("promoted object = %q (%d bytes)", body, info.Size)
		}
	})

	t.Run("a move cannot cross tenants", func(t *testing.T) {
		store := newStore(t)
		from := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-4"}
		if _, err := store.Put(ctx, from, strings.NewReader("x"), "text/plain"); err != nil {
			t.Fatalf("put: %v", err)
		}
		to := Key{TenantID: "student-b", State: StateLibrary, ID: "doc-4"}
		if err := store.Move(ctx, from, to); err == nil {
			t.Fatal("move crossed tenants")
		}
	})

	t.Run("invalid keys never reach storage", func(t *testing.T) {
		store := newStore(t)
		bad := []Key{
			{TenantID: "../../etc", State: StateLibrary, ID: "doc-5"},
			{TenantID: "student-a", State: "public", ID: "doc-5"},
			{TenantID: "student-a", State: StateLibrary, ID: "../escape"},
			{TenantID: "student-a", State: StateLibrary, ID: "doc/5"},
			{TenantID: "", State: StateLibrary, ID: "doc-5"},
			{TenantID: "student-a", State: StateLibrary, ID: ""},
		}
		for _, key := range bad {
			if _, err := store.Put(ctx, key, strings.NewReader("x"), "text/plain"); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("put %+v = %v, want ErrInvalidKey", key, err)
			}
			if _, _, err := store.Open(ctx, key); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("open %+v = %v, want ErrInvalidKey", key, err)
			}
		}
	})

	t.Run("delete is idempotent", func(t *testing.T) {
		store := newStore(t)
		key := Key{TenantID: "student-a", State: StateLibrary, ID: "doc-6"}
		if _, err := store.Put(ctx, key, strings.NewReader("x"), "text/plain"); err != nil {
			t.Fatalf("put: %v", err)
		}
		if err := store.Delete(ctx, key); err != nil {
			t.Fatalf("first delete: %v", err)
		}
		if err := store.Delete(ctx, key); err != nil {
			t.Fatalf("second delete: %v", err)
		}
		if _, _, err := store.Open(ctx, key); !errors.Is(err, ErrNotFound) {
			t.Fatalf("open after delete = %v", err)
		}
	})

	t.Run("a body over the limit is rejected and leaves nothing behind", func(t *testing.T) {
		store := newStore(t)
		key := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-7"}
		oversized := strings.Repeat("x", int(DefaultMaxSize)+1)
		if _, err := store.Put(ctx, key, strings.NewReader(oversized), "text/plain"); !errors.Is(err, ErrTooLarge) {
			t.Fatalf("oversized put = %v, want ErrTooLarge", err)
		}
		if _, _, err := store.Open(ctx, key); !errors.Is(err, ErrNotFound) {
			t.Fatalf("oversized object was published: %v", err)
		}
	})

	t.Run("a reader error leaves nothing behind", func(t *testing.T) {
		store := newStore(t)
		key := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-8"}
		if _, err := store.Put(ctx, key, &failingReader{}, "text/plain"); err == nil {
			t.Fatal("a failing reader was accepted")
		}
		if _, _, err := store.Open(ctx, key); !errors.Is(err, ErrNotFound) {
			t.Fatalf("partial object was published: %v", err)
		}
	})
}

type failingReader struct {
	read bool
}

func (r *failingReader) Read(p []byte) (int, error) {
	if r.read {
		return 0, errors.New("source failed")
	}
	r.read = true
	copy(p, "partial")
	return len("partial"), nil
}
