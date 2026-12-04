package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/storage"
)

func newBYOKTestServer(t *testing.T) (*Server, *http.ServeMux, *storage.SQLiteStore, string, string, string) {
	t.Helper()
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	key := bytes.Repeat([]byte{0x42}, 32)
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: key})
	if err != nil {
		t.Fatalf("NewStaticKeyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		t.Fatalf("NewVault: %v", err)
	}
	mgr, err := integrations.NewManager(nil, store.OAuthStates(), vault)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	s, mux, _, aliceToken, aliceID := courseMapperServerOn(t, store, "alicebyok", "Engine!n1",
		WithIntegrations(mgr, true),
		WithCredentialVault(vault),
	)
	bobToken, _, err := s.auth.Signup("Bob BYOK", "bobbyok", "Engine!n1")
	if err != nil {
		t.Fatalf("signup bob: %v", err)
	}
	return s, mux, store, aliceToken, aliceID, bobToken
}

func TestBYOKCRUDAndIsolation(t *testing.T) {
	_, mux, store, aliceToken, aliceID, bobToken := newBYOKTestServer(t)

	// Config advertises byok_enabled=true.
	cfgRec := httptest.NewRecorder()
	mux.ServeHTTP(cfgRec, httptest.NewRequest(http.MethodGet, "/api/config", nil))
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("GET /api/config status = %d", cfgRec.Code)
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRec.Body.Bytes(), &cfg)
	if cfg["byok_enabled"] != true {
		t.Fatalf("byok_enabled = %v, want true", cfg["byok_enabled"])
	}

	// Reject unknown provider and invalid key.
	badProv := httptest.NewRequest(http.MethodPut, "/api/byok/unknown", strings.NewReader(`{"api_key":"sk-12345678901234"}`))
	badProv.Header.Set("Authorization", "Bearer "+aliceToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, badProv)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown provider status = %d, want 404", rec.Code)
	}

	badKey := httptest.NewRequest(http.MethodPut, "/api/byok/openai", strings.NewReader(`{"api_key":"short key"}`))
	badKey.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, badKey)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad key status = %d, want 400", rec.Code)
	}

	// Alice saves an OpenAI key.
	secret := "sk-live-secret-9876543210abcd"
	putReq := httptest.NewRequest(http.MethodPut, "/api/byok/openai", strings.NewReader(`{"api_key":"`+secret+`","model":"gpt-4o"}`))
	putReq.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, putReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/byok/openai status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("PUT response leaked plaintext api key")
	}

	// Raw DB records must not contain plaintext secret.
	recs, err := store.Credentials().List(context.Background(), aliceID)
	if err != nil || len(recs) != 1 {
		t.Fatalf("expected 1 stored credential, got %d (err=%v)", len(recs), err)
	}
	if bytes.Contains(recs[0].Sealed.Ciphertext, []byte(secret)) {
		t.Fatalf("stored ciphertext contains plaintext key")
	}

	// OAuth /api/integrations must not list byok:* credentials.
	intReq := httptest.NewRequest(http.MethodGet, "/api/integrations", nil)
	intReq.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, intReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/integrations status = %d", rec.Code)
	}
	var intResp struct {
		Connections []any `json:"connections"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &intResp)
	if len(intResp.Connections) != 0 {
		t.Fatalf("integrations list leaked BYOK records: %+v", intResp.Connections)
	}

	// Alice lists her saved key metadata (hint only, no plaintext).
	listReq := httptest.NewRequest(http.MethodGet, "/api/byok", nil)
	listReq.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, listReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/byok status = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("GET /api/byok leaked plaintext secret")
	}
	var listResp struct {
		Enabled bool              `json:"enabled"`
		Keys    []byokKeyMetadata `json:"keys"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listResp)
	if !listResp.Enabled || len(listResp.Keys) != 1 || listResp.Keys[0].Provider != "openai" || listResp.Keys[0].Model != "gpt-4o" || listResp.Keys[0].KeyHint != "sk-...abcd" {
		t.Fatalf("unexpected BYOK list: %+v", listResp)
	}

	// Bob sees zero keys.
	bobList := httptest.NewRequest(http.MethodGet, "/api/byok", nil)
	bobList.Header.Set("Authorization", "Bearer "+bobToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, bobList)
	var bobResp struct {
		Keys []byokKeyMetadata `json:"keys"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &bobResp)
	if len(bobResp.Keys) != 0 {
		t.Fatalf("bob saw alice keys: %+v", bobResp.Keys)
	}

	// Alice deletes her key.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/byok/openai", nil)
	delReq.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, delReq)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/byok/openai status = %d, want 204", rec.Code)
	}

	listReq2 := httptest.NewRequest(http.MethodGet, "/api/byok", nil)
	listReq2.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, listReq2)
	_ = json.Unmarshal(rec.Body.Bytes(), &listResp)
	if len(listResp.Keys) != 0 {
		t.Fatalf("expected 0 keys after delete, got %+v", listResp.Keys)
	}
}

func TestBYOKAnthropicChainUsedWhenServerChainAbsent(t *testing.T) {
	s, mux, _, aliceToken, aliceID, _ := newBYOKTestServer(t)

	var receivedKey, receivedModel string
	mockAnthropic := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedKey = r.Header.Get("x-api-key")
		var body struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		receivedModel = body.Model
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model":"claude-3-5-haiku-latest",
			"stop_reason":"end_turn",
			"content":[{"type":"text","text":"{\"ok\":true}"}],
			"usage":{"input_tokens":8,"output_tokens":4}
		}`))
	}))
	defer mockAnthropic.Close()
	s.byokBaseURLs = map[string]string{"anthropic": mockAnthropic.URL}

	// Save Anthropic key via API.
	apiKey := "sk-ant-api03-testkey99887766"
	putReq := httptest.NewRequest(http.MethodPut, "/api/byok/anthropic", strings.NewReader(`{"api_key":"`+apiKey+`","model":"claude-3-5-haiku-latest"}`))
	putReq.Header.Set("Authorization", "Bearer "+aliceToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, putReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/byok/anthropic status = %d body=%s", rec.Code, rec.Body.String())
	}

	chain, isBYOK := s.aiChainForStudent(context.Background(), aliceID)
	if !isBYOK || chain == nil || !chain.Enabled() {
		t.Fatalf("expected active BYOK chain for alice, got isBYOK=%v chain=%v", isBYOK, chain)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := chain.Complete(ctx, ai.DataPseudonymous, ai.Request{
		Messages:  []ai.Message{{Role: ai.RoleUser, Content: "hello"}},
		MaxTokens: 64,
	})
	if err != nil {
		t.Fatalf("BYOK Complete: %v", err)
	}
	if receivedKey != apiKey {
		t.Errorf("provider received x-api-key=%q, want %q", receivedKey, apiKey)
	}
	if receivedModel != "claude-3-5-haiku-latest" {
		t.Errorf("provider received model=%q", receivedModel)
	}
	if res.Response.Text != `{"ok":true}` {
		t.Errorf("unexpected response text: %q", res.Response.Text)
	}
}


