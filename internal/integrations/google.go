package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

const (
	googleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL    = "https://oauth2.googleapis.com/token"
	googleUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"
	// GoogleDriveFileScope is the narrow Drive scope. It lets Mathua read and
	// write only files the learner selected through the Google Picker, not the
	// learner's whole Drive. Phase 1 deliberately does not request drive.readonly
	// or drive.
	GoogleDriveFileScope = "https://www.googleapis.com/auth/drive.file"
	maxGoogleAccountBody = 1 << 20
)

// GoogleConfig is the server-owned registration for the Google integration.
// The client id and secret come from the environment and never from a request.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
	HTTPClient   *http.Client
}

// GoogleProvider implements Provider for Google Drive.
type GoogleProvider struct {
	config oauth.Config
	client *http.Client
	drive  DriveAPI
}

// NewGoogleProvider validates the registration and builds the OAuth config.
// Missing client credentials are a configuration error, not a degraded mode:
// a half-configured provider would show a button that can only fail.
func NewGoogleProvider(cfg GoogleConfig) (*GoogleProvider, error) {
	clientID := strings.TrimSpace(cfg.ClientID)
	clientSecret := strings.TrimSpace(cfg.ClientSecret)
	redirectURL := strings.TrimSpace(cfg.RedirectURL)
	if clientID == "" || clientSecret == "" || redirectURL == "" {
		return nil, errors.New("integrations: google client id, secret and redirect are required")
	}
	scopes := append([]string(nil), cfg.Scopes...)
	if len(scopes) == 0 {
		scopes = []string{GoogleDriveFileScope, "openid", "email", "profile"}
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &GoogleProvider{
		config: oauth.Config{
			Provider:     "google",
			ClientID:     clientID,
			ClientSecret: clientSecret,
			AuthURL:      googleAuthURL,
			TokenURL:     googleTokenURL,
			RedirectURL:  redirectURL,
			Scopes:       scopes,
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
			// Google only returns a refresh token when the learner is asked for
			// offline access. Without consent on a reconnect, the previous
			// refresh token is preserved by the manager.
			ExtraAuthParams: map[string]string{
				"access_type": "offline",
				"prompt":      "consent",
			},
			HTTPClient: client,
		},
		client: client,
		drive:  NewGoogleDrive(client),
	}, nil
}

// Name implements Provider.
func (g *GoogleProvider) Name() string { return "google" }

// Label implements Provider.
func (g *GoogleProvider) Label() string { return "Google Drive" }

// Drive implements DriveProvider. The adapter shares the provider's HTTP
// client, so one timeout policy covers the account lookup and file reads.
func (g *GoogleProvider) Drive() DriveAPI { return g.drive }

// OAuthConfig implements Provider. Callers receive a copy of the scopes so they
// cannot mutate the provider's registration.
func (g *GoogleProvider) OAuthConfig() oauth.Config {
	cfg := g.config
	cfg.Scopes = append([]string(nil), g.config.Scopes...)
	if g.config.ExtraAuthParams != nil {
		cfg.ExtraAuthParams = make(map[string]string, len(g.config.ExtraAuthParams))
		for k, v := range g.config.ExtraAuthParams {
			cfg.ExtraAuthParams[k] = v
		}
	}
	return cfg
}

// FetchAccount asks Google's userinfo endpoint which account the token belongs
// to. The URL is fixed in this package; a token endpoint response cannot choose
// where the request goes.
func (g *GoogleProvider) FetchAccount(ctx context.Context, token oauth.Token) (Account, error) {
	if strings.TrimSpace(token.AccessToken) == "" {
		return Account{}, errors.New("integrations: google access token is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return Account{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/json")
	res, err := g.client.Do(req)
	if err != nil {
		return Account{}, fmt.Errorf("integrations: google userinfo: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Account{}, fmt.Errorf("integrations: google userinfo status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxGoogleAccountBody+1))
	if err != nil {
		return Account{}, fmt.Errorf("integrations: google userinfo read: %w", err)
	}
	if len(body) > maxGoogleAccountBody {
		return Account{}, errors.New("integrations: google userinfo response is too large")
	}
	var info struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return Account{}, fmt.Errorf("integrations: google userinfo decode: %w", err)
	}
	if strings.TrimSpace(info.ID) == "" {
		return Account{}, errors.New("integrations: google userinfo has no account id")
	}
	return Account{ID: info.ID, Email: info.Email, Name: info.Name}, nil
}
