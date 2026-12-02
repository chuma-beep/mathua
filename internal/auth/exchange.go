package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// SessionExchangeTTL bounds an OAuth handoff code. It only has to survive one
// redirect from the callback to /login, so ninety seconds is generous.
const SessionExchangeTTL = 90 * time.Second

// exchangePrefix separates an exchange hash from a provider-connect link hash.
// Both live in link_tokens, so without the prefix a link token could be
// redeemed as a session handoff, which is the confusion this code removes.
const exchangePrefix = "exchange:"

func hashExchangeCode(code string) string {
	sum := sha256.Sum256([]byte(exchangePrefix + code))
	return hex.EncodeToString(sum[:])
}

// CreateSessionExchangeCode mints a single-use code that /login can trade for a
// session token. The token is never placed in a redirect URL, so a copied
// address, a proxy log or browser history does not carry a 30-day credential.
func (a *AuthService) CreateSessionExchangeCode(studentID string) (string, error) {
	studentID = strings.TrimSpace(studentID)
	if studentID == "" {
		return "", errors.New("exchange code: student id is required")
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	code := base64.RawURLEncoding.EncodeToString(b)
	if err := a.repo.CreateLinkToken(hashExchangeCode(code), studentID, time.Now().UTC().Add(SessionExchangeTTL)); err != nil {
		return "", err
	}
	return code, nil
}

// ConsumeSessionExchangeCode burns a code and returns the student it belongs
// to. A missing, used or expired code reports ok=false rather than an error.
func (a *AuthService) ConsumeSessionExchangeCode(code string) (string, bool, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", false, nil
	}
	return a.repo.ConsumeLinkToken(hashExchangeCode(code))
}
