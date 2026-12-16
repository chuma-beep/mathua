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
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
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

	// The handshake and the tool list stay open on Free so a client can connect
	// and see what Plus would unlock.
	toolsFree := mcpCall(t, mux, created.Token, map[string]any{"jsonrpc": "2.0", "id": 9, "method": "tools/list"})
	if toolsFree.Code != http.StatusOK || !strings.Contains(toolsFree.Body.String(), "get_learning_progress") {
		t.Fatalf("free tools/list = %d %s", toolsFree.Code, toolsFree.Body.String())
	}

	// Every tool call needs Plus, not only the Course Mapper ones.
	for _, call := range []struct {
		id   int
		name string
	}{{10, "get_learning_progress"}, {12, "list_course_maps"}} {
		rec := mcpCall(t, mux, created.Token, map[string]any{
			"jsonrpc": "2.0",
			"id":      call.id,
			"method":  "tools/call",
			"params":  map[string]any{"name": call.name, "arguments": map[string]any{}},
		})
		if !strings.Contains(rec.Body.String(), `"isError":true`) || !strings.Contains(rec.Body.String(), "Mathua Plus") {
			t.Fatalf("expected Plus gate on %s, got %s", call.name, rec.Body.String())
		}
	}

	// Upgrade learner to Plus, upload a syllabus and query via MCP.
	seedPremium(t, store, sid)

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
	_, mux, store, jwtToken, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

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

