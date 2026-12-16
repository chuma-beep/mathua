package server

import (
	"bytes"
	"compress/flate"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	mcpOAuthCodeTTL            = 5 * time.Minute
	mcpOAuthMaxCodes           = 256
	mcpOAuthClientIDPrefix     = "mth_cli_"
	mcpOAuthClientSecretPrefix = "mth_sec_"
	mcpOAuthRefreshTokenPrefix = "mth_rft_"
	mcpOAuthMaxRedirectURIs    = 16
	mcpOAuthMaxClientNameLen   = 80
	mcpOAuthMaxBodyBytes       = 16 << 10
	mcpOAuthScopeReadStudy     = "read:study"
)

type mcpOAuthClientPayload struct {
	Name         string   `json:"n"`
	RedirectURIs []string `json:"r"`
	IssuedAt     int64    `json:"i"`
	AuthMethod   string   `json:"a,omitempty"`
}

func (p *mcpOAuthClientPayload) effectiveAuthMethod() string {
	if p == nil || strings.TrimSpace(p.AuthMethod) == "" {
		return "none"
	}
	return p.AuthMethod
}

type mcpOAuthRefreshPayload struct {
	TokenID    string `json:"t"`
	StudentID  string `json:"s"`
	ClientID   string `json:"c"`
	ClientName string `json:"n"`
	Scope      string `json:"k"`
	ExpiresAt  int64  `json:"e"`
}

type mcpOAuthCodeRecord struct {
	StudentID     string
	ClientID      string
	ClientName    string
	RedirectURI   string
	CodeChallenge string
	Scope         string
	Resource      string
	ExpiresAt     time.Time
}

type mcpOAuthState struct {
	mu     sync.Mutex
	secret []byte
	codes  map[string]mcpOAuthCodeRecord
}

func newMCPOAuthState() *mcpOAuthState {
	secret := auth.DeriveSubkey("mcp-oauth-dcr-v1")
	if len(secret) < 16 {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		secret = buf
	}
	return &mcpOAuthState{
		secret: secret,
		codes:  make(map[string]mcpOAuthCodeRecord),
	}
}

func (s *Server) mcpOAuthManager() *mcpOAuthState {
	s.mcpOAuthOnce.Do(func() {
		if s.mcpOAuth == nil {
			s.mcpOAuth = newMCPOAuthState()
		}
	})
	return s.mcpOAuth
}

func (m *mcpOAuthState) signClient(p mcpOAuthClientPayload) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	payloadBytes := raw
	if len(raw) > 200 {
		var buf bytes.Buffer
		buf.WriteByte('z')
		if zw, zerr := flate.NewWriter(&buf, flate.BestCompression); zerr == nil {
			if _, werr := zw.Write(raw); werr == nil && zw.Close() == nil && buf.Len() < len(raw) {
				payloadBytes = buf.Bytes()
			}
		}
	}
	body := base64.RawURLEncoding.EncodeToString(payloadBytes)
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte("mcp-client-v1:"))
	mac.Write([]byte(body))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return mcpOAuthClientIDPrefix + body + "." + sig, nil
}

func (m *mcpOAuthState) verifyClient(clientID string) (*mcpOAuthClientPayload, error) {
	if !strings.HasPrefix(clientID, mcpOAuthClientIDPrefix) {
		return nil, errors.New("invalid client_id")
	}
	rest := strings.TrimPrefix(clientID, mcpOAuthClientIDPrefix)
	body, sigStr, ok := strings.Cut(rest, ".")
	if !ok || body == "" || sigStr == "" {
		return nil, errors.New("malformed client_id")
	}
	sig, err := base64.RawURLEncoding.DecodeString(sigStr)
	if err != nil {
		return nil, errors.New("malformed client signature")
	}
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte("mcp-client-v1:"))
	mac.Write([]byte(body))
	expected := mac.Sum(nil)
	if subtle.ConstantTimeCompare(sig, expected) != 1 {
		return nil, errors.New("invalid client signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return nil, errors.New("malformed client payload")
	}
	if len(raw) > 1 && raw[0] == 'z' {
		zr := flate.NewReader(bytes.NewReader(raw[1:]))
		defer zr.Close()
		decompressed, derr := io.ReadAll(io.LimitReader(zr, mcpOAuthMaxBodyBytes))
		if derr != nil {
			return nil, errors.New("malformed compressed client payload")
		}
		raw = decompressed
	}
	var payload mcpOAuthClientPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, errors.New("invalid client payload")
	}
	if payload.Name == "" || len(payload.RedirectURIs) == 0 {
		return nil, errors.New("incomplete client payload")
	}
	return &payload, nil
}

