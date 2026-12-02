package integrations

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

// Phase 7 counts a provider outage as a bounded failure, not only as an error
// code. These tests hold a provider open and prove the caller gets control back
// rather than waiting on a hung connection.

func TestDriveListRespectsTheClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		_, _ = w.Write([]byte(`{"files":[]}`))
	}))
	defer server.Close()

	drive := NewGoogleDriveWithBase(server.URL, &http.Client{Timeout: 30 * time.Millisecond})
	started := time.Now()
	_, err := drive.List(context.Background(), "token", DriveQuery{})
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("a slow provider returned success")
	}
	if elapsed > 2*time.Second {
		t.Fatalf("the call took %s, the timeout was 30ms", elapsed)
	}
}

func TestDriveListRespectsTheCallerDeadline(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)

	drive := NewGoogleDriveWithBase(server.URL, &http.Client{Timeout: 5 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err := drive.List(ctx, "token", DriveQuery{})
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("a cancelled call returned success")
	}
	if elapsed > 2*time.Second {
		t.Fatalf("cancellation took %s", elapsed)
	}
}

func TestTokenRefreshRespectsTheCallerDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		_, _ = w.Write([]byte(`{"access_token":"late"}`))
	}))
	defer server.Close()

	manager, err := oauth.NewManager(oauth.Config{
		Provider:     "google",
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		AuthURL:      "https://auth.example/authorize",
		TokenURL:     server.URL,
		RedirectURL:  "https://mathua.example/cb",
		ClientAuth:   oauth.ClientAuthPost,
	}, &testStateStore{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, err = manager.Refresh(ctx, "refresh-token")
	elapsed := time.Since(started)
	if !errors.Is(err, oauth.ErrExchange) {
		t.Fatalf("error = %v, want ErrExchange", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("refresh took %s", elapsed)
	}
}
