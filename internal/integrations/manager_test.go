package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

type testStateStore struct {
	mu      sync.Mutex
	pending map[string]oauth.Pending
}

func (s *testStateStore) Create(_ context.Context, p oauth.Pending) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		s.pending = map[string]oauth.Pending{}
	}
	s.pending[p.StateHash] = p
	return nil
}

func (s *testStateStore) Consume(_ context.Context, hash string) (*oauth.Pending, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pending[hash]
	if !ok {
		return nil, oauth.ErrStateNotFound
	}
	delete(s.pending, hash)
	return &p, nil
}

func (s *testStateStore) DeleteExpired(_ context.Context, before time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n int64
	for hash, p := range s.pending {
		if p.ExpiresAt.Before(before) {
			delete(s.pending, hash)
			n++
		}
	}
	return n, nil
}

type testProvider struct {
	cfg     oauth.Config
	account Account
	err     error
}

func (p *testProvider) Name() string              { return "google" }
func (p *testProvider) Label() string             { return "Google Drive" }
func (p *testProvider) OAuthConfig() oauth.Config { return p.cfg }
func (p *testProvider) FetchAccount(_ context.Context, token oauth.Token) (Account, error) {
	if p.err != nil {
		return Account{}, p.err
	}
	if token.AccessToken == "" {
		return Account{}, errors.New("missing access token")
	}
	return p.account, nil
}

func testTokenServer(t *testing.T, refresh *string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("token method: got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("code") != "code-1" {
			t.Errorf("code: got %q", r.Form.Get("code"))
		}
		if r.Form.Get("code_verifier") == "" {
			t.Error("PKCE verifier was not sent")
		}
		if r.Form.Get("redirect_uri") != "https://mathua.example.test/api/integrations/oauth/google/callback" {
			t.Errorf("redirect: got %q", r.Form.Get("redirect_uri"))
		}
		w.Header().Set("Content-Type", "application/json")
		refreshPart := ""
		if refresh != nil && *refresh != "" {
			refreshPart = fmt.Sprintf(`,"refresh_token":%q`, *refresh)
		}
		fmt.Fprintf(w, `{"access_token":"access-token-value","token_type":"Bearer","expires_in":3600,"scope":"drive.file openid"%s}`, refreshPart)
	}))
}

func newTestManager(t *testing.T, provider Provider, tokenURL string) (*Manager, *credentials.Vault, *credentials.MemoryStore, *testStateStore) {
	t.Helper()
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: bytes.Repeat([]byte{0x42}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	store := credentials.NewMemoryStore()
	vault, err := credentials.NewVault(ring, store)
	if err != nil {
		t.Fatal(err)
	}
	states := &testStateStore{}
	manager, err := NewManager([]Provider{provider}, states, vault)
	if err != nil {
		t.Fatal(err)
	}
	return manager, vault, store, states
}

func beginState(t *testing.T, manager *Manager, returnTo string) string {
	t.Helper()
	raw, err := manager.Begin(context.Background(), "student-a", "google", returnTo)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	state := u.Query().Get("state")
	if state == "" {
		t.Fatal("authorization URL has no state")
	}
	if u.Query().Get("code_challenge_method") != "S256" {
		t.Fatal("authorization URL has no S256 challenge")
	}
	return state
}

func TestManagerCompleteStoresSealedTokensAndReturnsMetadata(t *testing.T) {
	refresh := "refresh-token-value"
	server := testTokenServer(t, &refresh)
	defer server.Close()
	provider := &testProvider{
		cfg: oauth.Config{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			AuthURL:      "https://accounts.example.test/auth",
			TokenURL:     server.URL,
			RedirectURL:  "https://mathua.example.test/api/integrations/oauth/google/callback",
			Scopes:       []string{"drive.file", "openid"},
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
		},
		account: Account{ID: "external-account-1", Email: "learner@example.test"},
	}
	manager, vault, store, _ := newTestManager(t, provider, server.URL)
	state := beginState(t, manager, "/course-mapper")

	connection, returnTo, err := manager.Complete(context.Background(), "google", state, "code-1")
	if err != nil {
		t.Fatal(err)
	}
	if returnTo != "/course-mapper" {
		t.Fatalf("return path: got %q", returnTo)
	}
	if connection.Provider != "google" || connection.ExternalAccountID != "external-account-1" {
		t.Fatalf("connection: got %+v", connection)
	}
	if len(connection.Scopes) != 2 {
		t.Fatalf("scopes: got %v", connection.Scopes)
	}
	if connection.ExpiresAt.IsZero() || connection.UpdatedAt.IsZero() {
		t.Fatalf("timestamps: got %+v", connection)
	}

	binding := credentials.Binding{StudentID: "student-a", Provider: "google", ExternalAccountID: "external-account-1"}
	tokens, _, err := vault.Get(context.Background(), binding)
	if err != nil {
		t.Fatal(err)
	}
	if tokens.AccessToken != "access-token-value" || tokens.RefreshToken != "refresh-token-value" {
		t.Fatalf("tokens: got %+v", tokens)
	}

	record, err := store.Get(context.Background(), binding.StudentID, binding.Provider, binding.ExternalAccountID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"access-token-value", "refresh-token-value"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Fatalf("stored credential contains plaintext %q", secret)
		}
	}

	connections, err := manager.List(context.Background(), "student-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(connections) != 1 || connections[0].ExternalAccountID != "external-account-1" {
		t.Fatalf("list: got %+v", connections)
	}
	other, err := manager.List(context.Background(), "student-b")
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 0 {
		t.Fatalf("cross-student list returned %+v", other)
	}
}