func (m *mcpOAuthState) clientSecretFor(clientID string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte("mcp-client-secret-v1:"))
	mac.Write([]byte(clientID))
	return mcpOAuthClientSecretPrefix + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (m *mcpOAuthState) verifyClientSecret(clientID, presented string) bool {
	if strings.TrimSpace(presented) == "" {
		return false
	}
	expected := m.clientSecretFor(clientID)
	return subtle.ConstantTimeCompare([]byte(presented), []byte(expected)) == 1
}

func (m *mcpOAuthState) signRefreshToken(p mcpOAuthRefreshPayload) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte("mcp-refresh-v1:"))
	mac.Write([]byte(body))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return mcpOAuthRefreshTokenPrefix + body + "." + sig, nil
}

func (m *mcpOAuthState) verifyRefreshToken(token string, now time.Time) (*mcpOAuthRefreshPayload, error) {
	if !strings.HasPrefix(token, mcpOAuthRefreshTokenPrefix) {
		return nil, errors.New("invalid refresh_token")
	}
	rest := strings.TrimPrefix(token, mcpOAuthRefreshTokenPrefix)
	body, sigStr, ok := strings.Cut(rest, ".")
	if !ok || body == "" || sigStr == "" {
		return nil, errors.New("malformed refresh_token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(sigStr)
	if err != nil {
		return nil, errors.New("malformed refresh_token signature")
	}
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte("mcp-refresh-v1:"))
	mac.Write([]byte(body))
	if subtle.ConstantTimeCompare(sig, mac.Sum(nil)) != 1 {
		return nil, errors.New("invalid refresh_token signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return nil, errors.New("malformed refresh_token payload")
	}
	var payload mcpOAuthRefreshPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, errors.New("invalid refresh_token payload")
	}
	if payload.TokenID == "" || payload.StudentID == "" || payload.ClientID == "" || now.Unix() > payload.ExpiresAt {
		return nil, errors.New("expired or incomplete refresh_token")
	}
	return &payload, nil
}

func (m *mcpOAuthState) issueCode(rec mcpOAuthCodeRecord, now time.Time) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	code := base64.RawURLEncoding.EncodeToString(buf)
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range m.codes {
		if now.After(v.ExpiresAt) {
			delete(m.codes, k)
		}
	}
	if len(m.codes) >= mcpOAuthMaxCodes {
		return "", errors.New("authorization queue is full; try again shortly")
	}
	rec.ExpiresAt = now.Add(mcpOAuthCodeTTL)
	m.codes[code] = rec
	return code, nil
}

func (m *mcpOAuthState) consumeCode(code string, now time.Time) (mcpOAuthCodeRecord, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.codes[code]
	if !ok {
		return mcpOAuthCodeRecord{}, false
	}
	delete(m.codes, code)
	if now.After(rec.ExpiresAt) {
		return mcpOAuthCodeRecord{}, false
	}
	return rec, true
}

func mcpPublicOrigin(r *http.Request) string {
	if env := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/"); env != "" {
		if u, err := url.Parse(env); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}
	scheme := "https"
	if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto == "http" || proto == "https" {
		scheme = proto
	} else if r.TLS == nil && (strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1")) {
		scheme = "http"
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		host = "mathua.com"
	}
	return scheme + "://" + host
}

var allowedDesktopRedirectSchemes = map[string]bool{
	"cursor":          true,
	"vscode":          true,
	"vscode-insiders": true,
	"windsurf":        true,
	"zed":             true,
	"raycast":         true,
	"claude":          true,
	"chatgpt":         true,
	"trae":            true,
	"cherrystudio":    true,
	"qoder":           true,
	"kimi":            true,
	"qwen":            true,
	"deepseek":        true,
	"manus":           true,
	"mistral":         true,
}

