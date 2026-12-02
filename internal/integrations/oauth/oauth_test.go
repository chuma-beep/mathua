package oauth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type memoryStateStore struct {
	mu      sync.Mutex
	pending map[string]Pending
	last    Pending
}

func (m *memoryStateStore) Create(_ context.Context, p Pending) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending == nil {
		m.pending = map[string]Pending{}
	}
	if _, exists := m.pending[p.StateHash]; exists {
		return errors.New("duplicate state")
	}
	m.pending[p.StateHash] = p
	m.last = p
	return nil
}

func (m *memoryStateStore) Consume(_ context.Context, hash string) (*Pending, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.pending[hash]
	if !ok {
		return nil, ErrStateNotFound
	}
	delete(m.pending, hash)
	return &p, nil
}

func (m *memoryStateStore) DeleteExpired(_ context.Context, before time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for hash, p := range m.pending {
		if p.ExpiresAt.Before(before) {
			delete(m.pending, hash)
			n++
		}
	}
	return n, nil
}

func testConfig(tokenURL string) Config {
	return Config{
		Provider:     "google",
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		AuthURL:      "https://accounts.example.test/auth",
		TokenURL:     tokenURL,
		RedirectURL:  "https://mathua.example.test/api/integrations/oauth/google/callback",
		Scopes:       []string{"https://www.googleapis.com/auth/drive.file", "openid"},
		UsePKCE:      true,
		ClientAuth:   ClientAuthPost,
	}
}

func TestBeginAndCompletePKCE(t *testing.T) {
	var gotVerifier string
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		gotVerifier = r.Form.Get("code_verifier")
		if r.Form.Get("code") != "code-1" {
			t.Errorf("code = %q", r.Form.Get("code"))
		}
		if r.Form.Get("client_secret") != "client-secret" {
			t.Errorf("client secret missing")
		}
		_, _ = io.WriteString(w, `{"access_token":"access-1","refresh_token":"refresh-1","token_type":"Bearer","scope":"openid drive.file","expires_in":3600}`)
	}))
	defer tokenServer.Close()

	store := &memoryStateStore{}
	m, err := NewManager(testConfig(tokenServer.URL), store)
	if err != nil {
		t.Fatal(err)
	}
	authURL, err := m.Begin(context.Background(), "student-1", "/settings/integrations")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	state := q.Get("state")
	if state == "" || q.Get("code_challenge") == "" || q.Get("code_challenge_method") != "S256" {
		t.Fatalf("authorization URL lacks PKCE or state: %s", authURL)
	}
	if got := q.Get("scope"); got != "https://www.googleapis.com/auth/drive.file openid" {
		t.Errorf("scope = %q", got)
	}
	if store.last.Verifier == "" {
		t.Fatal("PKCE verifier was not stored")
	}
	wantChallenge := challengeForTest(store.last.Verifier)
	if q.Get("code_challenge") != wantChallenge {
		t.Errorf("challenge = %q, want %q", q.Get("code_challenge"), wantChallenge)
	}

	tok, pending, err := m.Complete(context.Background(), state, "code-1")
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "access-1" || tok.RefreshToken != "refresh-1" {
		t.Fatalf("token = %+v", tok)
	}
	if gotVerifier != store.last.Verifier {
		t.Errorf("token endpoint verifier = %q, want %q", gotVerifier, store.last.Verifier)
	}
	if pending.ReturnTo != "/settings/integrations" {
		t.Errorf("return path = %q", pending.ReturnTo)
	}
	if tok.ExpiresAt.IsZero() || tok.ExpiresAt.Before(time.Now()) {
		t.Errorf("expiry = %v", tok.ExpiresAt)
	}

	if _, _, err := m.Complete(context.Background(), state, "code-1"); !errors.Is(err, ErrStateNotFound) {
		t.Fatalf("replay error = %v, want ErrStateNotFound", err)
	}
}

func TestCompleteRejectsExpiredState(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("token endpoint must not be called for an expired state")
	}))
	defer tokenServer.Close()
	cfg := testConfig(tokenServer.URL)
	cfg.Now = func() time.Time { return now }
	store := &memoryStateStore{}
	m, err := NewManager(cfg, store)
	if err != nil {
		t.Fatal(err)
	}
	authURL, err := m.Begin(context.Background(), "student-1", "")
	if err != nil {
		t.Fatal(err)
	}
	state := mustQuery(t, authURL).Get("state")
	now = now.Add(stateLifetime + time.Second)
	if _, _, err := m.Complete(context.Background(), state, "code-1"); !errors.Is(err, ErrStateExpired) {
		t.Fatalf("error = %v, want ErrStateExpired", err)
	}
	if _, err := store.Consume(context.Background(), hashState(state)); !errors.Is(err, ErrStateNotFound) {
		t.Fatalf("expired state was not consumed: %v", err)
	}
}

