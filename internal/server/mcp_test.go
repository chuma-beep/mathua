package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func mcpCall(t *testing.T, mux *http.ServeMux, pat string, payload map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/mcp", bytes.NewReader(body))
	if pat != "" {
		req.Header.Set("Authorization", "Bearer "+pat)
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestPersonalTokensAndMCPAuthLifecycle(t *testing.T) {
	_, mux, _, jwtToken, _ := courseMapperServer(t)

	// Unauthenticated token listing fails.
	req := httptest.NewRequest(http.MethodGet, "/api/tokens", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/tokens unauth = %d, want 401", rec.Code)
	}

	// Create a personal access token.
	createReq := httptest.NewRequest(http.MethodPost, "/api/tokens", strings.NewReader(`{"name":"Claude Desktop","expires_in_days":30}`))
	createReq.Header.Set("Authorization", "Bearer "+jwtToken)
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	mux.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/tokens = %d: %s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		Token  string `json:"token"`
		Record struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Prefix string `json:"prefix"`
			Scopes string `json:"scopes"`
		} `json:"record"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if !strings.HasPrefix(created.Token, personalTokenPrefix) || created.Record.ID == "" {
		t.Fatalf("unexpected token response: %+v", created)
	}

	// Listing tokens never leaks the plaintext token or hash.
	listReq := httptest.NewRequest(http.MethodGet, "/api/tokens", nil)
	listReq.Header.Set("Authorization", "Bearer "+jwtToken)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/tokens = %d: %s", listRec.Code, listRec.Body.String())
	}
	if strings.Contains(listRec.Body.String(), created.Token) || strings.Contains(listRec.Body.String(), "token_hash") {
		t.Fatalf("GET /api/tokens leaked secret material: %s", listRec.Body.String())
	}

	// Regular session JWT is rejected on /api/mcp (only PATs allowed).
	jwtMCP := mcpCall(t, mux, jwtToken, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if jwtMCP.Code != http.StatusUnauthorized {
		t.Fatalf("JWT on /api/mcp = %d, want 401", jwtMCP.Code)
	}

	// PAT succeeds on initialize and tools/list.
	initRec := mcpCall(t, mux, created.Token, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if initRec.Code != http.StatusOK {
		t.Fatalf("MCP initialize = %d: %s", initRec.Code, initRec.Body.String())
	}
	if !strings.Contains(initRec.Body.String(), mcpProtocolVersion) {
		t.Fatalf("missing protocolVersion: %s", initRec.Body.String())
	}

	toolsRec := mcpCall(t, mux, created.Token, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	if toolsRec.Code != http.StatusOK {
		t.Fatalf("MCP tools/list = %d: %s", toolsRec.Code, toolsRec.Body.String())
	}
	for _, toolName := range []string{"list_course_maps", "get_course_map_gaps", "get_due_reviews", "get_learning_progress", "explain_concept_prerequisites"} {
		if !strings.Contains(toolsRec.Body.String(), toolName) {
			t.Fatalf("tools/list missing %q: %s", toolName, toolsRec.Body.String())
		}
	}

	// Revoke the token and verify /api/mcp immediately rejects it.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/tokens/"+created.Record.ID, nil)
	delReq.Header.Set("Authorization", "Bearer "+jwtToken)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/tokens = %d: %s", delRec.Code, delRec.Body.String())
	}
	revokedRec := mcpCall(t, mux, created.Token, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "ping"})
	if revokedRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked PAT on /api/mcp = %d, want 401", revokedRec.Code)
	}
}

func TestMCPToolsRespectEntitlementsAndReturnLiveCourseGaps(t *testing.T) {
	srv, mux, store, jwtToken, sid := courseMapperServer(t)

	// Mint a PAT for the learner (initially Free).
	createReq := httptest.NewRequest(http.MethodPost, "/api/tokens", strings.NewReader(`{"name":"Cursor"}`))
	createReq.Header.Set("Authorization", "Bearer "+jwtToken)
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	mux.ServeHTTP(createRec, createReq)
	var created struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	// Free learner can use get_learning_progress and explain_concept_prerequisites.
	progRec := mcpCall(t, mux, created.Token, map[string]any{
		"jsonrpc": "2.0",
		"id":      10,
		"method":  "tools/call",
		"params":  map[string]any{"name": "get_learning_progress", "arguments": map[string]any{}},
	})
	if progRec.Code != http.StatusOK || strings.Contains(progRec.Body.String(), `"isError":true`) {
		t.Fatalf("get_learning_progress failed: %d %s", progRec.Code, progRec.Body.String())
	}

	sampleConcept := srv.eng.GetDAG().Order()[0]
	prereqRec := mcpCall(t, mux, created.Token, map[string]any{
		"jsonrpc": "2.0",
		"id":      11,
		"method":  "tools/call",
		"params":  map[string]any{"name": "explain_concept_prerequisites", "arguments": map[string]any{"query": sampleConcept.Label}},
	})
	if prereqRec.Code != http.StatusOK || strings.Contains(prereqRec.Body.String(), `"isError":true`) || !strings.Contains(prereqRec.Body.String(), sampleConcept.ID) {
		t.Fatalf("explain_concept_prerequisites failed: %d %s", prereqRec.Code, prereqRec.Body.String())
	}

	// Free learner cannot call list_course_maps (Plus capability enforced).
	freeMapsRec := mcpCall(t, mux, created.Token, map[string]any{
		"jsonrpc": "2.0",
		"id":      12,
		"method":  "tools/call",
		"params":  map[string]any{"name": "list_course_maps", "arguments": map[string]any{}},
	})
	if !strings.Contains(freeMapsRec.Body.String(), `"isError":true`) || !strings.Contains(freeMapsRec.Body.String(), "Mathua Plus") {
		t.Fatalf("expected Plus gate on list_course_maps, got %s", freeMapsRec.Body.String())
	}

	// Upgrade learner to Plus, upload a syllabus and query via MCP.
	seedPremium(t, store, sid)
	syllabus := []byte("# MATH 201 Calculus\n- Chain rule\n- Integration by parts\n- Eigenvalues\n")
	upRec := uploadNamedCourseMapperDoc(t, mux, jwtToken, "math201.md", syllabus)
	if upRec.Code != http.StatusOK {
		t.Fatalf("upload syllabus = %d: %s", upRec.Code, upRec.Body.String())
	}
	var upRes struct {
		Map struct {
			ID string `json:"id"`
		} `json:"map"`
	}
	_ = json.Unmarshal(upRec.Body.Bytes(), &upRes)

	mapsRec := mcpCall(t, mux, created.Token, map[string]any{
		"jsonrpc": "2.0",
		"id":      13,
		"method":  "tools/call",
		"params":  map[string]any{"name": "list_course_maps", "arguments": map[string]any{}},
	})
	if mapsRec.Code != http.StatusOK || !strings.Contains(mapsRec.Body.String(), upRes.Map.ID) {
		t.Fatalf("list_course_maps missing uploaded map: %s", mapsRec.Body.String())
	}

	gapsRec := mcpCall(t, mux, created.Token, map[string]any{
		"jsonrpc": "2.0",
		"id":      14,
		"method":  "tools/call",
		"params":  map[string]any{"name": "get_course_map_gaps", "arguments": map[string]any{"map_id": upRes.Map.ID}},
	})
	if gapsRec.Code != http.StatusOK || strings.Contains(gapsRec.Body.String(), `"isError":true`) {
		t.Fatalf("get_course_map_gaps failed: %s", gapsRec.Body.String())
	}
	if !strings.Contains(gapsRec.Body.String(), "unmastered_topics") {
		t.Fatalf("get_course_map_gaps missing structured gaps: %s", gapsRec.Body.String())
	}
}


func TestMCPv2StudyGuideStudyPlanAndOAuthPKCE(t *testing.T) {
	_, mux, _, jwtToken, _ := courseMapperServer(t)

	// Discovery metadata endpoints (RFC 9728 + RFC 8414).
	prmRec := httptest.NewRecorder()
	mux.ServeHTTP(prmRec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	if prmRec.Code != http.StatusOK || !strings.Contains(prmRec.Body.String(), "/api/mcp") {
		t.Fatalf("protected resource metadata = %d: %s", prmRec.Code, prmRec.Body.String())
	}

	asmRec := httptest.NewRecorder()
	mux.ServeHTTP(asmRec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil))
	if asmRec.Code != http.StatusOK || !strings.Contains(asmRec.Body.String(), "/api/mcp/oauth/token") || !strings.Contains(asmRec.Body.String(), `"S256"`) {
		t.Fatalf("authorization server metadata = %d: %s", asmRec.Code, asmRec.Body.String())
	}

	// Unauthenticated POST /api/mcp advertises resource_metadata in WWW-Authenticate.
	unauthRec := mcpCall(t, mux, "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	if unauthRec.Code != http.StatusUnauthorized || !strings.Contains(unauthRec.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("expected 401 with resource_metadata header, got %d header=%q", unauthRec.Code, unauthRec.Header().Get("WWW-Authenticate"))
	}

	// Reject unsafe non-HTTPS non-localhost redirect URI during DCR.
	badReg := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/register", strings.NewReader(`{"client_name":"Bad","redirect_uris":["http://evil.example/cb"]}`))
	badRegRec := httptest.NewRecorder()
	mux.ServeHTTP(badRegRec, badReg)
	if badRegRec.Code != http.StatusBadRequest {
		t.Fatalf("unsafe redirect_uri register = %d, want 400", badRegRec.Code)
	}

	// Register a valid remote MCP connector client.
	redirectURI := "https://claude.ai/api/mcp/auth_callback"
	regReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/register", strings.NewReader(`{"client_name":"Claude Web","redirect_uris":["`+redirectURI+`"]}`))
	regRec := httptest.NewRecorder()
	mux.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("DCR status = %d: %s", regRec.Code, regRec.Body.String())
	}
	var regResp struct {
		ClientID string `json:"client_id"`
	}
	_ = json.Unmarshal(regRec.Body.Bytes(), &regResp)
	if !strings.HasPrefix(regResp.ClientID, mcpOAuthClientIDPrefix) {
		t.Fatalf("unexpected client_id: %q", regResp.ClientID)
	}

	// Learner approves consent with PKCE S256 challenge.
	verifier := "abcdefghijklmnopqrstuvwxyz0123456789-pkce-verifier"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	authBody, _ := json.Marshal(map[string]any{
		"client_id":             regResp.ClientID,
		"redirect_uri":          redirectURI,
		"state":                 "xyz-state",
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
		"scope":                 "read:study",
		"approve":               true,
	})
	authReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/authorize", bytes.NewReader(authBody))
	authReq.Header.Set("Authorization", "Bearer "+jwtToken)
	authRec := httptest.NewRecorder()
	mux.ServeHTTP(authRec, authReq)
	if authRec.Code != http.StatusOK {
		t.Fatalf("authorize status = %d: %s", authRec.Code, authRec.Body.String())
	}
	var authResp struct {
		RedirectURL string `json:"redirect_url"`
	}
	_ = json.Unmarshal(authRec.Body.Bytes(), &authResp)
	parsedRedir, err := url.Parse(authResp.RedirectURL)
	if err != nil {
		t.Fatalf("parse redirect_url: %v", err)
	}
	code := parsedRedir.Query().Get("code")
	if code == "" || parsedRedir.Query().Get("state") != "xyz-state" {
		t.Fatalf("unexpected redirect_url: %s", authResp.RedirectURL)
	}

	// Exchange code for scoped Bearer token via form-encoded OAuth token request.
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {regResp.ClientID},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
	}
	tokReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(form.Encode()))
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokRec := httptest.NewRecorder()
	mux.ServeHTTP(tokRec, tokReq)
	if tokRec.Code != http.StatusOK {
		t.Fatalf("token exchange = %d: %s", tokRec.Code, tokRec.Body.String())
	}
	var tokResp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		Scope       string `json:"scope"`
	}
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tokResp)
	if !strings.HasPrefix(tokResp.AccessToken, personalTokenPrefix) || tokResp.TokenType != "Bearer" || tokResp.Scope != "read:study" {
		t.Fatalf("unexpected token response: %+v", tokResp)
	}

	// Replaying the same authorization code must fail.
	replayReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(form.Encode()))
	replayReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	replayRec := httptest.NewRecorder()
	mux.ServeHTTP(replayRec, replayReq)
	if replayRec.Code != http.StatusBadRequest {
		t.Fatalf("code replay = %d, want 400", replayRec.Code)
	}

	// Call MCP v2 tools with the OAuth-issued token: tools/list, get_study_plan, get_concept_study_guide.
	toolsRec := mcpCall(t, mux, tokResp.AccessToken, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	if toolsRec.Code != http.StatusOK || !strings.Contains(toolsRec.Body.String(), "get_study_plan") || !strings.Contains(toolsRec.Body.String(), "get_concept_study_guide") {
		t.Fatalf("tools/list missing v2 tools: %s", toolsRec.Body.String())
	}

	planRec := mcpCall(t, mux, tokResp.AccessToken, map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params":  map[string]any{"name": "get_study_plan", "arguments": map[string]any{}},
	})
	if planRec.Code != http.StatusOK || strings.Contains(planRec.Body.String(), `"isError":true`) {
		t.Fatalf("get_study_plan failed: %s", planRec.Body.String())
	}

	guideRec := mcpCall(t, mux, tokResp.AccessToken, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params":  map[string]any{"name": "get_concept_study_guide", "arguments": map[string]any{"query": "vector spaces"}},
	})
	if guideRec.Code != http.StatusOK || !strings.Contains(guideRec.Body.String(), "closure under addition") {
		t.Fatalf("get_concept_study_guide missing practice hints: %s", guideRec.Body.String())
	}
}
