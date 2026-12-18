package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/chuma-beep/mathua/internal/storage"
)

var (
	jwtSecretOnce sync.Once
	jwtSecret     []byte
	// secretFile, when set via SetSecretFile before first use, persists a
	// generated secret across restarts (zero-config logins survive redeploys
	// on single-machine volumes). Explicit JWT_SECRET env always wins.
	secretFile string
)

// SetSecretFile configures the path used to persist an auto-generated JWT
// secret. Must be called before first token operation; later calls are ignored.
func SetSecretFile(path string) {
	if path == "" {
		return
	}
	// Only honored before the secret is loaded once.
	if jwtSecret != nil {
		return
	}
	secretFile = path
}

func loadSecret() []byte {
	if s := os.Getenv("JWT_SECRET"); s != "" {
		if b, err := hex.DecodeString(s); err == nil && len(b) == 32 {
			log.Println("auth: using JWT_SECRET from environment (hex-encoded, 32 bytes)")
			return b
		}
		if len(s) < 32 {
			log.Fatalf("auth: JWT_SECRET must be at least 32 characters long (got %d)", len(s))
		}
		log.Println("auth: using JWT_SECRET from environment")
		return []byte(s)
	}
	if p := os.Getenv("JWT_SECRET_FILE"); p != "" {
		if b, ok := loadSecretFile(p); ok {
			return b
		}
	}
	if secretFile != "" {
		if b, ok := loadSecretFile(secretFile); ok {
			return b
		}
	}
	secret := generateSecret()
	log.Println("auth: generated random JWT secret (set JWT_SECRET for persistence)")
	return secret
}

// loadSecretFile loads a persisted hex secret, generating and storing one on
// first boot. File holds 32 bytes hex-encoded with 0600 permissions.
func loadSecretFile(path string) ([]byte, bool) {
	if b, err := os.ReadFile(path); err == nil {
		raw := strings.TrimSpace(string(b))
		if decoded, derr := hex.DecodeString(raw); derr == nil && len(decoded) == 32 {
			log.Printf("auth: using persisted JWT secret from %s", path)
			return decoded, true
		}
		// Corrupt: quarantine aside and fall through to fresh generation.
		backup := path + ".bad." + time.Now().UTC().Format("20060102T150405Z")
		if rerr := os.Rename(path, backup); rerr != nil {
			log.Printf("auth: persisted JWT secret at %s is corrupt and cannot be quarantined: %v", path, rerr)
			return nil, false
		}
		log.Printf("auth: persisted JWT secret at %s was corrupt (quarantined to %s); generating fresh", path, backup)
	}
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Printf("auth: cannot create secret dir %s: %v", dir, err)
			return nil, false
		}
	}
	fresh := GenerateSecretHex()
	// O_EXCL: a concurrent first boot may win; adopt the winner's secret.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			if b, rerr := os.ReadFile(path); rerr == nil {
				if decoded, derr := hex.DecodeString(strings.TrimSpace(string(b))); derr == nil && len(decoded) == 32 {
					log.Printf("auth: using persisted JWT secret from %s (concurrent boot)", path)
					return decoded, true
				}
			}
		}
		log.Printf("auth: cannot persist JWT secret to %s: %v", path, err)
		return nil, false
	}
	if _, werr := f.WriteString(fresh + "\n"); werr != nil {
		log.Printf("auth: cannot write JWT secret to %s: %v", path, werr)
		f.Close()
		return nil, false
	}
	if cerr := f.Close(); cerr != nil {
		log.Printf("auth: cannot close JWT secret file %s: %v", path, cerr)
		return nil, false
	}
	log.Printf("auth: generated and persisted JWT secret to %s", path)
	decoded, _ := hex.DecodeString(fresh)
	return decoded, true
}

func getJWTSecret() []byte {
	jwtSecretOnce.Do(func() {
		jwtSecret = loadSecret()
	})
	return jwtSecret
}

// DeriveSubkey returns a 32-byte domain-separated HMAC key derived from the
// server's loaded JWT secret so secondary subsystems such as MCP OAuth DCR
// client signing survive restarts without exposing the raw JWT signing key.
func DeriveSubkey(purpose string) []byte {
	mac := hmac.New(sha256.New, getJWTSecret())
	mac.Write([]byte("mathua-subkey-v1:"))
	mac.Write([]byte(purpose))
	return mac.Sum(nil)
}

