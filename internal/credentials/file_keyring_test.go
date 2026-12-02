package credentials

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeKeyFile(t *testing.T, dir, name string, key []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), key, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFileKeyringLoadsVersionedKeys(t *testing.T) {
	dir := t.TempDir()
	first := bytes.Repeat([]byte{0x11}, 32)
	second := bytes.Repeat([]byte{0x22}, 32)
	writeKeyFile(t, dir, "v1.key", first)
	writeKeyFile(t, dir, "v2.key", second)

	ring, err := NewFileKeyring(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	version, err := ring.Current(context.Background())
	if err != nil || version != 2 {
		t.Fatalf("current = %d, %v", version, err)
	}
	got, err := ring.Key(context.Background(), 1)
	if err != nil || !bytes.Equal(got, first) {
		t.Fatalf("v1 key mismatch: %v", err)
	}
	got[0] = 0x33
	again, err := ring.Key(context.Background(), 1)
	if err != nil || !bytes.Equal(again, first) {
		t.Fatalf("caller mutated stored key: %v", err)
	}
	if _, err := ring.Key(context.Background(), 9); !errors.Is(err, ErrKey) {
		t.Fatalf("missing version error = %v", err)
	}
}

func TestFileKeyringRejectsUnsafeFiles(t *testing.T) {
	t.Run("current missing", func(t *testing.T) {
		dir := t.TempDir()
		writeKeyFile(t, dir, "v1.key", bytes.Repeat([]byte{1}, 32))
		if _, err := NewFileKeyring(dir, 2); !errors.Is(err, ErrKey) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("wrong length", func(t *testing.T) {
		dir := t.TempDir()
		writeKeyFile(t, dir, "v1.key", bytes.Repeat([]byte{1}, 31))
		if _, err := NewFileKeyring(dir, 1); !errors.Is(err, ErrKey) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("group readable", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "v1.key")
		if err := os.WriteFile(path, bytes.Repeat([]byte{1}, 32), 0o640); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o640); err != nil {
			t.Fatal(err)
		}
		if _, err := NewFileKeyring(dir, 1); !errors.Is(err, ErrKey) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("symlink", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(t.TempDir(), "v1.key")
		if err := os.WriteFile(target, bytes.Repeat([]byte{1}, 32), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(dir, "v1.key")); err != nil {
			t.Fatal(err)
		}
		if _, err := NewFileKeyring(dir, 1); !errors.Is(err, ErrKey) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("world writable directory", func(t *testing.T) {
		dir := t.TempDir()
		writeKeyFile(t, dir, "v1.key", bytes.Repeat([]byte{1}, 32))
		if err := os.Chmod(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		if _, err := NewFileKeyring(dir, 1); !errors.Is(err, ErrKey) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("empty directory", func(t *testing.T) {
		if _, err := NewFileKeyring(t.TempDir(), 1); !errors.Is(err, ErrKey) {
			t.Fatalf("err = %v", err)
		}
	})
}
