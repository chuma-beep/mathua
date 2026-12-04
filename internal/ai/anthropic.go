package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	anthropicAPIVersion   = "2023-06-01"
	anthropicDefaultLimit = 1024
)

// AnthropicProvider speaks the Anthropic Messages API so learner-supplied
// Anthropic keys work through the same Provider interface and failover chain as
// OpenAI-compatible providers.
type AnthropicProvider struct {
	id      string
	baseURL string
	apiKey  string
	model   string
	pol     Policy
	caps    Capabilities
	client  *http.Client
}

// AnthropicConfig builds an AnthropicProvider.
type AnthropicConfig struct {
	ID           string
	BaseURL      string
	APIKey       string
	Model        string
	Policy       Policy
	Capabilities Capabilities
	Timeout      time.Duration
}

// NewAnthropicProvider validates cfg and returns a ready provider.
func NewAnthropicProvider(cfg AnthropicConfig) (*AnthropicProvider, error) {
	if strings.TrimSpace(cfg.ID) == "" {
		return nil, fmt.Errorf("ai: provider id is required")
	}
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return nil, fmt.Errorf("ai: provider %q needs a model", cfg.ID)
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("ai: provider %q needs an api key", cfg.ID)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultProviderTimeout
	}
	return &AnthropicProvider{
		id:      cfg.ID,
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  cfg.APIKey,
		model:   cfg.Model,
		pol:     cfg.Policy,
		caps:    cfg.Capabilities,
		client:  &http.Client{Timeout: timeout},
	}, nil
}

func (p *AnthropicProvider) ID() string                 { return p.id }
func (p *AnthropicProvider) Policy() Policy             { return p.pol }
func (p *AnthropicProvider) Capabilities() Capabilities { return p.caps }

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicResponse struct {
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// Chat sends one Anthropic Messages completion. System prompts are extracted
// into the top-level system field as required by the Messages API.
func (p *AnthropicProvider) Chat(ctx context.Context, req Request) (Response, error) {
	model := req.Model
	if model == "" {
		model = p.model
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = anthropicDefaultLimit
	}
	var systemParts []string
	messages := make([]anthropicMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == RoleSystem {
			if s := strings.TrimSpace(m.Content); s != "" {
				systemParts = append(systemParts, s)
			}
			continue
		}
		role := string(m.Role)
		if role != "user" && role != "assistant" {
			role = "user"
		}
		messages = append(messages, anthropicMessage{Role: role, Content: m.Content})
	}
	if len(messages) == 0 {
		return Response{}, NewPermanent(0, fmt.Errorf("%s: at least one non-system message is required", p.id))
	}

	body := anthropicRequest{
		Model:     model,
		MaxTokens: maxTokens,
		System:    strings.Join(systemParts, "\n\n"),
		Messages:  messages,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return Response{}, NewPermanent(0, fmt.Errorf("marshal request: %w", err))
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/messages", bytes.NewReader(payload))
	if err != nil {
		return Response{}, NewPermanent(0, fmt.Errorf("build request: %w", err))
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicAPIVersion)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return Response{}, &Error{Kind: ErrPermanent, Err: ctx.Err()}
		}
		return Response{}, NewTransient(0, 0, fmt.Errorf("%s: %w", p.id, err))
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		msg := providerErrorSummary(resp.StatusCode, raw)
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		if isTransientStatus(resp.StatusCode) {
			return Response{}, NewTransient(resp.StatusCode, retryAfter, fmt.Errorf("%s: %s: %s", p.id, resp.Status, msg))
		}
		return Response{}, NewPermanent(resp.StatusCode, fmt.Errorf("%s: %s: %s", p.id, resp.Status, msg))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxSuccessBody))
	if err != nil {
		return Response{}, NewTransient(0, 0, fmt.Errorf("%s: read body: %w", p.id, err))
	}
	var parsed anthropicResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, NewTransient(0, 0, fmt.Errorf("%s: decode response: %w", p.id, err))
	}

	var textParts []string
	for _, block := range parsed.Content {
		if block.Type == "text" && strings.TrimSpace(block.Text) != "" {
			textParts = append(textParts, block.Text)
		}
	}
	finishReason := parsed.StopReason
	if finishReason == "max_tokens" {
		finishReason = "length"
	}
	out := Response{
		Text:         strings.TrimSpace(strings.Join(textParts, "\n")),
		Model:        parsed.Model,
		PromptTokens: parsed.Usage.InputTokens,
		OutputTokens: parsed.Usage.OutputTokens,
		FinishReason: finishReason,
	}
	if out.Text == "" {
		return Response{}, NewTransient(resp.StatusCode, 0, fmt.Errorf("%s: %w (stop_reason=%q)", p.id, ErrEmptyCompletion, parsed.StopReason))
	}
	if out.FinishReason == "length" {
		return Response{}, NewTransient(resp.StatusCode, 0, fmt.Errorf("%s: %w (max_tokens=%d)", p.id, ErrTruncated, maxTokens))
	}
	return out, nil
}
