// Package oauth is the provider-independent OAuth 2.0 foundation for
// integrations. It separates the browser dance from provider-specific APIs:
// one state machine, one PKCE implementation and one token exchange shape.
// Provider clients only supply endpoints and scopes.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	stateLifetime = 10 * time.Minute
	stateBytes    = 32
	verifierBytes = 32
	maxTokenBody  = 1 << 20
)

var (
	// ErrStateNotFound means the state was already used, never existed or was
	// deleted. The caller must not retry with the same state.
	ErrStateNotFound = errors.New("oauth state not found")
	// ErrStateExpired means the state was genuine but older than its lifetime.
	ErrStateExpired = errors.New("oauth state expired")
	// ErrProviderMismatch means the callback provider does not own the state.
	ErrProviderMismatch = errors.New("oauth provider does not match the state")
	// ErrExchange is returned for any token endpoint failure. It deliberately
	// does not wrap the provider body, which can contain secrets.
	ErrExchange = errors.New("oauth token exchange failed")
	// ErrNoRefreshToken means there is no refresh token to renew, so the
	// learner has to grant access again.
	ErrNoRefreshToken = errors.New("oauth: no refresh token")
)

// ClientAuth is how the client proves itself at the token endpoint. OAuth 2.0
// allows both forms; providers differ on which one they accept.
type ClientAuth string

const (
	ClientAuthPost  ClientAuth = "client_secret_post"
	ClientAuthBasic ClientAuth = "client_secret_basic"
	ClientAuthNone  ClientAuth = "none"
)

// Config is one provider's OAuth endpoints and client registration.
type Config struct {
	Provider     string
	ClientID     string
	ClientSecret string
	AuthURL      string
	TokenURL     string
	RedirectURL  string
	Scopes       []string
	UsePKCE      bool
	ClientAuth   ClientAuth
	// ExtraAuthParams are added to the authorization URL. Google needs
	// access_type=offline to return a refresh token.
	ExtraAuthParams map[string]string
	HTTPClient      *http.Client
	Rand            io.Reader
	Now             func() time.Time
}

