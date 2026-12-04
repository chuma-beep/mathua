// Package integrations connects learner-owned external accounts to Mathua.
// It owns the provider catalog and the authorization dance, but not the
// provider-specific APIs. Tokens cross this package only once, on the way into
// the credential vault; callers receive connection metadata, never secrets.
package integrations

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

var (
	// ErrProviderNotFound means the provider is not configured in this build.
	ErrProviderNotFound = errors.New("integrations: provider not found")
	// ErrInvalidReturnTo means the callback cannot send the learner to that
	// destination. Only a local absolute path is allowed.
	ErrInvalidReturnTo = errors.New("integrations: return path is not local")
	// ErrReconnectRequired means the stored grant has no refresh token, or the
	// provider rejected it, so the learner has to connect the account again.
	ErrReconnectRequired = errors.New("integrations: reconnect required")
)

// refreshSkew renews an access token slightly before the provider expires it,
// so a request is not sent with a token that dies in flight.
const refreshSkew = 2 * time.Minute

// Account is the provider-side identity a token belongs to. It is not the
// Mathua student id and must never be trusted as one.
type Account struct {
	ID    string
	Email string
	Name  string
}

// Provider is one external service. OAuthConfig supplies endpoints and scopes;
// FetchAccount turns an access token into the external account identity.
type Provider interface {
	Name() string
	Label() string
	OAuthConfig() oauth.Config
	FetchAccount(ctx context.Context, token oauth.Token) (Account, error)
}

// ProviderInfo is the public part of the catalog. It contains no client secret.
type ProviderInfo struct {
	Name   string   `json:"name"`
	Label  string   `json:"label"`
	Scopes []string `json:"scopes"`
	// Kind tells the settings surface which browse action applies: "files" for a
	// document source, "courses" for a class list, empty when neither exists.
	// The client uses it instead of guessing from the provider name.
	Kind       string `json:"kind,omitempty"`
	Configured bool   `json:"configured"`
}

// CourseProvider is implemented by providers that expose a read-only class
// surface instead of files. Browsing a class lists published titles; it never
// downloads an attachment, because the Drive scope that would need is not
// requested here.
type CourseProvider interface {
	Courses() CourseAPI
}

// DriveProvider is implemented by providers that expose a read-only file
// surface. It is optional so a provider without files does not have to stub
// one, and a type assertion failure is a clean "not supported" answer.
type DriveProvider interface {
	Drive() DriveAPI
}

