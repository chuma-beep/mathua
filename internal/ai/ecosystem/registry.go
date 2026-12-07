// Package ecosystem declares Mathua's global AI provider registry, unified
// dynamic model catalogue, live discovery and connection testing across direct
// providers, international providers, inference platforms, aggregators and
// user-controlled self-hosted or local endpoints.
package ecosystem

import "strings"

const CatalogueVerifiedDate = "2026-12-07"

// RegionEndpoint pairs a regional slug with its official API base URL and notes.
type RegionEndpoint struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	BaseURL string `json:"base_url"`
	Note    string `json:"note,omitempty"`
}

// ModelMetadata describes one model's capabilities, modalities, pricing and
// regional availability in Mathua's unified catalogue.
type ModelMetadata struct {
	Provider                 string   `json:"provider"`
	ModelID                  string   `json:"model_id"`
	DisplayName              string   `json:"display_name"`
	UnderlyingProvider       string   `json:"underlying_provider,omitempty"`
	ContextWindow            int      `json:"context_window"`
	MaxOutputTokens          int      `json:"max_output_tokens"`
	InputModalities          []string `json:"input_modalities"`
	OutputModalities         []string `json:"output_modalities"`
	SupportsTools            bool     `json:"supports_tools"`
	SupportsStructuredOutput bool     `json:"supports_structured_output"`
	SupportsStreaming        bool     `json:"supports_streaming"`
	SupportsReasoning        bool     `json:"supports_reasoning"`
	SupportsVision           bool     `json:"supports_vision"`
	SupportsFiles            bool     `json:"supports_files"`
	AvailabilityStatus       string   `json:"availability_status"` // active | preview | deprecated | retired
	PricingInputPer1M        *float64 `json:"pricing_input_per_1m,omitempty"`
	PricingOutputPer1M       *float64 `json:"pricing_output_per_1m,omitempty"`
	Currency                 string   `json:"currency,omitempty"`
	RegionRestrictions       []string `json:"region_restrictions,omitempty"`
	VerifiedAt               string   `json:"verified_at"`
	Source                   string   `json:"source"` // live_discovery | curated_fallback
}

// ProviderManifest declaratively registers one AI provider or runtime.
type ProviderManifest struct {
	ID                    string           `json:"id"`
	Name                  string           `json:"name"`
	Priority              int              `json:"priority"` // 1, 2 or 3
	Category              string           `json:"category"` // direct | aggregator | inference | local
	ConnectionTypes       []string         `json:"connection_types"`
	DefaultConnectionType string           `json:"default_connection_type"`
	WireFormat            string           `json:"wire_format"` // openai | anthropic | replicate
	Regions               []RegionEndpoint `json:"regions"`
	DefaultModel          string           `json:"default_model"`
	KeyPlaceholder        string           `json:"key_placeholder"`
	RequiresAPIKey        bool             `json:"requires_api_key"`
	SupportsCustomBaseURL bool             `json:"supports_custom_base_url"`
	SupportsBrowserLocal  bool             `json:"supports_browser_local"`
	SupportsDiscovery     bool             `json:"supports_discovery"`
	DiscoveryPath         string           `json:"discovery_path,omitempty"`
	ExtraHeaders          map[string]string `json:"-"`
	DocsURL               string           `json:"docs_url"`
	BillingNote           string           `json:"billing_note"`
	PrivacyNote           string           `json:"privacy_note"`
	RegionNotes           string           `json:"region_notes"`
	CuratedModels         []ModelMetadata  `json:"curated_models"`
}

func fptr(v float64) *float64 { return &v }

func textModel(provider, id, name string, ctx, maxOut int, tools, structured, reasoning, vision bool, inP, outP *float64, currency string, regions ...string) ModelMetadata {
	inMods := []string{"text"}
	if vision {
		inMods = append(inMods, "image")
	}
	return ModelMetadata{
		Provider:                 provider,
		ModelID:                  id,
		DisplayName:              name,
		ContextWindow:            ctx,
		MaxOutputTokens:          maxOut,
		InputModalities:          inMods,
		OutputModalities:         []string{"text"},
		SupportsTools:            tools,
		SupportsStructuredOutput: structured,
		SupportsStreaming:        true,
		SupportsReasoning:        reasoning,
		SupportsVision:           vision,
		SupportsFiles:            false,
		AvailabilityStatus:       "active",
		PricingInputPer1M:        inP,
		PricingOutputPer1M:       outP,
		Currency:                 currency,
		RegionRestrictions:       regions,
		VerifiedAt:               CatalogueVerifiedDate,
		Source:                   "curated_fallback",
	}
}