func validMCPRedirectURI(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 512 {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Fragment != "" || u.User != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if scheme == "http" {
		return isLocal
	}
	if allowedDesktopRedirectSchemes[scheme] {
		return true
	}
	if scheme != "https" {
		return false
	}
	if ip := net.ParseIP(host); ip != nil && !isLocal {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return false
		}
	}
	return true
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func validPKCEVerifier(raw string) bool {
	if len(raw) < 43 || len(raw) > 128 {
		return false
	}
	for _, c := range raw {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '.' || c == '_' || c == '~' {
			continue
		}
		return false
	}
	return true
}

func normalizeMCPOAuthScope(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return mcpOAuthScopeReadStudy, true
	}
	fields := strings.Fields(trimmed)
	hasAllowed := false
	for _, f := range fields {
		lower := strings.ToLower(f)
		if strings.HasPrefix(lower, "write:") || strings.HasPrefix(lower, "admin:") || strings.HasPrefix(lower, "delete:") {
			return "", false
		}
		switch lower {
		case mcpOAuthScopeReadStudy, "offline_access", "openid", "profile", "read":
			hasAllowed = true
		}
	}
	if !hasAllowed {
		return "", false
	}
	return mcpOAuthScopeReadStudy, true
}

// handleMCPOAuthProtectedResource serves RFC 9728 OAuth 2.0 Protected Resource
// Metadata so remote MCP clients (Claude web, ChatGPT) discover Mathua's auth
// server automatically.
func (s *Server) handleMCPOAuthProtectedResource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	origin := mcpPublicOrigin(r)
	writeJSON(w, map[string]any{
		"resource":                 origin + "/api/mcp",
		"authorization_servers":    []string{origin},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         []string{mcpOAuthScopeReadStudy},
		"resource_documentation":   origin + "/settings",
	})
}

// handleMCPOAuthServerMetadata serves RFC 8414 OAuth 2.0 Authorization Server
// Metadata for PKCE S256 + RFC 7591 dynamic client registration.
func (s *Server) handleMCPOAuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	origin := mcpPublicOrigin(r)
	writeJSON(w, map[string]any{
		"issuer":                                         origin,
		"authorization_endpoint":                         origin + "/settings/mcp-authorize",
		"token_endpoint":                                 origin + "/api/mcp/oauth/token",
		"registration_endpoint":                          origin + "/api/mcp/oauth/register",
		"revocation_endpoint":                            origin + "/api/mcp/oauth/revoke",
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"token_endpoint_auth_methods_supported":          []string{"none", "client_secret_post", "client_secret_basic"},
		"revocation_endpoint_auth_methods_supported":     []string{"none", "client_secret_post", "client_secret_basic"},
		"code_challenge_methods_supported":               []string{"S256"},
		"scopes_supported":                               []string{mcpOAuthScopeReadStudy},
		"authorization_response_iss_parameter_supported": true,
	})
}

// handleMCPOAuthRoute dispatches /api/mcp/oauth/{register,client,authorize,token,revoke}.
func (s *Server) handleMCPOAuthRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	action := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/mcp/oauth/"), "/")
	switch action {
	case "register":
		s.handleMCPOAuthRegister(w, r)
	case "client":
		s.handleMCPOAuthClientInspect(w, r)
	case "authorize":
		s.handleMCPOAuthAuthorize(w, r)
	case "token":
		s.handleMCPOAuthToken(w, r)
	case "revoke":
		s.handleMCPOAuthRevoke(w, r)
	default:
		writeError(w, "not found", http.StatusNotFound)
	}
}

func validMCPResourceIndicator(r *http.Request, raw string) bool {
	res := strings.TrimRight(strings.TrimSpace(raw), "/")
	if res == "" {
		return true
	}
	origin := strings.TrimRight(mcpPublicOrigin(r), "/")
	return strings.EqualFold(res, origin+"/api/mcp") || strings.EqualFold(res, origin)
}