// Connection is what a settings screen may show. It deliberately has no
// access token, refresh token or sealed envelope.
type Connection struct {
	// StudentID is set on Complete for the audit boundary and never serialised.
	// Settings responses carry connection metadata, not the learner id.
	StudentID         string    `json:"-"`
	Provider          string    `json:"provider"`
	ExternalAccountID string    `json:"external_account_id"`
	Scopes            []string  `json:"scopes"`
	ExpiresAt         time.Time `json:"expires_at,omitzero"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// RefreshObserver is told about every on-demand token renewal, so the caller can
// record an audit event without this package depending on the audit store. It is
// called after the attempt, with a nil error on success. A nil observer is valid
// and leaves renewal unchanged.
type RefreshObserver func(ctx context.Context, provider, studentID, externalAccountID string, err error)

// Manager coordinates provider flows, state, account lookup and the vault.
// It is safe for concurrent use because every dependency is either immutable
// or internally synchronised.
type Manager struct {
	vault     *credentials.Vault
	providers map[string]Provider
	clients   map[string]*oauth.Manager
	// refreshLocks serialise renewal per binding. A provider that rotates the
	// refresh token on every use would invalidate a concurrent refresh, so two
	// requests for one account must not race the token endpoint.
	refreshLocksMu sync.Mutex
	refreshLocks   map[string]*sync.Mutex
	// observeRefresh is optional. Renewal is a security-relevant event even when
	// it succeeds, and the audit trail has to see both outcomes.
	observeRefresh RefreshObserver
}

// NewManager builds a manager from an explicit provider list. An empty list is
// valid: the feature is then dark and every provider lookup fails closed.
func NewManager(providers []Provider, states oauth.StateStore, vault *credentials.Vault) (*Manager, error) {
	if states == nil {
		return nil, errors.New("integrations: state store is required")
	}
	if vault == nil {
		return nil, errors.New("integrations: credential vault is required")
	}
	m := &Manager{
		vault:        vault,
		providers:    make(map[string]Provider, len(providers)),
		clients:      make(map[string]*oauth.Manager, len(providers)),
		refreshLocks: make(map[string]*sync.Mutex, len(providers)),
	}
	for _, provider := range providers {
		if provider == nil {
			return nil, errors.New("integrations: nil provider")
		}
		name := strings.TrimSpace(provider.Name())
		if name == "" {
			return nil, errors.New("integrations: provider name is required")
		}
		if _, exists := m.providers[name]; exists {
			return nil, fmt.Errorf("integrations: duplicate provider %q", name)
		}
		cfg := provider.OAuthConfig()
		cfg.Provider = name
		client, err := oauth.NewManager(cfg, states)
		if err != nil {
			return nil, fmt.Errorf("integrations: %s: %w", name, err)
		}
		m.providers[name] = provider
		m.clients[name] = client
	}
	return m, nil
}

// SetRefreshObserver attaches the renewal observer. It is not an Option because
// the manager is built before the audit recorder in some call paths, and a nil
// observer must stay a valid state.
func (m *Manager) SetRefreshObserver(fn RefreshObserver) {
	m.observeRefresh = fn
}

// Providers returns the configured catalog in stable order.
func (m *Manager) Providers() []ProviderInfo {
	out := make([]ProviderInfo, 0, len(m.providers))
	for _, provider := range m.providers {
		cfg := provider.OAuthConfig()
		kind := ""
		if _, ok := provider.(DriveProvider); ok {
			kind = "files"
		} else if _, ok := provider.(CourseProvider); ok {
			kind = "courses"
		}
		out = append(out, ProviderInfo{
			Name:       provider.Name(),
			Label:      provider.Label(),
			Scopes:     append([]string(nil), cfg.Scopes...),
			Kind:       kind,
			Configured: true,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Begin starts an authorization flow for one learner and returns the URL the
// browser must visit. returnTo is stored server-side and must be a local path.
func (m *Manager) Begin(ctx context.Context, studentID, providerName, returnTo string) (string, error) {
	if strings.TrimSpace(studentID) == "" {
		return "", errors.New("integrations: student is required")
	}
	client, ok := m.clients[providerName]
	if !ok {
		return "", ErrProviderNotFound
	}
	safe, err := LocalReturnTo(returnTo)
	if err != nil {
		return "", err
	}
	return client.Begin(ctx, studentID, safe)
}

// Complete consumes the state, exchanges the code and stores the token pair.
// It returns the connection metadata and the server-side return path. The
// state is consumed even when the provider exchange fails.
func (m *Manager) Complete(ctx context.Context, providerName, state, code string) (Connection, string, error) {
	provider, ok := m.providers[providerName]
	if !ok {
		return Connection{}, "", ErrProviderNotFound
	}
	client := m.clients[providerName]
	token, pending, err := client.Complete(ctx, state, code)
	if err != nil {
		return Connection{}, "", err
	}
	if pending == nil {
		return Connection{}, "", errors.New("integrations: state was consumed without a pending record")
	}
	account, err := provider.FetchAccount(ctx, *token)
	if err != nil {
		return Connection{}, "", fmt.Errorf("integrations: %s account: %w", providerName, err)
	}
	if strings.TrimSpace(account.ID) == "" {
		return Connection{}, "", fmt.Errorf("integrations: %s returned an empty account id", providerName)
	}
	binding := credentials.Binding{
		StudentID:         pending.StudentID,
		Provider:          providerName,
		ExternalAccountID: account.ID,
	}
	tokens := credentials.Tokens{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}
	// Google and several other providers return a refresh token only on the
	// first consent. A reconnect with a new access token must not erase the
	// refresh path the learner already granted.
	if tokens.RefreshToken == "" {
		if old, _, getErr := m.vault.Get(ctx, binding); getErr == nil && old.RefreshToken != "" {
			tokens.RefreshToken = old.RefreshToken
		}
	}
	scopes := append([]string(nil), token.Scopes...)
	if len(scopes) == 0 {
		scopes = append([]string(nil), provider.OAuthConfig().Scopes...)
	}
	if err := m.vault.Put(ctx, binding, tokens, scopes, token.ExpiresAt); err != nil {
		return Connection{}, "", err
	}
	return Connection{
		StudentID:         pending.StudentID,
		Provider:          providerName,
		ExternalAccountID: account.ID,
		Scopes:            scopes,
		ExpiresAt:         token.ExpiresAt,
		UpdatedAt:         time.Now().UTC(),
	}, pending.ReturnTo, nil
}

// AccessToken returns an access token a provider client can use. It renews the
// grant when the stored token is expired or close to expiry, seals the result
// and returns the token in memory only. It is never serialised into a response
// or a log.
func (m *Manager) AccessToken(ctx context.Context, binding credentials.Binding) (string, error) {
	if strings.TrimSpace(binding.StudentID) == "" || strings.TrimSpace(binding.Provider) == "" ||
		strings.TrimSpace(binding.ExternalAccountID) == "" {
		return "", errors.New("integrations: binding is incomplete")
	}
	client, ok := m.clients[binding.Provider]
	if !ok {
		return "", ErrProviderNotFound
	}

	lock := m.refreshLock(binding)
	lock.Lock()
	defer lock.Unlock()

	// notify reports one renewal attempt. It is only called on the renewal path,
	// so a request that used a fresh token records nothing.
	notify := func(err error) {
		if m.observeRefresh != nil {
			m.observeRefresh(ctx, binding.Provider, binding.StudentID, binding.ExternalAccountID, err)
		}
	}

	tokens, record, err := m.vault.Get(ctx, binding)
	if err != nil {
		return "", err
	}
	if record.ExpiresAt.IsZero() || time.Now().UTC().Add(refreshSkew).Before(record.ExpiresAt) {
		return tokens.AccessToken, nil
	}
	if strings.TrimSpace(tokens.RefreshToken) == "" {
		notify(ErrReconnectRequired)
		return "", ErrReconnectRequired
	}
	refreshed, err := client.Refresh(ctx, tokens.RefreshToken)
	if err != nil {
		if errors.Is(err, oauth.ErrNoRefreshToken) {
			notify(ErrReconnectRequired)
			return "", ErrReconnectRequired
		}
		wrapped := fmt.Errorf("integrations: refresh %s: %w", binding.Provider, err)
		notify(wrapped)
		return "", wrapped
	}
	next := credentials.Tokens{AccessToken: refreshed.AccessToken, RefreshToken: refreshed.RefreshToken}
	if next.RefreshToken == "" {
		next.RefreshToken = tokens.RefreshToken
	}
	scopes := refreshed.Scopes
	if len(scopes) == 0 {
		scopes = record.Scopes
	}
	if err := m.vault.Put(ctx, binding, next, scopes, refreshed.ExpiresAt); err != nil {
		notify(err)
		return "", err
	}
	notify(nil)
	return next.AccessToken, nil
}

// refreshLock returns the mutex for one binding, creating it on first use.
func (m *Manager) refreshLock(binding credentials.Binding) *sync.Mutex {
	key := binding.StudentID + "\x00" + binding.Provider + "\x00" + binding.ExternalAccountID
	m.refreshLocksMu.Lock()
	defer m.refreshLocksMu.Unlock()
	lock, ok := m.refreshLocks[key]
	if !ok {
		lock = &sync.Mutex{}
		m.refreshLocks[key] = lock
	}
	return lock
}

// List returns connection metadata for one learner. It never decrypts a token.
func (m *Manager) List(ctx context.Context, studentID string) ([]Connection, error) {
	connections, err := m.vault.List(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]Connection, 0, len(connections))
	for _, connection := range connections {
		if strings.HasPrefix(connection.Provider, "byok:") {
			continue
		}
		out = append(out, Connection{
			Provider:          connection.Provider,
			ExternalAccountID: connection.ExternalAccountID,
			Scopes:            append([]string(nil), connection.Scopes...),
			ExpiresAt:         connection.ExpiresAt,
			UpdatedAt:         connection.UpdatedAt,
		})
	}
	return out, nil
}

// Disconnect removes one provider account for one learner. It is idempotent:
// deleting an already removed connection is not an error.
func (m *Manager) Disconnect(ctx context.Context, studentID, providerName, externalAccountID string) error {
	if strings.TrimSpace(studentID) == "" {
		return errors.New("integrations: student is required")
	}
	if _, ok := m.providers[providerName]; !ok {
		return ErrProviderNotFound
	}
	if strings.TrimSpace(externalAccountID) == "" {
		return errors.New("integrations: external account is required")
	}
	return m.vault.Delete(ctx, credentials.Binding{
		StudentID:         studentID,
		Provider:          providerName,
		ExternalAccountID: externalAccountID,
	})
}

// ListDriveFiles returns one page of files the learner's grant can see. The
// access token is renewed if needed and stays inside this call.
func (m *Manager) ListDriveFiles(ctx context.Context, binding credentials.Binding, query DriveQuery) (DrivePage, error) {
	drive, err := m.driveFor(binding)
	if err != nil {
		return DrivePage{}, err
	}
	token, err := m.AccessToken(ctx, binding)
	if err != nil {
		return DrivePage{}, err
	}
	return drive.List(ctx, token, query)
}

// DownloadDriveFile opens one file for import. The caller owns closing the
// reader. The size and content-type limits belong to the Drive adapter and the
// blob guard, not to the caller.
func (m *Manager) DownloadDriveFile(ctx context.Context, binding credentials.Binding, fileID string) (io.ReadCloser, string, error) {
	drive, err := m.driveFor(binding)
	if err != nil {
		return nil, "", err
	}
	token, err := m.AccessToken(ctx, binding)
	if err != nil {
		return nil, "", err
	}
	return drive.Download(ctx, token, fileID)
}

// ListClassroomCourses lists the active classes this grant can see.
func (m *Manager) ListClassroomCourses(ctx context.Context, binding credentials.Binding, pageToken string) (ClassroomCoursePage, error) {
	classroom, err := m.classroomFor(binding)
	if err != nil {
		return ClassroomCoursePage{}, err
	}
	token, err := m.AccessToken(ctx, binding)
	if err != nil {
		return ClassroomCoursePage{}, err
	}
	return classroom.ListCourses(ctx, token, pageToken)
}

// ListClassroomCoursework lists the published titles in one class. It reads no
// submission and no grade.
func (m *Manager) ListClassroomCoursework(ctx context.Context, binding credentials.Binding, courseID, pageToken string) (ClassroomCourseworkPage, error) {
	classroom, err := m.classroomFor(binding)
	if err != nil {
		return ClassroomCourseworkPage{}, err
	}
	token, err := m.AccessToken(ctx, binding)
	if err != nil {
		return ClassroomCourseworkPage{}, err
	}
	return classroom.ListCoursework(ctx, token, courseID, pageToken)
}

// GetCourseSyllabus returns cleaned syllabus text for LMS providers that
// implement CourseSyllabusAPI (such as Canvas), or an empty string when the
// provider has no separate syllabus endpoint.
func (m *Manager) GetCourseSyllabus(ctx context.Context, binding credentials.Binding, courseID string) (string, error) {
	classroom, err := m.classroomFor(binding)
	if err != nil {
		return "", err
	}
	syllabusAPI, ok := classroom.(CourseSyllabusAPI)
	if !ok {
		return "", nil
	}
	token, err := m.AccessToken(ctx, binding)
	if err != nil {
		return "", err
	}
	return syllabusAPI.GetCourseSyllabus(ctx, token, courseID)
}

func (m *Manager) driveFor(binding credentials.Binding) (DriveAPI, error) {
	if strings.TrimSpace(binding.Provider) == "" {
		return nil, fmt.Errorf("%w: provider is required", ErrProviderNotFound)
	}
	provider, ok := m.providers[binding.Provider]
	if !ok {
		return nil, ErrProviderNotFound
	}
	driveProvider, ok := provider.(DriveProvider)
	if !ok {
		return nil, fmt.Errorf("%w: %s has no file surface", ErrProviderNotFound, binding.Provider)
	}
	drive := driveProvider.Drive()
	if drive == nil {
		return nil, fmt.Errorf("%w: %s has no file surface", ErrProviderNotFound, binding.Provider)
	}
	return drive, nil
}

func (m *Manager) courseFor(binding credentials.Binding) (CourseAPI, error) {
	if strings.TrimSpace(binding.Provider) == "" {
		return nil, fmt.Errorf("%w: provider is required", ErrProviderNotFound)
	}
	provider, ok := m.providers[binding.Provider]
	if !ok {
		return nil, ErrProviderNotFound
	}
	courseProvider, ok := provider.(CourseProvider)
	if !ok {
		return nil, fmt.Errorf("%w: %s has no course surface", ErrProviderNotFound, binding.Provider)
	}
	courses := courseProvider.Courses()
	if courses == nil {
		return nil, fmt.Errorf("%w: %s has no course surface", ErrProviderNotFound, binding.Provider)
	}
	return courses, nil
}

// classroomFor is kept for the Phase 6 Classroom call sites. It reads the same
// provider-neutral surface, so a second course provider needs no new accessor.
func (m *Manager) classroomFor(binding credentials.Binding) (CourseAPI, error) {
	return m.courseFor(binding)
}

// LocalReturnTo accepts only a local absolute path. A protocol-relative path,
// a host, a backslash or a control character could turn a callback into an open
// redirect. Exported because the OAuth login callbacks validate the same shape.
func LocalReturnTo(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "/settings/integrations", nil
	}
	if len(raw) > 512 {
		return "", ErrInvalidReturnTo
	}
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.Contains(raw, "\\") {
		return "", ErrInvalidReturnTo
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", ErrInvalidReturnTo
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" {
		return "", ErrInvalidReturnTo
	}
	return raw, nil
}
