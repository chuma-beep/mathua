package integrations

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
)

// TestRefreshObserverSeesBothOutcomes proves the audit boundary has what it
// needs: a renewal reports success, a grant without a refresh token reports
// ErrReconnectRequired, and a request that used a fresh token reports nothing.
func TestRefreshObserverSeesBothOutcomes(t *testing.T) {
	var calls int64
	server := refreshServer(t, "stored-refresh-token", &calls)
	defer server.Close()

	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	type seen struct {
		provider string
		student  string
		account  string
		err      error
	}
	var events []seen
	manager.SetRefreshObserver(func(_ context.Context, provider, studentID, account string, err error) {
		events = append(events, seen{provider: provider, student: studentID, account: account, err: err})
	})

	// A fresh token is not a renewal, so nothing is reported.
	binding := seedTokens(t, vault, time.Now().UTC().Add(time.Hour))
	if _, err := manager.AccessToken(context.Background(), binding); err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("a fresh token reported a renewal: %+v", events)
	}

	// An expired grant renews and reports success.
	binding = seedTokens(t, vault, time.Now().UTC().Add(-time.Minute))
	if _, err := manager.AccessToken(context.Background(), binding); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("renewal events = %+v", events)
	}
	got := events[0]
	if got.provider != "google" || got.student != "student-a" || got.account != "external-account-1" || got.err != nil {
		t.Fatalf("renewal event = %+v", got)
	}

	// A grant with no refresh token is a reconnect, not a silent success.
	if err := vault.Put(context.Background(), binding,
		credentials.Tokens{AccessToken: "expired-access-token"}, []string{"drive.file"}, time.Now().UTC().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.AccessToken(context.Background(), binding); !errors.Is(err, ErrReconnectRequired) {
		t.Fatalf("missing refresh token = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("reconnect events = %+v", events)
	}
	if !errors.Is(events[1].err, ErrReconnectRequired) {
		t.Fatalf("reconnect event error = %v", events[1].err)
	}
}
