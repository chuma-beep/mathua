package ecosystem

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
)

const (
	maxDiscoveryBytes = 4 << 20
	discoveryTimeout  = 10 * time.Second
)

// DiscoveryResult returns the unified model catalogue for one connection, plus
// whether live discovery succeeded or fell back to the dated curated catalogue.
type DiscoveryResult struct {
	ProviderID string          `json:"provider_id"`
	Source     string          `json:"source"` // live_discovery | curated_fallback
	VerifiedAt string          `json:"verified_at"`
	Warning    string          `json:"warning,omitempty"`
	Models     []ModelMetadata `json:"models"`
}

// TestResult captures one connection verification attempt.
type TestResult struct {
	OK        bool   `json:"ok"`
	LatencyMS int    `json:"latency_ms"`
	Models    int    `json:"models_discovered,omitempty"`
	Error     string `json:"error,omitempty"`
	Message   string `json:"message,omitempty"`
}

// DiscoverModels queries the provider's live model-discovery API when supported
// and merges the result with Mathua's curated metadata, falling back cleanly
// when discovery is unsupported or unreachable.
func DiscoverModels(
	ctx context.Context,
	m ProviderManifest,
	baseURL string,
	apiKey string,
	httpClient *http.Client,
) DiscoveryResult {
	today := time.Now().UTC().Format("2006-01-02")
	fallback := DiscoveryResult{
		ProviderID: m.ID,
		Source:     "curated_fallback",
		VerifiedAt: CatalogueVerifiedDate,
		Models:     cloneModels(m.CuratedModels),
	}
	if !m.SupportsDiscovery || strings.TrimSpace(baseURL) == "" {
		return fallback
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: discoveryTimeout}
	}

	path := m.DiscoveryPath
	if path == "" {
		path = "/models"
	}
	endpoint := strings.TrimRight(baseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		fallback.Warning = "invalid discovery endpoint"
		return fallback
	}
	applyAuthHeaders(req, m, apiKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		fallback.Warning = fmt.Sprintf("live model discovery failed: %v", err)
		return fallback
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		fallback.Warning = fmt.Sprintf("live model discovery returned HTTP %d; showing curated catalogue", resp.StatusCode)
		return fallback
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxDiscoveryBytes))
	if err != nil {
		fallback.Warning = "could not read discovery response"
		return fallback
	}

	discovered := parseDiscoveredModels(m, raw, today)
	if len(discovered) == 0 {
		fallback.Warning = "provider returned no models; showing curated catalogue"
		return fallback
	}
	return DiscoveryResult{
		ProviderID: m.ID,
		Source:     "live_discovery",
		VerifiedAt: today,
		Models:     discovered,
	}
}

// TestConnection verifies credentials and reachability against the provider
// without mutating any learner state.
func TestConnection(
	ctx context.Context,
	m ProviderManifest,
	baseURL string,
	apiKey string,
	model string,
	httpClient *http.Client,
) TestResult {
	start := time.Now()
	if strings.TrimSpace(baseURL) == "" {
		return TestResult{OK: false, Error: "base URL is required for this provider"}
	}
	if m.RequiresAPIKey && strings.TrimSpace(apiKey) == "" {
		return TestResult{OK: false, Error: "API key is required for this provider"}
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: discoveryTimeout}
	}

	// Prefer zero-token discovery check when supported; fall back to a 1-token
	// completion test for providers without a discovery endpoint (e.g. MiniMax, Replicate).
	if m.SupportsDiscovery {
		path := m.DiscoveryPath
		if path == "" {
			path = "/models"
		}
		endpoint := strings.TrimRight(baseURL, "/") + path
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return TestResult{OK: false, Error: "invalid endpoint URL"}
		}
		applyAuthHeaders(req, m, apiKey)
		resp, err := httpClient.Do(req)
		if err != nil {
			return TestResult{OK: false, LatencyMS: int(time.Since(start).Milliseconds()), Error: err.Error()}
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxDiscoveryBytes))
		latency := int(time.Since(start).Milliseconds())
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return TestResult{OK: false, LatencyMS: latency, Error: fmt.Sprintf("authentication failed (HTTP %d): check your API key and account permissions", resp.StatusCode)}
		}
		if resp.StatusCode >= 400 {
			return TestResult{OK: false, LatencyMS: latency, Error: fmt.Sprintf("provider returned HTTP %d", resp.StatusCode)}
		}
		models := parseDiscoveredModels(m, raw, time.Now().UTC().Format("2006-01-02"))
		return TestResult{
			OK:        true,
			LatencyMS: latency,
			Models:    len(models),
			Message:   fmt.Sprintf("Connected to %s (%d models available)", m.Name, len(models)),
		}
	}

	// Micro-ping via the provider adapter for non-discovery providers.
	testModel := strings.TrimSpace(model)
	if testModel == "" {
		testModel = m.DefaultModel
	}
	prov, err := BuildProvider(m, baseURL, apiKey, testModel, httpClient)
	if err != nil {
		return TestResult{OK: false, Error: err.Error()}
	}
	_, err = prov.Chat(ctx, ai.Request{
		Model:     testModel,
		MaxTokens: 8,
		Messages:  []ai.Message{{Role: ai.RoleUser, Content: "Reply OK."}},
	})
	latency := int(time.Since(start).Milliseconds())
	if err != nil {
		return TestResult{OK: false, LatencyMS: latency, Error: err.Error()}
	}
	return TestResult{
		OK:        true,
		LatencyMS: latency,
		Message:   fmt.Sprintf("Connected to %s (%s)", m.Name, testModel),
	}
}