func TestMCPProtocolNegotiationToolsTenantIsolationAndOAuthHardening(t *testing.T) {
	srv, mux, store, aliceJWT, aliceID := courseMapperServer(t)

	// Create a second learner Bob to verify strict cross-tenant isolation.
	bobJWT, bobStudent, err := srv.auth.Signup("Bob", "bob_mcp_iso", "StrongPass!9")
	if err != nil {
		t.Fatalf("signup bob: %v", err)
	}
	bobID := bobStudent.ID
	seedPremium(t, store, aliceID)
	seedPremium(t, store, bobID)

	// Create PATs for Alice and Bob.
	mintPAT := func(jwtTok, label string) (string, string) {
		req := httptest.NewRequest(http.MethodPost, "/api/tokens", strings.NewReader(`{"name":"`+label+`"}`))
		req.Header.Set("Authorization", "Bearer "+jwtTok)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("mint PAT %s = %d: %s", label, rec.Code, rec.Body.String())
		}
		var out struct {
			Token  string `json:"token"`
			Record struct {
				ID string `json:"id"`
			} `json:"record"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.Token, out.Record.ID
	}
	alicePAT, alicePATID := mintPAT(aliceJWT, "Alice Client")
	bobPAT, bobPATID := mintPAT(bobJWT, "Bob Client")

	// Alice cannot revoke Bob's PAT.
	crossDel := httptest.NewRequest(http.MethodDelete, "/api/tokens/"+bobPATID, nil)
	crossDel.Header.Set("Authorization", "Bearer "+aliceJWT)
	crossDelRec := httptest.NewRecorder()
	mux.ServeHTTP(crossDelRec, crossDel)
	if crossDelRec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant token delete = %d, want 404", crossDelRec.Code)
	}
	_ = alicePATID

	// Guest tokens cannot create PATs or authorize OAuth clients.
	guestJWT, err := auth.IssueGuestToken("guest_mcp_check_1")
	if err != nil {
		t.Fatalf("issue guest jwt: %v", err)
	}
	guestPATReq := httptest.NewRequest(http.MethodPost, "/api/tokens", strings.NewReader(`{"name":"Guest"}`))
	guestPATReq.Header.Set("Authorization", "Bearer "+guestJWT)
	guestPATReq.Header.Set("Content-Type", "application/json")
	guestPATRec := httptest.NewRecorder()
	mux.ServeHTTP(guestPATRec, guestPATReq)
	if guestPATRec.Code != http.StatusUnauthorized && guestPATRec.Code != http.StatusForbidden {
		t.Fatalf("guest POST /api/tokens = %d, want 401 or 403", guestPATRec.Code)
	}

	// Protocol version negotiation & headers.
	init2025 := mcpCall(t, mux, alicePAT, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{"protocolVersion": "2025-11-25"},
	})
	if init2025.Code != http.StatusOK || !strings.Contains(init2025.Body.String(), `"2025-11-25"`) {
		t.Fatalf("initialize 2025-11-25 failed: %d %s", init2025.Code, init2025.Body.String())
	}
	if got := init2025.Header().Get("MCP-Protocol-Version"); got != "2025-11-25" {
		t.Fatalf("MCP-Protocol-Version header = %q, want 2025-11-25", got)
	}

	// DELETE /api/mcp -> 204, GET /api/mcp -> 405 with Allow: POST, DELETE.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/mcp", nil)
	delReq.Header.Set("Authorization", "Bearer "+alicePAT)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/mcp = %d, want 204", delRec.Code)
	}
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/mcp", nil))
	if getRec.Code != http.StatusMethodNotAllowed || !strings.Contains(getRec.Header().Get("Allow"), "DELETE") {
		t.Fatalf("GET /api/mcp = %d allow=%q", getRec.Code, getRec.Header().Get("Allow"))
	}

	// Notifications -> 202, resources/list & prompts/list -> 200 empty arrays.
	notifRec := mcpCall(t, mux, alicePAT, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	if notifRec.Code != http.StatusAccepted {
		t.Fatalf("notifications/initialized = %d, want 202", notifRec.Code)
	}
	resRec := mcpCall(t, mux, alicePAT, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "resources/list"})
	if resRec.Code != http.StatusOK || !strings.Contains(resRec.Body.String(), `"resources":[]`) {
		t.Fatalf("resources/list = %d %s", resRec.Code, resRec.Body.String())
	}
	promptsRec := mcpCall(t, mux, alicePAT, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "prompts/list"})
	if promptsRec.Code != http.StatusOK || !strings.Contains(promptsRec.Body.String(), `"prompts":[]`) {
		t.Fatalf("prompts/list = %d %s", promptsRec.Code, promptsRec.Body.String())
	}

	// Malformed JSON -> HTTP 400 and JSON-RPC -32700; unknown argument -> -32602.
	badJSONReq := httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader("{bad"))
	badJSONReq.Header.Set("Authorization", "Bearer "+alicePAT)
	badJSONRec := httptest.NewRecorder()
	mux.ServeHTTP(badJSONRec, badJSONReq)
	if badJSONRec.Code != http.StatusBadRequest || !strings.Contains(badJSONRec.Body.String(), "-32700") {
		t.Fatalf("bad JSON = %d %s", badJSONRec.Code, badJSONRec.Body.String())
	}
	badArgRec := mcpCall(t, mux, alicePAT, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params":  map[string]any{"name": "get_due_reviews", "arguments": map[string]any{"unknown_field": 1}},
	})
	if !strings.Contains(badArgRec.Body.String(), "-32602") {
		t.Fatalf("unknown arg should return -32602, got %s", badArgRec.Body.String())
	}

	// Verify all 10 tools are listed and the 3 new tools execute cleanly.
	toolsRec := mcpCall(t, mux, alicePAT, map[string]any{"jsonrpc": "2.0", "id": 5, "method": "tools/list"})
	for _, toolName := range []string{
		"list_course_maps", "get_course_map_gaps", "get_due_reviews", "get_learning_progress",
		"explain_concept_prerequisites", "get_study_plan", "get_concept_study_guide",
		"get_learning_profile", "get_weak_concepts", "get_learning_history",
	} {
		if !strings.Contains(toolsRec.Body.String(), `"`+toolName+`"`) {
			t.Fatalf("tools/list missing %q", toolName)
		}
	}

	profileRec := mcpCall(t, mux, alicePAT, map[string]any{
		"jsonrpc": "2.0", "id": 6, "method": "tools/call",
		"params": map[string]any{"name": "get_learning_profile", "arguments": map[string]any{}},
	})
	if profileRec.Code != http.StatusOK || strings.Contains(profileRec.Body.String(), `"isError":true`) || strings.Contains(profileRec.Body.String(), "password") {
		t.Fatalf("get_learning_profile failed or leaked fields: %s", profileRec.Body.String())
	}
	weakRec := mcpCall(t, mux, alicePAT, map[string]any{
		"jsonrpc": "2.0", "id": 7, "method": "tools/call",
		"params": map[string]any{"name": "get_weak_concepts", "arguments": map[string]any{"limit": 10}},
	})
	if weakRec.Code != http.StatusOK || strings.Contains(weakRec.Body.String(), `"isError":true`) {
		t.Fatalf("get_weak_concepts failed: %s", weakRec.Body.String())
	}
	histRec := mcpCall(t, mux, alicePAT, map[string]any{
		"jsonrpc": "2.0", "id": 8, "method": "tools/call",
		"params": map[string]any{"name": "get_learning_history", "arguments": map[string]any{"limit": 10}},
	})
	if histRec.Code != http.StatusOK || strings.Contains(histRec.Body.String(), `"isError":true`) {
		t.Fatalf("get_learning_history failed: %s", histRec.Body.String())
	}

	// Verify get_study_plan never leaks a raw *float64 pointer when a deadline is set.
	pSrv := plannerServer(t)
	pStudent, err := pSrv.repo.CreateStudent("PlanLearner")
	if err != nil {
		t.Fatalf("create plan learner: %v", err)
	}
	if _, err := pSrv.eng.SavePlan(pStudent.ID, firstDestination(t), 50, 30, 0); err != nil {
		t.Fatalf("SavePlan: %v", err)
	}
	planOut := pSrv.mcpGetStudyPlan(pStudent.ID, "", time.Now().UTC())
	planRaw, _ := json.Marshal(planOut)
	if strings.Contains(string(planRaw), "%!d") || strings.Contains(string(planRaw), "0x") || !strings.Contains(string(planRaw), "XP remaining") {
		t.Fatalf("get_study_plan leaked pointer or failed: %s", string(planRaw))
	}

	// Cross-tenant Course Mapper isolation: Bob uploads a syllabus; Alice cannot read it.
	bobUp := uploadNamedCourseMapperDoc(t, mux, bobJWT, "bob-course.md", []byte("# BOB 301\n- Eigenvalues\n"))
	if bobUp.Code != http.StatusOK {
		t.Fatalf("bob upload = %d: %s", bobUp.Code, bobUp.Body.String())
	}
	var bobMap struct {
		Map struct {
			ID string `json:"id"`
		} `json:"map"`
	}
	_ = json.Unmarshal(bobUp.Body.Bytes(), &bobMap)

	aliceReadsBob := mcpCall(t, mux, alicePAT, map[string]any{
		"jsonrpc": "2.0", "id": 10, "method": "tools/call",
		"params": map[string]any{"name": "get_course_map_gaps", "arguments": map[string]any{"map_id": bobMap.Map.ID}},
	})
	if !strings.Contains(aliceReadsBob.Body.String(), `"isError":true`) || !strings.Contains(aliceReadsBob.Body.String(), "not found") {
		t.Fatalf("Alice read Bob's course map! body=%s", aliceReadsBob.Body.String())
	}
	// Sanity check: Bob CAN read his own course map.
	bobReadsBob := mcpCall(t, mux, bobPAT, map[string]any{
		"jsonrpc": "2.0", "id": 11, "method": "tools/call",
		"params": map[string]any{"name": "get_course_map_gaps", "arguments": map[string]any{"map_id": bobMap.Map.ID}},
	})
	if strings.Contains(bobReadsBob.Body.String(), `"isError":true`) || !strings.Contains(bobReadsBob.Body.String(), bobMap.Map.ID) {
		t.Fatalf("Bob failed to read own course map: %s", bobReadsBob.Body.String())
	}

	// OAuth 2.1 RFC 8707 resource validation, RFC 7636 PKCE validation, RFC 7009 revocation and CORS separation.
	redirectURI := "https://chatgpt.com/connector_platform_oauth_redirect"
	regReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/register", strings.NewReader(`{"client_name":"ChatGPT","redirect_uris":["`+redirectURI+`"]}`))
	regReq.Header.Set("Origin", "https://inspector.modelcontextprotocol.io")
	regRec := httptest.NewRecorder()
	mux.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated || regRec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("DCR CORS/status = %d origin=%q", regRec.Code, regRec.Header().Get("Access-Control-Allow-Origin"))
	}
	var regOut struct {
		ClientID string `json:"client_id"`
	}
	_ = json.Unmarshal(regRec.Body.Bytes(), &regOut)

	// /api/mcp/oauth/authorize must NOT allow arbitrary foreign origins via CORS.
	evilOpt := httptest.NewRequest(http.MethodOptions, "/api/mcp/oauth/authorize", nil)
	evilOpt.Header.Set("Origin", "https://evil.example")
	evilOptRec := httptest.NewRecorder()
	mux.ServeHTTP(evilOptRec, evilOpt)
	if evilOptRec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("authorize leaked CORS to foreign origin: %q", evilOptRec.Header().Get("Access-Control-Allow-Origin"))
	}

	// Mismatched RFC 8707 resource indicator is rejected with invalid_target.
	verifier := "abcdefghijklmnopqrstuvwxyz0123456789-pkce-verifier"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	badResBody, _ := json.Marshal(map[string]any{
		"client_id":             regOut.ClientID,
		"redirect_uri":          redirectURI,
		"state":                 "s1",
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
		"scope":                 "read:study",
		"resource":              "https://evil.example/api/mcp",
		"approve":               true,
	})
	badResReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/authorize", bytes.NewReader(badResBody))
	badResReq.Header.Set("Authorization", "Bearer "+aliceJWT)
	badResRec := httptest.NewRecorder()
	mux.ServeHTTP(badResRec, badResReq)
	if badResRec.Code != http.StatusBadRequest || !strings.Contains(badResRec.Body.String(), "invalid_target") {
		t.Fatalf("mismatched resource = %d %s", badResRec.Code, badResRec.Body.String())
	}

	// Matching resource succeeds, token exchange works, and RFC 7009 revoke invalidates immediately.
	okResBody, _ := json.Marshal(map[string]any{
		"client_id":             regOut.ClientID,
		"redirect_uri":          redirectURI,
		"state":                 "s2",
		"code_challenge":        challenge,
		"code_challenge_method": "S256",
		"scope":                 "read:study",
		"resource":              "https://example.com/api/mcp",
		"approve":               true,
	})
	okResReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/authorize", bytes.NewReader(okResBody))
	okResReq.Header.Set("Authorization", "Bearer "+aliceJWT)
	okResRec := httptest.NewRecorder()
	mux.ServeHTTP(okResRec, okResReq)
	if okResRec.Code != http.StatusOK {
		t.Fatalf("matching resource authorize = %d %s", okResRec.Code, okResRec.Body.String())
	}
	var okAuthOut struct {
		RedirectURL string `json:"redirect_url"`
	}
	_ = json.Unmarshal(okResRec.Body.Bytes(), &okAuthOut)
	parsedRedir, _ := url.Parse(okAuthOut.RedirectURL)
	code := parsedRedir.Query().Get("code")

	tokForm := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {regOut.ClientID},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
		"resource":      {"https://example.com/api/mcp"},
	}
	tokReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(tokForm.Encode()))
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokRec := httptest.NewRecorder()
	mux.ServeHTTP(tokRec, tokReq)
	if tokRec.Code != http.StatusOK {
		t.Fatalf("token exchange with resource = %d %s", tokRec.Code, tokRec.Body.String())
	}
	var tokOut struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tokOut)

	// Revoke via RFC 7009 endpoint and verify /api/mcp immediately rejects it.
	revForm := url.Values{"token": {tokOut.AccessToken}}
	revReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/revoke", strings.NewReader(revForm.Encode()))
	revReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	revRec := httptest.NewRecorder()
	mux.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("RFC 7009 revoke = %d %s", revRec.Code, revRec.Body.String())
	}
	afterRev := mcpCall(t, mux, tokOut.AccessToken, map[string]any{"jsonrpc": "2.0", "id": 12, "method": "ping"})
	if afterRev.Code != http.StatusUnauthorized || !strings.Contains(afterRev.Header().Get("WWW-Authenticate"), "invalid_token") {
		t.Fatalf("revoked OAuth token should return 401 invalid_token, got %d header=%q", afterRev.Code, afterRev.Header().Get("WWW-Authenticate"))
	}
}

func TestMCPOAuthConfidentialClientRefreshAndDiscovery(t *testing.T) {
	_, mux, _, aliceJWT, _ := courseMapperServer(t)

	// Verify OIDC and path-inserted OAuth metadata discovery endpoints.
	for _, path := range []string{
		"/.well-known/oauth-authorization-server",
		"/.well-known/oauth-authorization-server/api/mcp",
		"/.well-known/openid-configuration",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", path, rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		for _, want := range []string{`"client_secret_post"`, `"client_secret_basic"`, `"refresh_token"`, `"authorization_response_iss_parameter_supported":true`} {
			if !strings.Contains(body, want) {
				t.Fatalf("%s missing %s: %s", path, want, body)
			}
		}
	}

	// Simulate Gemini registering 6 Google redirect URIs with client_secret_post and refresh_token.
	redirectURIs := []string{
		"https://oauth-redirect.googleusercontent.com/r/user_bound_custom-mcp-prod-1",
		"https://oauth-redirect-sandbox.googleusercontent.com/r/user_bound_custom-mcp-sbx-1",
		"https://oauth-redirect.googleusercontent.com/r/user_bound_custom-mcp-prod-2",
		"https://oauth-redirect-sandbox.googleusercontent.com/r/user_bound_custom-mcp-sbx-2",
		"https://vertexaisearch.cloud.google.com/oauth-redirect",
		"https://gemini.google.com/oauth-redirect",
	}
	regPayload, _ := json.Marshal(map[string]any{
		"client_name":                "Google Gemini",
		"redirect_uris":              redirectURIs,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "client_secret_post",
	})
	regReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/register", bytes.NewReader(regPayload))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	mux.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("confidential DCR = %d %s", regRec.Code, regRec.Body.String())
	}
	var regOut struct {
		ClientID                string   `json:"client_id"`
		ClientSecret            string   `json:"client_secret"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
		GrantTypes              []string `json:"grant_types"`
	}
	if err := json.Unmarshal(regRec.Body.Bytes(), &regOut); err != nil {
		t.Fatalf("decode DCR response: %v", err)
	}
	if !strings.HasPrefix(regOut.ClientID, "mth_cli_") || !strings.HasPrefix(regOut.ClientSecret, "mth_sec_") {
		t.Fatalf("unexpected credentials: id=%q secret=%q", regOut.ClientID, regOut.ClientSecret)
	}
	if len(regOut.ClientID) > 512 {
		t.Fatalf("compressed client_id too long (%d chars): %q", len(regOut.ClientID), regOut.ClientID)
	}
	if regOut.TokenEndpointAuthMethod != "client_secret_post" || !containsString(regOut.GrantTypes, "refresh_token") {
		t.Fatalf("unexpected DCR metadata: auth=%q grants=%v", regOut.TokenEndpointAuthMethod, regOut.GrantTypes)
	}

	// Issue an authorization code and verify RFC 9207 iss parameter in redirect_url.
	verifier := "gemini-pkce-verifier-0123456789abcdefghijklmnopqrstuvwxyz"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	issueCode := func() string {
		t.Helper()
		authBody, _ := json.Marshal(map[string]any{
			"client_id":             regOut.ClientID,
			"redirect_uri":          redirectURIs[0],
			"state":                 "gem-state-1",
			"code_challenge":        challenge,
			"code_challenge_method": "S256",
			"scope":                 "read:study",
			"approve":               true,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/authorize", bytes.NewReader(authBody))
		req.Header.Set("Authorization", "Bearer "+aliceJWT)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("authorize = %d %s", rec.Code, rec.Body.String())
		}
		var out struct {
			RedirectURL string `json:"redirect_url"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		u, err := url.Parse(out.RedirectURL)
		if err != nil {
			t.Fatalf("parse redirect_url: %v", err)
		}
		if u.Query().Get("iss") != "https://example.com" {
			t.Fatalf("RFC 9207 iss = %q, want https://example.com", u.Query().Get("iss"))
		}
		return u.Query().Get("code")
	}

	// Wrong client_secret must be rejected with 401 invalid_client.
	badForm := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {issueCode()},
		"client_id":     {regOut.ClientID},
		"client_secret": {"mth_sec_wrong"},
		"redirect_uri":  {redirectURIs[0]},
		"code_verifier": {verifier},
	}
	badTokReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(badForm.Encode()))
	badTokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badTokRec := httptest.NewRecorder()
	mux.ServeHTTP(badTokRec, badTokReq)
	if badTokRec.Code != http.StatusUnauthorized || !strings.Contains(badTokRec.Body.String(), "invalid_client") {
		t.Fatalf("wrong client_secret = %d %s, want 401 invalid_client", badTokRec.Code, badTokRec.Body.String())
	}

	// Valid client_secret_post exchange succeeds and returns access_token + refresh_token.
	tokForm := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {issueCode()},
		"client_id":     {regOut.ClientID},
		"client_secret": {regOut.ClientSecret},
		"redirect_uri":  {redirectURIs[0]},
		"code_verifier": {verifier},
	}
	tokReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(tokForm.Encode()))
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokRec := httptest.NewRecorder()
	mux.ServeHTTP(tokRec, tokReq)
	if tokRec.Code != http.StatusOK {
		t.Fatalf("confidential token exchange = %d %s", tokRec.Code, tokRec.Body.String())
	}
	var tokOut struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tokOut)
	if !strings.HasPrefix(tokOut.AccessToken, "mth_pat_") || !strings.HasPrefix(tokOut.RefreshToken, "mth_rft_") {
		t.Fatalf("unexpected token response: %+v", tokOut)
	}

	// Refresh via HTTP Basic Auth (client_secret_basic) rotates both access and refresh tokens.
	refForm := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {tokOut.RefreshToken},
	}
	refReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(refForm.Encode()))
	refReq.SetBasicAuth(regOut.ClientID, regOut.ClientSecret)
	refReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	refRec := httptest.NewRecorder()
	mux.ServeHTTP(refRec, refReq)
	if refRec.Code != http.StatusOK {
		t.Fatalf("refresh_token exchange = %d %s", refRec.Code, refRec.Body.String())
	}
	var refOut struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(refRec.Body.Bytes(), &refOut)
	if refOut.AccessToken == "" || refOut.AccessToken == tokOut.AccessToken {
		t.Fatalf("refresh did not rotate access token: old=%q new=%q", tokOut.AccessToken, refOut.AccessToken)
	}

	// Old access token and old refresh token must both be rejected after rotation.
	if oldCall := mcpCall(t, mux, tokOut.AccessToken, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); oldCall.Code != http.StatusUnauthorized {
		t.Fatalf("rotated-out access token still worked: %d", oldCall.Code)
	}
	replayRefReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/token", strings.NewReader(refForm.Encode()))
	replayRefReq.SetBasicAuth(regOut.ClientID, regOut.ClientSecret)
	replayRefReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	replayRefRec := httptest.NewRecorder()
	mux.ServeHTTP(replayRefRec, replayRefReq)
	if replayRefRec.Code != http.StatusBadRequest {
		t.Fatalf("replayed refresh token = %d %s, want 400", replayRefRec.Code, replayRefRec.Body.String())
	}

	// New access token works on /api/mcp, and revoking via the new refresh_token invalidates it.
	if newCall := mcpCall(t, mux, refOut.AccessToken, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"}); newCall.Code != http.StatusOK {
		t.Fatalf("rotated access token failed on /api/mcp: %d %s", newCall.Code, newCall.Body.String())
	}
	revReq := httptest.NewRequest(http.MethodPost, "/api/mcp/oauth/revoke", strings.NewReader(url.Values{"token": {refOut.RefreshToken}}.Encode()))
	revReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	revRec := httptest.NewRecorder()
	mux.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("revoke refresh_token = %d %s", revRec.Code, revRec.Body.String())
	}
	if afterRev := mcpCall(t, mux, refOut.AccessToken, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "ping"}); afterRev.Code != http.StatusUnauthorized {
		t.Fatalf("access token still worked after revoking its refresh token: %d", afterRev.Code)
	}

	// Verify cross-client compatibility edge cases: desktop schemes (Cursor/VS Code),
	// offline_access scope (OpenAI/Claude refresh flows) and bare-origin resource indicator.
	for _, uri := range []string{
		"https://claude.ai/api/mcp/auth_callback",
		"https://claude.com/api/mcp/auth_callback",
		"https://chatgpt.com/connector_platform_oauth_redirect",
		"cursor://anysphere.cursor-mcp/oauth/callback",
		"vscode://ms-vscode.mcp/auth-callback",
		"trae://auth/mcp/callback",
		"cherrystudio://oauth/callback",
		"http://127.0.0.1:43123/callback",
	} {
		if !validMCPRedirectURI(uri) {
			t.Fatalf("expected redirect URI %q to be allowed", uri)
		}
	}
	for _, bad := range []string{"javascript:alert(1)", "http://evil.example/cb", "file:///etc/passwd"} {
		if validMCPRedirectURI(bad) {
			t.Fatalf("expected unsafe redirect URI %q to be rejected", bad)
		}
	}
	if scope, ok := normalizeMCPOAuthScope("offline_access"); !ok || scope != mcpOAuthScopeReadStudy {
		t.Fatalf("offline_access scope = (%q, %v), want (%q, true)", scope, ok, mcpOAuthScopeReadStudy)
	}
	if _, ok := normalizeMCPOAuthScope("read:study write:progress"); ok {
		t.Fatalf("write scope must still be rejected")
	}
	baseReq := httptest.NewRequest(http.MethodPost, "https://example.com/api/mcp/oauth/token", nil)
	if !validMCPResourceIndicator(baseReq, "https://example.com") || !validMCPResourceIndicator(baseReq, "https://example.com/api/mcp") {
		t.Fatalf("expected origin and /api/mcp resource indicators to be accepted")
	}
	if validMCPResourceIndicator(baseReq, "https://evil.example/api/mcp") {
		t.Fatalf("foreign resource indicator must be rejected")
	}
}
