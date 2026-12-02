package credentials

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func testKey(fill byte) []byte {
	return bytes.Repeat([]byte{fill}, 32)
}

func testVault(t *testing.T) (*Vault, *StaticKeyring, *MemoryStore) {
	t.Helper()
	keys := map[int][]byte{1: testKey(0x11), 2: testKey(0x22)}
	ring, err := NewStaticKeyring(1, keys)
	if err != nil {
		t.Fatal(err)
	}
	store := NewMemoryStore()
	vault, err := NewVault(ring, store)
	if err != nil {
		t.Fatal(err)
	}
	return vault, ring, store
}

func testBinding(student string) Binding {
	return Binding{StudentID: student, Provider: "google", ExternalAccountID: "acct-1"}
}

func testTokens() Tokens {
	return Tokens{AccessToken: "access-token-value", RefreshToken: "refresh-token-value"}
}

func TestVaultRoundTripAndCiphertextOnlyAtRest(t *testing.T) {
	vault, _, store := testVault(t)
	ctx := context.Background()
	binding := testBinding("student-a")
	expires := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)

	if err := vault.Put(ctx, binding, testTokens(), []string{"drive.file"}, expires); err != nil {
		t.Fatal(err)
	}

	tokens, record, err := vault.Get(ctx, binding)
	if err != nil {
		t.Fatal(err)
	}
	if tokens != testTokens() {
		t.Fatalf("tokens round trip: got %+v", tokens)
	}
	if record.Sealed.Version != 1 {
		t.Fatalf("key version: got %d want 1", record.Sealed.Version)
	}
	if len(record.Sealed.Nonce) == 0 || len(record.Sealed.Ciphertext) == 0 {
		t.Fatal("sealed record has no nonce or ciphertext")
	}
	if len(record.Scopes) != 1 || record.Scopes[0] != "drive.file" {
		t.Fatalf("scopes: got %v", record.Scopes)
	}
	if !record.ExpiresAt.Equal(expires) {
		t.Fatalf("expiry: got %s want %s", record.ExpiresAt, expires)
	}

	stored, err := store.Get(ctx, binding.StudentID, binding.Provider, binding.ExternalAccountID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"access-token-value", "refresh-token-value"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Fatalf("stored record contains plaintext %q", secret)
		}
	}
}

func TestVaultRejectsAnotherLearner(t *testing.T) {
	vault, _, _ := testVault(t)
	ctx := context.Background()
	if err := vault.Put(ctx, testBinding("student-a"), testTokens(), nil, time.Time{}); err != nil {
		t.Fatal(err)
	}

	_, _, err := vault.Get(ctx, testBinding("student-b"))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("different learner: got %v want ErrNotFound", err)
	}
}

func TestVaultRejectsARecordFromAConfusedStore(t *testing.T) {
	_, ring, _ := testVault(t)
	ctx := context.Background()
	envelope, err := NewEnvelope(ring)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := envelope.Seal(ctx, testBinding("student-a"), testTokens())
	if err != nil {
		t.Fatal(err)
	}
	leaky := &leakyStore{record: Record{
		StudentID:         "student-a",
		Provider:          "google",
		ExternalAccountID: "acct-1",
		Sealed:            sealed,
	}}
	vault, err := NewVault(ring, leaky)
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = vault.Get(ctx, testBinding("student-b"))
	if !errors.Is(err, ErrIsolation) {
		t.Fatalf("confused store: got %v want ErrIsolation", err)
	}
}

func TestVaultRejectsTamperedCiphertext(t *testing.T) {
	vault, _, store := testVault(t)
	ctx := context.Background()
	binding := testBinding("student-a")
	if err := vault.Put(ctx, binding, testTokens(), nil, time.Time{}); err != nil {
		t.Fatal(err)
	}
	record, err := store.Get(ctx, binding.StudentID, binding.Provider, binding.ExternalAccountID)
	if err != nil {
		t.Fatal(err)
	}
	record.Sealed.Ciphertext[0] ^= 0xff
	if err := store.Put(ctx, *record); err != nil {
		t.Fatal(err)
	}

	_, _, err = vault.Get(ctx, binding)
	if !errors.Is(err, ErrIsolation) {
		t.Fatalf("tampered record: got %v want ErrIsolation", err)
	}
}

