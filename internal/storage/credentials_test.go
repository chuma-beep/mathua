package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
)

func TestCredentialStoreSealsAndScopesByStudent(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("credential owner")
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	other, err := store.CreateStudent("credential other")
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: bytes.Repeat([]byte{0x42}, 32)})
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		t.Fatalf("vault: %v", err)
	}
	ctx := context.Background()
	binding := credentials.Binding{
		StudentID:         owner.ID,
		Provider:          "google",
		ExternalAccountID: "google-account-1",
	}
	tokens := credentials.Tokens{
		AccessToken:  "access-token-never-in-the-database",
		RefreshToken: "refresh-token-never-in-the-database",
	}
	if err := vault.Put(ctx, binding, tokens, []string{"drive.file"}, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("put: %v", err)
	}

	var nonce, ciphertext []byte
	if err := store.db.QueryRow(`
		SELECT nonce, ciphertext FROM integration_credentials
		WHERE student_id = ? AND provider = ? AND external_account_id = ?
	`, owner.ID, binding.Provider, binding.ExternalAccountID).Scan(&nonce, &ciphertext); err != nil {
		t.Fatalf("read raw credential: %v", err)
	}
	for _, secret := range []string{tokens.AccessToken, tokens.RefreshToken} {
		if bytes.Contains(nonce, []byte(secret)) || bytes.Contains(ciphertext, []byte(secret)) {
			t.Fatalf("plaintext token was stored in the credential table")
		}
	}

	got, record, err := vault.Get(ctx, binding)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != tokens {
		t.Fatalf("tokens round trip: got %+v, want %+v", got, tokens)
	}
	if record.Scopes == nil || len(record.Scopes) != 1 || record.Scopes[0] != "drive.file" {
		t.Fatalf("scopes: got %#v", record.Scopes)
	}

	if _, _, err := vault.Get(ctx, credentials.Binding{
		StudentID:         other.ID,
		Provider:          binding.Provider,
		ExternalAccountID: binding.ExternalAccountID,
	}); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("cross-student read: got %v, want ErrNotFound", err)
	}

	if err := vault.Delete(ctx, binding); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, _, err := vault.Get(ctx, binding); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("read after delete: got %v, want ErrNotFound", err)
	}
}

// TestCredentialStorePostgresParity runs the same seal, scope, ownership and
// deletion checks on Postgres. The store is skipped unless TEST_POSTGRES_DSN is
// set, because the suite must pass on a machine without a database server.
func TestCredentialStorePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	suffix := time.Now().UnixNano()
	owner, err := store.CreateStudent(fmt.Sprintf("credential pg owner %d", suffix))
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	other, err := store.CreateStudent(fmt.Sprintf("credential pg other %d", suffix))
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: bytes.Repeat([]byte{0x43}, 32)})
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		t.Fatalf("vault: %v", err)
	}
	ctx := context.Background()
	binding := credentials.Binding{
		StudentID:         owner.ID,
		Provider:          "google",
		ExternalAccountID: fmt.Sprintf("google-pg-account-%d", suffix),
	}
	tokens := credentials.Tokens{
		AccessToken:  "postgres-access-token-never-in-the-database",
		RefreshToken: "postgres-refresh-token-never-in-the-database",
	}
	if err := vault.Put(ctx, binding, tokens, []string{"drive.file"}, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("put: %v", err)
	}

	var nonce, ciphertext []byte
	if err := store.db.QueryRow(`
		SELECT nonce, ciphertext FROM integration_credentials
		WHERE student_id = $1 AND provider = $2 AND external_account_id = $3
	`, owner.ID, binding.Provider, binding.ExternalAccountID).Scan(&nonce, &ciphertext); err != nil {
		t.Fatalf("read raw credential: %v", err)
	}
	for _, secret := range []string{tokens.AccessToken, tokens.RefreshToken} {
		if bytes.Contains(nonce, []byte(secret)) || bytes.Contains(ciphertext, []byte(secret)) {
			t.Fatalf("plaintext token was stored in the credential table")
		}
	}

	got, record, err := vault.Get(ctx, binding)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != tokens {
		t.Fatalf("tokens round trip: got %+v, want %+v", got, tokens)
	}
	if record.Scopes == nil || len(record.Scopes) != 1 || record.Scopes[0] != "drive.file" {
		t.Fatalf("scopes: got %#v", record.Scopes)
	}

	if _, _, err := vault.Get(ctx, credentials.Binding{
		StudentID:         other.ID,
		Provider:          binding.Provider,
		ExternalAccountID: binding.ExternalAccountID,
	}); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("cross-student read: got %v, want ErrNotFound", err)
	}

	if err := vault.Delete(ctx, binding); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, _, err := vault.Get(ctx, binding); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("read after delete: got %v, want ErrNotFound", err)
	}
}