func (s *Server) handleMCPOAuthRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
		GrantTypes              []string `json:"grant_types"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, mcpOAuthMaxBodyBytes))
	if err := dec.Decode(&req); err != nil {
		writeOAuthError(w, "invalid_client_metadata", "invalid client registration payload", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.ClientName)
	if name == "" {
		name = "MCP Client"
	}
	name = truncateRunes(name, mcpOAuthMaxClientNameLen)
	if len(req.RedirectURIs) == 0 || len(req.RedirectURIs) > mcpOAuthMaxRedirectURIs {
		writeOAuthError(w, "invalid_redirect_uri", fmt.Sprintf("provide between 1 and %d redirect_uris", mcpOAuthMaxRedirectURIs), http.StatusBadRequest)
		return
	}
	cleanURIs := make([]string, 0, len(req.RedirectURIs))
	for _, uri := range req.RedirectURIs {
		uri = strings.TrimSpace(uri)
		if !validMCPRedirectURI(uri) {
			writeOAuthError(w, "invalid_redirect_uri", "redirect_uri must be a valid https:// (or localhost) URL without fragments", http.StatusBadRequest)
			return
		}
		cleanURIs = append(cleanURIs, uri)
	}
	authMethod := strings.TrimSpace(req.TokenEndpointAuthMethod)
	if authMethod == "" {
		authMethod = "none"
	}
	switch authMethod {
	case "none", "client_secret_post", "client_secret_basic":
	default:
		writeOAuthError(w, "invalid_client_metadata", "token_endpoint_auth_method must be none, client_secret_post or client_secret_basic", http.StatusBadRequest)
		return
	}
	grantedTypes := []string{"authorization_code", "refresh_token"}
	if len(req.GrantTypes) > 0 && !containsString(req.GrantTypes, "refresh_token") {
		grantedTypes = []string{"authorization_code"}
	}
	now := time.Now().UTC()
	payload := mcpOAuthClientPayload{
		Name:         name,
		RedirectURIs: cleanURIs,
		IssuedAt:     now.Unix(),
	}
	if authMethod != "none" {
		payload.AuthMethod = authMethod
	}
	clientID, err := s.mcpOAuthManager().signClient(payload)
	if err != nil {
		writeError(w, "could not register client", http.StatusInternalServerError)
		return
	}
	resp := map[string]any{
		"client_id":                  clientID,
		"client_name":                name,
		"redirect_uris":              cleanURIs,
		"grant_types":                grantedTypes,
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": authMethod,
		"client_id_issued_at":        now.Unix(),
	}
	if authMethod != "none" {
		resp["client_secret"] = s.mcpOAuthManager().clientSecretFor(clientID)
		resp["client_secret_expires_at"] = 0
	}
	writeJSONWithStatus(w, resp, http.StatusCreated)
}

func (s *Server) handleMCPOAuthClientInspect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	clientID := strings.TrimSpace(r.URL.Query().Get("client_id"))
	redirectURI := strings.TrimSpace(r.URL.Query().Get("redirect_uri"))
	client, err := s.mcpOAuthManager().verifyClient(clientID)
	if err != nil || !containsString(client.RedirectURIs, redirectURI) {
		writeError(w, "unrecognized client or redirect_uri", http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{
		"client_id":    clientID,
		"client_name":  client.Name,
		"redirect_uri": redirectURI,
		"scopes":       []string{mcpOAuthScopeReadStudy},
	})
}

func (s *Server) handleMCPOAuthAuthorize(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if strings.HasPrefix(studentID, "guest_") {
		writeError(w, "sign in to a Mathua account to authorize external AI clients", http.StatusForbidden)
		return
	}
	var req struct {
		ClientID            string `json:"client_id"`
		RedirectURI         string `json:"redirect_uri"`
		State               string `json:"state"`
		CodeChallenge       string `json:"code_challenge"`
		CodeChallengeMethod string `json:"code_challenge_method"`
		Scope               string `json:"scope"`
		Resource            string `json:"resource"`
		Approve             bool   `json:"approve"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, mcpOAuthMaxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, "invalid authorization request", http.StatusBadRequest)
		return
	}
	if !validMCPResourceIndicator(r, req.Resource) {
		writeOAuthError(w, "invalid_target", "resource indicator does not match Mathua's MCP endpoint", http.StatusBadRequest)
		return
	}
	client, err := s.mcpOAuthManager().verifyClient(strings.TrimSpace(req.ClientID))
	if err != nil || !containsString(client.RedirectURIs, strings.TrimSpace(req.RedirectURI)) {
		writeError(w, "unrecognized client or redirect_uri", http.StatusBadRequest)
		return
	}
	redirectTarget, err := url.Parse(strings.TrimSpace(req.RedirectURI))
	if err != nil {
		writeError(w, "invalid redirect_uri", http.StatusBadRequest)
		return
	}
	q := redirectTarget.Query()
	q.Set("iss", mcpPublicOrigin(r))
	if req.State != "" {
		q.Set("state", req.State)
	}
	if !req.Approve {
		q.Set("error", "access_denied")
		redirectTarget.RawQuery = q.Encode()
		writeJSON(w, map[string]any{"redirect_url": redirectTarget.String()})
		return
	}
	cleanChallenge := strings.TrimSpace(req.CodeChallenge)
	if client.effectiveAuthMethod() == "none" || cleanChallenge != "" {
		if req.CodeChallengeMethod != "S256" || len(cleanChallenge) < 32 {
			writeError(w, "PKCE S256 code_challenge is required", http.StatusBadRequest)
			return
		}
	}
	scope, scopeOK := normalizeMCPOAuthScope(req.Scope)
	if !scopeOK {
		writeOAuthError(w, "invalid_scope", "only read:study scope is supported", http.StatusBadRequest)
		return
	}

	code, err := s.mcpOAuthManager().issueCode(mcpOAuthCodeRecord{
		StudentID:     studentID,
		ClientID:      strings.TrimSpace(req.ClientID),
		ClientName:    client.Name,
		RedirectURI:   strings.TrimSpace(req.RedirectURI),
		CodeChallenge: cleanChallenge,
		Scope:         scope,
		Resource:      strings.TrimRight(strings.TrimSpace(req.Resource), "/"),
	}, time.Now().UTC())
	if err != nil {
		writeError(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	q.Set("code", code)
	redirectTarget.RawQuery = q.Encode()
	writeJSON(w, map[string]any{"redirect_url": redirectTarget.String()})
}

func extractOAuthClientCredentials(r *http.Request, bodyClientID, bodyClientSecret string) (string, string) {
	cid := strings.TrimSpace(bodyClientID)
	sec := strings.TrimSpace(bodyClientSecret)
	if basicID, basicSecret, ok := r.BasicAuth(); ok {
		if unescaped, err := url.QueryUnescape(basicID); err == nil {
			basicID = unescaped
		}
		if unescaped, err := url.QueryUnescape(basicSecret); err == nil {
			basicSecret = unescaped
		}
		if cid == "" {
			cid = strings.TrimSpace(basicID)
		}
		if sec == "" {
			sec = strings.TrimSpace(basicSecret)
		}
	}
	return cid, sec
}

func (s *Server) handleMCPOAuthToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.personalTokenStore()
	if store == nil {
		writeError(w, "token storage is unavailable", http.StatusServiceUnavailable)
		return
	}

	var grantType, code, refreshToken, bodyClientID, bodyClientSecret, redirectURI, codeVerifier, resource string
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if strings.HasPrefix(ct, "application/json") {
		var body struct {
			GrantType    string `json:"grant_type"`
			Code         string `json:"code"`
			RefreshToken string `json:"refresh_token"`
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
			RedirectURI  string `json:"redirect_uri"`
			CodeVerifier string `json:"code_verifier"`
			Resource     string `json:"resource"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, mcpOAuthMaxBodyBytes)).Decode(&body); err != nil {
			writeOAuthError(w, "invalid_request", "invalid token payload", http.StatusBadRequest)
			return
		}
		grantType, code, refreshToken, bodyClientID, bodyClientSecret, redirectURI, codeVerifier, resource =
			body.GrantType, body.Code, body.RefreshToken, body.ClientID, body.ClientSecret, body.RedirectURI, body.CodeVerifier, body.Resource
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, mcpOAuthMaxBodyBytes)
		if err := r.ParseForm(); err != nil {
			writeOAuthError(w, "invalid_request", "invalid form payload", http.StatusBadRequest)
			return
		}
		grantType = r.FormValue("grant_type")
		code = r.FormValue("code")
		refreshToken = r.FormValue("refresh_token")
		bodyClientID = r.FormValue("client_id")
		bodyClientSecret = r.FormValue("client_secret")
		redirectURI = r.FormValue("redirect_uri")
		codeVerifier = r.FormValue("code_verifier")
		resource = r.FormValue("resource")
	}

	clientID, clientSecret := extractOAuthClientCredentials(r, bodyClientID, bodyClientSecret)

	if !validMCPResourceIndicator(r, resource) {
		writeOAuthError(w, "invalid_target", "resource indicator does not match Mathua's MCP endpoint", http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	mgr := s.mcpOAuthManager()

	var studentID, clientName, scope, rotateTokenID string
	switch grantType {
	case "authorization_code":
		rec, ok := mgr.consumeCode(strings.TrimSpace(code), now)
		if !ok {
			writeOAuthError(w, "invalid_grant", "authorization code is invalid or expired", http.StatusBadRequest)
			return
		}
		if rec.ClientID != clientID || rec.RedirectURI != strings.TrimSpace(redirectURI) {
			writeOAuthError(w, "invalid_grant", "client_id or redirect_uri mismatch", http.StatusBadRequest)
			return
		}
		client, err := mgr.verifyClient(clientID)
		if err != nil {
			writeOAuthError(w, "invalid_client", "unrecognized client_id", http.StatusUnauthorized)
			return
		}
		if client.effectiveAuthMethod() != "none" && !mgr.verifyClientSecret(clientID, clientSecret) {
			writeOAuthError(w, "invalid_client", "invalid client credentials", http.StatusUnauthorized)
			return
		}
		cleanRes := strings.TrimRight(strings.TrimSpace(resource), "/")
		if rec.Resource != "" && cleanRes != "" && !strings.EqualFold(rec.Resource, cleanRes) {
			writeOAuthError(w, "invalid_target", "resource indicator does not match authorization request", http.StatusBadRequest)
			return
		}
		if rec.CodeChallenge != "" {
			cleanVerifier := strings.TrimSpace(codeVerifier)
			if !validPKCEVerifier(cleanVerifier) {
				writeOAuthError(w, "invalid_grant", "invalid PKCE code_verifier format", http.StatusBadRequest)
				return
			}
			sum := sha256.Sum256([]byte(cleanVerifier))
			computed := base64.RawURLEncoding.EncodeToString(sum[:])
			if subtle.ConstantTimeCompare([]byte(computed), []byte(rec.CodeChallenge)) != 1 {
				writeOAuthError(w, "invalid_grant", "PKCE verification failed", http.StatusBadRequest)
				return
			}
		}
		studentID, clientName, scope = rec.StudentID, rec.ClientName, rec.Scope

	case "refresh_token":
		rft, err := mgr.verifyRefreshToken(strings.TrimSpace(refreshToken), now)
		if err != nil {
			writeOAuthError(w, "invalid_grant", "refresh token is invalid or expired", http.StatusBadRequest)
			return
		}
		if clientID != "" && rft.ClientID != clientID {
			writeOAuthError(w, "invalid_grant", "refresh token does not match client_id", http.StatusBadRequest)
			return
		}
		clientID = rft.ClientID
		client, err := mgr.verifyClient(clientID)
		if err != nil {
			writeOAuthError(w, "invalid_client", "unrecognized client_id", http.StatusUnauthorized)
			return
		}
		if client.effectiveAuthMethod() != "none" && !mgr.verifyClientSecret(clientID, clientSecret) {
			writeOAuthError(w, "invalid_client", "invalid client credentials", http.StatusUnauthorized)
			return
		}
		tokens, err := store.ListPersonalTokens(rft.StudentID)
		if err != nil {
			writeOAuthError(w, "server_error", "could not verify refresh token", http.StatusInternalServerError)
			return
		}
		active := false
		for _, t := range tokens {
			if t.ID == rft.TokenID && t.RevokedAt == nil && (t.ExpiresAt == nil || t.ExpiresAt.After(now)) {
				active = true
				break
			}
		}
		if !active {
			writeOAuthError(w, "invalid_grant", "refresh token has been revoked or rotated", http.StatusBadRequest)
			return
		}
		studentID, clientName, scope, rotateTokenID = rft.StudentID, rft.ClientName, rft.Scope, rft.TokenID

	default:
		writeOAuthError(w, "unsupported_grant_type", "only authorization_code and refresh_token are supported", http.StatusBadRequest)
		return
	}

	if rotateTokenID == "" {
		activeCount, err := store.CountActivePersonalTokens(studentID, now)
		if err != nil {
			writeOAuthError(w, "server_error", "could not check active tokens", http.StatusInternalServerError)
			return
		}
		if activeCount >= personalTokenMaxActive {
			writeOAuthError(w, "invalid_request", "maximum active access tokens reached; revoke one in Settings", http.StatusBadRequest)
			return
		}
	}

	raw, prefix, hash, err := generatePersonalToken()
	if err != nil {
		writeOAuthError(w, "server_error", "could not generate token", http.StatusInternalServerError)
		return
	}
	expiresAt := now.Add(time.Duration(personalTokenDefaultDays) * 24 * time.Hour)
	label := truncateRunes(clientName+" (OAuth)", 80)
	pat := storage.PersonalAccessToken{
		ID:          newUUID(),
		StudentID:   studentID,
		Name:        label,
		TokenPrefix: prefix,
		TokenHash:   hash,
		Scopes:      scope,
		CreatedAt:   now,
		ExpiresAt:   &expiresAt,
	}
	if err := store.CreatePersonalToken(pat); err != nil {
		writeOAuthError(w, "server_error", "could not store token", http.StatusInternalServerError)
		return
	}
	if rotateTokenID != "" {
		_, _ = store.RevokePersonalToken(studentID, rotateTokenID, now)
	}
	newRefresh, err := mgr.signRefreshToken(mcpOAuthRefreshPayload{
		TokenID:    pat.ID,
		StudentID:  studentID,
		ClientID:   clientID,
		ClientName: clientName,
		Scope:      scope,
		ExpiresAt:  expiresAt.Unix(),
	})
	if err != nil {
		writeOAuthError(w, "server_error", "could not issue refresh token", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"access_token":  raw,
		"token_type":    "Bearer",
		"expires_in":    personalTokenDefaultDays * 24 * 3600,
		"scope":         scope,
		"refresh_token": newRefresh,
	})
}

// handleMCPOAuthRevoke implements RFC 7009 OAuth 2.0 Token Revocation so
// external MCP clients can revoke their own scoped Bearer token cleanly on
// disconnect. Per RFC 7009 Section 2.2, unknown or already-revoked tokens
// return 200 OK without leaking token existence.
func (s *Server) handleMCPOAuthRevoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.personalTokenStore()
	if store == nil {
		writeError(w, "token storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	var token string
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if strings.HasPrefix(ct, "application/json") {
		var body struct {
			Token string `json:"token"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, mcpOAuthMaxBodyBytes)).Decode(&body); err != nil {
			writeOAuthError(w, "invalid_request", "invalid revocation payload", http.StatusBadRequest)
			return
		}
		token = body.Token
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, mcpOAuthMaxBodyBytes)
		if err := r.ParseForm(); err != nil {
			writeOAuthError(w, "invalid_request", "invalid form payload", http.StatusBadRequest)
			return
		}
		token = r.FormValue("token")
	}
	token = strings.TrimSpace(token)
	now := time.Now().UTC()
	if strings.HasPrefix(token, personalTokenPrefix) {
		_, _ = store.RevokePersonalTokenByHash(hashPersonalToken(token), now)
	} else if strings.HasPrefix(token, mcpOAuthRefreshTokenPrefix) {
		if rft, err := s.mcpOAuthManager().verifyRefreshToken(token, now); err == nil {
			_, _ = store.RevokePersonalToken(rft.StudentID, rft.TokenID, now)
		}
	}
	writeJSON(w, map[string]any{"revoked": true})
}

func writeOAuthError(w http.ResponseWriter, code, description string, status int) {
	writeJSONWithStatus(w, map[string]any{
		"error":             code,
		"error_description": description,
	}, status)
}

func mcpWWWAuthenticateHeader(r *http.Request, errCode string) string {
	origin := mcpPublicOrigin(r)
	base := fmt.Sprintf(`Bearer realm="mathua-mcp", resource_metadata="%s/.well-known/oauth-protected-resource/api/mcp", scope="%s"`, origin, mcpOAuthScopeReadStudy)
	if errCode != "" {
		base += fmt.Sprintf(`, error="%s"`, errCode)
	}
	return base
}