func TestVaultRotationPreservesTokensAndUsesNewVersion(t *testing.T) {
	vault, ring, store := testVault(t)
	ctx := context.Background()
	binding := testBinding("student-a")
	if err := vault.Put(ctx, binding, testTokens(), nil, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := ring.SetCurrent(2); err != nil {
		t.Fatal(err)
	}
	if err := vault.Rotate(ctx, binding); err != nil {
		t.Fatal(err)
	}

	tokens, record, err := vault.Get(ctx, binding)
	if err != nil {
		t.Fatal(err)
	}
	if tokens != testTokens() {
		t.Fatalf("tokens after rotation: got %+v", tokens)
	}
	if record.Sealed.Version != 2 {
		t.Fatalf("rotated version: got %d want 2", record.Sealed.Version)
	}

	// A second rotation is a no-op, so a retry cannot churn the record.
	before, _ := store.Get(ctx, binding.StudentID, binding.Provider, binding.ExternalAccountID)
	if err := vault.Rotate(ctx, binding); err != nil {
		t.Fatal(err)
	}
	after, _ := store.Get(ctx, binding.StudentID, binding.Provider, binding.ExternalAccountID)
	if !before.UpdatedAt.Equal(after.UpdatedAt) {
		t.Fatal("idempotent rotation changed the stored record")
	}
}

func TestVaultDeleteRemovesTheBinding(t *testing.T) {
	vault, _, _ := testVault(t)
	ctx := context.Background()
	binding := testBinding("student-a")
	if err := vault.Put(ctx, binding, testTokens(), nil, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := vault.Delete(ctx, binding); err != nil {
		t.Fatal(err)
	}
	if _, _, err := vault.Get(ctx, binding); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: got %v want ErrNotFound", err)
	}
}

func TestEnvelopeRejectsBadInput(t *testing.T) {
	_, ring, _ := testVault(t)
	envelope, err := NewEnvelope(ring)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := envelope.Seal(ctx, Binding{Provider: "google"}, testTokens()); !errors.Is(err, ErrMalformed) {
		t.Fatalf("missing learner: got %v", err)
	}
	if _, err := envelope.Seal(ctx, testBinding("student-a"), Tokens{}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("empty access token: got %v", err)
	}
	if _, err := envelope.Open(ctx, testBinding("student-a"), Sealed{}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("empty sealed record: got %v", err)
	}
	if _, err := envelope.Open(ctx, testBinding("student-a"), Sealed{Version: 99, Nonce: make([]byte, 12), Ciphertext: []byte("x")}); !errors.Is(err, ErrKey) {
		t.Fatalf("missing key version: got %v", err)
	}
}

func TestStaticKeyringValidatesAndCopiesKeys(t *testing.T) {
	if _, err := NewStaticKeyring(1, map[int][]byte{1: testKey(0x11)}); err != nil {
		t.Fatalf("valid keyring: %v", err)
	}
	if _, err := NewStaticKeyring(1, map[int][]byte{1: make([]byte, 31)}); !errors.Is(err, ErrKey) {
		t.Fatalf("short key: got %v", err)
	}
	if _, err := NewStaticKeyring(2, map[int][]byte{1: testKey(0x11)}); !errors.Is(err, ErrKey) {
		t.Fatalf("missing current key: got %v", err)
	}

	key := testKey(0x11)
	ring, err := NewStaticKeyring(1, map[int][]byte{1: key})
	if err != nil {
		t.Fatal(err)
	}
	key[0] = 0xff
	got, err := ring.Key(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != 0x11 {
		t.Fatal("keyring kept a reference to the caller's key")
	}
}

type leakyStore struct {
	record Record
}

func (s *leakyStore) Put(context.Context, Record) error { return nil }

func (s *leakyStore) Get(context.Context, string, string, string) (*Record, error) {
	record := s.record
	return &record, nil
}

func (s *leakyStore) List(context.Context, string) ([]*Record, error) {
	record := s.record
	return []*Record{&record}, nil
}

func (s *leakyStore) Delete(context.Context, string, string, string) error { return nil }

func TestVaultListReturnsMetadataOnly(t *testing.T) {
	vault, _, _ := testVault(t)
	ctx := context.Background()
	expires := time.Date(2027, 2, 3, 4, 5, 6, 0, time.UTC)
	if err := vault.Put(ctx, testBinding("student-a"), testTokens(), []string{"drive.file"}, expires); err != nil {
		t.Fatal(err)
	}
	list, err := vault.List(ctx, "student-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("list: got %d connections", len(list))
	}
	got := list[0]
	if got.Provider != "google" || got.ExternalAccountID != "acct-1" {
		t.Fatalf("connection: got %+v", got)
	}
	if len(got.Scopes) != 1 || got.Scopes[0] != "drive.file" {
		t.Fatalf("scopes: got %v", got.Scopes)
	}
	if !got.ExpiresAt.Equal(expires) || got.UpdatedAt.IsZero() {
		t.Fatalf("metadata timestamps: got expiry %s updated %s", got.ExpiresAt, got.UpdatedAt)
	}
}

func TestVaultListRejectsCrossTenantRows(t *testing.T) {
	vault, ring, store := testVault(t)
	ctx := context.Background()
	if err := vault.Put(ctx, testBinding("student-a"), testTokens(), []string{"drive.file"}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	record, err := store.Get(ctx, "student-a", "google", "acct-1")
	if err != nil {
		t.Fatal(err)
	}
	leaky, err := NewVault(ring, &leakyStore{record: *record})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := leaky.List(ctx, "student-b"); !errors.Is(err, ErrIsolation) {
		t.Fatalf("cross-tenant list: got %v want ErrIsolation", err)
	}
}
