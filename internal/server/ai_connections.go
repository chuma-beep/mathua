package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/ai/ecosystem"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	aiVaultProviderPrefix = "ai:"
	maxAIConnBodyBytes    = 16 << 10
)

// TaskSpec describes one semantic Mathua feature task that can be routed to a
// student-selected AI provider and model.
type TaskSpec struct {
	Key                    string `json:"key"`
	Label                  string `json:"label"`
	Description            string `json:"description"`
	RequiresStructuredJSON bool   `json:"requires_structured_json"`
}

var aiTaskCatalog = []TaskSpec{
	{Key: "socratic_tutor", Label: "Socratic Tutor", Description: "Structured diagnostic, 0-5 Skill Map, spaced review and final assessment.", RequiresStructuredJSON: true},
	{Key: "reasoning_coach", Label: "Socratic Reasoning", Description: "Step-by-step guiding questions on Reasoning Lab drills.", RequiresStructuredJSON: false},
	{Key: "course_map_extract", Label: "Course Outline Analysis", Description: "Extract topics and units from uploaded course syllabi.", RequiresStructuredJSON: true},
	{Key: "course_map_structure", Label: "Course Map Alignment", Description: "Map syllabus topics to Mathua concepts and prerequisites.", RequiresStructuredJSON: true},
	{Key: "concept_explain", Label: "Concept Explanations", Description: "Short clarifying explanations and examples.", RequiresStructuredJSON: false},
	{Key: "study_feedback", Label: "Study Assistance", Description: "Permitted study hints and feedback.", RequiresStructuredJSON: false},
	{Key: "assistant", Label: "Floating Assistant", Description: "Personal math and Mathua assistant chat in the floating corner dock.", RequiresStructuredJSON: false},
	{Key: "document_assistant", Label: "Document Assistant", Description: "Answer questions over your uploaded documents with citations.", RequiresStructuredJSON: false},
}

// TaskRouteOverride pins one semantic task to a specific connection and model.
type TaskRouteOverride struct {
	ConnectionID string `json:"connection_id"`
	Model        string `json:"model,omitempty"`
}

type aiRoutingView struct {
	DefaultConnectionID     string                       `json:"default_connection_id"`
	DefaultModel            string                       `json:"default_model"`
	TaskRoutes              map[string]TaskRouteOverride `json:"task_routes"`
	ExplicitFallbackEnabled bool                         `json:"explicit_fallback_enabled"`
	FallbackConnectionIDs   []string                     `json:"fallback_connection_ids"`
	FallbackConsentAt       string                       `json:"fallback_consent_at,omitempty"`
	DataDisclosureAckAt     string                       `json:"data_disclosure_ack_at,omitempty"`
}

type aiConnectionView struct {
	ID               string  `json:"id"`
	ProviderID       string  `json:"provider_id"`
	ProviderName     string  `json:"provider_name"`
	Category         string  `json:"category"`
	Label            string  `json:"label"`
	ConnectionType   string  `json:"connection_type"`
	Region           string  `json:"region"`
	BaseURL          string  `json:"base_url,omitempty"`
	APIFormat        string  `json:"api_format"`
	ExecutionMode    string  `json:"execution_mode"`
	DefaultModel     string  `json:"default_model"`
	KeyHint          string  `json:"key_hint"`
	SpendingLimitUSD float64 `json:"spending_limit_usd"`
	BillingNote      string  `json:"billing_note"`
	PrivacyNote      string  `json:"privacy_note"`
	LastTestStatus   string  `json:"last_test_status,omitempty"`
	LastTestError    string  `json:"last_test_error,omitempty"`
	LastTestedAt     string  `json:"last_tested_at,omitempty"`
	UpdatedAt        string  `json:"updated_at"`
}

func (s *Server) aiEcosystemStore() storage.AIEcosystemStore {
	if provider, ok := s.repo.(interface {
		AIEcosystem() storage.AIEcosystemStore
	}); ok {
		return provider.AIEcosystem()
	}
	return nil
}

func allowLocalAIEndpoints() bool {
	v := strings.TrimSpace(os.Getenv("MATHUA_ALLOW_LOCAL_AI_ENDPOINTS"))
	return v == "1" || strings.EqualFold(v, "true")
}

func newAIConnectionID() string {
	var b [10]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "aic_" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("aic_%d", time.Now().UTC().UnixNano())
}

// GET /api/ai/providers returns the full declarative global provider registry.
func (s *Server) handleAIProviders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]any{
		"providers":             ecosystem.AllManifests(),
		"tasks":                 aiTaskCatalog,
		"allow_local_endpoints": allowLocalAIEndpoints(),
		"verified_at":           ecosystem.CatalogueVerifiedDate,
	})
}

