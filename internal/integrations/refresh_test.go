package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

// refreshServer accepts only the refresh grant and records how many times it
// was called. Each call answers with a new access token and, when refreshToken
// is non-empty, a rotated refresh token.
func refreshServer(t *testing.T, refreshToken string, calls *int64) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(calls, 1)
		if r.Method != http.MethodPost {
			t.Errorf("token method: got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
			return
		}
		if got := r.Form.Get("grant_type"); got != "refresh_token" {
			t.Errorf("grant_type = %q, want refresh_token", got)
		}
		if got := r.Form.Get("refresh_token"); got != "stored-refresh-token" {
			t.Errorf("refresh_token = %q", got)
		}
		if got := r.Form.Get("client_secret"); got != "client-secret" {
			t.Errorf("client_secret = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		rotated := ""
		if refreshToken != "" {
			rotated = fmt.Sprintf(`,"refresh_token":%q`, refreshToken)
		}
		fmt.Fprintf(w, `{"access_token":"refreshed-access-token","token_type":"Bearer","expires_in":3600,"scope":"drive.file"%s}`, rotated)
	}))
}

func refreshProvider(tokenURL string) *testProvider {
	return &testProvider{
		cfg: oauth.Config{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			AuthURL:      "https://accounts.example.test/auth",
			TokenURL:     tokenURL,
			RedirectURL:  "https://mathua.example.test/api/integrations/google/callback",
			Scopes:       []string{"drive.file"},
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
		},
		account: Account{ID: "external-account-1"},
	}
}

func seedTokens(t *testing.T, vault *credentials.Vault, expiresAt time.Time) credentials.Binding {
	t.Helper()
	binding := credentials.Binding{StudentID: "student-a", Provider: "google", ExternalAccountID: "external-account-1"}
	tokens := credentials.Tokens{AccessToken: "stored-access-token", RefreshToken: "stored-refresh-token"}
	if err := vault.Put(context.Background(), binding, tokens, []string{"drive.file"}, expiresAt); err != nil {
		t.Fatalf("seed vault: %v", err)
	}
	return binding
}

func TestAccessTokenRefreshesAnExpiredGrant(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(-time.Hour))

	token, err := manager.AccessToken(context.Background(), binding)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token != "refreshed-access-token" {
		t.Fatalf("token = %q, want refreshed-access-token", token)
	}
	if got := atomic.LoadInt64(&calls); got != 1 {
		t.Fatalf("token endpoint calls = %d, want 1", got)
	}

	stored, record, err := vault.Get(context.Background(), binding)
	if err != nil {
		t.Fatalf("read vault: %v", err)
	}
	if stored.AccessToken != "refreshed-access-token" {
		t.Fatalf("stored access token = %q", stored.AccessToken)
	}
	if stored.RefreshToken != "stored-refresh-token" {
		t.Fatalf("refresh token was lost or changed: %q", stored.RefreshToken)
	}
	if record.ExpiresAt.Before(time.Now().Add(30 * time.Minute)) {
		t.Fatalf("stored expiry was not extended: %s", record.ExpiresAt)
	}
	if len(record.Scopes) != 1 || record.Scopes[0] != "drive.file" {
		t.Fatalf("scopes after refresh = %v", record.Scopes)
	}
}

func TestAccessTokenSkipsRefreshWhileFresh(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(time.Hour))

	token, err := manager.AccessToken(context.Background(), binding)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token != "stored-access-token" {
		t.Fatalf("token = %q, want stored-access-token", token)
	}
	if got := atomic.LoadInt64(&calls); got != 0 {
		t.Fatalf("token endpoint was called %d times for a fresh grant", got)
	}
}

func TestAccessTokenWithUnknownExpiryIsUsedAsIs(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := seedTokens(t, vault, time.Time{})

	token, err := manager.AccessToken(context.Background(), binding)
	if err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	if token != "stored-access-token" || atomic.LoadInt64(&calls) != 0 {
		t.Fatalf("token = %q, calls = %d", token, atomic.LoadInt64(&calls))
	}
}

func TestAccessTokenRequiresReconnectWithoutARefreshToken(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := credentials.Binding{StudentID: "student-a", Provider: "google", ExternalAccountID: "external-account-1"}
	if err := vault.Put(context.Background(), binding,
		credentials.Tokens{AccessToken: "stored-access-token"}, []string{"drive.file"},
		time.Now().UTC().Add(-time.Hour)); err != nil {
		t.Fatalf("seed vault: %v", err)
	}

	if _, err := manager.AccessToken(context.Background(), binding); !errors.Is(err, ErrReconnectRequired) {
		t.Fatalf("error = %v, want ErrReconnectRequired", err)
	}
	if got := atomic.LoadInt64(&calls); got != 0 {
		t.Fatalf("token endpoint calls = %d, want 0", got)
	}
}

func TestAccessTokenStoresARotatedRefreshToken(t *testing.T) {
	var calls int64
	server := refreshServer(t, "rotated-refresh-token", &calls)
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(-time.Hour))

	if _, err := manager.AccessToken(context.Background(), binding); err != nil {
		t.Fatalf("AccessToken: %v", err)
	}
	stored, _, err := vault.Get(context.Background(), binding)
	if err != nil {
		t.Fatalf("read vault: %v", err)
	}
	if stored.RefreshToken != "rotated-refresh-token" {
		t.Fatalf("refresh token = %q, want rotated-refresh-token", stored.RefreshToken)
	}
}

func TestAccessTokenSerialisesConcurrentRefresh(t *testing.T) {
	var calls int64
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&calls, 1)
		if n == 1 {
			// Hold the first exchange so every other caller is waiting on the
			// per-binding lock while it is in flight.
			<-release
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"refreshed-access-token","token_type":"Bearer","expires_in":3600}`))
	}))
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(-time.Hour))

	const callers = 8
	var wg sync.WaitGroup
	tokens := make([]string, callers)
	errs := make([]error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tokens[i], errs[i] = manager.AccessToken(context.Background(), binding)
		}(i)
	}
	// Every caller is now either inside AccessToken or queued on the lock.
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()

	for i := 0; i < callers; i++ {
		if errs[i] != nil {
			t.Fatalf("caller %d: %v", i, errs[i])
		}
		if tokens[i] != "refreshed-access-token" {
			t.Fatalf("caller %d token = %q", i, tokens[i])
		}
	}
	if got := atomic.LoadInt64(&calls); got != 1 {
		t.Fatalf("concurrent access made %d token requests, want 1", got)
	}
}

func TestAccessTokenRejectsIncompleteBindingAndUnknownProvider(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	manager, vault, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(-time.Hour))

	if _, err := manager.AccessToken(context.Background(), credentials.Binding{Provider: "google"}); err == nil {
		t.Fatal("an empty student was accepted")
	}
	unknown := binding
	unknown.Provider = "microsoft"
	if _, err := manager.AccessToken(context.Background(), unknown); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("unknown provider = %v, want ErrProviderNotFound", err)
	}
	missing := binding
	missing.ExternalAccountID = "other-account"
	if _, err := manager.AccessToken(context.Background(), missing); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("missing credential = %v, want ErrNotFound", err)
	}
}
