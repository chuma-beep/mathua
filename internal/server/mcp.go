package server

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
	"github.com/chuma-beep/mathua/internal/xp"
)

const (
	personalTokenPrefix       = "mth_pat_"
	personalTokenMaxActive    = 10
	personalTokenDefaultDays  = 90
	personalTokenMaxDays      = 365
	maxPersonalTokenBodyBytes = 4 << 10
	maxMCPRequestBodyBytes    = 64 << 10
	mcpProtocolVersion        = "2025-06-18"
)

var mcpSupportedProtocolVersions = []string{
	"2025-11-25",
	"2025-06-18",
	"2025-03-26",
	"2024-11-05",
}

func (s *Server) personalTokenStore() storage.PersonalTokenStore {
	if provider, ok := s.repo.(interface {
		PersonalTokens() storage.PersonalTokenStore
	}); ok {
		return provider.PersonalTokens()
	}
	return nil
}

func generatePersonalToken() (raw string, prefix string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", "", err
	}
	raw = personalTokenPrefix + base64.RawURLEncoding.EncodeToString(buf)
	prefix = raw
	if len(prefix) > 16 {
		prefix = raw[:16]
	}
	sum := sha256.Sum256([]byte(raw))
	return raw, prefix, hex.EncodeToString(sum[:]), nil
}

func hashPersonalToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// handlePersonalTokens serves GET /api/tokens and POST /api/tokens behind
// normal learner JWT auth. Raw tokens are returned once on creation and never
// stored in plaintext.
func (s *Server) handlePersonalTokens(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.personalTokenStore()
	if store == nil {
		writeError(w, "personal access tokens are unavailable", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		tokens, err := store.ListPersonalTokens(studentID)
		if err != nil {
			writeError(w, "could not list access tokens", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"tokens": tokens})
	case http.MethodPost:
		if strings.HasPrefix(studentID, "guest_") {
			writeError(w, "sign in to a Mathua account to create personal access tokens", http.StatusForbidden)
			return
		}
		var req struct {
			Name          string `json:"name"`
			ExpiresInDays int    `json:"expires_in_days"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPersonalTokenBodyBytes))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" || len(name) > 80 {
			writeError(w, "enter a token name between 1 and 80 characters", http.StatusBadRequest)
			return
		}
		days := req.ExpiresInDays
		if days == 0 {
			days = personalTokenDefaultDays
		}
		if days < 1 || days > personalTokenMaxDays {
			writeError(w, fmt.Sprintf("expires_in_days must be between 1 and %d", personalTokenMaxDays), http.StatusBadRequest)
			return
		}
		now := time.Now().UTC()
		activeCount, err := store.CountActivePersonalTokens(studentID, now)
		if err != nil {
			writeError(w, "could not check token limit", http.StatusInternalServerError)
			return
		}
		if activeCount >= personalTokenMaxActive {
			writeError(w, fmt.Sprintf("you can have at most %d active access tokens; revoke one first", personalTokenMaxActive), http.StatusConflict)
			return
		}
		raw, prefix, hash, err := generatePersonalToken()
		if err != nil {
			writeError(w, "could not generate token", http.StatusInternalServerError)
			return
		}
		expiresAt := now.Add(time.Duration(days) * 24 * time.Hour)
		rec := storage.PersonalAccessToken{
			ID:          newUUID(),
			StudentID:   studentID,
			Name:        name,
			TokenPrefix: prefix,
			TokenHash:   hash,
			Scopes:      "read:study",
			CreatedAt:   now,
			ExpiresAt:   &expiresAt,
		}
		if err := store.CreatePersonalToken(rec); err != nil {
			writeError(w, "could not store access token", http.StatusInternalServerError)
			return
		}
		writeJSONWithStatus(w, map[string]any{
			"token":  raw,
			"record": rec,
		}, http.StatusCreated)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handlePersonalTokenByID serves DELETE /api/tokens/{id} behind learner JWT auth.
func (s *Server) handlePersonalTokenByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	store := s.personalTokenStore()
	if store == nil {
		writeError(w, "personal access tokens are unavailable", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/tokens/"), "/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, "token id is required", http.StatusBadRequest)
		return
	}
	ok, err := store.RevokePersonalToken(studentID, id, time.Now().UTC())
	if err != nil {
		writeError(w, "could not revoke token", http.StatusInternalServerError)
		return
	}
	if !ok {
		writeError(w, "access token not found", http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]any{"revoked": true})
}

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

// handleMCP exposes a stateless, read-only Streamable HTTP Model Context
// Protocol (MCP) JSON-RPC 2.0 endpoint authenticated via scoped Personal Access
// Tokens (Authorization: Bearer mth_pat_...).
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		w.Header().Set("Allow", "POST, DELETE")
		if r.Method == http.MethodGet && extractBearerToken(r.Header.Get("Authorization")) == "" {
			w.Header().Set("WWW-Authenticate", mcpWWWAuthenticateHeader(r, ""))
		}
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.personalTokenStore()
	if store == nil {
		writeError(w, "mcp is unavailable", http.StatusServiceUnavailable)
		return
	}

	rawToken := extractBearerToken(r.Header.Get("Authorization"))
	if !strings.HasPrefix(rawToken, personalTokenPrefix) {
		if s.mcpLimiter != nil && !s.mcpLimiter.allow("mcp-unauth:"+clientIP(r, s.ipHeader)) {
			w.Header().Set("Retry-After", "2")
			writeError(w, "rate limit exceeded, retry shortly", http.StatusTooManyRequests)
			return
		}
		errCode := ""
		if rawToken != "" {
			errCode = "invalid_token"
		}
		w.Header().Set("WWW-Authenticate", mcpWWWAuthenticateHeader(r, errCode))
		writeError(w, "valid personal access token required", http.StatusUnauthorized)
		return
	}
	now := time.Now().UTC()
	tok, err := store.LookupPersonalTokenByHash(hashPersonalToken(rawToken), now)
	if err != nil || tok == nil {
		if s.mcpLimiter != nil && !s.mcpLimiter.allow("mcp-unauth:"+clientIP(r, s.ipHeader)) {
			w.Header().Set("Retry-After", "2")
			writeError(w, "rate limit exceeded, retry shortly", http.StatusTooManyRequests)
			return
		}
		w.Header().Set("WWW-Authenticate", mcpWWWAuthenticateHeader(r, "invalid_token"))
		writeError(w, "invalid, expired or revoked access token", http.StatusUnauthorized)
		return
	}
	if !hasMCPScope(tok.Scopes, mcpOAuthScopeReadStudy) {
		w.Header().Set("WWW-Authenticate", mcpWWWAuthenticateHeader(r, "insufficient_scope"))
		writeError(w, "token lacks required read:study scope", http.StatusForbidden)
		return
	}
	if s.mcpLimiter != nil && !s.mcpLimiter.allow("mcp-student:"+tok.StudentID) {
		w.Header().Set("Retry-After", "2")
		writeError(w, "rate limit exceeded, retry shortly", http.StatusTooManyRequests)
		return
	}
	_ = store.TouchPersonalToken(tok.ID, now)

	headerVer := negotiateMCPProtocolVersion(r.Header.Get("MCP-Protocol-Version"))
	w.Header().Set("MCP-Protocol-Version", headerVer)

	if r.Method == http.MethodDelete {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var req mcpRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMCPRequestBodyBytes))
	if err := dec.Decode(&req); err != nil {
		writeMCPJSONWithStatus(w, http.StatusBadRequest, mcpResponse{
			JSONRPC: "2.0",
			Error:   &mcpError{Code: -32700, Message: "invalid JSON-RPC request"},
		})
		return
	}
	if (req.JSONRPC != "" && req.JSONRPC != "2.0") || strings.TrimSpace(req.Method) == "" {
		writeMCPJSONWithStatus(w, http.StatusBadRequest, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &mcpError{Code: -32600, Message: "invalid JSON-RPC 2.0 request"},
		})
		return
	}

	if strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch req.Method {
	case "initialize":
		var initParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params, &initParams)
		}
		negotiated := negotiateMCPProtocolVersion(initParams.ProtocolVersion)
		w.Header().Set("MCP-Protocol-Version", negotiated)
		writeMCPJSON(w, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": negotiated,
				"capabilities": map[string]any{
					"tools": map[string]any{"listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    "mathua",
					"version": "2.1.0",
				},
				"instructions": "Read-only access to the authenticated learner's Mathua profile, course maps, study plans, prerequisite graph, practice hints, worked examples, mastery progress, weak concepts, recent learning history and due reviews.",
			},
		})
	case "ping":
		writeMCPJSON(w, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		})
	case "tools/list":
		writeMCPJSON(w, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": mcpToolDefinitions()},
		})
	case "resources/list":
		writeMCPJSON(w, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"resources": []any{}},
		})
	case "prompts/list":
		writeMCPJSON(w, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"prompts": []any{}},
		})
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || strings.TrimSpace(params.Name) == "" {
			writeMCPJSON(w, mcpResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &mcpError{Code: -32602, Message: "tool name is required"},
			})
			return
		}
		// Handshake and discovery stay open so a client can connect and see the
		// tools. Every call needs Plus, and the refusal is a tool result rather
		// than a transport error, so an assistant can show the learner why.
		if !s.entitlementForStudent(tok.StudentID).Allows(entitlements.CapabilityIntegrations) {
			writeMCPJSON(w, mcpResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  mcpToolError("Mathua Plus is required to call Mathua MCP tools. Upgrade in Settings, then retry."),
			})
			return
		}
		result, rpcErr := s.executeMCPTool(tok.StudentID, params.Name, params.Arguments, now)
		if rpcErr != nil {
			writeMCPJSON(w, mcpResponse{JSONRPC: "2.0", ID: req.ID, Error: rpcErr})
			return
		}
		writeMCPJSON(w, mcpResponse{JSONRPC: "2.0", ID: req.ID, Result: result})
	default:
		writeMCPJSON(w, mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &mcpError{Code: -32601, Message: "method not found"},
		})
	}
}

func negotiateMCPProtocolVersion(requested string) string {
	req := strings.TrimSpace(requested)
	if req != "" {
		for _, v := range mcpSupportedProtocolVersions {
			if v == req {
				return v
			}
		}
	}
	return mcpProtocolVersion
}

func hasMCPScope(scopes, required string) bool {
	for _, part := range strings.FieldsFunc(scopes, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t'
	}) {
		if part == required {
			return true
		}
	}
	return false
}

func decodeMCPArgs(raw json.RawMessage, dst any) *mcpError {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &mcpError{Code: -32602, Message: "invalid tool arguments"}
	}
	return nil
}

func extractBearerToken(header string) string {
	parts := strings.Fields(strings.TrimSpace(header))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

func writeMCPJSON(w http.ResponseWriter, resp mcpResponse) {
	writeMCPJSONWithStatus(w, http.StatusOK, resp)
}

func writeMCPJSONWithStatus(w http.ResponseWriter, status int, resp mcpResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func mcpToolDefinitions() []map[string]any {
	readOnly := map[string]any{
		"readOnlyHint":    true,
		"destructiveHint": false,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}
	return []map[string]any{
		{
			"name":        "list_course_maps",
			"description": "List the learner's Mathua Course Mapper courses with title, code, exam date, readiness counts and status.",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_course_map_gaps",
			"description": "Inspect one Course Mapper course to retrieve unmastered topics, missing prerequisite concepts in DAG order, due reviews and unplaced syllabus items.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"map_id": map[string]any{
						"type":        "string",
						"description": "Course map id returned by list_course_maps.",
					},
				},
				"required": []string{"map_id"},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_due_reviews",
			"description": "List concepts currently due for spaced repetition review for the learner.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"minimum":     1,
						"maximum":     50,
						"description": "Maximum number of due concepts to return (1 to 50, default 20).",
					},
				},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_learning_progress",
			"description": "Summarize the learner's mastery counts overall and by mathematical domain.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"domain": map[string]any{
						"type":        "string",
						"description": "Optional domain filter (for example calculus or linear_algebra).",
					},
				},
			},
			"annotations": readOnly,
		},
		{
			"name":        "explain_concept_prerequisites",
			"description": "Look up a concept in Mathua's curriculum graph by concept_id or search query and return its prerequisites and unlocked concepts with the learner's mastery state.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"concept_id": map[string]any{
						"type":        "string",
						"description": "Exact canonical concept id if known.",
					},
					"query": map[string]any{
						"type":        "string",
						"description": "Keyword or concept title to search when concept_id is unknown.",
					},
				},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_study_plan",
			"description": "Read the learner's active destination study plan (target, pace, deadline delta) or a specific Course Mapper study plan when map_id is supplied.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"map_id": map[string]any{
						"type":        "string",
						"description": "Optional Course Mapper map id to inspect that course's study plan instead of the general destination plan.",
					},
				},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_concept_study_guide",
			"description": "Retrieve practice hints (knowledge-point subgoals), worked examples and prerequisite readiness for a concept by concept_id or search query.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"concept_id": map[string]any{
						"type":        "string",
						"description": "Exact canonical concept id if known.",
					},
					"query": map[string]any{
						"type":        "string",
						"description": "Keyword or concept title to search when concept_id is unknown.",
					},
				},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_learning_profile",
			"description": "Read the authenticated learner's public Mathua study profile: display name, username, plan tier, daily XP goal, XP totals, active destination and mastery overview.",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_weak_concepts",
			"description": "List attempted concepts where the learner currently shows weakness or struggle, sorted by weakness score.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"domain": map[string]any{
						"type":        "string",
						"description": "Optional domain filter (for example calculus or linear_algebra).",
					},
					"limit": map[string]any{
						"type":        "integer",
						"minimum":     1,
						"maximum":     50,
						"description": "Maximum number of weak concepts to return (1 to 50, default 20).",
					},
				},
			},
			"annotations": readOnly,
		},
		{
			"name":        "get_learning_history",
			"description": "Read the learner's sanitized recent Mathua learning events (answers recorded, mastery reached, diagnostics, mastery checks and XP adjustments).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"minimum":     1,
						"maximum":     50,
						"description": "Maximum number of recent events to return (1 to 50, default 20).",
					},
				},
			},
			"annotations": readOnly,
		},
	}
}

func mcpToolSuccess(summary string, structured any) map[string]any {
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": summary}},
		"structuredContent": structured,
		"isError":           false,
	}
}

func mcpToolError(message string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": message}},
		"isError": true,
	}
}

func (s *Server) executeMCPTool(studentID, name string, rawArgs json.RawMessage, now time.Time) (map[string]any, *mcpError) {
	switch name {
	case "list_course_maps":
		var args struct{}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpListCourseMaps(studentID, now), nil
	case "get_course_map_gaps":
		var args struct {
			MapID string `json:"map_id"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetCourseMapGaps(studentID, strings.TrimSpace(args.MapID), now), nil
	case "get_due_reviews":
		var args struct {
			Limit int `json:"limit"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetDueReviews(studentID, args.Limit, now), nil
	case "get_learning_progress":
		var args struct {
			Domain string `json:"domain"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetLearningProgress(studentID, strings.TrimSpace(args.Domain), now), nil
	case "explain_concept_prerequisites":
		var args struct {
			ConceptID string `json:"concept_id"`
			Query     string `json:"query"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpExplainConceptPrerequisites(studentID, strings.TrimSpace(args.ConceptID), strings.TrimSpace(args.Query), now), nil
	case "get_study_plan":
		var args struct {
			MapID string `json:"map_id"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetStudyPlan(studentID, strings.TrimSpace(args.MapID), now), nil
	case "get_concept_study_guide":
		var args struct {
			ConceptID string `json:"concept_id"`
			Query     string `json:"query"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetConceptStudyGuide(studentID, strings.TrimSpace(args.ConceptID), strings.TrimSpace(args.Query), now), nil
	case "get_learning_profile":
		var args struct{}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetLearningProfile(studentID, now), nil
	case "get_weak_concepts":
		var args struct {
			Domain string `json:"domain"`
			Limit  int    `json:"limit"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetWeakConcepts(studentID, strings.TrimSpace(args.Domain), args.Limit, now), nil
	case "get_learning_history":
		var args struct {
			Limit int `json:"limit"`
		}
		if rpcErr := decodeMCPArgs(rawArgs, &args); rpcErr != nil {
			return nil, rpcErr
		}
		return s.mcpGetLearningHistory(studentID, args.Limit), nil
	default:
		return nil, &mcpError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", name)}
	}
}

func (s *Server) mcpListCourseMaps(studentID string, now time.Time) map[string]any {
	if !s.entitlementForStudent(studentID).Allows(entitlements.CapabilityCourseMapper) {
		return mcpToolError("Course Mapper requires Mathua Plus.")
	}
	store := s.courseMapperStore()
	if store == nil {
		return mcpToolError("Course Mapper storage is unavailable.")
	}
	maps, err := store.ListCourseMaps(studentID)
	if err != nil {
		return mcpToolError("Could not read course maps.")
	}
	summaries, _ := store.ListCourseMapTopicSummaries(studentID)
	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	items := make([]map[string]any, 0, len(maps))
	var lines []string
	for _, m := range maps {
		header := mapHeaderJSON(m, summaries[m.ID], snapshots, now)
		items = append(items, header)
		title, _ := header["title"].(string)
		if title == "" {
			title = m.ID
		}
		lines = append(lines, fmt.Sprintf("- %s (id=%s, status=%s, mastered=%v/%v)",
			title, m.ID, m.Status, header["mastered_count"], header["concept_count"]))
	}
	summary := "No course maps yet."
	if len(lines) > 0 {
		summary = fmt.Sprintf("Found %d course map(s):\n%s", len(lines), strings.Join(lines, "\n"))
	}
	return mcpToolSuccess(summary, map[string]any{"maps": items, "count": len(items)})
}

func (s *Server) mcpGetCourseMapGaps(studentID, mapID string, now time.Time) map[string]any {
	if !s.entitlementForStudent(studentID).Allows(entitlements.CapabilityCourseMapper) {
		return mcpToolError("Course Mapper requires Mathua Plus.")
	}
	if mapID == "" {
		return mcpToolError("map_id is required. Call list_course_maps first to find a course map id.")
	}
	store := s.courseMapperStore()
	if store == nil {
		return mcpToolError("Course Mapper storage is unavailable.")
	}
	mRec, topicRecs, err := store.GetCourseMap(studentID, mapID)
	if err != nil || mRec == nil {
		return mcpToolError("Course map not found.")
	}
	cm := mapFromRecords(mRec, topicRecs)
	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	dag := s.eng.GetDAG()

	courseConceptSet := map[string]bool{}
	for _, t := range cm.Topics {
		if t.Status != "rejected" && t.ConceptID != "" {
			courseConceptSet[t.ConceptID] = true
		}
	}

	var (
		unmastered     []map[string]any
		dueReviews     []map[string]any
		unplaced       []string
		missingPrereqs []map[string]any
		seenPrereq     = map[string]bool{}
		seenDue        = map[string]bool{}
		masteredCount  int
	)
	for cid := range courseConceptSet {
		if snapshotIsMastered(snapshots[cid]) {
			masteredCount++
		}
		if snapshotIsDue(snapshots[cid], now) && !seenDue[cid] {
			seenDue[cid] = true
			label := cid
			if c := dag.Concept(cid); c != nil {
				label = c.Label
			}
			dueReviews = append(dueReviews, map[string]any{"concept_id": cid, "label": label})
		}
	}

	missingPrereqSet := map[string]bool{}
	var collectPrereqs func(cid string)
	collectPrereqs = func(cid string) {
		node := dag.Concept(cid)
		if node == nil {
			return
		}
		for _, pid := range node.Prerequisites {
			if seenPrereq[pid] || snapshotIsMastered(snapshots[pid]) {
				continue
			}
			seenPrereq[pid] = true
			if !courseConceptSet[pid] {
				missingPrereqSet[pid] = true
			}
			collectPrereqs(pid)
		}
	}

	for _, t := range cm.Topics {
		if t.Status == "rejected" {
			continue
		}
		if t.ConceptID == "" {
			unplaced = append(unplaced, t.Name)
			continue
		}
		if !snapshotIsMastered(snapshots[t.ConceptID]) {
			unmastered = append(unmastered, map[string]any{
				"topic_name":    t.Name,
				"concept_id":    t.ConceptID,
				"concept_label": t.ConceptLabel,
				"unit":          t.Parent,
				"status":        snapshotStatusString(snapshots[t.ConceptID], now),
			})
			collectPrereqs(t.ConceptID)
		}
	}

	for _, c := range dag.Order() {
		if !missingPrereqSet[c.ID] {
			continue
		}
		missingPrereqs = append(missingPrereqs, map[string]any{
			"concept_id": c.ID,
			"label":      c.Label,
			"domain":     c.Domain,
			"status":     snapshotStatusString(snapshots[c.ID], now),
		})
	}

	title := cm.Meta.Title.Value
	if title == "" {
		title = cm.ID
	}
	structured := map[string]any{
		"map_id":                cm.ID,
		"title":                 title,
		"course_code":           cm.Meta.CourseCode.Value,
		"exam_date":             cm.Meta.ExamDate.Value,
		"daily_minutes":         cm.Meta.DailyMinutes,
		"mapped_concept_count":  len(courseConceptSet),
		"mastered_count":        masteredCount,
		"missing_prerequisites": missingPrereqs,
		"unmastered_topics":     unmastered,
		"due_reviews":           dueReviews,
		"unplaced_topics":       unplaced,
	}
	summary := fmt.Sprintf("%s: %d of %d mapped concepts mastered, %d missing prerequisites, %d due reviews and %d unplaced syllabus lines.",
		title, masteredCount, len(courseConceptSet), len(missingPrereqs), len(dueReviews), len(unplaced))
	return mcpToolSuccess(summary, structured)
}

func (s *Server) mcpGetDueReviews(studentID string, limit int, now time.Time) map[string]any {
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	snapshots, err := s.eng.LearnerSnapshots(studentID)
	if err != nil {
		return mcpToolError("Could not read review schedule.")
	}
	dag := s.eng.GetDAG()
	type dueRow struct {
		ConceptID string    `json:"concept_id"`
		Label     string    `json:"label"`
		Domain    string    `json:"domain"`
		DueSince  time.Time `json:"due_since"`
	}
	var rows []dueRow
	for cid, snap := range snapshots {
		if !snapshotIsDue(snap, now) {
			continue
		}
		label := cid
		domain := ""
		if c := dag.Concept(cid); c != nil {
			label = c.Label
			domain = c.Domain
		}
		dueAt := now
		if snap.NextReviewDue != nil {
			dueAt = snap.NextReviewDue.UTC()
		}
		rows = append(rows, dueRow{
			ConceptID: cid,
			Label:     label,
			Domain:    domain,
			DueSince:  dueAt,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].DueSince.Equal(rows[j].DueSince) {
			return rows[i].DueSince.Before(rows[j].DueSince)
		}
		return rows[i].ConceptID < rows[j].ConceptID
	})
	total := len(rows)
	if len(rows) > limit {
		rows = rows[:limit]
	}
	summary := "No concepts are currently due for review."
	if total > 0 {
		names := make([]string, 0, len(rows))
		for _, row := range rows {
			names = append(names, fmt.Sprintf("- %s (%s)", row.Label, row.Domain))
		}
		summary = fmt.Sprintf("%d concept(s) due for review (showing %d):\n%s", total, len(rows), strings.Join(names, "\n"))
	}
	return mcpToolSuccess(summary, map[string]any{
		"total_due": total,
		"reviews":   rows,
	})
}

func (s *Server) mcpGetLearningProgress(studentID, domainFilter string, now time.Time) map[string]any {
	snapshots, err := s.eng.LearnerSnapshots(studentID)
	if err != nil {
		return mcpToolError("Could not read learner progress.")
	}
	dag := s.eng.GetDAG()
	type domainSummary struct {
		Domain     string `json:"domain"`
		Total      int    `json:"total"`
		Mastered   int    `json:"mastered"`
		InProgress int    `json:"in_progress"`
		DueReview  int    `json:"due_review"`
	}
	byDomain := map[string]*domainSummary{}
	var totalAll, masteredAll, inProgressAll, dueAll int
	filter := strings.ToLower(domainFilter)

	for _, c := range dag.Order() {
		if filter != "" && strings.ToLower(c.Domain) != filter {
			continue
		}
		d := byDomain[c.Domain]
		if d == nil {
			d = &domainSummary{Domain: c.Domain}
			byDomain[c.Domain] = d
		}
		d.Total++
		totalAll++
		snap := snapshots[c.ID]
		switch {
		case snapshotIsDue(snap, now):
			d.DueReview++
			dueAll++
		case snapshotIsMastered(snap):
			d.Mastered++
			masteredAll++
		case snap != nil && (snap.Status == mastery.StatusLearning || snap.Status == mastery.StatusPracticing):
			d.InProgress++
			inProgressAll++
		}
	}
	domains := make([]domainSummary, 0, len(byDomain))
	for _, d := range byDomain {
		domains = append(domains, *d)
	}
	sort.Slice(domains, func(i, j int) bool { return domains[i].Domain < domains[j].Domain })

	summary := fmt.Sprintf("Progress: %d mastered, %d in progress, %d due for review out of %d concepts.",
		masteredAll, inProgressAll, dueAll, totalAll)
	return mcpToolSuccess(summary, map[string]any{
		"total_concepts": totalAll,
		"mastered":       masteredAll,
		"in_progress":    inProgressAll,
		"due_review":     dueAll,
		"domains":        domains,
	})
}

func (s *Server) mcpExplainConceptPrerequisites(studentID, conceptID, query string, now time.Time) map[string]any {
	if conceptID == "" && query == "" {
		return mcpToolError("Provide either concept_id or query.")
	}
	dag := s.eng.GetDAG()
	var target *concepts.Concept
	if conceptID != "" {
		target = dag.Concept(conceptID)
	}
	if target == nil && query != "" {
		q := strings.ToLower(query)
		for _, c := range dag.Order() {
			if strings.EqualFold(c.ID, q) || strings.EqualFold(c.Label, q) {
				target = c
				break
			}
		}
		if target == nil {
			for _, c := range dag.Order() {
				if strings.Contains(strings.ToLower(c.Label), q) || strings.Contains(strings.ToLower(c.ID), q) {
					target = c
					break
				}
			}
		}
	}
	if target == nil {
		return mcpToolError("No matching concept found in Mathua's curriculum graph.")
	}

	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	prereqs := make([]map[string]any, 0, len(target.Prerequisites))
	for _, pid := range target.Prerequisites {
		label := pid
		domain := ""
		if p := dag.Concept(pid); p != nil {
			label = p.Label
			domain = p.Domain
		}
		prereqs = append(prereqs, map[string]any{
			"concept_id": pid,
			"label":      label,
			"domain":     domain,
			"status":     snapshotStatusString(snapshots[pid], now),
		})
	}
	var unlocks []map[string]any
	for _, c := range dag.Order() {
		for _, pid := range c.Prerequisites {
			if pid == target.ID {
				unlocks = append(unlocks, map[string]any{
					"concept_id": c.ID,
					"label":      c.Label,
					"domain":     c.Domain,
					"status":     snapshotStatusString(snapshots[c.ID], now),
				})
				break
			}
		}
	}

	structured := map[string]any{
		"concept_id":    target.ID,
		"label":         target.Label,
		"domain":        target.Domain,
		"status":        snapshotStatusString(snapshots[target.ID], now),
		"prerequisites": prereqs,
		"unlocks":       unlocks,
	}
	summary := fmt.Sprintf("%s (%s, status=%s): %d direct prerequisite(s), unlocks %d concept(s).",
		target.Label, target.Domain, snapshotStatusString(snapshots[target.ID], now), len(prereqs), len(unlocks))
	return mcpToolSuccess(summary, structured)
}

func findMCPConcept(dag *concepts.DAG, conceptID, query string) *concepts.Concept {
	if dag == nil {
		return nil
	}
	if conceptID != "" {
		if c := dag.Concept(conceptID); c != nil {
			return c
		}
	}
	if query != "" {
		q := strings.ToLower(query)
		for _, c := range dag.Order() {
			if strings.EqualFold(c.ID, q) || strings.EqualFold(c.Label, q) {
				return c
			}
		}
		for _, c := range dag.Order() {
			if strings.Contains(strings.ToLower(c.Label), q) || strings.Contains(strings.ToLower(c.ID), q) {
				return c
			}
		}
	}
	return nil
}

func (s *Server) mcpGetStudyPlan(studentID, mapID string, now time.Time) map[string]any {
	if mapID != "" {
		if !s.entitlementForStudent(studentID).Allows(entitlements.CapabilityCourseMapper) {
			return mcpToolError("Course Mapper study plans require Mathua Plus.")
		}
		store := s.courseMapperStore()
		if store == nil {
			return mcpToolError("Course Mapper storage is unavailable.")
		}
		p, items, err := store.GetCoursePlan(studentID, mapID)
		if err != nil {
			return mcpToolError("Could not read the course study plan.")
		}
		if p == nil {
			return mcpToolError("No study plan exists for that course map yet.")
		}
		m, topics, err := store.GetCourseMap(studentID, mapID)
		if err != nil || m == nil {
			return mcpToolError("Course map not found.")
		}
		plan := planFromRecords(p, items)
		payload := s.courseMapperPlanWithProgress(studentID, m, topics, &plan, now, now.Format("2006-01-02"))
		cm := mapFromRecords(m, topics)
		title := cm.Meta.Title.Value
		if title == "" {
			title = m.ID
		}
		summary := fmt.Sprintf("Course study plan for %s (%d planned items, daily budget %d min).",
			title, len(plan.Items), plan.DailyMinutes)
		return mcpToolSuccess(summary, payload)
	}

	prefs, prefsOK := s.eng.GetPlanPrefs(studentID)
	snap, snapOK := s.eng.GetPlan(studentID)
	if !prefsOK && !snapOK {
		return mcpToolSuccess("No active destination study plan is set yet.", map[string]any{"plan": nil})
	}
	dest := ""
	deadline, rest := -1, 0
	if prefsOK {
		dest, deadline, rest = prefs.Destination, prefs.DeadlineDays, prefs.RestDays
	}
	if dest == "" && snapOK {
		dest = snap.Destination
	}
	goal := xp.DefaultDailyGoal
	if st, err := s.repo.GetStudent(studentID); err == nil && st != nil && st.DailyXPGoal > 0 {
		goal = st.DailyXPGoal
	}
	resp, err := s.eng.DestinationEstimate(studentID, dest, goal, deadline, rest, 0)
	if err != nil {
		return mcpToolSuccess(fmt.Sprintf("Active study plan destination: %s.", dest), map[string]any{
			"destination": dest,
			"plan":        snap,
			"prefs":       prefs,
		})
	}
	deltaText := "no deadline set"
	if resp.PlanDelta != nil {
		deltaText = fmt.Sprintf("delta %+.0f days", *resp.PlanDelta)
	}
	summary := fmt.Sprintf("Study plan for %s: %.0f XP remaining (daily goal %d XP, %s).",
		dest, resp.Estimate.XPRemaining, goal, deltaText)
	return mcpToolSuccess(summary, map[string]any{
		"destination":  dest,
		"daily_xp":     goal,
		"plan":         snap,
		"prefs":        prefs,
		"delta_days":   resp.PlanDelta,
		"fresh_start":  resp.FreshStart,
		"xp_remaining": resp.Estimate.XPRemaining,
	})
}

func (s *Server) mcpGetConceptStudyGuide(studentID, conceptID, query string, now time.Time) map[string]any {
	if conceptID == "" && query == "" {
		return mcpToolError("Provide either concept_id or query.")
	}
	dag := s.eng.GetDAG()
	target := findMCPConcept(dag, conceptID, query)
	if target == nil {
		return mcpToolError("No matching concept found in Mathua's curriculum graph.")
	}

	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	type kpGuide struct {
		Ordinal       int      `json:"ordinal"`
		Title         string   `json:"title"`
		PracticeHints []string `json:"practice_hints"`
		WorkedExample string   `json:"worked_example,omitempty"`
	}
	guides := make([]kpGuide, 0, len(target.KnowledgePoints))
	ll := s.eng.GetLessonLoader()
	if ll != nil {
		for idx, kp := range ll.KPs(target.ID) {
			we, _ := ll.TeachingSlice(target.ID, kp)
			we = truncateRunes(strings.TrimSpace(we), 1200)
			guides = append(guides, kpGuide{
				Ordinal:       idx + 1,
				Title:         kp.Label,
				PracticeHints: append([]string(nil), kp.Subgoals...),
				WorkedExample: we,
			})
		}
	}
	if len(guides) == 0 {
		for _, kp := range target.KnowledgePoints {
			guides = append(guides, kpGuide{
				Ordinal:       kp.Ordinal,
				Title:         kp.Title,
				PracticeHints: append([]string(nil), kp.Subgoals...),
			})
		}
	}

	structured := map[string]any{
		"concept_id":       target.ID,
		"label":            target.Label,
		"domain":           target.Domain,
		"status":           snapshotStatusString(snapshots[target.ID], now),
		"knowledge_points": guides,
	}
	if el, err := s.eng.EligibilityFor(studentID, target.ID); err == nil {
		structured["eligible"] = el.Eligible
		structured["readiness_state"] = el.State
		structured["readiness_reason"] = el.Reason
	}
	summary := fmt.Sprintf("Study guide for %s (%s, status=%s): %d knowledge point(s) with practice hints.",
		target.Label, target.Domain, snapshotStatusString(snapshots[target.ID], now), len(guides))
	return mcpToolSuccess(summary, structured)
}

func (s *Server) mcpGetLearningProfile(studentID string, now time.Time) map[string]any {
	st, err := s.repo.GetStudent(studentID)
	if err != nil || st == nil {
		return mcpToolError("Could not read learner profile.")
	}
	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	dag := s.eng.GetDAG()
	var totalAll, masteredAll, inProgressAll, dueAll int
	for _, c := range dag.Order() {
		totalAll++
		snap := snapshots[c.ID]
		switch {
		case snapshotIsDue(snap, now):
			dueAll++
		case snapshotIsMastered(snap):
			masteredAll++
		case snap != nil && (snap.Status == mastery.StatusLearning || snap.Status == mastery.StatusPracticing):
			inProgressAll++
		}
	}
	planTier := "free"
	if s.entitlementForStudent(studentID).Allows(entitlements.CapabilityCourseMapper) {
		planTier = "plus"
	}
	goal := xp.DefaultDailyGoal
	if st.DailyXPGoal > 0 {
		goal = st.DailyXPGoal
	}
	dest := ""
	if prefs, ok := s.eng.GetPlanPrefs(studentID); ok && prefs.Destination != "" {
		dest = prefs.Destination
	} else if snap, ok := s.eng.GetPlan(studentID); ok && snap.Destination != "" {
		dest = snap.Destination
	}
	structured := map[string]any{
		"display_name":         st.Name,
		"username":             st.Username,
		"plan_tier":            planTier,
		"daily_xp_goal":        goal,
		"xp_total":             st.XPTotal,
		"xp_today":             st.XPToday,
		"diagnostic_completed": st.DiagnosticCompleted,
		"active_destination":   dest,
		"total_concepts":       totalAll,
		"mastered":             masteredAll,
		"in_progress":          inProgressAll,
		"due_review":           dueAll,
	}
	name := st.Name
	if name == "" {
		name = st.Username
	}
	if name == "" {
		name = "Learner"
	}
	summary := fmt.Sprintf("%s (plan=%s): %d XP total, daily goal %d XP, %d mastered, %d in progress and %d due for review.",
		name, planTier, st.XPTotal, goal, masteredAll, inProgressAll, dueAll)
	return mcpToolSuccess(summary, structured)
}

func (s *Server) mcpGetWeakConcepts(studentID, domainFilter string, limit int, now time.Time) map[string]any {
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	weakMap := s.eng.WeaknessMap(studentID)
	progress, _ := s.repo.GetAllProgress(studentID)
	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	filter := strings.ToLower(domainFilter)

	type weakRow struct {
		ConceptID string  `json:"concept_id"`
		Label     string  `json:"label"`
		Domain    string  `json:"domain"`
		Weakness  float64 `json:"weakness"`
		Status    string  `json:"status"`
	}
	var rows []weakRow
	for _, c := range s.eng.GetDAG().Order() {
		if filter != "" && strings.ToLower(c.Domain) != filter {
			continue
		}
		if _, attempted := progress[c.ID]; !attempted {
			continue
		}
		w := weakMap[c.ID]
		if w <= 0.2 {
			continue
		}
		rows = append(rows, weakRow{
			ConceptID: c.ID,
			Label:     c.Label,
			Domain:    c.Domain,
			Weakness:  w,
			Status:    snapshotStatusString(snapshots[c.ID], now),
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Weakness != rows[j].Weakness {
			return rows[i].Weakness > rows[j].Weakness
		}
		return rows[i].ConceptID < rows[j].ConceptID
	})
	total := len(rows)
	if len(rows) > limit {
		rows = rows[:limit]
	}
	summary := "No weak concepts detected from attempted work."
	if total > 0 {
		lines := make([]string, 0, len(rows))
		for _, row := range rows {
			lines = append(lines, fmt.Sprintf("- %s (%s, weakness=%.2f)", row.Label, row.Domain, row.Weakness))
		}
		summary = fmt.Sprintf("%d weak concept(s) found (showing %d):\n%s", total, len(rows), strings.Join(lines, "\n"))
	}
	return mcpToolSuccess(summary, map[string]any{
		"total_weak": total,
		"concepts":   rows,
	})
}

func (s *Server) mcpGetLearningHistory(studentID string, limit int) map[string]any {
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	events, total, err := s.learnerHistory(studentID, s.eng.GetDAG(), limit, 0)
	if err != nil {
		return mcpToolError("Could not read recent learning history.")
	}
	summary := "No recent learning events recorded yet."
	if total > 0 {
		lines := make([]string, 0, len(events))
		for _, ev := range events {
			lines = append(lines, fmt.Sprintf("- %s: %s (%s)", ev.At.Format("2006-01-02"), ev.Title, ev.Detail))
		}
		summary = fmt.Sprintf("%d recent learning event(s) (showing %d):\n%s", total, len(events), strings.Join(lines, "\n"))
	}
	return mcpToolSuccess(summary, map[string]any{
		"total_events": total,
		"events":       events,
	})
}

func snapshotIsMastered(snap *scheduler.ConceptSnapshot) bool {
	if snap == nil || snap.Placement {
		return false
	}
	return snap.Status == mastery.StatusMastered
}

func snapshotIsDue(snap *scheduler.ConceptSnapshot, now time.Time) bool {
	if snap == nil || snap.Placement {
		return false
	}
	return snap.Status == mastery.StatusMastered && snap.NextReviewDue != nil && !snap.NextReviewDue.After(now)
}

func snapshotStatusString(snap *scheduler.ConceptSnapshot, now time.Time) string {
	if snap == nil {
		return "unseen"
	}
	if snap.Placement {
		return "placed"
	}
	if snapshotIsDue(snap, now) {
		return "due_review"
	}
	return strings.ToLower(string(snap.Status))
}
