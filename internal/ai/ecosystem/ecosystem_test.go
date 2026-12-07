package ecosystem

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
)

func TestRegistryCoversAllThreePriorities(t *testing.T) {
	all := AllManifests()
	if len(all) < 30 {
		t.Fatalf("expected at least 30 registered providers, got %d", len(all))
	}
	required := []string{
		"openrouter", "deepseek", "gemini", "openai", "anthropic",
		"mistral", "groq", "together", "fireworks", "xai",
		"qwen", "zai", "minimax", "moonshot", "qianfan", "tencent",
		"cohere", "nvidia_nim", "cerebras", "deepinfra", "novita",
		"siliconflow", "huggingface", "replicate",
		"litellm", "ollama", "lmstudio", "vllm", "sglang", "custom_openai",
	}
	for _, id := range required {
		m, ok := Lookup(id)
		if !ok {
			t.Errorf("missing required provider %q", id)
			continue
		}
		if len(m.ConnectionTypes) == 0 || m.BillingNote == "" || m.PrivacyNote == "" {
			t.Errorf("provider %q missing required disclosure metadata", id)
		}
	}
}

func TestSSRFValidationBlocksPrivateAndMetadataIPs(t *testing.T) {
	blocked := []string{
		"http://api.example.com/v1",
		"https://169.254.169.254/latest/meta-data",
		"https://10.0.0.5/v1",
		"https://192.168.1.10/v1",
		"https://127.0.0.1:11434/v1",
		"https://user:pass@api.example.com/v1",
		"http://localhost:11434/v1",
	}
	for _, raw := range blocked {
		if _, err := ai.ValidateEndpointURL(raw, false); err == nil {
			t.Errorf("expected SSRF validation error for %q when allowLocal=false", raw)
		}
	}
	// Remote HTTPS passes validation.
	if got, err := ai.ValidateEndpointURL("https://gateway.example.edu/v1/", false); err != nil || got != "https://gateway.example.edu/v1" {
		t.Fatalf("expected valid remote HTTPS URL, got=%q err=%v", got, err)
	}
	// Localhost HTTP allowed ONLY when allowLocal=true.
	if got, err := ai.ValidateEndpointURL("http://localhost:11434/v1", true); err != nil || got != "http://localhost:11434/v1" {
		t.Fatalf("expected valid local URL with allowLocal=true, got=%q err=%v", got, err)
	}
}

func TestOpenRouterRichModelDiscoveryAndReplicateAdapter(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/models":
			if r.Header.Get("HTTP-Referer") != "https://mathua.org" {
				t.Errorf("expected OpenRouter HTTP-Referer header")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":                   "anthropic/claude-sonnet-4",
						"name":                 "Claude Sonnet 4",
						"context_length":       200000,
						"supported_parameters": []string{"tools", "structured_outputs", "reasoning"},
						"architecture":         map[string]any{"input_modalities": []string{"text", "image"}, "output_modalities": []string{"text"}},
						"pricing":              map[string]string{"prompt": "0.000003", "completion": "0.000015"},
					},
				},
			})
		case "/models/meta/llama-3/predictions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "succeeded",
				"output": []string{"Hello ", "from Replicate"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	orManifest, _ := Lookup("openrouter")
	res := DiscoverModels(context.Background(), orManifest, ts.URL, "sk-or-test", ts.Client())
	if res.Source != "live_discovery" || len(res.Models) != 1 {
		t.Fatalf("unexpected OpenRouter discovery: %+v", res)
	}
	m := res.Models[0]
	if m.UnderlyingProvider != "anthropic" || m.ContextWindow != 200000 || !m.SupportsVision || !m.SupportsTools || !m.SupportsReasoning || m.PricingInputPer1M == nil || *m.PricingInputPer1M != 3.0 {
		t.Fatalf("unexpected OpenRouter metadata: %+v", m)
	}

	repManifest, _ := Lookup("replicate")
	prov, err := BuildProvider(repManifest, ts.URL, "r8_test", "meta/llama-3", ts.Client())
	if err != nil {
		t.Fatalf("BuildProvider replicate: %v", err)
	}
	out, err := prov.Chat(context.Background(), ai.Request{
		Messages: []ai.Message{{Role: ai.RoleUser, Content: "Hi"}},
	})
	if err != nil || out.Text != "Hello from Replicate" {
		t.Fatalf("unexpected replicate reply: out=%+v err=%v", out, err)
	}
}
