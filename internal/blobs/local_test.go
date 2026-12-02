package blobs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestLocalStore(t *testing.T) Store {
	t.Helper()
	store, err := NewLocalStore(filepath.Join(t.TempDir(), "blobs"), Limits{})
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}
	return store
}

func TestLocalStoreIsolationMatrix(t *testing.T) {
	runIsolationMatrix(t, func(t *testing.T) Store { return newTestLocalStore(t) })
}

func TestLocalStoreRejectsUnsafeRoots(t *testing.T) {
	t.Run("world writable", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "open")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(root, 0o777); err != nil {
			t.Fatal(err)
		}
		if _, err := NewLocalStore(root, Limits{}); err == nil {
			t.Fatal("a world writable root was accepted")
		}
	})
	t.Run("symlinked root", func(t *testing.T) {
		real := filepath.Join(t.TempDir(), "real")
		if err := os.Mkdir(real, 0o700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(real, link); err != nil {
			t.Fatal(err)
		}
		if _, err := NewLocalStore(link, Limits{}); err == nil {
			t.Fatal("a symlinked root was accepted")
		}
	})
	t.Run("unnamed root", func(t *testing.T) {
		if _, err := NewLocalStore("  ", Limits{}); err == nil {
			t.Fatal("an empty root was accepted")
		}
	})
}

func TestLocalStoreRefusesASymlinkedObject(t *testing.T) {
	store := newTestLocalStore(t).(*LocalStore)
	key := Key{TenantID: "student-a", State: StateLibrary, ID: "doc-1"}
	dir := filepath.Join(store.root, key.TenantID, key.State)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("not yours"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, store.objectPath(key)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Open(context.Background(), key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("symlinked object = %v, want ErrNotFound", err)
	}
}

func TestLocalStoreEnforcesAContentTypeAllowlist(t *testing.T) {
	store, err := NewLocalStore(filepath.Join(t.TempDir(), "blobs"), Limits{
		ContentTypes: []string{"application/pdf", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
	})
	if err != nil {
		t.Fatal(err)
	}
	key := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-1"}
	if _, err := store.Put(context.Background(), key, strings.NewReader("%PDF-1.7"), "application/pdf; charset=binary"); err != nil {
		t.Fatalf("allowed type rejected: %v", err)
	}
	if _, err := store.Put(context.Background(), key, strings.NewReader("<html>"), "text/html"); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("disallowed type = %v, want ErrInvalidKey", err)
	}
	if _, err := store.Put(context.Background(), key, strings.NewReader("x"), ""); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("missing type = %v, want ErrInvalidKey", err)
	}
}

func TestLocalStoreFilesArePrivate(t *testing.T) {
	store := newTestLocalStore(t).(*LocalStore)
	key := Key{TenantID: "student-a", State: StateQuarantine, ID: "doc-1"}
	if _, err := store.Put(context.Background(), key, strings.NewReader("x"), "text/plain"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(store.objectPath(key))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		t.Fatalf("object permissions = %o, want 0600", perm)
	}
	dir, err := os.Stat(filepath.Dir(store.objectPath(key)))
	if err != nil {
		t.Fatal(err)
	}
	if perm := dir.Mode().Perm(); perm&0o077 != 0 {
		t.Fatalf("directory permissions = %o, want 0700", perm)
	}
}
