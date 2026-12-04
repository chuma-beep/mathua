package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
