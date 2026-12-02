package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
)

// newRecoveryKeyDir writes versioned key files and returns their directory.
func newRecoveryKeyDir(t *testing.T, fills map[int]byte) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "keys")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for version, fill := range fills {
		name := filepath.Join(dir, fmt.Sprintf("v%d.key", version))
		if err := os.WriteFile(name, bytes.Repeat([]byte{fill}, 32), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// backupDatabase writes a consistent copy of the live database. VACUUM INTO
// checkpoints and copies pages, so the copy has no sidecar WAL to lose and the
// test does not depend on the process having closed cleanly.
func backupDatabase(t *testing.T, store *SQLiteStore, path string) {
	t.Helper()
	if _, err := store.db.Exec("VACUUM INTO ?", path); err != nil {
		t.Fatalf("backup: %v", err)
	}
}

// recoveryFixture seals one credential in a file-backed database and returns a
// backup of it. The key directory is separate from the database on purpose:
// that separation is the whole recovery property.
func recoveryFixture(t *testing.T) (backupPath, keyDir, studentID string, want credentials.Tokens) {
	t.Helper()
	keyDir = newRecoveryKeyDir(t, map[int]byte{1: 0x51})
	dbDir := t.TempDir()
	store, err := NewSQLiteStore(filepath.Join(dbDir, "live.db"))
	if err != nil {
		t.Fatalf("open live store: %v", err)
	}
	student, err := store.CreateStudent("recovery learner")
	if err != nil {
		store.Close()
		t.Fatalf("create student: %v", err)
	}
	ring, err := credentials.NewFileKeyring(keyDir, 1)
	if err != nil {
		store.Close()
		t.Fatalf("keyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		store.Close()
		t.Fatalf("vault: %v", err)
	}
	want = credentials.Tokens{
		AccessToken:  "recoverable-access-token",
		RefreshToken: "recoverable-refresh-token",
	}
	binding := credentials.Binding{StudentID: student.ID, Provider: "google", ExternalAccountID: "account-1"}
	if err := vault.Put(context.Background(), binding, want, []string{"drive.file"}, time.Time{}); err != nil {
		store.Close()
		t.Fatalf("put: %v", err)
	}
	backupPath = filepath.Join(dbDir, "backup.db")
	backupDatabase(t, store, backupPath)
	if err := store.Close(); err != nil {
		t.Fatalf("close live store: %v", err)
	}
	return backupPath, keyDir, student.ID, want
}

// restoreDatabase copies a backup into a fresh file and opens it, the way a
// replacement host would after a restore.
func restoreDatabase(t *testing.T, backupPath string) *SQLiteStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "restored.db")
	raw, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write restored database: %v", err)
	}
	store, err := NewSQLiteStore(path)
	if err != nil {
		t.Fatalf("open restored store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

// TestCredentialVaultRecoversFromDatabaseRestore is the Phase 0 recovery drill.
// The database backup is restored into a process that holds only the key
// directory, and the credential still opens. A backup without the key is not a
// recovery path, which the next test proves.
func TestCredentialVaultRecoversFromDatabaseRestore(t *testing.T) {
	backupPath, keyDir, studentID, want := recoveryFixture(t)
	restored := restoreDatabase(t, backupPath)

	ring, err := credentials.NewFileKeyring(keyDir, 1)
	if err != nil {
		t.Fatalf("restored keyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, restored.Credentials())
	if err != nil {
		t.Fatalf("restored vault: %v", err)
	}
	got, record, err := vault.Get(context.Background(), credentials.Binding{
		StudentID:         studentID,
		Provider:          "google",
		ExternalAccountID: "account-1",
	})
	if err != nil {
		t.Fatalf("open restored credential: %v", err)
	}
	if got != want {
		t.Fatalf("restored tokens = %+v, want %+v", got, want)
	}
	if len(record.Scopes) != 1 || record.Scopes[0] != "drive.file" {
		t.Fatalf("restored scopes = %v", record.Scopes)
	}
}

// TestCredentialVaultFailsClosedWithoutItsKey proves the inverse: the same
// database copy is useless without the key that sealed it. Neither a missing
// version nor a different key at the same version may yield a token.
func TestCredentialVaultFailsClosedWithoutItsKey(t *testing.T) {
	backupPath, _, studentID, _ := recoveryFixture(t)
	binding := credentials.Binding{StudentID: studentID, Provider: "google", ExternalAccountID: "account-1"}

	open := func(t *testing.T, keyDir string, current int) *credentials.Vault {
		t.Helper()
		ring, err := credentials.NewFileKeyring(keyDir, current)
		if err != nil {
			t.Fatalf("keyring: %v", err)
		}
		vault, err := credentials.NewVault(ring, restoreDatabase(t, backupPath).Credentials())
		if err != nil {
			t.Fatalf("vault: %v", err)
		}
		return vault
	}

	t.Run("no key file for the sealed version", func(t *testing.T) {
		vault := open(t, newRecoveryKeyDir(t, map[int]byte{2: 0x52}), 2)
		tokens, _, err := vault.Get(context.Background(), binding)
		if !errors.Is(err, credentials.ErrKey) {
			t.Fatalf("error = %v, want ErrKey", err)
		}
		if tokens.AccessToken != "" || tokens.RefreshToken != "" {
			t.Fatalf("failed open returned plaintext: %+v", tokens)
		}
	})

	t.Run("different key at the same version", func(t *testing.T) {
		vault := open(t, newRecoveryKeyDir(t, map[int]byte{1: 0x99}), 1)
		tokens, _, err := vault.Get(context.Background(), binding)
		if !errors.Is(err, credentials.ErrIsolation) {
			t.Fatalf("error = %v, want ErrIsolation", err)
		}
		if tokens.AccessToken != "" || tokens.RefreshToken != "" {
			t.Fatalf("failed open returned plaintext: %+v", tokens)
		}
	})
}

// TestRotationAfterRestoreUsesTheNewKey keeps the rotation path honest across a
// restore: a record sealed under v1 re-seals under v2 and still opens.
func TestRotationAfterRestoreUsesTheNewKey(t *testing.T) {
	backupPath, _, studentID, want := recoveryFixture(t)
	keyDir := newRecoveryKeyDir(t, map[int]byte{1: 0x51, 2: 0x62})
	ring, err := credentials.NewFileKeyring(keyDir, 2)
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, restoreDatabase(t, backupPath).Credentials())
	if err != nil {
		t.Fatalf("vault: %v", err)
	}
	binding := credentials.Binding{StudentID: studentID, Provider: "google", ExternalAccountID: "account-1"}
	if err := vault.Rotate(context.Background(), binding); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	got, record, err := vault.Get(context.Background(), binding)
	if err != nil {
		t.Fatalf("get after rotation: %v", err)
	}
	if got != want {
		t.Fatalf("tokens after rotation = %+v, want %+v", got, want)
	}
	if record.Sealed.Version != 2 {
		t.Fatalf("rotated version = %d, want 2", record.Sealed.Version)
	}
}
