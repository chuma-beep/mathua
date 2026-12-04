package storage

import (
	"testing"
	"time"
)

func TestPersonalAccessTokenLifecycleAndIsolation(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer store.Close()

	alice, err := store.CreateStudent("Alice")
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := store.CreateStudent("Bob")
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}

	now := time.Now().UTC()
	future := now.Add(24 * time.Hour)
	past := now.Add(-1 * time.Hour)
	tokens := store.PersonalTokens()

	if err := tokens.CreatePersonalToken(PersonalAccessToken{
		ID:          "tok-1",
		StudentID:   alice.ID,
		Name:        "Claude Desktop",
		TokenPrefix: "mth_pat_abcd",
		TokenHash:   "hash-active",
		Scopes:      "read:study",
		CreatedAt:   now,
		ExpiresAt:   &future,
	}); err != nil {
		t.Fatalf("create active token: %v", err)
	}
	if err := tokens.CreatePersonalToken(PersonalAccessToken{
		ID:          "tok-expired",
		StudentID:   alice.ID,
		Name:        "Old Laptop",
		TokenPrefix: "mth_pat_old0",
		TokenHash:   "hash-expired",
		Scopes:      "read:study",
		CreatedAt:   now.Add(-48 * time.Hour),
		ExpiresAt:   &past,
	}); err != nil {
		t.Fatalf("create expired token: %v", err)
	}

	count, err := tokens.CountActivePersonalTokens(alice.ID, now)
	if err != nil || count != 1 {
		t.Fatalf("CountActivePersonalTokens = %d, err=%v; want 1", count, err)
	}

	found, err := tokens.LookupPersonalTokenByHash("hash-active", now)
	if err != nil || found == nil || found.StudentID != alice.ID || found.ID != "tok-1" {
		t.Fatalf("LookupPersonalTokenByHash active = %+v, err=%v", found, err)
	}
	expired, err := tokens.LookupPersonalTokenByHash("hash-expired", now)
	if err != nil || expired != nil {
		t.Fatalf("expected nil for expired token, got %+v, err=%v", expired, err)
	}

	usedAt := now.Add(2 * time.Minute)
	if err := tokens.TouchPersonalToken("tok-1", usedAt); err != nil {
		t.Fatalf("TouchPersonalToken: %v", err)
	}
	listed, err := tokens.ListPersonalTokens(alice.ID)
	if err != nil || len(listed) != 2 {
		t.Fatalf("ListPersonalTokens = %d, err=%v", len(listed), err)
	}
	if listed[0].LastUsedAt == nil || !listed[0].LastUsedAt.Equal(usedAt) {
		t.Fatalf("expected last_used_at=%v, got %+v", usedAt, listed[0].LastUsedAt)
	}

	// Bob cannot revoke Alice's token.
	ok, err := tokens.RevokePersonalToken(bob.ID, "tok-1", now)
	if err != nil || ok {
		t.Fatalf("cross-owner revoke should fail: ok=%v err=%v", ok, err)
	}

	// Alice can revoke her own token and lookup immediately stops returning it.
	ok, err = tokens.RevokePersonalToken(alice.ID, "tok-1", now)
	if err != nil || !ok {
		t.Fatalf("owner revoke failed: ok=%v err=%v", ok, err)
	}
	afterRevoke, err := tokens.LookupPersonalTokenByHash("hash-active", now)
	if err != nil || afterRevoke != nil {
		t.Fatalf("revoked token still resolved: %+v, err=%v", afterRevoke, err)
	}
}