func TestCompleteRejectsProviderMismatch(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("token endpoint must not be called for a mismatched provider")
	}))
	defer tokenServer.Close()
	store := &memoryStateStore{}
	first, err := NewManager(testConfig(tokenServer.URL), store)
	if err != nil {
		t.Fatal(err)
	}
	authURL, err := first.Begin(context.Background(), "student-1", "")
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(tokenServer.URL)
	cfg.Provider = "microsoft"
	second, err := NewManager(cfg, store)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := second.Complete(context.Background(), mustQuery(t, authURL).Get("state"), "code-1"); !errors.Is(err, ErrProviderMismatch) {
		t.Fatalf("error = %v, want ErrProviderMismatch", err)
	}
}

func TestExchangeDoesNotLeakProviderBody(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_grant","detail":"access-1 refresh-1"}`)
	}))
	defer tokenServer.Close()
	store := &memoryStateStore{}
	m, err := NewManager(testConfig(tokenServer.URL), store)
	if err != nil {
		t.Fatal(err)
	}
	authURL, err := m.Begin(context.Background(), "student-1", "")
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = m.Complete(context.Background(), mustQuery(t, authURL).Get("state"), "code-1")
	if !errors.Is(err, ErrExchange) {
		t.Fatalf("error = %v, want ErrExchange", err)
	}
	if strings.Contains(err.Error(), "access-1") || strings.Contains(err.Error(), "refresh-1") {
		t.Fatalf("error leaked provider body: %v", err)
	}
}

func TestPublicClientRequiresPKCE(t *testing.T) {
	cfg := testConfig("https://example.test/token")
	cfg.ClientAuth = ClientAuthNone
	cfg.ClientSecret = ""
	cfg.UsePKCE = false
	if _, err := NewManager(cfg, &memoryStateStore{}); err == nil {
		t.Fatal("public client without PKCE was accepted")
	}
}

func TestBeginRequiresStudent(t *testing.T) {
	store := &memoryStateStore{}
	m, err := NewManager(testConfig("https://example.test/token"), store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Begin(context.Background(), "", ""); err == nil {
		t.Fatal("Begin accepted an empty student")
	}
}

func TestRefreshUsesTheRefreshGrant(t *testing.T) {
	var form url.Values
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		form = r.Form
		_, _ = io.WriteString(w, `{"access_token":"access-2","refresh_token":"refresh-2","token_type":"Bearer","expires_in":1800,"scope":"drive.file"}`)
	}))
	defer tokenServer.Close()

	m, err := NewManager(testConfig(tokenServer.URL), &memoryStateStore{})
	if err != nil {
		t.Fatal(err)
	}
	token, err := m.Refresh(context.Background(), "refresh-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := form.Get("grant_type"); got != "refresh_token" {
		t.Errorf("grant_type = %q, want refresh_token", got)
	}
	if got := form.Get("refresh_token"); got != "refresh-1" {
		t.Errorf("refresh_token = %q, want refresh-1", got)
	}
	if got := form.Get("client_secret"); got != "client-secret" {
		t.Errorf("client_secret = %q", got)
	}
	if form.Get("code") != "" || form.Get("code_verifier") != "" {
		t.Errorf("refresh grant carried code parameters: %v", form)
	}
	if token.AccessToken != "access-2" || token.RefreshToken != "refresh-2" {
		t.Fatalf("token = %+v", token)
	}
	if token.ExpiresAt.IsZero() || token.ExpiresAt.Before(time.Now()) {
		t.Fatalf("expiry = %v", token.ExpiresAt)
	}
	if len(token.Scopes) != 1 || token.Scopes[0] != "drive.file" {
		t.Fatalf("scopes = %v", token.Scopes)
	}
}

func TestRefreshRejectsAnEmptyRefreshToken(t *testing.T) {
	called := false
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer tokenServer.Close()
	m, err := NewManager(testConfig(tokenServer.URL), &memoryStateStore{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Refresh(context.Background(), "  "); !errors.Is(err, ErrNoRefreshToken) {
		t.Fatalf("error = %v, want ErrNoRefreshToken", err)
	}
	if called {
		t.Fatal("token endpoint was called without a refresh token")
	}
}

func challengeForTest(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func mustQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}