type Claims struct {
	StudentID string `json:"sub"`
	// Version is the student's token generation at issue time. ValidateToken
	// compares it to the stored value, so a password change can revoke tokens
	// that have not expired.
	Version int `json:"ver,omitempty"`
	// Purpose is empty on a session token. It exists so a token minted for a
	// narrower job can be rejected by ValidateToken rather than trusted for
	// everything the subject is allowed to do.
	Purpose string `json:"purpose,omitempty"`
	// Guest marks a token minted by IssueGuestToken. It is advisory for
	// metering and rate-limit identity; it never grants a capability. Existing
	// guest tokens minted before this claim expire within their 30-day lifetime.
	Guest bool `json:"guest,omitempty"`
	jwt.RegisteredClaims
}

const (
	// SessionAudience scopes a bearer token to session use. ValidateToken
	// requires it, so a token minted for another purpose with the same secret
	// cannot authenticate a request.
	SessionAudience = "session"
	sessionIssuer   = "mathua"
)

type AuthService struct {
	repo storage.Repository

	tokenMu       sync.Mutex
	tokenVersions map[string]tokenVersionEntry
}

type tokenVersionEntry struct {
	version int
	expires time.Time
}

// tokenVersionCacheTTL bounds how long a password change or reset on another
// replica can lag before an old token is rejected. Local changes invalidate
// the cache immediately.
const tokenVersionCacheTTL = 30 * time.Second

func New(repo storage.Repository) *AuthService {
	return &AuthService{repo: repo}
}

func (a *AuthService) cachedTokenVersion(studentID string) (int, error) {
	now := time.Now()
	a.tokenMu.Lock()
	if entry, ok := a.tokenVersions[studentID]; ok && now.Before(entry.expires) {
		a.tokenMu.Unlock()
		return entry.version, nil
	}
	a.tokenMu.Unlock()

	version, err := a.repo.TokenVersion(studentID)
	if err != nil {
		return 0, err
	}
	a.tokenMu.Lock()
	if a.tokenVersions == nil {
		a.tokenVersions = make(map[string]tokenVersionEntry)
	}
	if len(a.tokenVersions) > 10000 {
		for id, entry := range a.tokenVersions {
			if !now.Before(entry.expires) {
				delete(a.tokenVersions, id)
			}
		}
		if len(a.tokenVersions) > 10000 {
			a.tokenVersions = make(map[string]tokenVersionEntry)
		}
	}
	a.tokenVersions[studentID] = tokenVersionEntry{version: version, expires: now.Add(tokenVersionCacheTTL)}
	a.tokenMu.Unlock()
	return version, nil
}

func (a *AuthService) setCachedTokenVersion(studentID string, version int) {
	a.tokenMu.Lock()
	if a.tokenVersions == nil {
		a.tokenVersions = make(map[string]tokenVersionEntry)
	}
	a.tokenVersions[studentID] = tokenVersionEntry{version: version, expires: time.Now().Add(tokenVersionCacheTTL)}
	a.tokenMu.Unlock()
}

func (a *AuthService) invalidateTokenVersion(studentID string) {
	a.tokenMu.Lock()
	delete(a.tokenVersions, studentID)
	a.tokenMu.Unlock()
}

// InvalidateTokenVersion drops the cached token generation for a student.
// Account deletion uses it so a token for the removed row is rejected instead
// of being accepted from the cache until the next expiry.
func (a *AuthService) InvalidateTokenVersion(studentID string) {
	a.invalidateTokenVersion(studentID)
}

func SecretMinLength() int { return 32 }

// ErrGoogleOnly marks accounts created via Google Sign-In, which have no
// password, password login must point them at Google, not a generic error.
var ErrGoogleOnly = errors.New("this account uses Google sign-in")

// NormalizeUsername trims and lowercases: "Ada" and "ada" are one account.
func NormalizeUsername(u string) string { return strings.ToLower(strings.TrimSpace(u)) }

// NormalizeEmail trims and lowercases. Deliberately NOT plus/dot folding:
// those are provider-specific (Gmail-only) and folding risks merging two
// genuinely distinct mailboxes. Plus-addresses stay distinct accounts.
func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// ErrEmailInUse marks an address held by another account (409, not 400/500).
var ErrEmailInUse = errors.New("email already in use")

// ErrUsernameTaken marks a taken username (409, not a 400/500).
var ErrUsernameTaken = errors.New("username is taken")

// ErrGuestNotClaimable marks a guest row that already has a credential or an
// OAuth identity. Signup must not turn an existing account into a second one.
var ErrGuestNotClaimable = errors.New("guest account is already registered")

