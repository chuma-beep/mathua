package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

func TestOAuthStateStoreConsumesOnce(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("oauth state learner")
	if err != nil {
		t.Fatal(err)
	}
	states := store.OAuthStates()
	now := time.Now().UTC()
	pending := oauth.Pending{
		StateHash:   strings.Repeat("a", 64),
		StudentID:   student.ID,
		Provider:    "google",
		Verifier:    "verifier-1",
		RedirectURL: "https://mathua.test/api/integrations/oauth/google/callback",
		ReturnTo:    "/settings/integrations",
		CreatedAt:   now,
		ExpiresAt:   now.Add(10 * time.Minute),
	}
	if err := states.Create(context.Background(), pending); err != nil {
		t.Fatal(err)
	}
	got, err := states.Consume(context.Background(), pending.StateHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.StudentID != student.ID || got.Provider != "google" || got.Verifier != "verifier-1" ||
		got.ReturnTo != "/settings/integrations" || got.RedirectURL != pending.RedirectURL {
		t.Fatalf("pending = %+v", got)
	}
	if !got.CreatedAt.Equal(now) || !got.ExpiresAt.Equal(pending.ExpiresAt) {
		t.Fatalf("times = %v .. %v", got.CreatedAt, got.ExpiresAt)
	}
	if _, err := states.Consume(context.Background(), pending.StateHash); !errors.Is(err, oauth.ErrStateNotFound) {
		t.Fatalf("second consume = %v, want ErrStateNotFound", err)
	}

	expired := pending
	expired.StateHash = strings.Repeat("b", 64)
	expired.CreatedAt = now.Add(-2 * time.Minute)
	expired.ExpiresAt = now.Add(-time.Minute)
	if err := states.Create(context.Background(), expired); err != nil {
		t.Fatal(err)
	}
	n, err := states.DeleteExpired(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("deleted %d expired states, want 1", n)
	}
	if _, err := states.Consume(context.Background(), expired.StateHash); !errors.Is(err, oauth.ErrStateNotFound) {
		t.Fatalf("expired state survived: %v", err)
	}
}

func TestOAuthStateStoreRejectsInvalidPending(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("oauth invalid learner")
	if err != nil {
		t.Fatal(err)
	}
	states := store.OAuthStates()
	now := time.Now().UTC()
	cases := []oauth.Pending{
		{StudentID: student.ID, Provider: "google", RedirectURL: "https://mathua.test/cb", CreatedAt: now, ExpiresAt: now.Add(time.Minute)},
		{StateHash: strings.Repeat("c", 64), Provider: "google", RedirectURL: "https://mathua.test/cb", CreatedAt: now, ExpiresAt: now.Add(time.Minute)},
		{StateHash: strings.Repeat("d", 64), StudentID: student.ID, RedirectURL: "https://mathua.test/cb", CreatedAt: now, ExpiresAt: now.Add(time.Minute)},
		{StateHash: strings.Repeat("e", 64), StudentID: student.ID, Provider: "google", CreatedAt: now, ExpiresAt: now.Add(time.Minute)},
		{StateHash: strings.Repeat("f", 64), StudentID: student.ID, Provider: "google", RedirectURL: "https://mathua.test/cb", CreatedAt: now, ExpiresAt: now},
	}
	for i, p := range cases {
		if err := states.Create(context.Background(), p); err == nil {
			t.Errorf("case %d was accepted", i)
		}
	}
}

func TestOAuthStateStorePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	student, err := store.CreateStudent(fmt.Sprintf("oauth pg learner %d", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	states := store.OAuthStates()
	now := time.Now().UTC()
	pending := oauth.Pending{
		StateHash:   fmt.Sprintf("%064d", time.Now().UnixNano()),
		StudentID:   student.ID,
		Provider:    "google",
		Verifier:    "verifier-pg",
		RedirectURL: "https://mathua.test/api/integrations/oauth/google/callback",
		ReturnTo:    "/settings/integrations",
		CreatedAt:   now,
		ExpiresAt:   now.Add(10 * time.Minute),
	}
	if err := states.Create(context.Background(), pending); err != nil {
		t.Fatal(err)
	}
	got, err := states.Consume(context.Background(), pending.StateHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.StudentID != student.ID || got.Verifier != "verifier-pg" || got.Provider != "google" {
		t.Fatalf("pending = %+v", got)
	}
	if _, err := states.Consume(context.Background(), pending.StateHash); !errors.Is(err, oauth.ErrStateNotFound) {
		t.Fatalf("second consume = %v, want ErrStateNotFound", err)
	}
}
