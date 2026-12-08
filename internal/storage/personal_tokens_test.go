package storage

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func exercisePersonalTokenStore(t *testing.T, repo Repository, tokens PersonalTokenStore, suffix string) {
	t.Helper()

	alice, err := repo.CreateStudent("Alice-" + suffix)
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := repo.CreateStudent("Bob-" + suffix)
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	future := now.Add(24 * time.Hour)
	past := now.Add(-1 * time.Hour)
	idActive := "tok-active-" + suffix
	idExpired := "tok-expired-" + suffix
	idHashRevoke := "tok-hashrev-" + suffix
	hashActive := "hash-active-" + suffix
	hashExpired := "hash-expired-" + suffix
	hashRevoke := "hash-revoke-" + suffix

	if err := tokens.CreatePersonalToken(PersonalAccessToken{
		ID:          idActive,
		StudentID:   alice.ID,
		Name:        "Claude Desktop",
		TokenPrefix: "mth_pat_abcd",
		TokenHash:   hashActive,
		Scopes:      "read:study",
		CreatedAt:   now,
		ExpiresAt:   &future,
	}); err != nil {
		t.Fatalf("create active token: %v", err)
	}
	if err := tokens.CreatePersonalToken(PersonalAccessToken{
		ID:          idExpired,
		StudentID:   alice.ID,
		Name:        "Old Laptop",
		TokenPrefix: "mth_pat_old0",
		TokenHash:   hashExpired,
		Scopes:      "read:study",
		CreatedAt:   now.Add(-48 * time.Hour),
		ExpiresAt:   &past,
	}); err != nil {
		t.Fatalf("create expired token: %v", err)
	}
	if err := tokens.CreatePersonalToken(PersonalAccessToken{
		ID:          idHashRevoke,
		StudentID:   alice.ID,
		Name:        "OAuth Client",
		TokenPrefix: "mth_pat_oaut",
		TokenHash:   hashRevoke,
		Scopes:      "read:study",
		CreatedAt:   now.Add(-1 * time.Minute),
		ExpiresAt:   &future,
	}); err != nil {
		t.Fatalf("create hash-revoke token: %v", err)
	}

	count, err := tokens.CountActivePersonalTokens(alice.ID, now)
	if err != nil || count != 2 {
		t.Fatalf("CountActivePersonalTokens = %d, err=%v; want 2", count, err)
	}

	found, err := tokens.LookupPersonalTokenByHash(hashActive, now)
	if err != nil || found == nil || found.StudentID != alice.ID || found.ID != idActive {
		t.Fatalf("LookupPersonalTokenByHash active = %+v, err=%v", found, err)
	}
	expired, err := tokens.LookupPersonalTokenByHash(hashExpired, now)
	if err != nil || expired != nil {
		t.Fatalf("expected nil for expired token, got %+v, err=%v", expired, err)
	}

	usedAt := now.Add(2 * time.Minute)
	if err := tokens.TouchPersonalToken(idActive, usedAt); err != nil {
		t.Fatalf("TouchPersonalToken: %v", err)
	}
	listed, err := tokens.ListPersonalTokens(alice.ID)
	if err != nil || len(listed) != 3 {
		t.Fatalf("ListPersonalTokens = %d, err=%v; want 3", len(listed), err)
	}
	if listed[0].LastUsedAt == nil || !listed[0].LastUsedAt.Equal(usedAt) {
		t.Fatalf("expected last_used_at=%v, got %+v", usedAt, listed[0].LastUsedAt)
	}

	// Bob cannot revoke Alice's token.
	ok, err := tokens.RevokePersonalToken(bob.ID, idActive, now)
	if err != nil || ok {
		t.Fatalf("cross-owner revoke should fail: ok=%v err=%v", ok, err)
	}

	// Alice can revoke her own token and lookup immediately stops returning it.
	ok, err = tokens.RevokePersonalToken(alice.ID, idActive, now)
	if err != nil || !ok {
		t.Fatalf("owner revoke failed: ok=%v err=%v", ok, err)
	}
	afterRevoke, err := tokens.LookupPersonalTokenByHash(hashActive, now)
	if err != nil || afterRevoke != nil {
		t.Fatalf("revoked token still resolved: %+v, err=%v", afterRevoke, err)
	}

	// RFC 7009 revoke by hash revokes once, is idempotent on repeat and stops lookup.
	ok, err = tokens.RevokePersonalTokenByHash(hashRevoke, now)
	if err != nil || !ok {
		t.Fatalf("RevokePersonalTokenByHash first call: ok=%v err=%v", ok, err)
	}
	ok, err = tokens.RevokePersonalTokenByHash(hashRevoke, now)
	if err != nil || ok {
		t.Fatalf("RevokePersonalTokenByHash second call should return false: ok=%v err=%v", ok, err)
	}
	afterHashRevoke, err := tokens.LookupPersonalTokenByHash(hashRevoke, now)
	if err != nil || afterHashRevoke != nil {
		t.Fatalf("hash-revoked token still resolved: %+v, err=%v", afterHashRevoke, err)
	}
}

func TestPersonalAccessTokenLifecycleAndIsolation(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer store.Close()
	exercisePersonalTokenStore(t, store, store.PersonalTokens(), "sqlite")
}

func TestPersonalAccessTokenLifecyclePostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres personal token parity")
	}
	pg, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("NewPostgresStore: %v", err)
	}
	defer pg.Close()
	suffix := fmt.Sprintf("pg-%d", time.Now().UnixNano())
	exercisePersonalTokenStore(t, pg, pg.PersonalTokens(), suffix)
}