func (a *AuthService) Signup(name, username, password string) (string, *storage.Student, error) {
	return a.signup(name, username, password, "")
}

// SignupWithGuest creates an account on the guest row itself, preserving its
// progress, attempts and XP. An empty guest ID is the ordinary signup path.
func (a *AuthService) SignupWithGuest(name, username, password, guestID string) (string, *storage.Student, error) {
	return a.signup(name, username, password, guestID)
}

func (a *AuthService) signup(name, username, password, guestID string) (string, *storage.Student, error) {
	// Defense in depth: the handler and form already require a name, but
	// raw API/service callers bypass them, trim and enforce here so no
	// blank or oversized name ever reaches the leaderboard.
	name = strings.TrimSpace(name)
	if err := ValidateDisplayName(name); err != nil {
		return "", nil, err
	}
	username = NormalizeUsername(username)
	if username == "" {
		return "", nil, errors.New("username is required")
	}
	if err := ValidateUsername(username); err != nil {
		return "", nil, err
	}
	if err := ValidatePassword(password); err != nil {
		return "", nil, err
	}
	// Usernames have no UNIQUE constraint historically, check first so
	// duplicates (including case variants) get a clean 409, not a DB error.
	if existing, err := a.repo.FindByUsername(username); err != nil {
		return "", nil, err
	} else if existing != nil {
		return "", nil, ErrUsernameTaken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, err
	}
	var st *storage.Student
	if guestID = strings.TrimSpace(guestID); guestID != "" {
		existing, err := a.repo.GetStudent(guestID)
		if err != nil {
			return "", nil, err
		}
		if existing == nil {
			if !strings.HasPrefix(guestID, "guest_") {
				return "", nil, ErrGuestNotClaimable
			}
			if _, err := a.repo.ClaimGuestStudent(guestID, name); err != nil {
				return "", nil, err
			}
		} else {
			if existing.PasswordHash != "" || strings.TrimSpace(existing.Email) != "" {
				return "", nil, ErrGuestNotClaimable
			}
			identities, err := a.repo.ListIdentities(guestID)
			if err != nil {
				return "", nil, err
			}
			if len(identities) > 0 {
				return "", nil, ErrGuestNotClaimable
			}
		}
		st, err = a.repo.AdoptGuestAsUser(guestID, name, username, string(hash))
	} else {
		st, err = a.repo.CreateUser(name, username, string(hash))
	}
	if err != nil {
		return "", nil, err
	}
	token, err := a.issueToken(st.ID)
	if err != nil {
		return "", nil, err
	}
	return token, st, nil
}

func (a *AuthService) Login(username, password string) (string, *storage.Student, error) {
	username = NormalizeUsername(username)
	st, err := a.repo.FindByUsername(username)
	if err != nil {
		return "", nil, err
	}
	if st == nil && strings.Contains(username, "@") {
		// Email login attempt: route Google-only accounts to the
		// Google-sign-in message instead of a generic failure.
		st, err = a.repo.FindByEmail(username)
		if err != nil {
			return "", nil, err
		}
	}
	if st == nil {
		return "", nil, nil
	}
	if st.PasswordHash == "" {
		return "", nil, ErrGoogleOnly
	}
	if err := bcrypt.CompareHashAndPassword([]byte(st.PasswordHash), []byte(password)); err != nil {
		return "", nil, nil
	}
	token, err := a.issueToken(st.ID)
	if err != nil {
		return "", nil, err
	}
	return token, st, nil
}

// OAuthProfile is the normalized identity from any OAuth provider
// (Google, GitHub, Facebook, Microsoft, Apple) after its own verification.
type OAuthProfile struct {
	Provider      string // google | github | facebook | microsoft | apple
	ProviderID    string // provider-side stable user id
	Email         string
	EmailVerified bool // provider-attested (e.g. GitHub verified flag, Google)
	Name          string
	AvatarURL     string
	// Username is the provider's display handle when it has one. GitHub's
	// login can change, so it is display data, never an identity key.
	Username string
}