// Pending is the server-side half of an authorization request. The browser
// carries only the raw state; this row carries the verifier that must stay
// secret until the callback.
type Pending struct {
	StateHash   string
	StudentID   string
	Provider    string
	Verifier    string
	RedirectURL string
	ReturnTo    string
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

// StateStore persists pending authorization requests. Consume must be atomic:
// two callbacks with the same state must not both succeed.
type StateStore interface {
	Create(ctx context.Context, p Pending) error
	Consume(ctx context.Context, stateHash string) (*Pending, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// Token is the result of a successful code exchange. It never leaves the
// server; the credential vault seals it before storage.
type Token struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	Scopes       []string
	ExpiresAt    time.Time
}

// Manager owns one provider's authorization-code flow.
type Manager struct {
	cfg   Config
	store StateStore
	now   func() time.Time
	rand  io.Reader
	http  *http.Client
}

// NewManager validates a provider configuration and returns a manager. A nil
// store is rejected: an in-memory browser cookie is not a sufficient state
// store for a server-side callback.
func NewManager(cfg Config, store StateStore) (*Manager, error) {
	if strings.TrimSpace(cfg.Provider) == "" {
		return nil, errors.New("oauth: provider is required")
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("oauth: client id is required")
	}
	if strings.TrimSpace(cfg.AuthURL) == "" || strings.TrimSpace(cfg.TokenURL) == "" {
		return nil, errors.New("oauth: authorization and token URLs are required")
	}
	if strings.TrimSpace(cfg.RedirectURL) == "" {
		return nil, errors.New("oauth: redirect URL is required")
	}
	switch cfg.ClientAuth {
	case ClientAuthPost, ClientAuthBasic, ClientAuthNone:
	default:
		return nil, fmt.Errorf("oauth: unsupported client auth %q", cfg.ClientAuth)
	}
	if cfg.ClientAuth != ClientAuthNone && cfg.ClientSecret == "" {
		return nil, errors.New("oauth: client secret is required for this client auth")
	}
	if cfg.ClientAuth == ClientAuthNone && !cfg.UsePKCE {
		return nil, errors.New("oauth: a public client must use PKCE")
	}
	if store == nil {
		return nil, errors.New("oauth: state store is required")
	}
	if cfg.HTTPClient != nil && cfg.HTTPClient.Timeout == 0 {
		// Keep the configured client, but never let a caller accidentally use
		// one without a timeout.
		cfg.HTTPClient.Timeout = 15 * time.Second
	}
	m := &Manager{
		cfg:   cfg,
		store: store,
		now:   cfg.Now,
		rand:  cfg.Rand,
		http:  cfg.HTTPClient,
	}
	if m.now == nil {
		m.now = time.Now
	}
	if m.rand == nil {
		m.rand = rand.Reader
	}
	if m.http == nil {
		m.http = &http.Client{Timeout: 15 * time.Second}
	}
	return m, nil
}

// Begin creates a state row and returns the authorization URL. returnTo is
// server-side only; it is never placed in the state or the URL.
func (m *Manager) Begin(ctx context.Context, studentID, returnTo string) (string, error) {
	if strings.TrimSpace(studentID) == "" {
		return "", errors.New("oauth: student is required")
	}
	state, err := randomToken(m.rand, stateBytes)
	if err != nil {
		return "", fmt.Errorf("oauth: state: %w", err)
	}
	verifier := ""
	challenge := ""
	if m.cfg.UsePKCE {
		verifier, err = randomToken(m.rand, verifierBytes)
		if err != nil {
			return "", fmt.Errorf("oauth: verifier: %w", err)
		}
		sum := sha256.Sum256([]byte(verifier))
		challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	}
	now := m.now().UTC()
	p := Pending{
		StateHash:   hashState(state),
		StudentID:   studentID,
		Provider:    m.cfg.Provider,
		Verifier:    verifier,
		RedirectURL: m.cfg.RedirectURL,
		ReturnTo:    returnTo,
		CreatedAt:   now,
		ExpiresAt:   now.Add(stateLifetime),
	}
	if err := m.store.Create(ctx, p); err != nil {
		return "", fmt.Errorf("oauth: save state: %w", err)
	}
	u, err := url.Parse(m.cfg.AuthURL)
	if err != nil {
		return "", fmt.Errorf("oauth: authorization URL: %w", err)
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", m.cfg.ClientID)
	q.Set("redirect_uri", m.cfg.RedirectURL)
	q.Set("state", state)
	if len(m.cfg.Scopes) > 0 {
		scopes := append([]string(nil), m.cfg.Scopes...)
		sort.Strings(scopes)
		q.Set("scope", strings.Join(scopes, " "))
	}
	if challenge != "" {
		q.Set("code_challenge", challenge)
		q.Set("code_challenge_method", "S256")
	}
	for key, value := range m.cfg.ExtraAuthParams {
		if key == "" || value == "" {
			continue
		}
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Complete consumes the state, verifies its lifetime and provider, then
// exchanges the code. The state is consumed even when the exchange fails, so a
// code cannot be replayed against the same state.
func (m *Manager) Complete(ctx context.Context, state, code string) (*Token, *Pending, error) {
	if strings.TrimSpace(state) == "" {
		return nil, nil, ErrStateNotFound
	}
	if strings.TrimSpace(code) == "" {
		return nil, nil, errors.New("oauth: authorization code is required")
	}
	p, err := m.store.Consume(ctx, hashState(state))
	if err != nil {
		return nil, nil, err
	}
	if p.Provider != m.cfg.Provider {
		return nil, nil, ErrProviderMismatch
	}
	if !m.now().UTC().Before(p.ExpiresAt) {
		return nil, nil, ErrStateExpired
	}
	tok, err := m.exchange(ctx, p, code)
	if err != nil {
		return nil, p, err
	}
	return tok, p, nil
}

// Refresh renews an access token with the refresh-token grant. Google and
// several other providers return a new refresh token only occasionally; an
// empty RefreshToken in the result means the caller must keep the one it holds.
func (m *Manager) Refresh(ctx context.Context, refreshToken string) (*Token, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, ErrNoRefreshToken
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", m.cfg.ClientID)
	if m.cfg.ClientAuth == ClientAuthPost {
		form.Set("client_secret", m.cfg.ClientSecret)
	}
	return m.postToken(ctx, form)
}

func (m *Manager) exchange(ctx context.Context, p *Pending, code string) (*Token, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", p.RedirectURL)
	form.Set("client_id", m.cfg.ClientID)
	if m.cfg.ClientAuth == ClientAuthPost {
		form.Set("client_secret", m.cfg.ClientSecret)
	}
	if p.Verifier != "" {
		form.Set("code_verifier", p.Verifier)
	}
	return m.postToken(ctx, form)
}

// postToken performs the shared token-endpoint request for both grants. It
// never includes the provider's response body in an error: that body can echo
// the code, the refresh token or the client secret.
func (m *Manager) postToken(ctx context.Context, form url.Values) (*Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExchange, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if m.cfg.ClientAuth == ClientAuthBasic {
		// RFC 6749 section 2.3.1 requires the id and secret to be
		// form-urlencoded before they are joined and base64 encoded.
		raw := url.QueryEscape(m.cfg.ClientID) + ":" + url.QueryEscape(m.cfg.ClientSecret)
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(raw)))
	}
	res, err := m.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrExchange, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxTokenBody))
	if err != nil {
		return nil, fmt.Errorf("%w: read response: %v", ErrExchange, err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrExchange, res.StatusCode)
	}
	var raw struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		Scope        string `json:"scope"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("%w: malformed response", ErrExchange)
	}
	if strings.TrimSpace(raw.AccessToken) == "" {
		return nil, fmt.Errorf("%w: response has no access token", ErrExchange)
	}
	now := m.now().UTC()
	tok := &Token{
		AccessToken:  raw.AccessToken,
		RefreshToken: raw.RefreshToken,
		TokenType:    raw.TokenType,
		Scopes:       strings.Fields(raw.Scope),
	}
	if raw.ExpiresIn > 0 {
		tok.ExpiresAt = now.Add(time.Duration(raw.ExpiresIn) * time.Second)
	}
	return tok, nil
}

func randomToken(r io.Reader, n int) (string, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashState(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}