// BuildProvider constructs the appropriate ai.Provider adapter for a manifest.
func BuildProvider(m ProviderManifest, baseURL, apiKey, model string, httpClient *http.Client) (ai.Provider, error) {
	pol := ai.Policy{
		MaxClass:            ai.DataPseudonymous,
		ProductionPermitted: true,
		Retention:           ai.RetentionTemporary,
		Source:              "learner-connected " + m.Name,
	}
	caps := ai.Capabilities{JSON: true, Streaming: true}
	if strings.TrimSpace(model) == "" {
		model = m.DefaultModel
	}
	switch m.WireFormat {
	case "anthropic":
		return ai.NewAnthropicProvider(ai.AnthropicConfig{
			ID:           "ai-" + m.ID,
			BaseURL:      baseURL,
			APIKey:       apiKey,
			Model:        model,
			Policy:       pol,
			Capabilities: caps,
		})
	case "replicate":
		return ai.NewReplicateProvider(ai.ReplicateConfig{
			ID:           "ai-" + m.ID,
			BaseURL:      baseURL,
			APIKey:       apiKey,
			Model:        model,
			Policy:       pol,
			Capabilities: caps,
			HTTPClient:   httpClient,
		})
	default:
		return ai.NewOpenAIProvider(ai.OpenAIConfig{
			ID:           "ai-" + m.ID,
			BaseURL:      baseURL,
			APIKey:       apiKey,
			Model:        model,
			Policy:       pol,
			Capabilities: caps,
			ExtraHeaders: m.ExtraHeaders,
			HTTPClient:   httpClient,
		})
	}
}

func applyAuthHeaders(req *http.Request, m ProviderManifest, apiKey string) {
	req.Header.Set("Accept", "application/json")
	if m.WireFormat == "anthropic" {
		if apiKey != "" {
			req.Header.Set("x-api-key", apiKey)
		}
		req.Header.Set("anthropic-version", "2023-06-01")
	} else if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	for k, v := range m.ExtraHeaders {
		req.Header.Set(k, v)
	}
}

