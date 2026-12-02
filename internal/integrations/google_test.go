package integrations

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

func googleTestProvider(t *testing.T, handler http.Handler) *GoogleProvider {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: rewriteTransport{target: target}}
	provider, err := NewGoogleProvider(GoogleConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "https://mathua.example/api/integrations/google/callback",
		HTTPClient:   client,
	})
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

type rewriteTransport struct {
	target *url.URL
}

func (t rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	copied := req.Clone(req.Context())
	copied.URL.Scheme = t.target.Scheme
	copied.URL.Host = t.target.Host
	return http.DefaultTransport.RoundTrip(copied)
}

func TestGoogleProviderConfigIsNarrow(t *testing.T) {
	provider, err := NewGoogleProvider(GoogleConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "https://mathua.example/api/integrations/google/callback",
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := provider.OAuthConfig()
	if cfg.Provider != "google" || cfg.AuthURL != googleAuthURL || cfg.TokenURL != googleTokenURL {
		t.Fatalf("unexpected OAuth endpoints: %+v", cfg)
	}
	if !cfg.UsePKCE || cfg.ClientAuth != oauth.ClientAuthPost {
		t.Fatalf("google must use PKCE and client_secret_post: %+v", cfg)
	}
	if cfg.ExtraAuthParams["access_type"] != "offline" {
		t.Fatalf("google must request offline access: %+v", cfg.ExtraAuthParams)
	}
	var drive bool
	for _, scope := range cfg.Scopes {
		if scope == GoogleDriveFileScope {
			drive = true
		}
		if scope == "https://www.googleapis.com/auth/drive" || scope == "https://www.googleapis.com/auth/drive.readonly" {
			t.Fatalf("google registration requested a whole-drive scope: %s", scope)
		}
	}
	if !drive {
		t.Fatalf("google registration is missing drive.file: %v", cfg.Scopes)
	}
	cfg.Scopes[0] = "mutated"
	if provider.OAuthConfig().Scopes[0] == "mutated" {
		t.Fatal("OAuthConfig exposed the provider's scope slice")
	}
}

func TestGoogleProviderFetchesAccount(t *testing.T) {
	provider := googleTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2/v2/userinfo" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Errorf("unexpected authorization header %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"google-123","email":"ada@example.com","name":"Ada Lovelace"}`))
	}))
	account, err := provider.FetchAccount(context.Background(), oauth.Token{AccessToken: "access-token"})
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "google-123" || account.Email != "ada@example.com" || account.Name != "Ada Lovelace" {
		t.Fatalf("unexpected account: %+v", account)
	}
}

func TestGoogleProviderRejectsBadUserInfo(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{name: "status", status: http.StatusUnauthorized, body: `{}`, wantErr: "status 401"},
		{name: "json", status: http.StatusOK, body: `{`, wantErr: "decode"},
		{name: "missing id", status: http.StatusOK, body: `{"email":"a@example.com"}`, wantErr: "has no account id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			provider := googleTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			_, err := provider.FetchAccount(context.Background(), oauth.Token{AccessToken: "access-token"})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestNewGoogleProviderRequiresRegistration(t *testing.T) {
	if _, err := NewGoogleProvider(GoogleConfig{ClientID: "id"}); err == nil {
		t.Fatal("expected an error for an incomplete Google registration")
	}
}