func TestManagerReconnectPreservesRefreshToken(t *testing.T) {
	first := "refresh-token-value"
	server := testTokenServer(t, &first)
	defer server.Close()
	provider := &testProvider{
		cfg: oauth.Config{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			AuthURL:      "https://accounts.example.test/auth",
			TokenURL:     server.URL,
			RedirectURL:  "https://mathua.example.test/api/integrations/oauth/google/callback",
			Scopes:       []string{"drive.file"},
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
		},
		account: Account{ID: "external-account-1"},
	}
	manager, vault, _, _ := newTestManager(t, provider, server.URL)
	if _, _, err := manager.Complete(context.Background(), "google", beginState(t, manager, "/"), "code-1"); err != nil {
		t.Fatal(err)
	}

	first = ""
	if _, _, err := manager.Complete(context.Background(), "google", beginState(t, manager, "/"), "code-1"); err != nil {
		t.Fatal(err)
	}
	binding := credentials.Binding{StudentID: "student-a", Provider: "google", ExternalAccountID: "external-account-1"}
	tokens, _, err := vault.Get(context.Background(), binding)
	if err != nil {
		t.Fatal(err)
	}
	if tokens.RefreshToken != "refresh-token-value" {
		t.Fatalf("reconnect erased the refresh token: got %+v", tokens)
	}
}

func TestManagerRejectsUnsafeReturnPaths(t *testing.T) {
	server := testTokenServer(t, nil)
	defer server.Close()
	provider := &testProvider{
		cfg: oauth.Config{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			AuthURL:      "https://accounts.example.test/auth",
			TokenURL:     server.URL,
			RedirectURL:  "https://mathua.example.test/api/integrations/oauth/google/callback",
			Scopes:       []string{"drive.file"},
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
		},
		account: Account{ID: "external-account-1"},
	}
	manager, _, _, _ := newTestManager(t, provider, server.URL)
	for _, raw := range []string{"https://evil.example", "//evil.example/path", "/safe\\evil", "/safe\npath"} {
		if _, err := manager.Begin(context.Background(), "student-a", "google", raw); !errors.Is(err, ErrInvalidReturnTo) {
			t.Errorf("return path %q: got %v want ErrInvalidReturnTo", raw, err)
		}
	}
}

func TestManagerRejectsReplayAndEmptyAccount(t *testing.T) {
	server := testTokenServer(t, nil)
	defer server.Close()
	provider := &testProvider{
		cfg: oauth.Config{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			AuthURL:      "https://accounts.example.test/auth",
			TokenURL:     server.URL,
			RedirectURL:  "https://mathua.example.test/api/integrations/oauth/google/callback",
			Scopes:       []string{"drive.file"},
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
		},
		account: Account{ID: ""},
	}
	manager, _, _, _ := newTestManager(t, provider, server.URL)
	state := beginState(t, manager, "/")
	if _, _, err := manager.Complete(context.Background(), "google", state, "code-1"); err == nil || !strings.Contains(err.Error(), "empty account id") {
		t.Fatalf("empty account: got %v", err)
	}
	if _, _, err := manager.Complete(context.Background(), "google", state, "code-1"); !errors.Is(err, oauth.ErrStateNotFound) {
		t.Fatalf("replay: got %v want ErrStateNotFound", err)
	}
}

func TestManagerUnknownProviderAndDisconnect(t *testing.T) {
	server := testTokenServer(t, nil)
	defer server.Close()
	provider := &testProvider{
		cfg: oauth.Config{
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			AuthURL:      "https://accounts.example.test/auth",
			TokenURL:     server.URL,
			RedirectURL:  "https://mathua.example.test/api/integrations/oauth/google/callback",
			Scopes:       []string{"drive.file"},
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
		},
		account: Account{ID: "external-account-1"},
	}
	manager, _, _, _ := newTestManager(t, provider, server.URL)
	if _, err := manager.Begin(context.Background(), "student-a", "unknown", "/"); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("unknown begin: got %v", err)
	}
	if _, _, err := manager.Complete(context.Background(), "unknown", "state", "code"); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("unknown complete: got %v", err)
	}
	if err := manager.Disconnect(context.Background(), "student-a", "google", "external-account-1"); err != nil {
		t.Fatalf("idempotent disconnect: %v", err)
	}
}
