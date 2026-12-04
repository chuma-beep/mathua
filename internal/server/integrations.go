package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations"
)

const maxIntegrationBody = 4 << 10

// handleIntegrationsList returns the provider catalog and the caller's
// connection metadata. It never returns a token or a sealed envelope.
func (s *Server) handleIntegrationsList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if !s.integrationsEnabled || s.integrations == nil {
		writeError(w, "integrations are not enabled", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	paused, _ := s.killSwitch.Engaged()
	connections, err := s.integrations.List(r.Context(), studentID)
	if err != nil {
		log.Printf("integrations: list connections: %v", err)
		writeError(w, "could not read connections", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"enabled":     true,
		"paused":      paused,
		"providers":   s.integrations.Providers(),
		"connections": connections,
	})
}

// handleIntegrationsRoute serves start, callback and disconnect. The callback
// is public because the browser arrives from the provider; the one-time state
// is what binds it to a learner. Start and disconnect require the bearer token.
func (s *Server) handleIntegrationsRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if !s.integrationsEnabled || s.integrations == nil {
		writeError(w, "integrations are not enabled", http.StatusNotFound)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/integrations"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	provider, action := parts[0], parts[1]
	if !s.integrationsEnabled {
		writeError(w, "integrations are not enabled", http.StatusNotFound)
		return
	}
	if action == "callback" {
		// A paused switch must not consume the state: the learner can retry once
		// the pause is lifted, inside the ten-minute window.
		if engaged, _ := s.killSwitch.Engaged(); engaged {
			integrationRedirect(w, r, "/settings/integrations", url.Values{"error": {"paused"}})
			return
		}
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if action != "callback" && s.integrationsPaused(w, r, studentID) {
		return
	}
	switch action {
	case "start":
		s.handleIntegrationStart(w, r, provider)
	case "callback":
		s.handleIntegrationCallback(w, r, provider)
	case "disconnect":
		s.handleIntegrationDisconnect(w, r, provider)
	case "files":
		s.handleIntegrationFiles(w, r, provider)
	case "courses":
		s.handleIntegrationCourses(w, r, provider)
	case "coursework":
		s.handleIntegrationCoursework(w, r, provider)
	case "import":
		s.handleIntegrationImport(w, r, provider)
	case "import-batch":
		s.handleIntegrationImportBatch(w, r, provider)
	default:
		writeError(w, "not found", http.StatusNotFound)
	}
}

// handleIntegrationFiles lists the Drive files this grant can see. It is a
// browse call: it returns metadata only, never a token or file content, and it
// never writes anything. The account is chosen explicitly when the learner has
// more than one connection to the same provider.
func (s *Server) handleIntegrationFiles(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	query := r.URL.Query()
	accountID, status, message := s.resolveIntegrationAccount(r, studentID, provider, query.Get("account"))
	if status != 0 {
		writeError(w, message, status)
		return
	}

	driveQuery := integrations.DriveQuery{
		NameContains: query.Get("name"),
		PageToken:    query.Get("page_token"),
		FolderID:     query.Get("folder"),
		MimeTypes:    mimeTypesFromQuery(query["mime"]),
	}
	if raw := strings.TrimSpace(query.Get("page_size")); raw != "" {
		size, err := strconv.Atoi(raw)
		if err != nil || size <= 0 || size > 100 {
			writeError(w, "invalid page size", http.StatusBadRequest)
			return
		}
		driveQuery.PageSize = size
	}

	binding := credentials.Binding{StudentID: studentID, Provider: provider, ExternalAccountID: accountID}
	page, err := s.integrations.ListDriveFiles(r.Context(), binding, driveQuery)
	if err != nil {
		s.recordIntegrationAudit(r, studentID, "integration.browse", provider, "failed",
			map[string]string{"reason": driveAuditReason(err)})
		log.Printf("integrations: browse %s: %v", provider, err)
		writeError(w, driveClientMessage(err), driveClientStatus(err))
		return
	}
	writeJSON(w, map[string]any{
		"files":           page.Files,
		"next_page_token": page.NextPageToken,
	})
}

// resolveIntegrationAccount picks the connection a browse call is about. A
// non-zero status means the caller cannot proceed and message is safe to show.
func (s *Server) resolveIntegrationAccount(r *http.Request, studentID, provider, requested string) (string, int, string) {
	connections, err := s.integrations.List(r.Context(), studentID)
	if err != nil {
		log.Printf("integrations: list connections for browse: %v", err)
		return "", http.StatusInternalServerError, "could not read connections"
	}
	matches := make([]string, 0, len(connections))
	for _, connection := range connections {
		if connection.Provider == provider {
			matches = append(matches, connection.ExternalAccountID)
		}
	}
	switch {
	case len(matches) == 0:
		return "", http.StatusConflict, "connect an account first"
	case requested != "":
		for _, match := range matches {
			if match == requested {
				return match, 0, ""
			}
		}
		return "", http.StatusNotFound, "that account is not connected"
	case len(matches) == 1:
		return matches[0], 0, ""
	default:
		return "", http.StatusBadRequest, "choose which connected account to browse"
	}
}

func mimeTypesFromQuery(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

// driveClientStatus and driveClientMessage decide what a learner may be told.
// A revoked grant and a stock Drive error both read as "reconnect", because the
// missing consent cannot be fixed by retrying.
func driveClientStatus(err error) int {
	switch {
	case errors.Is(err, integrations.ErrDriveQuery):
		return http.StatusBadRequest
	case errors.Is(err, integrations.ErrDriveNotFound):
		return http.StatusNotFound
	case errors.Is(err, integrations.ErrDriveForbidden), errors.Is(err, integrations.ErrReconnectRequired):
		return http.StatusConflict
	default:
		return http.StatusBadGateway
	}
}

func driveClientMessage(err error) string {
	switch {
	case errors.Is(err, integrations.ErrDriveQuery):
		return "invalid browse request"
	case errors.Is(err, integrations.ErrDriveNotFound):
		return "the file is not available"
	case errors.Is(err, integrations.ErrDriveForbidden), errors.Is(err, integrations.ErrReconnectRequired):
		return "reconnect the account to continue"
	default:
		return "could not read the provider"
	}
}

func driveAuditReason(err error) string {
	switch {
	case errors.Is(err, integrations.ErrDriveQuery):
		return "invalid_query"
	case errors.Is(err, integrations.ErrDriveNotFound):
		return "not_found"
	case errors.Is(err, integrations.ErrDriveForbidden):
		return "forbidden"
	case errors.Is(err, integrations.ErrReconnectRequired):
		return "reconnect_required"
	default:
		return "provider_failed"
	}
}

func (s *Server) handleIntegrationStart(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	var req struct {
		ReturnTo string `json:"return_to"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxIntegrationBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	authURL, err := s.integrations.Begin(r.Context(), studentID, provider, req.ReturnTo)
	if err != nil {
		s.recordIntegrationAudit(r, studentID, "integration.start", provider, "failed", map[string]string{"reason": integrationAuditReason(err)})
		switch {
		case errors.Is(err, integrations.ErrProviderNotFound):
			writeError(w, "unknown provider", http.StatusNotFound)
		case errors.Is(err, integrations.ErrInvalidReturnTo):
			writeError(w, "invalid return path", http.StatusBadRequest)
		default:
			log.Printf("integrations: begin %s: %v", provider, err)
			writeError(w, "could not start the connection", http.StatusInternalServerError)
		}
		return
	}
	s.recordIntegrationAudit(r, studentID, "integration.start", provider, "ok", nil)
	writeJSON(w, map[string]any{"url": authURL})
}

func (s *Server) handleIntegrationCallback(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Query().Get("error") != "" {
		integrationRedirect(w, r, "/settings/integrations", url.Values{"error": {"provider_denied"}})
		return
	}
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if state == "" || code == "" {
		writeError(w, "missing oauth state or code", http.StatusBadRequest)
		return
	}
	connection, returnTo, err := s.integrations.Complete(r.Context(), provider, state, code)
	if err != nil {
		// The state is consumed before the exchange, so a logged failure cannot
		// be replayed. The log carries the provider and the error class, never
		// the code or the token.
		log.Printf("integrations: complete %s: %v", provider, err)
		integrationRedirect(w, r, "/settings/integrations", url.Values{"error": {"connection_failed"}})
		return
	}
	s.recordIntegrationAudit(r, connection.StudentID, "integration.connect", connection.Provider, "ok", nil)
	integrationRedirect(w, r, returnTo, url.Values{"connected": {connection.Provider}})
}

func (s *Server) handleIntegrationDisconnect(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	var req struct {
		ExternalAccountID string `json:"external_account_id"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxIntegrationBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if len(req.ExternalAccountID) > 512 {
		writeError(w, "invalid account", http.StatusBadRequest)
		return
	}
	if err := s.integrations.Disconnect(r.Context(), studentID, provider, req.ExternalAccountID); err != nil {
		s.recordIntegrationAudit(r, studentID, "integration.disconnect", provider, "failed", map[string]string{"reason": integrationAuditReason(err)})
		switch {
		case errors.Is(err, integrations.ErrProviderNotFound):
			writeError(w, "unknown provider", http.StatusNotFound)
		default:
			log.Printf("integrations: disconnect %s: %v", provider, err)
			writeError(w, "could not disconnect", http.StatusInternalServerError)
		}
		return
	}
	s.recordIntegrationAudit(r, studentID, "integration.disconnect", provider, "ok", nil)
	w.WriteHeader(http.StatusNoContent)
}

// integrationRedirect sends the browser back to the local return path. The
// provider's callback is public, so the destination must never come from the
// query string. The manager validated returnTo when it stored the state.
func integrationRedirect(w http.ResponseWriter, r *http.Request, returnTo string, values url.Values) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	target := returnTo
	if base != "" {
		if b, err := url.Parse(base); err == nil && (b.Scheme == "http" || b.Scheme == "https") && b.Host != "" && b.Path == "" {
			target = base + returnTo
		}
	}
	u, err := url.Parse(target)
	if err != nil || (!strings.HasPrefix(target, "/") && u.Host == "") {
		u, _ = url.Parse("/settings/integrations")
	}
	q := u.Query()
	for key, vals := range values {
		for _, value := range vals {
			q.Set(key, value)
		}
	}
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

// integrationsPaused reports whether the runtime switch has stopped provider
// access. It writes the refusal itself, so a caller cannot forget to answer.
// The audit event is recorded once per engagement: a paused switch would
// otherwise write one row per rejected request.
func (s *Server) integrationsPaused(w http.ResponseWriter, r *http.Request, studentID string) bool {
	engaged, err := s.killSwitch.Engaged()
	if err != nil {
		log.Printf("integrations: kill switch: %v", err)
	}
	s.killMu.Lock()
	alreadyLogged := s.killSwitchLogged
	s.killSwitchLogged = engaged
	s.killMu.Unlock()
	if !engaged {
		return false
	}
	if !alreadyLogged && studentID != "" {
		s.recordIntegrationAudit(r, studentID, "integration.pause", "integration", "denied", nil)
	}
	writeError(w, "external connections are paused right now", http.StatusServiceUnavailable)
	return true
}

// recordIntegrationAudit writes a content-free event. Audit is an observer:
// if it fails, the learner action still succeeds and the failure is logged.
func (s *Server) recordIntegrationAudit(r *http.Request, studentID, action, provider, outcome string, metadata map[string]string) {
	if s.audit == nil || studentID == "" {
		return
	}
	err := s.audit.Record(r.Context(), audit.Event{
		StudentID:  studentID,
		Action:     action,
		TargetType: "integration",
		TargetID:   provider,
		Outcome:    outcome,
		Metadata:   metadata,
	})
	if err != nil {
		log.Printf("audit: %s: %v", action, err)
	}
}

func integrationAuditReason(err error) string {
	switch {
	case errors.Is(err, integrations.ErrProviderNotFound):
		return "provider_not_found"
	case errors.Is(err, integrations.ErrInvalidReturnTo):
		return "invalid_return_to"
	default:
		return "failed"
	}
}

// googlePickerPublicConfig returns the non-secret browser settings needed by
// Google Drive Picker under the narrow drive.file scope. Client secrets and
// stored OAuth tokens never leave the server.
func googlePickerPublicConfig(integrationsActive bool) map[string]string {
	if !integrationsActive {
		return nil
	}
	clientID := strings.TrimSpace(os.Getenv("INTEGRATIONS_GOOGLE_CLIENT_ID"))
	apiKey := strings.TrimSpace(os.Getenv("INTEGRATIONS_GOOGLE_PICKER_API_KEY"))
	if clientID == "" || apiKey == "" {
		return nil
	}
	appID := strings.TrimSpace(os.Getenv("INTEGRATIONS_GOOGLE_APP_ID"))
	if appID == "" {
		if prefix, _, ok := strings.Cut(clientID, "-"); ok && isDigitsOnly(prefix) {
			appID = prefix
		}
	}
	if appID == "" {
		return nil
	}
	return map[string]string{
		"client_id": clientID,
		"api_key":   apiKey,
		"app_id":    appID,
	}
}

func isDigitsOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