// GET / POST /api/ai/connections manages a student's connected AI providers.
func (s *Server) handleAIConnections(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	studentID, ok := s.requireRegisteredStudent(w, r)
	if !ok {
		return
	}
	ecoStore := s.aiEcosystemStore()
	if ecoStore == nil {
		writeError(w, "AI connections storage is unavailable", http.StatusServiceUnavailable)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.syncLegacyBYOKToConnections(r.Context(), studentID, ecoStore)
		conns, err := ecoStore.ListAIConnections(studentID)
		if err != nil {
			writeError(w, "could not list AI connections", http.StatusInternalServerError)
			return
		}
		views := make([]aiConnectionView, 0, len(conns))
		for _, c := range conns {
			views = append(views, toAIConnectionView(c))
		}
		routing := s.loadRoutingView(studentID, ecoStore, conns)
		since := monthStartUTC(time.Now().UTC())
		usage, _ := ecoStore.SummarizeAIUsageSince(studentID, since)
		writeJSON(w, map[string]any{
			"enabled":     s.credVault != nil,
			"connections": views,
			"routing":     routing,
			"usage":       usage,
		})

	case http.MethodPost:
		s.createAIConnection(w, r, studentID, ecoStore)

	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// /api/ai/connections/{id}, /api/ai/connections/{id}/test, /api/ai/connections/{id}/models
func (s *Server) handleAIConnectionItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	studentID, ok := s.requireRegisteredStudent(w, r)
	if !ok {
		return
	}
	ecoStore := s.aiEcosystemStore()
	if ecoStore == nil {
		writeError(w, "AI connections storage is unavailable", http.StatusServiceUnavailable)
		return
	}

	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/ai/connections/"), "/")
	if rest == "" {
		writeError(w, "connection id is required", http.StatusBadRequest)
		return
	}
	parts := strings.Split(rest, "/")
	connID := parts[0]

	if len(parts) == 2 && parts[1] == "test" {
		if r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.testAIConnection(w, r, studentID, connID, ecoStore)
		return
	}
	if len(parts) == 2 && parts[1] == "models" {
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.discoverAIConnectionModels(w, r, studentID, connID, ecoStore)
		return
	}
	if len(parts) != 1 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}

	switch r.Method {
	case http.MethodPut:
		s.updateAIConnection(w, r, studentID, connID, ecoStore)
	case http.MethodDelete:
		s.deleteAIConnection(w, r, studentID, connID, ecoStore)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET / PUT /api/ai/routing manages default connection, per-task routing and
// explicit fallback consent (zero silent provider substitution).
func (s *Server) handleAIRouting(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	studentID, ok := s.requireRegisteredStudent(w, r)
	if !ok {
		return
	}
	ecoStore := s.aiEcosystemStore()
	if ecoStore == nil {
		writeError(w, "AI routing storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	conns, err := ecoStore.ListAIConnections(studentID)
	if err != nil {
		writeError(w, "could not load AI connections", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, s.loadRoutingView(studentID, ecoStore, conns))

	case http.MethodPut:
		var req struct {
			DefaultConnectionID     string                       `json:"default_connection_id"`
			DefaultModel            string                       `json:"default_model"`
			TaskRoutes              map[string]TaskRouteOverride `json:"task_routes"`
			ExplicitFallbackEnabled bool                         `json:"explicit_fallback_enabled"`
			FallbackConnectionIDs   []string                     `json:"fallback_connection_ids"`
			AckFallbackConsent      bool                         `json:"ack_fallback_consent"`
			AckDataDisclosure       bool                         `json:"ack_data_disclosure"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAIConnBodyBytes)).Decode(&req); err != nil {
			writeError(w, "invalid routing payload", http.StatusBadRequest)
			return
		}

		owned := make(map[string]bool, len(conns))
		for _, c := range conns {
			owned[c.ID] = true
		}
		if req.DefaultConnectionID != "" && !owned[req.DefaultConnectionID] {
			writeError(w, "default_connection_id does not belong to your account", http.StatusBadRequest)
			return
		}
		cleanTasks := make(map[string]TaskRouteOverride)
		for taskKey, ov := range req.TaskRoutes {
			if ov.ConnectionID == "" {
				continue
			}
			if !owned[ov.ConnectionID] {
				writeError(w, "task route connection does not belong to your account", http.StatusBadRequest)
				return
			}
			cleanTasks[taskKey] = TaskRouteOverride{
				ConnectionID: ov.ConnectionID,
				Model:        strings.TrimSpace(ov.Model),
			}
		}
		cleanFallbacks := make([]string, 0, len(req.FallbackConnectionIDs))
		for _, fid := range req.FallbackConnectionIDs {
			if owned[fid] && fid != req.DefaultConnectionID {
				cleanFallbacks = append(cleanFallbacks, fid)
			}
		}

		existing, _ := ecoStore.GetAIRoutingPrefs(studentID)
		var consentAt, ackAt time.Time
		if existing != nil {
			consentAt = existing.FallbackConsentAt
			ackAt = existing.DataDisclosureAckAt
		}
		now := time.Now().UTC()
		if req.ExplicitFallbackEnabled {
			if !req.AckFallbackConsent && consentAt.IsZero() {
				writeError(w, "explicit fallback consent is required before enabling cross-provider fallback", http.StatusBadRequest)
				return
			}
			if req.AckFallbackConsent {
				consentAt = now
			}
		}
		if req.AckDataDisclosure {
			ackAt = now
		}

		tasksBytes, _ := json.Marshal(cleanTasks)
		fbBytes, _ := json.Marshal(cleanFallbacks)
		if _, err := ecoStore.UpsertAIRoutingPrefs(storage.AIRoutingPrefsRecord{
			StudentID:                 studentID,
			DefaultConnectionID:       req.DefaultConnectionID,
			DefaultModel:              strings.TrimSpace(req.DefaultModel),
			TaskRoutesJSON:            string(tasksBytes),
			ExplicitFallbackEnabled:   req.ExplicitFallbackEnabled,
			FallbackConnectionIDsJSON: string(fbBytes),
			FallbackConsentAt:         consentAt,
			DataDisclosureAckAt:       ackAt,
			UpdatedAt:                 now,
		}); err != nil {
			writeError(w, "could not save routing preferences", http.StatusInternalServerError)
			return
		}
		s.recordBYOKAudit(r, studentID, "ai.routing.update", req.DefaultConnectionID, "ok")
		writeJSON(w, s.loadRoutingView(studentID, ecoStore, conns))

	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /api/ai/usage returns monthly summaries and recent attributed usage events.
func (s *Server) handleAIUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, ok := s.requireRegisteredStudent(w, r)
	if !ok {
		return
	}
	ecoStore := s.aiEcosystemStore()
	if ecoStore == nil {
		writeError(w, "AI usage storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	since := monthStartUTC(time.Now().UTC())
	summary, err := ecoStore.SummarizeAIUsageSince(studentID, since)
	if err != nil {
		writeError(w, "could not summarize AI usage", http.StatusInternalServerError)
		return
	}
	events, err := ecoStore.ListAIUsageEvents(studentID, 40)
	if err != nil {
		writeError(w, "could not list AI usage events", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"month_start": since.Format(time.RFC3339),
		"summary":     summary,
		"events":      events,
	})
}

func (s *Server) createAIConnection(w http.ResponseWriter, r *http.Request, studentID string, ecoStore storage.AIEcosystemStore) {
	var req struct {
		ProviderID       string  `json:"provider_id"`
		Label            string  `json:"label"`
		ConnectionType   string  `json:"connection_type"`
		Region           string  `json:"region"`
		BaseURL          string  `json:"base_url"`
		APIFormat        string  `json:"api_format"`
		ExecutionMode    string  `json:"execution_mode"`
		APIKey           string  `json:"api_key"`
		DefaultModel     string  `json:"default_model"`
		SpendingLimitUSD float64 `json:"spending_limit_usd"`
		SetAsDefault     bool    `json:"set_as_default"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAIConnBodyBytes)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	manifest, ok := ecosystem.Lookup(req.ProviderID)
	if !ok {
		writeError(w, "unknown AI provider", http.StatusBadRequest)
		return
	}

	execMode := strings.TrimSpace(req.ExecutionMode)
	if execMode != "browser_local" {
		execMode = "server"
	}
	if execMode == "browser_local" && !manifest.SupportsBrowserLocal {
		writeError(w, "this provider does not use browser-local execution", http.StatusBadRequest)
		return
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if manifest.RequiresAPIKey && apiKey == "" {
		writeError(w, "API key is required for "+manifest.Name, http.StatusBadRequest)
		return
	}
	if apiKey != "" && !validBYOKKey(apiKey) {
		writeError(w, "enter a valid API key with no spaces or line breaks", http.StatusBadRequest)
		return
	}
	if apiKey != "" && s.credVault == nil {
		writeError(w, "encrypted key storage is not enabled on this server", http.StatusServiceUnavailable)
		return
	}

	baseURL := strings.TrimSpace(req.BaseURL)
	if manifest.SupportsCustomBaseURL && baseURL != "" {
		allowLocal := execMode == "browser_local" || allowLocalAIEndpoints()
		validated, err := ai.ValidateEndpointURL(baseURL, allowLocal)
		if err != nil {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
		baseURL = validated
	} else {
		baseURL = ""
	}

	model := strings.TrimSpace(req.DefaultModel)
	if model == "" {
		model = manifest.DefaultModel
	}
	label := strings.TrimSpace(req.Label)
	if label == "" {
		label = manifest.Name
	}
	if len([]rune(label)) > 80 {
		label = string([]rune(label)[:80])
	}
	connType := strings.TrimSpace(req.ConnectionType)
	if connType == "" {
		connType = manifest.DefaultConnectionType
	}
	region := strings.TrimSpace(req.Region)
	if region == "" && len(manifest.Regions) > 0 {
		region = manifest.Regions[0].ID
	}
	apiFormat := strings.TrimSpace(req.APIFormat)
	if apiFormat == "" {
		apiFormat = manifest.WireFormat
	}
	if req.SpendingLimitUSD < 0 {
		req.SpendingLimitUSD = 0
	}

	connID := newAIConnectionID()
	keyHint := "no key"
	if apiKey != "" {
		keyHint = maskBYOKKey(apiKey)
		if err := s.credVault.Put(r.Context(), credentials.Binding{
			StudentID:         studentID,
			Provider:          aiVaultProviderPrefix + manifest.ID,
			ExternalAccountID: connID,
		}, credentials.Tokens{
			AccessToken:  apiKey,
			RefreshToken: model,
		}, []string{"hint:" + keyHint, "model:" + model}, time.Time{}); err != nil {
			log.Printf("ai connections: vault put %s: %v", manifest.ID, err)
			writeError(w, "could not store encrypted API key", http.StatusInternalServerError)
			return
		}
	}

	rec, err := ecoStore.UpsertAIConnection(storage.AIConnectionRecord{
		ID:               connID,
		StudentID:        studentID,
		ProviderID:       manifest.ID,
		Label:            label,
		ConnectionType:   connType,
		Region:           region,
		BaseURL:          baseURL,
		APIFormat:        apiFormat,
		ExecutionMode:    execMode,
		DefaultModel:     model,
		KeyHint:          keyHint,
		SpendingLimitUSD: req.SpendingLimitUSD,
	})
	if err != nil {
		writeError(w, "could not save AI connection", http.StatusInternalServerError)
		return
	}

	// Set as default if requested OR if the learner had no default connection yet.
	existingPrefs, _ := ecoStore.GetAIRoutingPrefs(studentID)
	if req.SetAsDefault || existingPrefs == nil || existingPrefs.DefaultConnectionID == "" {
		prefs := storage.AIRoutingPrefsRecord{
			StudentID:           studentID,
			DefaultConnectionID: rec.ID,
			DefaultModel:        rec.DefaultModel,
		}
		if existingPrefs != nil {
			prefs = *existingPrefs
			prefs.DefaultConnectionID = rec.ID
			prefs.DefaultModel = rec.DefaultModel
		}
		prefs.UpdatedAt = time.Now().UTC()
		_, _ = ecoStore.UpsertAIRoutingPrefs(prefs)
	}

	s.recordBYOKAudit(r, studentID, "ai.connection.create", manifest.ID, "ok")
	writeJSON(w, toAIConnectionView(rec))
}

func (s *Server) updateAIConnection(w http.ResponseWriter, r *http.Request, studentID, connID string, ecoStore storage.AIEcosystemStore) {
	existing, err := ecoStore.GetAIConnection(studentID, connID)
	if err != nil {
		writeError(w, "could not load connection", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		writeError(w, "connection not found", http.StatusNotFound)
		return
	}
	manifest, ok := ecosystem.Lookup(existing.ProviderID)
	if !ok {
		writeError(w, "unknown provider", http.StatusBadRequest)
		return
	}

	var req struct {
		Label            *string  `json:"label"`
		Region           *string  `json:"region"`
		BaseURL          *string  `json:"base_url"`
		ExecutionMode    *string  `json:"execution_mode"`
		DefaultModel     *string  `json:"default_model"`
		APIKey           *string  `json:"api_key"`
		SpendingLimitUSD *float64 `json:"spending_limit_usd"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAIConnBodyBytes)).Decode(&req); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Label != nil && strings.TrimSpace(*req.Label) != "" {
		existing.Label = strings.TrimSpace(*req.Label)
	}
	if req.Region != nil && strings.TrimSpace(*req.Region) != "" {
		existing.Region = strings.TrimSpace(*req.Region)
	}
	if req.ExecutionMode != nil {
		mode := strings.TrimSpace(*req.ExecutionMode)
		if mode == "browser_local" && manifest.SupportsBrowserLocal {
			existing.ExecutionMode = "browser_local"
		} else {
			existing.ExecutionMode = "server"
		}
	}
	if req.BaseURL != nil && manifest.SupportsCustomBaseURL {
		rawURL := strings.TrimSpace(*req.BaseURL)
		if rawURL == "" {
			existing.BaseURL = ""
		} else {
			allowLocal := existing.ExecutionMode == "browser_local" || allowLocalAIEndpoints()
			validated, err := ai.ValidateEndpointURL(rawURL, allowLocal)
			if err != nil {
				writeError(w, err.Error(), http.StatusBadRequest)
				return
			}
			existing.BaseURL = validated
		}
	}
	if req.DefaultModel != nil {
		existing.DefaultModel = strings.TrimSpace(*req.DefaultModel)
	}
	if req.SpendingLimitUSD != nil && *req.SpendingLimitUSD >= 0 {
		existing.SpendingLimitUSD = *req.SpendingLimitUSD
	}
	if req.APIKey != nil && strings.TrimSpace(*req.APIKey) != "" {
		key := strings.TrimSpace(*req.APIKey)
		if !validBYOKKey(key) {
			writeError(w, "enter a valid API key with no spaces or line breaks", http.StatusBadRequest)
			return
		}
		if s.credVault == nil {
			writeError(w, "encrypted key storage is not enabled", http.StatusServiceUnavailable)
			return
		}
		existing.KeyHint = maskBYOKKey(key)
		if err := s.credVault.Put(r.Context(), credentials.Binding{
			StudentID:         studentID,
			Provider:          aiVaultProviderPrefix + manifest.ID,
			ExternalAccountID: existing.ID,
		}, credentials.Tokens{
			AccessToken:  key,
			RefreshToken: existing.DefaultModel,
		}, []string{"hint:" + existing.KeyHint, "model:" + existing.DefaultModel}, time.Time{}); err != nil {
			writeError(w, "could not update API key", http.StatusInternalServerError)
			return
		}
	}
	existing.UpdatedAt = time.Now().UTC()
	saved, err := ecoStore.UpsertAIConnection(*existing)
	if err != nil {
		writeError(w, "could not update connection", http.StatusInternalServerError)
		return
	}
	writeJSON(w, toAIConnectionView(saved))
}

func (s *Server) deleteAIConnection(w http.ResponseWriter, r *http.Request, studentID, connID string, ecoStore storage.AIEcosystemStore) {
	existing, err := ecoStore.GetAIConnection(studentID, connID)
	if err != nil {
		writeError(w, "could not load connection", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		writeError(w, "connection not found", http.StatusNotFound)
		return
	}
	if s.credVault != nil {
		_ = s.credVault.Delete(r.Context(), credentials.Binding{
			StudentID:         studentID,
			Provider:          aiVaultProviderPrefix + existing.ProviderID,
			ExternalAccountID: existing.ID,
		})
		// Also clean legacy vault binding if this connection was projected from byok:*.
		if strings.HasPrefix(existing.ID, "legacy_") {
			_ = s.credVault.Delete(r.Context(), credentials.Binding{
				StudentID:         studentID,
				Provider:          byokProviderPrefix + existing.ProviderID,
				ExternalAccountID: byokDefaultAccount,
			})
		}
	}
	_, _ = ecoStore.DeleteAIConnection(studentID, connID)

	// Clean any routing references pointing to the deleted connection.
	if prefs, _ := ecoStore.GetAIRoutingPrefs(studentID); prefs != nil {
		changed := false
		if prefs.DefaultConnectionID == connID {
			prefs.DefaultConnectionID = ""
			prefs.DefaultModel = ""
			changed = true
		}
		var tasks map[string]TaskRouteOverride
		if json.Unmarshal([]byte(prefs.TaskRoutesJSON), &tasks) == nil {
			for k, v := range tasks {
				if v.ConnectionID == connID {
					delete(tasks, k)
					changed = true
				}
			}
			if changed {
				b, _ := json.Marshal(tasks)
				prefs.TaskRoutesJSON = string(b)
			}
		}
		var fbs []string
		if json.Unmarshal([]byte(prefs.FallbackConnectionIDsJSON), &fbs) == nil {
			next := make([]string, 0, len(fbs))
			for _, id := range fbs {
				if id != connID {
					next = append(next, id)
				} else {
					changed = true
				}
			}
			if changed {
				b, _ := json.Marshal(next)
				prefs.FallbackConnectionIDsJSON = string(b)
			}
		}
		if changed {
			prefs.UpdatedAt = time.Now().UTC()
			_, _ = ecoStore.UpsertAIRoutingPrefs(*prefs)
		}
	}

	s.recordBYOKAudit(r, studentID, "ai.connection.delete", existing.ProviderID, "ok")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) testAIConnection(w http.ResponseWriter, r *http.Request, studentID, connID string, ecoStore storage.AIEcosystemStore) {
	conn, err := ecoStore.GetAIConnection(studentID, connID)
	if err != nil || conn == nil {
		writeError(w, "connection not found", http.StatusNotFound)
		return
	}
	manifest, ok := ecosystem.Lookup(conn.ProviderID)
	if !ok {
		writeError(w, "unknown provider", http.StatusBadRequest)
		return
	}
	if conn.ExecutionMode == "browser_local" {
		writeJSON(w, ecosystem.TestResult{
			OK:      true,
			Message: "Browser-local endpoint: test runs directly from your browser to " + ecosystem.ResolveBaseURL(manifest, conn.Region, conn.BaseURL),
		})
		return
	}
	baseURL := s.resolveAIConnectionBaseURL(manifest, *conn)
	if manifest.SupportsCustomBaseURL {
		if _, err := ai.ValidateEndpointURL(baseURL, allowLocalAIEndpoints()); err != nil {
			_ = ecoStore.UpdateAIConnectionTest(studentID, connID, "error", err.Error(), time.Now().UTC())
			writeJSON(w, ecosystem.TestResult{OK: false, Error: err.Error()})
			return
		}
	}
	apiKey := s.decryptAIConnectionKey(r.Context(), studentID, *conn)
	client := s.httpClientForConnection(manifest)
	res := ecosystem.TestConnection(r.Context(), manifest, baseURL, apiKey, conn.DefaultModel, client)
	status := "ok"
	if !res.OK {
		status = "error"
	}
	_ = ecoStore.UpdateAIConnectionTest(studentID, connID, status, res.Error, time.Now().UTC())
	s.recordBYOKAudit(r, studentID, "ai.connection.test", manifest.ID, status)
	writeJSON(w, res)
}

func (s *Server) discoverAIConnectionModels(w http.ResponseWriter, r *http.Request, studentID, connID string, ecoStore storage.AIEcosystemStore) {
	conn, err := ecoStore.GetAIConnection(studentID, connID)
	if err != nil || conn == nil {
		writeError(w, "connection not found", http.StatusNotFound)
		return
	}
	manifest, ok := ecosystem.Lookup(conn.ProviderID)
	if !ok {
		writeError(w, "unknown provider", http.StatusBadRequest)
		return
	}
	if conn.ExecutionMode == "browser_local" {
		writeJSON(w, ecosystem.DiscoveryResult{
			ProviderID: manifest.ID,
			Source:     "curated_fallback",
			VerifiedAt: ecosystem.CatalogueVerifiedDate,
			Models:     manifest.CuratedModels,
		})
		return
	}
	baseURL := s.resolveAIConnectionBaseURL(manifest, *conn)
	if manifest.SupportsCustomBaseURL {
		if _, err := ai.ValidateEndpointURL(baseURL, allowLocalAIEndpoints()); err != nil {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	apiKey := s.decryptAIConnectionKey(r.Context(), studentID, *conn)
	res := ecosystem.DiscoverModels(r.Context(), manifest, baseURL, apiKey, s.httpClientForConnection(manifest))
	writeJSON(w, res)
}

// routedAIResult carries the model completion plus full provider/billing
// attribution so UIs can show the exact provider and underlying model used.
type routedAIResult struct {
	Response           ai.Response
	ConnectionID       string
	ProviderID         string
	ProviderName       string
	ConnectionType     string
	UnderlyingProvider string
	ModelID            string
	UsingUserModel     bool
	FallbackUsed       bool
	Attempted          bool
	Err                error
}

// routeAIForStudent executes a semantic task using the student's explicitly
// configured connection and model. It NEVER silently substitutes another
// provider unless explicit_fallback_enabled is true and consented.
func (s *Server) routeAIForStudent(ctx context.Context, studentID, taskKey string, req ai.Request) routedAIResult {
	ecoStore := s.aiEcosystemStore()
	if ecoStore == nil || studentID == "" {
		return routedAIResult{}
	}
	s.syncLegacyBYOKToConnections(ctx, studentID, ecoStore)
	conns, err := ecoStore.ListAIConnections(studentID)
	if err != nil || len(conns) == 0 {
		return routedAIResult{}
	}

	byID := make(map[string]storage.AIConnectionRecord, len(conns))
	for _, c := range conns {
		byID[c.ID] = c
	}
	prefs := s.loadRoutingView(studentID, ecoStore, conns)

	type candidate struct {
		conn  storage.AIConnectionRecord
		model string
	}
	queue := make([]candidate, 0, 1+len(prefs.FallbackConnectionIDs))
	if ov, ok := prefs.TaskRoutes[taskKey]; ok {
		if c, exists := byID[ov.ConnectionID]; exists {
			m := ov.Model
			if m == "" {
				m = c.DefaultModel
			}
			queue = append(queue, candidate{conn: c, model: m})
		}
	}
	if len(queue) == 0 {
		if c, exists := byID[prefs.DefaultConnectionID]; exists {
			m := prefs.DefaultModel
			if m == "" {
				m = c.DefaultModel
			}
			queue = append(queue, candidate{conn: c, model: m})
		} else {
			queue = append(queue, candidate{conn: conns[0], model: conns[0].DefaultModel})
		}
	}

	// Only append fallback connections if the student EXPLICITLY opted in.
	if prefs.ExplicitFallbackEnabled && prefs.FallbackConsentAt != "" {
		primaryID := queue[0].conn.ID
		for _, fid := range prefs.FallbackConnectionIDs {
			if fid == primaryID {
				continue
			}
			if c, exists := byID[fid]; exists {
				queue = append(queue, candidate{conn: c, model: c.DefaultModel})
			}
		}
	}

	var lastErr error
	since := monthStartUTC(time.Now().UTC())
	for idx, cand := range queue {
		if cand.conn.ExecutionMode == "browser_local" {
			lastErr = fmt.Errorf("connection %q uses browser-local execution", cand.conn.Label)
			continue
		}
		manifest, ok := ecosystem.Lookup(cand.conn.ProviderID)
		if !ok {
			lastErr = fmt.Errorf("unknown provider %q", cand.conn.ProviderID)
			continue
		}
		if cand.conn.SpendingLimitUSD > 0 {
			spent, _ := ecoStore.MonthlySpendForConnection(studentID, cand.conn.ID, since)
			if spent >= cand.conn.SpendingLimitUSD {
				lastErr = fmt.Errorf("monthly spending cap ($%.2f) reached for %s", cand.conn.SpendingLimitUSD, cand.conn.Label)
				if !prefs.ExplicitFallbackEnabled {
					break
				}
				continue
			}
		}
		baseURL := s.resolveAIConnectionBaseURL(manifest, cand.conn)
		if manifest.SupportsCustomBaseURL {
			if _, err := ai.ValidateEndpointURL(baseURL, allowLocalAIEndpoints()); err != nil {
				lastErr = err
				if !prefs.ExplicitFallbackEnabled {
					break
				}
				continue
			}
		}
		apiKey := s.decryptAIConnectionKey(ctx, studentID, cand.conn)
		prov, err := ecosystem.BuildProvider(manifest, baseURL, apiKey, cand.model, s.httpClientForConnection(manifest))
		if err != nil {
			lastErr = err
			if !prefs.ExplicitFallbackEnabled {
				break
			}
			continue
		}

		callReq := req
		callReq.Model = cand.model
		start := time.Now()
		resp, err := prov.Chat(ctx, callReq)
		latency := int(time.Since(start).Milliseconds())
		if err != nil {
			lastErr = err
			_ = ecoStore.RecordAIUsageEvent(storage.AIUsageEventRecord{
				StudentID:    studentID,
				ConnectionID: cand.conn.ID,
				ProviderID:   manifest.ID,
				ModelID:      cand.model,
				TaskKey:      taskKey,
				Status:       "error",
				LatencyMS:    latency,
			})
			if !prefs.ExplicitFallbackEnabled {
				break
			}
			continue
		}

		modelUsed := resp.Model
		if modelUsed == "" {
			modelUsed = cand.model
		}
		underlying := resp.UnderlyingProvider
		if underlying == "" && manifest.ID == "openrouter" && strings.Contains(modelUsed, "/") {
			underlying = strings.SplitN(modelUsed, "/", 2)[0]
		}
		estCost := estimateModelCostUSD(manifest, modelUsed, resp.PromptTokens, resp.OutputTokens)
		_ = ecoStore.RecordAIUsageEvent(storage.AIUsageEventRecord{
			StudentID:          studentID,
			ConnectionID:       cand.conn.ID,
			ProviderID:         manifest.ID,
			UnderlyingProvider: underlying,
			ModelID:            modelUsed,
			TaskKey:            taskKey,
			PromptTokens:       resp.PromptTokens,
			OutputTokens:       resp.OutputTokens,
			EstimatedCostUSD:   estCost,
			Currency:           "USD",
			Status:             "ok",
			LatencyMS:          latency,
		})
		return routedAIResult{
			Response:           resp,
			ConnectionID:       cand.conn.ID,
			ProviderID:         manifest.ID,
			ProviderName:       manifest.Name,
			ConnectionType:     cand.conn.ConnectionType,
			UnderlyingProvider: underlying,
			ModelID:            modelUsed,
			UsingUserModel:     true,
			FallbackUsed:       idx > 0,
			Attempted:          true,
		}
	}

	return routedAIResult{
		UsingUserModel: true,
		Attempted:      true,
		Err:            lastErr,
	}
}

// aiChainForStudentTask returns an ai.Chain scoped strictly to the learner's
// selected connection (plus explicitly consented fallbacks) for a given task.
// When the learner has connected at least one provider, it NEVER silently falls
// back to the server's shared AI chain.
func (s *Server) aiChainForStudentTask(ctx context.Context, studentID, taskKey string) (*ai.Chain, bool) {
	if ecoStore := s.aiEcosystemStore(); ecoStore != nil && studentID != "" {
		s.syncLegacyBYOKToConnections(ctx, studentID, ecoStore)
		conns, err := ecoStore.ListAIConnections(studentID)
		if err == nil && len(conns) > 0 {
			byID := make(map[string]storage.AIConnectionRecord, len(conns))
			for _, c := range conns {
				byID[c.ID] = c
			}
			prefs := s.loadRoutingView(studentID, ecoStore, conns)
			type candidate struct {
				conn  storage.AIConnectionRecord
				model string
			}
			queue := make([]candidate, 0, 1+len(prefs.FallbackConnectionIDs))
			if ov, ok := prefs.TaskRoutes[taskKey]; ok {
				if c, exists := byID[ov.ConnectionID]; exists {
					m := ov.Model
					if m == "" {
						m = c.DefaultModel
					}
					queue = append(queue, candidate{conn: c, model: m})
				}
			}
			if len(queue) == 0 {
				if c, exists := byID[prefs.DefaultConnectionID]; exists {
					m := prefs.DefaultModel
					if m == "" {
						m = c.DefaultModel
					}
					queue = append(queue, candidate{conn: c, model: m})
				} else {
					queue = append(queue, candidate{conn: conns[0], model: conns[0].DefaultModel})
				}
			}
			if prefs.ExplicitFallbackEnabled && prefs.FallbackConsentAt != "" {
				primaryID := queue[0].conn.ID
				for _, fid := range prefs.FallbackConnectionIDs {
					if fid == primaryID {
						continue
					}
					if c, exists := byID[fid]; exists {
						queue = append(queue, candidate{conn: c, model: c.DefaultModel})
					}
				}
			}

			since := monthStartUTC(time.Now().UTC())
			providers := make([]ai.Provider, 0, len(queue))
			for _, cand := range queue {
				if cand.conn.ExecutionMode == "browser_local" {
					continue
				}
				manifest, ok := ecosystem.Lookup(cand.conn.ProviderID)
				if !ok {
					continue
				}
				if cand.conn.SpendingLimitUSD > 0 {
					spent, _ := ecoStore.MonthlySpendForConnection(studentID, cand.conn.ID, since)
					if spent >= cand.conn.SpendingLimitUSD {
						continue
					}
				}
				baseURL := s.resolveAIConnectionBaseURL(manifest, cand.conn)
				if manifest.SupportsCustomBaseURL {
					if _, err := ai.ValidateEndpointURL(baseURL, allowLocalAIEndpoints()); err != nil {
						continue
					}
				}
				apiKey := s.decryptAIConnectionKey(ctx, studentID, cand.conn)
				prov, err := ecosystem.BuildProvider(manifest, baseURL, apiKey, cand.model, s.httpClientForConnection(manifest))
				if err != nil {
					continue
				}
				providers = append(providers, prov)
			}
			if len(providers) == 0 {
				return nil, true
			}
			reg, err := ai.NewRegistry(providers, ai.Options{Production: true})
			if err != nil {
				return nil, true
			}
			return ai.NewChain(reg), true
		}
	}
	if s.credVault != nil && studentID != "" {
		if chain := s.buildBYOKChain(ctx, studentID); chain != nil && chain.Enabled() {
			return chain, true
		}
	}
	return s.aiChain, false
}

// routedStudentCompleter adapts completeStudentAI to coursemapper.AICompleter
// so BYOK Course Mapper calls enforce strict routing, spending caps and usage
// logging automatically while falling back to the server chain only when the
// learner has no connected AI provider.
type routedStudentCompleter struct {
	s              *Server
	studentID      string
	taskKey        string
	isBYOK         bool
	sharedFallback bool
	fallback       *ai.Chain
}

func (c *routedStudentCompleter) Enabled() bool {
	if c == nil {
		return false
	}
	if c.isBYOK {
		return true
	}
	return c.fallback != nil && c.fallback.Enabled()
}

func (c *routedStudentCompleter) Complete(ctx context.Context, class ai.DataClass, req ai.Request) (ai.Result, error) {
	if c == nil {
		return ai.Result{}, errors.New("ai: disabled")
	}
	if c.isBYOK {
		res := c.s.routeAIForStudent(ctx, c.studentID, c.taskKey, req)
		if res.UsingUserModel {
			if res.Err != nil {
				return ai.Result{}, res.Err
			}
			resp := res.Response
			if resp.Model == "" {
				resp.Model = res.ModelID
			}
			return ai.Result{
				Provider: res.ProviderID,
				Response: resp,
			}, nil
		}
		if c.fallback != nil && c.fallback.Enabled() {
			if c.sharedFallback {
				return c.s.callSharedAIForStudent(ctx, c.studentID, c.fallback, req)
			}
			return c.fallback.Complete(ctx, class, req)
		}
		return ai.Result{}, errors.New("ai: no connected provider available")
	}
	if c.fallback == nil || !c.fallback.Enabled() {
		return ai.Result{}, errors.New("ai: disabled")
	}
	if c.sharedFallback {
		return c.s.callSharedAIForStudent(ctx, c.studentID, c.fallback, req)
	}
	return c.fallback.Complete(ctx, class, req)
}

// studentTaskCompleter returns an AICompleter scoped to a semantic task key
// (such as "course_map_extract" or "course_map_structure") along with whether
// the learner's own BYOK connection is active.
func (s *Server) studentTaskCompleter(ctx context.Context, studentID, taskKey string) (*routedStudentCompleter, bool) {
	if ecoStore := s.aiEcosystemStore(); ecoStore != nil && studentID != "" {
		s.syncLegacyBYOKToConnections(ctx, studentID, ecoStore)
		if conns, err := ecoStore.ListAIConnections(studentID); err == nil && len(conns) > 0 {
			hasServerConn := false
			for _, conn := range conns {
				if conn.ExecutionMode != "browser_local" {
					hasServerConn = true
					break
				}
			}
			if !hasServerConn {
				return nil, true
			}
			return &routedStudentCompleter{
				s:         s,
				studentID: studentID,
				taskKey:   taskKey,
				isBYOK:    true,
			}, true
		}
	}
	if s.credVault != nil && studentID != "" {
		if chain := s.buildBYOKChain(ctx, studentID); chain != nil && chain.Enabled() {
			return &routedStudentCompleter{
				s:         s,
				studentID: studentID,
				taskKey:   taskKey,
				isBYOK:    false,
				fallback:  chain,
			}, true
		}
	}
	if s.aiChain == nil || !s.aiChain.Enabled() {
		return nil, false
	}
	return &routedStudentCompleter{
		s:              s,
		studentID:      studentID,
		taskKey:        taskKey,
		isBYOK:         false,
		fallback:       s.aiChain,
		sharedFallback: true,
	}, false
}

func (s *Server) syncLegacyBYOKToConnections(ctx context.Context, studentID string, ecoStore storage.AIEcosystemStore) {
	if s.credVault == nil || ecoStore == nil || studentID == "" {
		return
	}
	existing, err := ecoStore.ListAIConnections(studentID)
	if err != nil {
		return
	}
	hasID := make(map[string]bool, len(existing))
	for _, c := range existing {
		hasID[c.ID] = true
	}
	conns, err := s.credVault.List(ctx, studentID)
	if err != nil {
		return
	}
	for _, vc := range conns {
		if !strings.HasPrefix(vc.Provider, byokProviderPrefix) {
			continue
		}
		pid := strings.TrimPrefix(vc.Provider, byokProviderPrefix)
		manifest, ok := ecosystem.Lookup(pid)
		if !ok {
			continue
		}
		legacyID := "legacy_" + pid
		if hasID[legacyID] {
			continue
		}
		hint := "saved"
		model := manifest.DefaultModel
		for _, sc := range vc.Scopes {
			if strings.HasPrefix(sc, "hint:") {
				hint = strings.TrimPrefix(sc, "hint:")
			} else if strings.HasPrefix(sc, "model:") {
				if m := strings.TrimSpace(strings.TrimPrefix(sc, "model:")); m != "" {
					model = m
				}
			}
		}
		region := "global"
		if len(manifest.Regions) > 0 {
			region = manifest.Regions[0].ID
		}
		_, _ = ecoStore.UpsertAIConnection(storage.AIConnectionRecord{
			ID:             legacyID,
			StudentID:      studentID,
			ProviderID:     manifest.ID,
			Label:          manifest.Name,
			ConnectionType: manifest.DefaultConnectionType,
			Region:         region,
			APIFormat:      manifest.WireFormat,
			ExecutionMode:  "server",
			DefaultModel:   model,
			KeyHint:        hint,
			CreatedAt:      vc.UpdatedAt,
			UpdatedAt:      vc.UpdatedAt,
		})
	}
}

func (s *Server) decryptAIConnectionKey(ctx context.Context, studentID string, conn storage.AIConnectionRecord) string {
	if s.credVault == nil {
		return ""
	}
	binding := credentials.Binding{
		StudentID:         studentID,
		Provider:          aiVaultProviderPrefix + conn.ProviderID,
		ExternalAccountID: conn.ID,
	}
	if strings.HasPrefix(conn.ID, "legacy_") {
		binding = credentials.Binding{
			StudentID:         studentID,
			Provider:          byokProviderPrefix + conn.ProviderID,
			ExternalAccountID: byokDefaultAccount,
		}
	}
	toks, _, err := s.credVault.Get(ctx, binding)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(toks.AccessToken)
}

func (s *Server) resolveAIConnectionBaseURL(m ecosystem.ProviderManifest, conn storage.AIConnectionRecord) string {
	if override, ok := s.byokBaseURLs[m.ID]; ok && override != "" {
		return strings.TrimRight(override, "/")
	}
	return ecosystem.ResolveBaseURL(m, conn.Region, conn.BaseURL)
}

func (s *Server) httpClientForConnection(m ecosystem.ProviderManifest) *http.Client {
	if m.SupportsCustomBaseURL {
		return ai.NewSSRFProtectedClient(45*time.Second, allowLocalAIEndpoints())
	}
	return &http.Client{Timeout: 45 * time.Second}
}

func (s *Server) loadRoutingView(studentID string, ecoStore storage.AIEcosystemStore, conns []storage.AIConnectionRecord) aiRoutingView {
	out := aiRoutingView{
		TaskRoutes:            map[string]TaskRouteOverride{},
		FallbackConnectionIDs: []string{},
	}
	prefs, _ := ecoStore.GetAIRoutingPrefs(studentID)
	if prefs != nil {
		out.DefaultConnectionID = prefs.DefaultConnectionID
		out.DefaultModel = prefs.DefaultModel
		out.ExplicitFallbackEnabled = prefs.ExplicitFallbackEnabled
		_ = json.Unmarshal([]byte(prefs.TaskRoutesJSON), &out.TaskRoutes)
		_ = json.Unmarshal([]byte(prefs.FallbackConnectionIDsJSON), &out.FallbackConnectionIDs)
		if !prefs.FallbackConsentAt.IsZero() {
			out.FallbackConsentAt = prefs.FallbackConsentAt.UTC().Format(time.RFC3339)
		}
		if !prefs.DataDisclosureAckAt.IsZero() {
			out.DataDisclosureAckAt = prefs.DataDisclosureAckAt.UTC().Format(time.RFC3339)
		}
	}
	if out.DefaultConnectionID == "" && len(conns) > 0 {
		out.DefaultConnectionID = conns[0].ID
		out.DefaultModel = conns[0].DefaultModel
	}
	if out.TaskRoutes == nil {
		out.TaskRoutes = map[string]TaskRouteOverride{}
	}
	if out.FallbackConnectionIDs == nil {
		out.FallbackConnectionIDs = []string{}
	}
	return out
}

func (s *Server) requireRegisteredStudent(w http.ResponseWriter, r *http.Request) (string, bool) {
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return "", false
	}
	if !s.registeredAccount(studentID) {
		writeError(w, "create an account to connect AI providers", http.StatusForbidden)
		return "", false
	}
	return studentID, true
}

func toAIConnectionView(rec storage.AIConnectionRecord) aiConnectionView {
	view := aiConnectionView{
		ID:               rec.ID,
		ProviderID:       rec.ProviderID,
		ProviderName:     rec.ProviderID,
		Category:         "direct",
		Label:            rec.Label,
		ConnectionType:   rec.ConnectionType,
		Region:           rec.Region,
		BaseURL:          rec.BaseURL,
		APIFormat:        rec.APIFormat,
		ExecutionMode:    rec.ExecutionMode,
		DefaultModel:     rec.DefaultModel,
		KeyHint:          rec.KeyHint,
		SpendingLimitUSD: rec.SpendingLimitUSD,
		LastTestStatus:   rec.LastTestStatus,
		LastTestError:    rec.LastTestError,
		UpdatedAt:        rec.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if !rec.LastTestedAt.IsZero() {
		view.LastTestedAt = rec.LastTestedAt.UTC().Format(time.RFC3339)
	}
	if m, ok := ecosystem.Lookup(rec.ProviderID); ok {
		view.ProviderName = m.Name
		view.Category = m.Category
		view.BillingNote = m.BillingNote
		view.PrivacyNote = m.PrivacyNote
	}
	return view
}

func estimateModelCostUSD(m ecosystem.ProviderManifest, modelID string, promptTokens, outputTokens int) float64 {
	for _, cm := range m.CuratedModels {
		if cm.ModelID == modelID && cm.PricingInputPer1M != nil && cm.PricingOutputPer1M != nil {
			return (float64(promptTokens)/1_000_000.0)*(*cm.PricingInputPer1M) +
				(float64(outputTokens)/1_000_000.0)*(*cm.PricingOutputPer1M)
		}
	}
	return 0
}

func monthStartUTC(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}
