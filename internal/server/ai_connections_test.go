package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestAIConnectionsMultiAccountNoSilentFallbackAndAttribution(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	s, mux, _, aliceToken, aliceID := courseMapperServerOn(t, store, "aliceai", "Engine!n1")
	bobToken, bobUser, err := s.auth.Signup("Bob AI", "bobai", "Engine!n1")
	if err != nil {
		t.Fatalf("signup bob: %v", err)
	}
	key := bytes.Repeat([]byte{0x42}, 32)
	kr, err := credentials.NewStaticKeyring(1, map[int][]byte{1: key})
	if err != nil {
		t.Fatalf("NewStaticKeyring: %v", err)
	}
	vault, err := credentials.NewVault(kr, store.Credentials())
	if err != nil {
		t.Fatalf("NewVault: %v", err)
	}
	s.credVault = vault

	// Connecting a provider is the Plus integrations capability, so both
	// learners are paid. The assertions below are about routing and tenant
	// isolation, not about plan.
	seedPremium(t, store, aliceID)
	seedPremium(t, store, bobUser.ID)

	// Stub two providers: deepseek (fails with 503) and openrouter (succeeds with underlying provider attribution).
	deepseekCalls := 0
	openrouterCalls := 0
	dsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "deepseek-chat"}}})
			return
		}
		deepseekCalls++
		http.Error(w, `{"error":{"message":"overloaded"}}`, http.StatusServiceUnavailable)
	}))
	defer dsSrv.Close()

	orSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "google/gemini-2.5-flash"}}})
			return
		}
		openrouterCalls++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":    "google/gemini-2.5-flash",
			"provider": "Google",
			"choices":  []map[string]any{{"message": map[string]string{"role": "assistant", "content": "Hello from OpenRouter"}, "finish_reason": "stop"}},
			"usage":    map[string]any{"prompt_tokens": 100, "completion_tokens": 50},
		})
	}))
	defer orSrv.Close()

	s.byokBaseURLs = map[string]string{
		"deepseek":   dsSrv.URL,
		"openrouter": orSrv.URL,
	}

	doReq := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		return rr
	}

	// 1. Public providers registry returns all 30 providers.
	rr := doReq(http.MethodGet, "/api/ai/providers", "", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/ai/providers status=%d", rr.Code)
	}

	// 2. Alice connects DeepSeek (primary) and OpenRouter (secondary).
	rr = doReq(http.MethodPost, "/api/ai/connections", aliceToken, `{"provider_id":"deepseek","label":"My DeepSeek","api_key":"sk-deepseek-test-123456","default_model":"deepseek-chat","set_as_default":true}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("create deepseek status=%d body=%s", rr.Code, rr.Body.String())
	}
	var dsConn aiConnectionView
	_ = json.Unmarshal(rr.Body.Bytes(), &dsConn)

	rr = doReq(http.MethodPost, "/api/ai/connections", aliceToken, `{"provider_id":"openrouter","label":"My OpenRouter","api_key":"sk-or-test-123456","default_model":"google/gemini-2.5-flash"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("create openrouter status=%d body=%s", rr.Code, rr.Body.String())
	}
	var orConn aiConnectionView
	_ = json.Unmarshal(rr.Body.Bytes(), &orConn)

	// 3. Test connection + model discovery work and Bob is blocked (404) from Alice's connection.
	rr = doReq(http.MethodPost, "/api/ai/connections/"+orConn.ID+"/test", aliceToken, "")
	if rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"ok":true`)) {
		t.Fatalf("test openrouter failed: %d %s", rr.Code, rr.Body.String())
	}
	rr = doReq(http.MethodGet, "/api/ai/connections/"+orConn.ID+"/models", bobToken, "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for Bob accessing Alice models, got %d", rr.Code)
	}

	// 4. NO SILENT SUBSTITUTION: With explicit fallback OFF (default), failing DeepSeek must NOT call OpenRouter!
	res := s.routeAIForStudent(context.Background(), aliceID, "socratic_tutor", ai.Request{
		Messages: []ai.Message{{Role: ai.RoleUser, Content: "Hi"}},
	})
	if res.Err == nil || deepseekCalls != 1 || openrouterCalls != 0 {
		t.Fatalf("silent substitution occurred! err=%v dsCalls=%d orCalls=%d", res.Err, deepseekCalls, openrouterCalls)
	}

	// 5. Enabling fallback WITHOUT explicit consent is rejected (400).
	rr = doReq(http.MethodPut, "/api/ai/routing", aliceToken, `{"default_connection_id":"`+dsConn.ID+`","explicit_fallback_enabled":true,"fallback_connection_ids":["`+orConn.ID+`"]}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without ack_fallback_consent, got %d", rr.Code)
	}

	// 6. Enabling fallback WITH explicit consent succeeds and falls over cleanly with attribution + usage tracking!
	rr = doReq(http.MethodPut, "/api/ai/routing", aliceToken, `{"default_connection_id":"`+dsConn.ID+`","explicit_fallback_enabled":true,"ack_fallback_consent":true,"fallback_connection_ids":["`+orConn.ID+`"]}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("save consented fallback failed: %d %s", rr.Code, rr.Body.String())
	}
	res = s.routeAIForStudent(context.Background(), aliceID, "socratic_tutor", ai.Request{
		Messages: []ai.Message{{Role: ai.RoleUser, Content: "Hi"}},
	})
	if res.Err != nil || !res.FallbackUsed || res.ProviderID != "openrouter" || res.UnderlyingProvider != "Google" {
		t.Fatalf("expected attributed fallback to OpenRouter/Google, got %+v", res)
	}

	// 7. Usage endpoint attributes requests to Alice and zero to Bob.
	rr = doReq(http.MethodGet, "/api/ai/usage", aliceToken, "")
	if rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"Google"`)) {
		t.Fatalf("expected Google underlying_provider in Alice usage: %d %s", rr.Code, rr.Body.String())
	}
	rr = doReq(http.MethodGet, "/api/ai/usage", bobToken, "")
	if rr.Code != http.StatusOK || bytes.Contains(rr.Body.Bytes(), []byte(`"Google"`)) {
		t.Fatalf("Bob must not see Alice usage: %d %s", rr.Code, rr.Body.String())
	}

	// 7b. Floating /api/ai/assistant routes through Alice's connected provider
	// with personal BYOK attribution metadata.
	rr = doReq(http.MethodPost, "/api/ai/assistant", aliceToken, `{"message":"Explain derivatives intuitively"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("assistant BYOK call failed: %d %s", rr.Code, rr.Body.String())
	}
	var assistResp aiAssistantResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &assistResp); err != nil {
		t.Fatalf("decode assistant response: %v", err)
	}
	if !assistResp.UsingUserModel || assistResp.ProviderID != "openrouter" || assistResp.ProviderName != "OpenRouter" || assistResp.ModelID == "" {
		t.Fatalf("expected BYOK attribution on /api/ai/assistant, got %+v", assistResp)
	}

	// 8. Disposable guest accounts (ordinary UUIDs, not guest_ prefix) cannot connect AI providers.
	guestRR := doReq(http.MethodPost, "/api/auth/guest", "", `{"name":"Guest"}`)
	if guestRR.Code != http.StatusOK {
		t.Fatalf("create guest: %d %s", guestRR.Code, guestRR.Body.String())
	}
	var guestResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(guestRR.Body.Bytes(), &guestResp); err != nil || guestResp.Token == "" {
		t.Fatalf("decode guest token: %v %s", err, guestRR.Body.String())
	}
	rr = doReq(http.MethodPost, "/api/ai/connections", guestResp.Token, `{"provider_id":"deepseek","label":"Guest Key","api_key":"sk-guest-test-123456"}`)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for guest connecting AI provider, got %d: %s", rr.Code, rr.Body.String())
	}
}