var registry = []ProviderManifest{
	// ---------------- Priority 1: Broad API Compatibility (10 providers) ----------------
	{
		ID:                    "openrouter",
		Name:                  "OpenRouter",
		Priority:              1,
		Category:              "aggregator",
		ConnectionTypes:       []string{"aggregator_key"},
		DefaultConnectionType: "aggregator_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://openrouter.ai/api/v1"},
		},
		DefaultModel:          "google/gemini-2.5-flash",
		KeyPlaceholder:        "sk-or-...",
		RequiresAPIKey:        true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		ExtraHeaders:          map[string]string{"HTTP-Referer": "https://mathua.org", "X-Title": "Mathua"},
		DocsURL:               "https://openrouter.ai/docs",
		BillingNote:           "Aggregator credit balance billed by OpenRouter (not a direct subscription to underlying model vendors).",
		PrivacyNote:           "Requests route through OpenRouter to the selected upstream provider. Actual model and provider are logged per turn.",
		RegionNotes:           "Broad international card and crypto payment access; individual upstream models may enforce regional policies.",
		CuratedModels: []ModelMetadata{
			textModel("openrouter", "google/gemini-2.5-flash", "Gemini 2.5 Flash (via OpenRouter)", 1000000, 65536, true, true, true, true, fptr(0.15), fptr(0.60), "USD"),
			textModel("openrouter", "deepseek/deepseek-chat", "DeepSeek V3 (via OpenRouter)", 128000, 8192, true, true, false, false, fptr(0.27), fptr(1.10), "USD"),
			textModel("openrouter", "anthropic/claude-sonnet-4", "Claude Sonnet 4 (via OpenRouter)", 200000, 16384, true, true, true, true, fptr(3.0), fptr(15.0), "USD"),
			textModel("openrouter", "openai/gpt-4o-mini", "GPT-4o mini (via OpenRouter)", 128000, 16384, true, true, false, true, fptr(0.15), fptr(0.60), "USD"),
		},
	},
	{
		ID:                    "deepseek",
		Name:                  "DeepSeek",
		Priority:              1,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.deepseek.com/v1"},
		},
		DefaultModel:      "deepseek-chat",
		KeyPlaceholder:    "sk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://api-docs.deepseek.com/",
		BillingNote:       "Pay-as-you-go API balance billed directly by DeepSeek (separate from DeepSeek web/app).",
		PrivacyNote:       "Prompts are processed on DeepSeek's API servers under DeepSeek's API terms.",
		RegionNotes:       "Accessible globally with USD or CNY top-up options.",
		CuratedModels: []ModelMetadata{
			textModel("deepseek", "deepseek-chat", "DeepSeek Chat (V3)", 64000, 8192, true, true, false, false, fptr(0.27), fptr(1.10), "USD"),
			textModel("deepseek", "deepseek-reasoner", "DeepSeek Reasoner (R1)", 64000, 8192, false, false, true, false, fptr(0.55), fptr(2.19), "USD"),
		},
	},
	{
		ID:                    "gemini",
		Name:                  "Google Gemini",
		Priority:              1,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global (Google AI Studio)", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
		},
		DefaultModel:      "gemini-2.5-flash",
		KeyPlaceholder:    "AIza...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://ai.google.dev/gemini-api/docs",
		BillingNote:       "Google AI Studio free tier or Cloud billing (separate from consumer Gemini Advanced subscriptions).",
		PrivacyNote:       "Paid Google AI API keys disable training on prompts; free-tier keys follow Google AI Studio free-tier terms.",
		RegionNotes:       "Available in most countries; restricted in EEA free tier and sanctioned regions.",
		CuratedModels: []ModelMetadata{
			textModel("gemini", "gemini-2.5-flash", "Gemini 2.5 Flash", 1000000, 65536, true, true, true, true, fptr(0.15), fptr(0.60), "USD"),
			textModel("gemini", "gemini-2.5-pro", "Gemini 2.5 Pro", 1000000, 65536, true, true, true, true, fptr(1.25), fptr(10.0), "USD"),
		},
	},
	{
		ID:                    "openai",
		Name:                  "OpenAI",
		Priority:              1,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key", "org_project_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.openai.com/v1"},
		},
		DefaultModel:      "gpt-4o-mini",
		KeyPlaceholder:    "sk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://platform.openai.com/docs",
		BillingNote:       "OpenAI Platform API credits billed directly by OpenAI (separate from ChatGPT Plus/Pro subscriptions).",
		PrivacyNote:       "OpenAI API traffic is not used to train models by default under OpenAI API data policies.",
		RegionNotes:       "Available in OpenAI-supported countries; not available in Mainland China or sanctioned regions.",
		CuratedModels: []ModelMetadata{
			textModel("openai", "gpt-4o-mini", "GPT-4o mini", 128000, 16384, true, true, false, true, fptr(0.15), fptr(0.60), "USD"),
			textModel("openai", "gpt-4.1-mini", "GPT-4.1 mini", 1047576, 32768, true, true, false, true, fptr(0.40), fptr(1.60), "USD"),
			textModel("openai", "o4-mini", "o4-mini (Reasoning)", 200000, 100000, true, true, true, true, fptr(1.10), fptr(4.40), "USD"),
		},
	},
	{
		ID:                    "anthropic",
		Name:                  "Anthropic",
		Priority:              1,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key", "org_project_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "anthropic",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.anthropic.com"},
		},
		DefaultModel:      "claude-3-5-haiku-latest",
		KeyPlaceholder:    "sk-ant-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/v1/models",
		DocsURL:           "https://docs.anthropic.com/",
		BillingNote:       "Anthropic Console API balance billed directly by Anthropic (separate from Claude Pro consumer subscriptions).",
		PrivacyNote:       "Commercial API requests are not trained on by default under Anthropic commercial terms.",
		RegionNotes:       "Available in Anthropic-supported jurisdictions.",
		CuratedModels: []ModelMetadata{
			textModel("anthropic", "claude-3-5-haiku-latest", "Claude 3.5 Haiku", 200000, 8192, true, true, false, true, fptr(0.80), fptr(4.0), "USD"),
			textModel("anthropic", "claude-sonnet-4-20250514", "Claude Sonnet 4", 200000, 16384, true, true, true, true, fptr(3.0), fptr(15.0), "USD"),
		},
	},
	{
		ID:                    "mistral",
		Name:                  "Mistral AI",
		Priority:              1,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "eu", Label: "EU (La Plateforme)", BaseURL: "https://api.mistral.ai/v1"},
		},
		DefaultModel:      "mistral-small-latest",
		KeyPlaceholder:    "Paste Mistral API key",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.mistral.ai/",
		BillingNote:       "Billed directly by Mistral AI (EUR/USD).",
		PrivacyNote:       "EU-hosted data processing under Mistral API terms.",
		RegionNotes:       "Strong EU/GDPR data residency option.",
		CuratedModels: []ModelMetadata{
			textModel("mistral", "mistral-small-latest", "Mistral Small", 128000, 8192, true, true, false, false, fptr(0.10), fptr(0.30), "USD"),
			textModel("mistral", "mistral-large-latest", "Mistral Large", 128000, 8192, true, true, false, false, fptr(2.0), fptr(6.0), "USD"),
		},
	},
	{
		ID:                    "groq",
		Name:                  "Groq",
		Priority:              1,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.groq.com/openai/v1"},
		},
		DefaultModel:      "llama-3.3-70b-versatile",
		KeyPlaceholder:    "gsk_...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://console.groq.com/docs",
		BillingNote:       "GroqCloud free developer tier or pay-as-you-go token billing.",
		PrivacyNote:       "Low-latency inference processed on GroqCloud infrastructure.",
		RegionNotes:       "Accessible internationally with generous free developer limits.",
		CuratedModels: []ModelMetadata{
			textModel("groq", "llama-3.3-70b-versatile", "Llama 3.3 70B Versatile", 128000, 32768, true, true, false, false, fptr(0.59), fptr(0.79), "USD"),
			textModel("groq", "openai/gpt-oss-120b", "GPT-OSS 120B (Groq)", 128000, 32768, true, true, true, false, fptr(0.15), fptr(0.75), "USD"),
		},
	},
	{
		ID:                    "together",
		Name:                  "Together AI",
		Priority:              1,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.together.xyz/v1"},
		},
		DefaultModel:      "meta-llama/Llama-3.3-70B-Instruct-Turbo",
		KeyPlaceholder:    "Paste Together API key",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.together.ai/",
		BillingNote:       "Pay-as-you-go open-weights inference billed directly by Together AI.",
		PrivacyNote:       "Processed on Together AI endpoints under Together privacy terms.",
		RegionNotes:       "Broad open-weight model selection with USD card billing.",
		CuratedModels: []ModelMetadata{
			textModel("together", "meta-llama/Llama-3.3-70B-Instruct-Turbo", "Llama 3.3 70B Turbo", 131072, 8192, true, true, false, false, fptr(0.88), fptr(0.88), "USD"),
			textModel("together", "Qwen/Qwen2.5-72B-Instruct-Turbo", "Qwen 2.5 72B Turbo", 32768, 8192, true, true, false, false, fptr(1.20), fptr(1.20), "USD"),
		},
	},
	{
		ID:                    "fireworks",
		Name:                  "Fireworks AI",
		Priority:              1,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.fireworks.ai/inference/v1"},
		},
		DefaultModel:      "accounts/fireworks/models/deepseek-v3",
		KeyPlaceholder:    "fw_...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.fireworks.ai/",
		BillingNote:       "Pay-as-you-go serverless inference billed directly by Fireworks AI.",
		PrivacyNote:       "Fireworks serverless API does not train on API traffic.",
		RegionNotes:       "Fast serverless open-weight hosting.",
		CuratedModels: []ModelMetadata{
			textModel("fireworks", "accounts/fireworks/models/deepseek-v3", "DeepSeek V3 (Fireworks)", 128000, 16384, true, true, false, false, fptr(0.90), fptr(0.90), "USD"),
			textModel("fireworks", "accounts/fireworks/models/llama-v3p3-70b-instruct", "Llama 3.3 70B (Fireworks)", 131072, 16384, true, true, false, false, fptr(0.90), fptr(0.90), "USD"),
		},
	},
	{
		ID:                    "xai",
		Name:                  "xAI (Grok)",
		Priority:              1,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.x.ai/v1"},
		},
		DefaultModel:      "grok-3-mini",
		KeyPlaceholder:    "xai-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.x.ai/",
		BillingNote:       "xAI Console API credits billed directly by xAI (separate from X Premium consumer subscriptions).",
		PrivacyNote:       "Processed under xAI API terms.",
		RegionNotes:       "Available in xAI API supported regions.",
		CuratedModels: []ModelMetadata{
			textModel("xai", "grok-3-mini", "Grok 3 Mini", 131072, 16384, true, true, true, false, fptr(0.30), fptr(0.50), "USD"),
			textModel("xai", "grok-3", "Grok 3", 131072, 16384, true, true, false, false, fptr(3.0), fptr(15.0), "USD"),
		},
	},

	// ---------------- Priority 2: International & Inference Providers (14 providers) ----------------
	{
		ID:                    "qwen",
		Name:                  "Alibaba Cloud Model Studio (Qwen)",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "intl", Label: "International (Singapore)", BaseURL: "https://dashscope-intl.aliyuncs.com/compatible-mode/v1", Note: "Use with Alibaba Cloud International API keys."},
			{ID: "cn", Label: "Mainland China (Beijing)", BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", Note: "Use with Mainland China DashScope API keys."},
		},
		DefaultModel:      "qwen-plus",
		KeyPlaceholder:    "sk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://www.alibabacloud.com/help/en/model-studio/",
		BillingNote:       "Billed through Alibaba Cloud Model Studio (international USD or China CNY depending on region).",
		PrivacyNote:       "Region determines data residency (Singapore for intl, Beijing for cn).",
		RegionNotes:       "Supports both international and Mainland China accounts via region switch.",
		CuratedModels: []ModelMetadata{
			textModel("qwen", "qwen-plus", "Qwen Plus", 131072, 8192, true, true, true, false, fptr(0.40), fptr(1.20), "USD"),
			textModel("qwen", "qwen-max", "Qwen Max", 32768, 8192, true, true, false, false, fptr(1.60), fptr(6.40), "USD"),
			textModel("qwen", "qwq-plus", "QwQ Plus (Reasoning)", 131072, 8192, false, false, true, false, fptr(0.80), fptr(2.40), "USD"),
		},
	},
	{
		ID:                    "zai",
		Name:                  "Z.ai / Zhipu GLM",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "intl", Label: "International (Z.ai)", BaseURL: "https://api.z.ai/api/paas/v4"},
			{ID: "cn", Label: "Mainland China (BigModel)", BaseURL: "https://open.bigmodel.cn/api/paas/v4"},
		},
		DefaultModel:      "glm-4.5-air",
		KeyPlaceholder:    "Paste Z.ai / BigModel API key",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.z.ai/",
		BillingNote:       "Billed directly by Z.ai (USD) or BigModel (CNY) based on account region.",
		PrivacyNote:       "Data processed on Z.ai or BigModel regional servers.",
		RegionNotes:       "Choose International (Z.ai) or Mainland China (BigModel).",
		CuratedModels: []ModelMetadata{
			textModel("zai", "glm-4.5-air", "GLM-4.5 Air", 128000, 16384, true, true, true, false, fptr(0.20), fptr(1.10), "USD"),
			textModel("zai", "glm-4.5", "GLM-4.5", 128000, 16384, true, true, true, false, fptr(0.60), fptr(2.20), "USD"),
		},
	},
	{
		ID:                    "minimax",
		Name:                  "MiniMax",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "intl", Label: "International", BaseURL: "https://api.minimax.io/v1"},
			{ID: "cn", Label: "Mainland China", BaseURL: "https://api.minimaxi.com/v1"},
		},
		DefaultModel:      "MiniMax-Text-01",
		KeyPlaceholder:    "Paste MiniMax API key",
		RequiresAPIKey:    true,
		SupportsDiscovery: false,
		DocsURL:           "https://www.minimax.io/platform/document",
		BillingNote:       "Billed directly by MiniMax API Platform.",
		PrivacyNote:       "Select international or China endpoint matching your MiniMax account.",
		RegionNotes:       "Separate API keys for international (minimax.io) and China (minimaxi.com).",
		CuratedModels: []ModelMetadata{
			textModel("minimax", "MiniMax-Text-01", "MiniMax Text 01", 1000000, 16384, true, true, false, false, fptr(0.20), fptr(1.10), "USD"),
		},
	},
	{
		ID:                    "moonshot",
		Name:                  "Moonshot AI (Kimi)",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "intl", Label: "International (moonshot.ai)", BaseURL: "https://api.moonshot.ai/v1"},
			{ID: "cn", Label: "Mainland China (moonshot.cn)", BaseURL: "https://api.moonshot.cn/v1"},
		},
		DefaultModel:      "kimi-k2-0711-preview",
		KeyPlaceholder:    "sk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://platform.moonshot.ai/docs",
		BillingNote:       "Pay-as-you-go balance billed by Moonshot AI Platform (separate from Kimi consumer app).",
		PrivacyNote:       "Data handled according to selected Moonshot international or China endpoint.",
		RegionNotes:       "Supports both international USD and Mainland China CNY accounts.",
		CuratedModels: []ModelMetadata{
			textModel("moonshot", "kimi-k2-0711-preview", "Kimi K2", 128000, 16384, true, true, false, false, fptr(0.60), fptr(2.50), "USD"),
			textModel("moonshot", "moonshot-v1-32k", "Moonshot v1 32K", 32768, 8192, true, true, false, false, fptr(0.30), fptr(1.20), "USD"),
		},
	},
	{
		ID:                    "qianfan",
		Name:                  "Baidu Qianfan (ERNIE)",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "cn", Label: "Mainland China (Qianfan v2)", BaseURL: "https://qianfan.baidubce.com/v2"},
		},
		DefaultModel:      "ernie-4.5-turbo-128k",
		KeyPlaceholder:    "bce-v3/...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://cloud.baidu.com/doc/WENXINWORKSHOP/index.html",
		BillingNote:       "Billed through Baidu Cloud Qianfan v2 API Key (CNY).",
		PrivacyNote:       "Processed on Baidu Cloud Mainland China infrastructure.",
		RegionNotes:       "Primarily serves Mainland China accounts and payment methods.",
		CuratedModels: []ModelMetadata{
			textModel("qianfan", "ernie-4.5-turbo-128k", "ERNIE 4.5 Turbo 128K", 128000, 8192, true, true, false, false, nil, nil, "CNY", "CN"),
			textModel("qianfan", "ernie-x1-turbo-32k", "ERNIE X1 Turbo (Reasoning)", 32768, 8192, false, false, true, false, nil, nil, "CNY", "CN"),
		},
	},
	{
		ID:                    "tencent",
		Name:                  "Tencent Cloud (Hunyuan)",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "cn", Label: "Tencent Cloud Hunyuan", BaseURL: "https://api.hunyuan.cloud.tencent.com/v1"},
		},
		DefaultModel:      "hunyuan-turbos-latest",
		KeyPlaceholder:    "sk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://cloud.tencent.com/document/product/1729",
		BillingNote:       "Billed through Tencent Cloud Hunyuan OpenAI-compatible API key.",
		PrivacyNote:       "Processed on Tencent Cloud infrastructure.",
		RegionNotes:       "Supports Tencent Cloud China and International billing accounts.",
		CuratedModels: []ModelMetadata{
			textModel("tencent", "hunyuan-turbos-latest", "Hunyuan TurboS", 32768, 8192, true, true, false, false, nil, nil, "CNY"),
			textModel("tencent", "hunyuan-t1-latest", "Hunyuan T1 (Reasoning)", 64000, 8192, false, false, true, false, nil, nil, "CNY"),
		},
	},
	{
		ID:                    "cohere",
		Name:                  "Cohere",
		Priority:              2,
		Category:              "direct",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global (Compatibility API)", BaseURL: "https://api.cohere.ai/compatibility/v1"},
		},
		DefaultModel:      "command-a-03-2025",
		KeyPlaceholder:    "Paste Cohere API key",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.cohere.com/",
		BillingNote:       "Billed directly by Cohere (trial keys are rate-limited; production keys bill per token).",
		PrivacyNote:       "Production Cohere API keys exclude prompts from training.",
		RegionNotes:       "Broad international access.",
		CuratedModels: []ModelMetadata{
			textModel("cohere", "command-a-03-2025", "Command A", 256000, 8192, true, true, false, false, fptr(2.50), fptr(10.0), "USD"),
			textModel("cohere", "command-r-plus-08-2024", "Command R+", 128000, 4096, true, true, false, false, fptr(2.50), fptr(10.0), "USD"),
		},
	},
	{
		ID:                    "nvidia_nim",
		Name:                  "NVIDIA NIM",
		Priority:              2,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "NVIDIA Build API", BaseURL: "https://integrate.api.nvidia.com/v1"},
		},
		DefaultModel:      "meta/llama-3.3-70b-instruct",
		KeyPlaceholder:    "nvapi-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://build.nvidia.com/",
		BillingNote:       "NVIDIA Developer free prototyping credits or NVIDIA AI Enterprise.",
		PrivacyNote:       "Hosted on NVIDIA Build inference infrastructure.",
		RegionNotes:       "Free developer credits available globally in NVIDIA-supported regions.",
		CuratedModels: []ModelMetadata{
			textModel("nvidia_nim", "meta/llama-3.3-70b-instruct", "Llama 3.3 70B (NIM)", 128000, 8192, true, true, false, false, nil, nil, "USD"),
			textModel("nvidia_nim", "deepseek-ai/deepseek-r1", "DeepSeek R1 (NIM)", 128000, 8192, false, false, true, false, nil, nil, "USD"),
		},
	},
	{
		ID:                    "cerebras",
		Name:                  "Cerebras",
		Priority:              2,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.cerebras.ai/v1"},
		},
		DefaultModel:      "llama-3.3-70b",
		KeyPlaceholder:    "csk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://inference-docs.cerebras.ai/",
		BillingNote:       "Cerebras Inference free tier or pay-as-you-go token billing.",
		PrivacyNote:       "Ultra-fast inference on Cerebras wafer-scale cloud.",
		RegionNotes:       "Global access with low-latency responses ideal for interactive tutoring.",
		CuratedModels: []ModelMetadata{
			textModel("cerebras", "llama-3.3-70b", "Llama 3.3 70B (Cerebras)", 128000, 8192, true, true, false, false, fptr(0.85), fptr(1.20), "USD"),
			textModel("cerebras", "qwen-3-32b", "Qwen 3 32B (Cerebras)", 128000, 8192, true, true, true, false, fptr(0.40), fptr(0.80), "USD"),
		},
	},
	{
		ID:                    "deepinfra",
		Name:                  "DeepInfra",
		Priority:              2,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.deepinfra.com/v1/openai"},
		},
		DefaultModel:      "meta-llama/Llama-3.3-70B-Instruct",
		KeyPlaceholder:    "Paste DeepInfra token",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://deepinfra.com/docs",
		BillingNote:       "Pay-as-you-go open-weight inference billed directly by DeepInfra.",
		PrivacyNote:       "DeepInfra does not log or train on API payloads.",
		RegionNotes:       "Global USD billing with low per-token pricing.",
		CuratedModels: []ModelMetadata{
			textModel("deepinfra", "meta-llama/Llama-3.3-70B-Instruct", "Llama 3.3 70B (DeepInfra)", 131072, 8192, true, true, false, false, fptr(0.23), fptr(0.40), "USD"),
			textModel("deepinfra", "deepseek-ai/DeepSeek-V3", "DeepSeek V3 (DeepInfra)", 128000, 8192, true, true, false, false, fptr(0.38), fptr(0.89), "USD"),
		},
	},
	{
		ID:                    "novita",
		Name:                  "Novita AI",
		Priority:              2,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.novita.ai/v3/openai"},
		},
		DefaultModel:      "deepseek/deepseek-v3-0324",
		KeyPlaceholder:    "Paste Novita API key",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://novita.ai/docs",
		BillingNote:       "Prepaid credits billed by Novita AI (cards, Alipay and international payment methods).",
		PrivacyNote:       "Processed on Novita AI inference servers.",
		RegionNotes:       "Accessible across Asia, Europe and Americas.",
		CuratedModels: []ModelMetadata{
			textModel("novita", "deepseek/deepseek-v3-0324", "DeepSeek V3 0324 (Novita)", 128000, 16384, true, true, false, false, fptr(0.33), fptr(1.30), "USD"),
			textModel("novita", "meta-llama/llama-3.3-70b-instruct", "Llama 3.3 70B (Novita)", 131072, 8192, true, true, false, false, fptr(0.39), fptr(0.39), "USD"),
		},
	},
	{
		ID:                    "siliconflow",
		Name:                  "SiliconFlow",
		Priority:              2,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "intl", Label: "International (siliconflow.com)", BaseURL: "https://api.siliconflow.com/v1"},
			{ID: "cn", Label: "Mainland China (siliconflow.cn)", BaseURL: "https://api.siliconflow.cn/v1"},
		},
		DefaultModel:      "deepseek-ai/DeepSeek-V3",
		KeyPlaceholder:    "sk-...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://docs.siliconflow.com/",
		BillingNote:       "Pay-as-you-go balance on SiliconFlow (international USD or China CNY).",
		PrivacyNote:       "Region determines endpoint residency.",
		RegionNotes:       "Accessible internationally and in Mainland China.",
		CuratedModels: []ModelMetadata{
			textModel("siliconflow", "deepseek-ai/DeepSeek-V3", "DeepSeek V3 (SiliconFlow)", 128000, 8192, true, true, false, false, fptr(0.27), fptr(1.10), "USD"),
			textModel("siliconflow", "Qwen/Qwen2.5-72B-Instruct", "Qwen 2.5 72B (SiliconFlow)", 32768, 8192, true, true, false, false, fptr(0.56), fptr(0.56), "USD"),
		},
	},
	{
		ID:                    "huggingface",
		Name:                  "Hugging Face Inference Providers",
		Priority:              2,
		Category:              "aggregator",
		ConnectionTypes:       []string{"aggregator_key"},
		DefaultConnectionType: "aggregator_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "HF Router", BaseURL: "https://router.huggingface.co/v1"},
		},
		DefaultModel:      "deepseek-ai/DeepSeek-V3-0324",
		KeyPlaceholder:    "hf_...",
		RequiresAPIKey:    true,
		SupportsDiscovery: true,
		DiscoveryPath:     "/models",
		DocsURL:           "https://huggingface.co/docs/inference-providers",
		BillingNote:       "Billed through Hugging Face Inference credits (routes across partner providers; append :fastest, :cheapest or :provider).",
		PrivacyNote:       "Routes through Hugging Face to the selected partner inference provider.",
		RegionNotes:       "Single HF token unlocks open-weight models across global inference partners.",
		CuratedModels: []ModelMetadata{
			textModel("huggingface", "deepseek-ai/DeepSeek-V3-0324", "DeepSeek V3 (HF Router)", 128000, 8192, true, true, false, false, nil, nil, "USD"),
			textModel("huggingface", "Qwen/Qwen2.5-72B-Instruct:fastest", "Qwen 2.5 72B (:fastest)", 32768, 8192, true, true, false, false, nil, nil, "USD"),
		},
	},
	{
		ID:                    "replicate",
		Name:                  "Replicate",
		Priority:              2,
		Category:              "inference",
		ConnectionTypes:       []string{"direct_api_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "replicate",
		Regions: []RegionEndpoint{
			{ID: "global", Label: "Global", BaseURL: "https://api.replicate.com/v1"},
		},
		DefaultModel:      "meta/meta-llama-3-70b-instruct",
		KeyPlaceholder:    "r8_...",
		RequiresAPIKey:    true,
		SupportsDiscovery: false,
		DocsURL:           "https://replicate.com/docs",
		BillingNote:       "Pay-per-second or pay-per-token Predictions API billed directly by Replicate.",
		PrivacyNote:       "Processed via Replicate Predictions API.",
		RegionNotes:       "Use owner/model slugs (for example meta/meta-llama-3-70b-instruct).",
		CuratedModels: []ModelMetadata{
			textModel("replicate", "meta/meta-llama-3-70b-instruct", "Llama 3 70B Instruct (Replicate)", 8192, 4096, false, false, false, false, nil, nil, "USD"),
			textModel("replicate", "deepseek-ai/deepseek-r1", "DeepSeek R1 (Replicate)", 64000, 8192, false, false, true, false, nil, nil, "USD"),
		},
	},

	// ---------------- Priority 3: Gateways, Self-Hosted and Local Inference (6 providers) ----------------
	{
		ID:                    "litellm",
		Name:                  "LiteLLM Gateway",
		Priority:              3,
		Category:              "aggregator",
		ConnectionTypes:       []string{"aggregator_key"},
		DefaultConnectionType: "aggregator_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "custom", Label: "Your HTTPS LiteLLM Gateway", BaseURL: ""},
		},
		DefaultModel:          "gpt-4o-mini",
		KeyPlaceholder:        "sk-... (gateway key)",
		RequiresAPIKey:        false,
		SupportsCustomBaseURL: true,
		SupportsBrowserLocal:  true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		DocsURL:               "https://docs.litellm.ai/docs/simple_proxy",
		BillingNote:           "Billed through whatever upstream provider keys you configured on your LiteLLM proxy.",
		PrivacyNote:           "Traffic goes only to your configured gateway URL (HTTPS enforced for remote hosts, SSRF-checked).",
		RegionNotes:           "Self-hosted or university-hosted OpenAI-compatible gateway.",
		CuratedModels:         []ModelMetadata{},
	},
	{
		ID:                    "ollama",
		Name:                  "Ollama (Local / Self-Hosted)",
		Priority:              3,
		Category:              "local",
		ConnectionTypes:       []string{"local_endpoint"},
		DefaultConnectionType: "local_endpoint",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "local", Label: "Local laptop (localhost:11434)", BaseURL: "http://localhost:11434/v1"},
		},
		DefaultModel:          "qwen2.5:14b",
		KeyPlaceholder:        "Optional token (blank for local Ollama)",
		RequiresAPIKey:        false,
		SupportsCustomBaseURL: true,
		SupportsBrowserLocal:  true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		DocsURL:               "https://ollama.com/blog/openai-compatibility",
		BillingNote:           "Runs on your own hardware at zero API token cost.",
		PrivacyNote:           "Prompts stay on your own device (browser-direct local mode when Mathua is hosted in the cloud).",
		RegionNotes:           "Works offline or in any country without external payment cards.",
		CuratedModels: []ModelMetadata{
			textModel("ollama", "qwen2.5:14b", "Qwen 2.5 14B (Local)", 32768, 8192, true, true, false, false, fptr(0), fptr(0), "USD"),
			textModel("ollama", "deepseek-r1:14b", "DeepSeek R1 14B (Local)", 32768, 8192, false, false, true, false, fptr(0), fptr(0), "USD"),
		},
	},
	{
		ID:                    "lmstudio",
		Name:                  "LM Studio (Local)",
		Priority:              3,
		Category:              "local",
		ConnectionTypes:       []string{"local_endpoint"},
		DefaultConnectionType: "local_endpoint",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "local", Label: "Local server (localhost:1234)", BaseURL: "http://localhost:1234/v1"},
		},
		DefaultModel:          "local-model",
		KeyPlaceholder:        "Optional token (blank for local LM Studio)",
		RequiresAPIKey:        false,
		SupportsCustomBaseURL: true,
		SupportsBrowserLocal:  true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		DocsURL:               "https://lmstudio.ai/docs/app/api/endpoints/openai",
		BillingNote:           "Runs locally on your own computer at zero API cost.",
		PrivacyNote:           "Enable CORS in LM Studio Developer settings for browser-direct local mode.",
		RegionNotes:           "Works in any country with zero cloud billing.",
		CuratedModels:         []ModelMetadata{},
	},
	{
		ID:                    "vllm",
		Name:                  "vLLM (Self-Hosted)",
		Priority:              3,
		Category:              "local",
		ConnectionTypes:       []string{"local_endpoint", "direct_api_key"},
		DefaultConnectionType: "local_endpoint",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "custom", Label: "Your vLLM OpenAI Server", BaseURL: "http://localhost:8000/v1"},
		},
		DefaultModel:          "Qwen/Qwen2.5-7B-Instruct",
		KeyPlaceholder:        "Optional vLLM --api-key",
		RequiresAPIKey:        false,
		SupportsCustomBaseURL: true,
		SupportsBrowserLocal:  true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		DocsURL:               "https://docs.vllm.ai/en/latest/serving/openai_compatible_server.html",
		BillingNote:           "Runs on your own GPU or university cluster.",
		PrivacyNote:           "Remote URLs require HTTPS and pass SSRF protection; localhost uses browser-direct mode.",
		RegionNotes:           "Full user ownership of weights and data.",
		CuratedModels:         []ModelMetadata{},
	},
	{
		ID:                    "sglang",
		Name:                  "SGLang (Self-Hosted)",
		Priority:              3,
		Category:              "local",
		ConnectionTypes:       []string{"local_endpoint", "direct_api_key"},
		DefaultConnectionType: "local_endpoint",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "custom", Label: "Your SGLang Server", BaseURL: "http://localhost:30000/v1"},
		},
		DefaultModel:          "default",
		KeyPlaceholder:        "Optional SGLang API key",
		RequiresAPIKey:        false,
		SupportsCustomBaseURL: true,
		SupportsBrowserLocal:  true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		DocsURL:               "https://docs.sglang.ai/",
		BillingNote:           "Runs on your own GPU or cluster.",
		PrivacyNote:           "Remote URLs require HTTPS and pass SSRF validation.",
		RegionNotes:           "High-throughput self-hosted OpenAI-compatible runtime.",
		CuratedModels:         []ModelMetadata{},
	},
	{
		ID:                    "custom_openai",
		Name:                  "Custom OpenAI-Compatible Endpoint",
		Priority:              3,
		Category:              "local",
		ConnectionTypes:       []string{"local_endpoint", "direct_api_key", "aggregator_key"},
		DefaultConnectionType: "direct_api_key",
		WireFormat:            "openai",
		Regions: []RegionEndpoint{
			{ID: "custom", Label: "Custom Base URL", BaseURL: ""},
		},
		DefaultModel:          "",
		KeyPlaceholder:        "Optional Bearer API key",
		RequiresAPIKey:        false,
		SupportsCustomBaseURL: true,
		SupportsBrowserLocal:  true,
		SupportsDiscovery:     true,
		DiscoveryPath:         "/models",
		DocsURL:               "https://platform.openai.com/docs/api-reference/chat",
		BillingNote:           "Billed by whichever custom endpoint or gateway you connect.",
		PrivacyNote:           "Remote URLs enforce HTTPS and connect-time SSRF IP checks.",
		RegionNotes:           "Connect any standards-compliant OpenAI chat completions provider.",
		CuratedModels:         []ModelMetadata{},
	},
}

// AllManifests returns a copy of the full declarative provider registry.
func AllManifests() []ProviderManifest {
	out := make([]ProviderManifest, len(registry))
	copy(out, registry)
	return out
}

// Lookup finds a provider manifest by ID.
func Lookup(id string) (ProviderManifest, bool) {
	needle := strings.ToLower(strings.TrimSpace(id))
	for _, m := range registry {
		if m.ID == needle {
			return m, true
		}
	}
	return ProviderManifest{}, false
}

// ResolveBaseURL picks the effective base URL for a manifest, region and
// optional custom base URL override.
func ResolveBaseURL(m ProviderManifest, region string, customURL string) string {
	if m.SupportsCustomBaseURL && strings.TrimSpace(customURL) != "" {
		return strings.TrimRight(strings.TrimSpace(customURL), "/")
	}
	want := strings.ToLower(strings.TrimSpace(region))
	for _, r := range m.Regions {
		if r.ID == want && r.BaseURL != "" {
			return strings.TrimRight(r.BaseURL, "/")
		}
	}
	if len(m.Regions) > 0 {
		return strings.TrimRight(m.Regions[0].BaseURL, "/")
	}
	return ""
}