// LoginOrCreateOAuth is the provider-agnostic login core:
//  1. known (provider, id) identity → log in (refresh avatar);
//  2. provider-verified email matching a row that is verified OR has no
//     password → link + log in (the provider attests mailbox ownership, so
//     an unverified passwordless row is safe to join; a password row is
//     never joined, claiming its email at signup proves nothing);
//  3. otherwise → fresh account. Unverified-provider emails NEVER merge,
//     this is what stops account takeover via claimed emails.
func (a *AuthService) LoginOrCreateOAuth(p OAuthProfile) (string, *storage.Student, error) {
	if p.Provider == "" || p.ProviderID == "" {
		return "", nil, jwt.ErrTokenRequiredClaimMissing
	}
	p.Email = NormalizeEmail(p.Email)
	p.Name = SafeDisplayName(p.Name, p.Email)
	if st, err := a.repo.FindStudentByIdentity(p.Provider, p.ProviderID); err != nil {
		return "", nil, err
	} else if st != nil {
		if p.AvatarURL != "" && st.AvatarURL != p.AvatarURL {
			if err := a.repo.SetAvatarURL(st.ID, p.AvatarURL); err != nil {
				return "", nil, err
			}
			st.AvatarURL = p.AvatarURL
		}
		// A provider that attests the mailbox is stronger evidence than the
		// flag stored at signup. Without this, an account created with a
		// password and later signed in with Google kept email_verified=false,
		// and the friends gate asked a Google user to verify an address Google
		// had already verified.
		if p.EmailVerified && !st.EmailVerified {
			if err := a.repo.SetEmailVerified(st.ID, true); err != nil {
				return "", nil, err
			}
			st.EmailVerified = true
		}
		tok, err := a.issueToken(st.ID)
		if err != nil {
			return "", nil, err
		}
		return tok, st, nil
	}
	if p.Email != "" && p.EmailVerified {
		if st, err := a.repo.FindByEmail(p.Email); err != nil {
			return "", nil, err
		} else if st != nil && st.EmailVerified {
			if err := a.repo.CreateIdentity(p.Provider, p.ProviderID, st.ID, p.Email, true); err != nil {
				return "", nil, err
			}
			if !st.EmailVerified {
				if err := a.repo.SetEmailVerified(st.ID, true); err != nil {
					return "", nil, err
				}
				st.EmailVerified = true
			}
			if p.AvatarURL != "" && st.AvatarURL == "" {
				_ = a.repo.SetAvatarURL(st.ID, p.AvatarURL)
				st.AvatarURL = p.AvatarURL
			}
			tok, err := a.issueToken(st.ID)
			if err != nil {
				return "", nil, err
			}
			return tok, st, nil
		}
	}
	// No silent forks: an address already on another row errors out instead
	// of creating a duplicate (the unique index would reject it anyway).
	// The caller logs in with the existing credential, then connects the
	// provider in Settings. Unverified-provider emails are blocked the same
	// way, an unverified claim must neither merge nor fork.
	if p.Email != "" {
		if existing, err := a.repo.FindByEmail(p.Email); err != nil {
			return "", nil, err
		} else if existing != nil {
			return "", nil, ErrEmailInUse
		}
	}
	st, err := a.repo.CreateOAuthUser(p.Provider, p.ProviderID, p.Name, p.Email, p.EmailVerified, p.AvatarURL)
	if err != nil {
		return "", nil, err
	}
	// OAuth accounts have no user-chosen username, assign a random handle
	// so every account carries one (leaderboard fallback, future @mentions).
	// Best-effort: a failure leaves the account exactly as before.
	if u := a.EnsureUsername(st.ID); u != "" {
		st.Username = u
	}
	tok, err := a.issueToken(st.ID)
	if err != nil {
		return "", nil, err
	}
	return tok, st, nil
}

// LoginOrCreateGoogle keeps the Google call sites stable, both One-Tap and
// the redirect flow converge here. emailVerified is Google's email_verified
// claim, not an inference from a non-empty address.
func (a *AuthService) LoginOrCreateGoogle(name, email, googleID, avatarURL string, emailVerified bool) (string, *storage.Student, error) {
	return a.LoginOrCreateOAuth(OAuthProfile{
		Provider: "google", ProviderID: googleID, Email: email, EmailVerified: emailVerified,
		Name: name, AvatarURL: avatarURL,
	})
}

// ConnectProvider links a provider identity to an already-logged-in student
// (explicit user intent, safe without email verification). Fails when the
// provider account already belongs to someone else.
func (a *AuthService) ConnectProvider(studentID string, p OAuthProfile) error {
	if p.Provider == "" || p.ProviderID == "" {
		return jwt.ErrTokenRequiredClaimMissing
	}
	p.Email = NormalizeEmail(p.Email)
	if st, err := a.repo.FindStudentByIdentity(p.Provider, p.ProviderID); err != nil {
		return err
	} else if st != nil {
		if st.ID == studentID {
			return nil // idempotent
		}
		return errors.New("that account is already connected elsewhere")
	}
	return a.repo.CreateIdentity(p.Provider, p.ProviderID, studentID, p.Email, p.EmailVerified)
}