func parseDiscoveredModels(m ProviderManifest, raw []byte, verifiedAt string) []ModelMetadata {
	curatedByID := make(map[string]ModelMetadata, len(m.CuratedModels))
	for _, cm := range m.CuratedModels {
		curatedByID[cm.ModelID] = cm
	}

	// OpenAI / OpenRouter / Anthropic / Groq / Together / Fireworks / HF format: { data: [...] }
	var env struct {
		Data []struct {
			ID                  string   `json:"id"`
			Name                string   `json:"name"`
			DisplayName         string   `json:"display_name"`
			ContextLength       int      `json:"context_length"`
			MaxCompletionTokens int      `json:"max_completion_tokens"`
			SupportedParameters []string `json:"supported_parameters"`
			Architecture        struct {
				InputModalities  []string `json:"input_modalities"`
				OutputModalities []string `json:"output_modalities"`
			} `json:"architecture"`
			TopProvider struct {
				ContextLength       int `json:"context_length"`
				MaxCompletionTokens int `json:"max_completion_tokens"`
			} `json:"top_provider"`
			Pricing struct {
				Prompt     string `json:"prompt"`
				Completion string `json:"completion"`
			} `json:"pricing"`
		} `json:"data"`
		// Ollama native /api/tags fallback shape: { models: [{ name }] }
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil
	}

	out := make([]ModelMetadata, 0, len(env.Data)+len(env.Models))
	seen := make(map[string]bool)

	for _, item := range env.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true

		meta := ModelMetadata{
			Provider:           m.ID,
			ModelID:            id,
			DisplayName:        firstNonEmpty(item.DisplayName, item.Name, id),
			InputModalities:    []string{"text"},
			OutputModalities:   []string{"text"},
			SupportsStreaming:  true,
			AvailabilityStatus: "active",
			VerifiedAt:         verifiedAt,
			Source:             "live_discovery",
		}
		if m.ID == "openrouter" && strings.Contains(id, "/") {
			meta.UnderlyingProvider = strings.SplitN(id, "/", 2)[0]
		}
		if base, ok := curatedByID[id]; ok {
			meta.ContextWindow = base.ContextWindow
			meta.MaxOutputTokens = base.MaxOutputTokens
			meta.SupportsTools = base.SupportsTools
			meta.SupportsStructuredOutput = base.SupportsStructuredOutput
			meta.SupportsReasoning = base.SupportsReasoning
			meta.SupportsVision = base.SupportsVision
			meta.SupportsFiles = base.SupportsFiles
			meta.PricingInputPer1M = base.PricingInputPer1M
			meta.PricingOutputPer1M = base.PricingOutputPer1M
			meta.Currency = base.Currency
			meta.RegionRestrictions = base.RegionRestrictions
		}
		if item.ContextLength > 0 {
			meta.ContextWindow = item.ContextLength
		} else if item.TopProvider.ContextLength > 0 {
			meta.ContextWindow = item.TopProvider.ContextLength
		}
		if item.MaxCompletionTokens > 0 {
			meta.MaxOutputTokens = item.MaxCompletionTokens
		} else if item.TopProvider.MaxCompletionTokens > 0 {
			meta.MaxOutputTokens = item.TopProvider.MaxCompletionTokens
		}
		if len(item.Architecture.InputModalities) > 0 {
			meta.InputModalities = item.Architecture.InputModalities
			for _, mod := range item.Architecture.InputModalities {
				if mod == "image" {
					meta.SupportsVision = true
				}
				if mod == "file" || mod == "pdf" {
					meta.SupportsFiles = true
				}
			}
		}
		if len(item.Architecture.OutputModalities) > 0 {
			meta.OutputModalities = item.Architecture.OutputModalities
		}
		for _, param := range item.SupportedParameters {
			switch param {
			case "tools":
				meta.SupportsTools = true
			case "structured_outputs", "response_format":
				meta.SupportsStructuredOutput = true
			case "reasoning", "include_reasoning":
				meta.SupportsReasoning = true
			}
		}
		if pIn, ok := parsePerTokenToPer1M(item.Pricing.Prompt); ok {
			meta.PricingInputPer1M = &pIn
			meta.Currency = "USD"
		}
		if pOut, ok := parsePerTokenToPer1M(item.Pricing.Completion); ok {
			meta.PricingOutputPer1M = &pOut
			meta.Currency = "USD"
		}
		out = append(out, meta)
	}

	for _, item := range env.Models {
		id := strings.TrimSpace(item.Name)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, ModelMetadata{
			Provider:           m.ID,
			ModelID:            id,
			DisplayName:        id,
			InputModalities:    []string{"text"},
			OutputModalities:   []string{"text"},
			SupportsStreaming:  true,
			AvailabilityStatus: "active",
			VerifiedAt:         verifiedAt,
			Source:             "live_discovery",
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].ModelID < out[j].ModelID
	})
	return out
}

func parsePerTokenToPer1M(raw string) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 {
		return 0, false
	}
	return v * 1_000_000, true
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func cloneModels(in []ModelMetadata) []ModelMetadata {
	out := make([]ModelMetadata, len(in))
	copy(out, in)
	return out
}