func TestBYOKGeminiAndOpenRouterCatalogAndRouting(t *testing.T) {
	s, mux, _, aliceToken, aliceID, _ := newBYOKTestServer(t)

	var gotAuth, gotModel string
	mockGemini := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model":"gemini-2.5-flash",
			"choices":[{"message":{"role":"assistant","content":"{\"ok\":true}"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":5,"completion_tokens":3}
		}`))
	}))
	defer mockGemini.Close()
	s.byokBaseURLs = map[string]string{"gemini": mockGemini.URL}

	// Verify catalog lists all 8 providers.
	listRec := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/byok", nil)
	listReq.Header.Set("Authorization", "Bearer "+aliceToken)
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/byok status = %d", listRec.Code)
	}
	for _, want := range []string{"gemini", "openai", "anthropic", "openrouter", "deepseek", "groq", "mistral", "xai"} {
		if !strings.Contains(listRec.Body.String(), `"`+want+`"`) {
			t.Errorf("BYOK catalog missing provider %q", want)
		}
	}

	// Save a Gemini key and verify completion routes through the OpenAI-compatible endpoint.
	gemKey := "AIzaSyTestGeminiKey123456"
	putReq := httptest.NewRequest(http.MethodPut, "/api/byok/gemini", strings.NewReader(`{"api_key":"`+gemKey+`"}`))
	putReq.Header.Set("Authorization", "Bearer "+aliceToken)
	putRec := httptest.NewRecorder()
	mux.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /api/byok/gemini status = %d body=%s", putRec.Code, putRec.Body.String())
	}

	chain, isBYOK := s.aiChainForStudent(context.Background(), aliceID)
	if !isBYOK || chain == nil || !chain.Enabled() {
		t.Fatalf("expected active Gemini BYOK chain")
	}
	res, err := chain.Complete(context.Background(), ai.DataPseudonymous, ai.Request{
		Messages:  []ai.Message{{Role: ai.RoleUser, Content: "hi"}},
		MaxTokens: 32,
	})
	if err != nil {
		t.Fatalf("Gemini BYOK Complete: %v", err)
	}
	if gotAuth != "Bearer "+gemKey || gotModel != "gemini-2.5-flash" || res.Response.Text != `{"ok":true}` {
		t.Fatalf("unexpected Gemini BYOK call: auth=%q model=%q text=%q", gotAuth, gotModel, res.Response.Text)
	}
}