// DisconnectProvider removes a link, refusing to strand an account with no
// remaining credential (no password and a single identity).
func (a *AuthService) DisconnectProvider(studentID, provider string) error {
	st, err := a.repo.GetStudent(studentID)
	if err != nil || st == nil {
		return fmt.Errorf("load student: %w", err)
	}
	ids, err := a.repo.ListIdentities(studentID)
	if err != nil {
		return err
	}
	keep := false
	for _, id := range ids {
		if id.Provider != provider {
			keep = true
			break
		}
	}
	if !keep && st.PasswordHash == "" {
		return errors.New("cannot disconnect the last sign-in method")
	}
	return a.repo.DeleteIdentity(provider, studentID)
}

func (a *AuthService) ValidateToken(tokenStr string) (string, error) {
	claims, err := a.ValidateTokenInfo(tokenStr)
	if err != nil {
		return "", err
	}
	return claims.StudentID, nil
}

// ValidateTokenInfo validates a session token and returns its claims, including
// the guest marker used for metering and rate-limit identity.
func (a *AuthService) ValidateTokenInfo(tokenStr string) (Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, jwt.ErrSignatureInvalid
		}
		return getJWTSecret(), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(sessionIssuer),
		jwt.WithAudience(SessionAudience))
	if err != nil {
		return Claims{}, err
	}
	if !tok.Valid {
		return Claims{}, jwt.ErrSignatureInvalid
	}
	// A session token never carries a purpose. Rejecting a non-empty one keeps
	// any future narrow-purpose token from becoming a session by accident.
	if claims.Purpose != "" {
		return Claims{}, jwt.ErrTokenInvalidClaims
	}
	if claims.StudentID == "" {
		return Claims{}, jwt.ErrTokenRequiredClaimMissing
	}
	// A token minted before a password change carries an older generation and
	// stops working here, without waiting for the 30-day expiry. The version is
	// cached briefly so every authenticated request does not pay a database
	// round trip; local password changes invalidate the cache immediately.
	version, err := a.cachedTokenVersion(claims.StudentID)
	if err != nil || version != claims.Version {
		return Claims{}, jwt.ErrTokenInvalidClaims
	}
	return *claims, nil
}

func generateToken(studentID string, version int) (string, error) {
	return generateTokenWithGuest(studentID, version, false)
}

func generateTokenWithGuest(studentID string, version int, guest bool) (string, error) {
	claims := &Claims{
		StudentID: studentID,
		Version:   version,
		Guest:     guest,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    sessionIssuer,
			Audience:  jwt.ClaimStrings{SessionAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(getJWTSecret())
}

// issueToken stamps the student's current token generation into a fresh token.
func (a *AuthService) issueToken(studentID string) (string, error) {
	version, err := a.repo.TokenVersion(studentID)
	if err != nil {
		return "", err
	}
	a.setCachedTokenVersion(studentID, version)
	return generateToken(studentID, version)
}

// IssueSessionToken mints the 30-day bearer token for a student. It reads the
// student's token generation so a password change can invalidate older tokens.
func (a *AuthService) IssueSessionToken(studentID string) (string, error) {
	if strings.TrimSpace(studentID) == "" {
		return "", errors.New("student_id is required")
	}
	return a.issueToken(studentID)
}

// IssueGuestToken mints a bearer token for a guest student row. It carries
// no guest marker, ownership is uniform: the token proves the caller owns
// the student ID, registered or not. Guest rows never bump their token
// generation, so version 0 is the correct stamp.
func IssueGuestToken(studentID string) (string, error) {
	if strings.TrimSpace(studentID) == "" {
		return "", errors.New("student_id is required")
	}
	return generateTokenWithGuest(studentID, 0, true)
}

func generateSecret() []byte {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatalf("auth: failed to generate random secret: %v", err)
	}
	return b
}

func GenerateSecretHex() string {
	return hex.EncodeToString(generateSecret())
}

func (a *AuthService) VerifyGoogleIDToken(ctx context.Context, idToken string) (*GoogleProfile, error) {
	return VerifyGoogleIDToken(ctx, idToken)
}

func (a *AuthService) ExchangeGoogleCode(ctx context.Context, code string, r *http.Request) (*GoogleProfile, error) {
	return ExchangeGoogleCode(ctx, code, r)
}
