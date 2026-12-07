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

// ReplicateConfig builds a ReplicateProvider speaking Replicate's official
// Predictions API (/v1/models/{owner}/{name}/predictions with Prefer: wait).
type ReplicateConfig struct {
	ID           string
	BaseURL      string
	APIKey       string
	Model        string // owner/name slug (e.g. meta/meta-llama-3-70b-instruct)
	Policy       Policy
	Capabilities Capabilities
	HTTPClient   *http.Client
	Timeout      time.Duration
}

// ReplicateProvider adapts Replicate's Predictions API to ai.Provider.
type ReplicateProvider struct {
	id      string
	baseURL string
	apiKey  string
	model   string
	pol     Policy
	caps    Capabilities
	client  *http.Client
}

// NewReplicateProvider validates cfg and returns a Replicate provider.
func NewReplicateProvider(cfg ReplicateConfig) (*ReplicateProvider, error) {
	if strings.TrimSpace(cfg.ID) == "" {
		return nil, fmt.Errorf("ai: replicate provider id is required")
	}
	if strings.TrimSpace(cfg.Model) == "" || !strings.Contains(cfg.Model, "/") {
		return nil, fmt.Errorf("ai: replicate model must use owner/name format")
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = "https://api.replicate.com/v1"
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &ReplicateProvider{
		id:      cfg.ID,
		baseURL: base,
		apiKey:  cfg.APIKey,
		model:   strings.TrimSpace(cfg.Model),
		pol:     cfg.Policy,
		caps:    cfg.Capabilities,
		client:  client,
	}, nil
}

func (p *ReplicateProvider) ID() string                 { return p.id }
func (p *ReplicateProvider) Policy() Policy             { return p.pol }
func (p *ReplicateProvider) Capabilities() Capabilities { return p.caps }

func (p *ReplicateProvider) Chat(ctx context.Context, req Request) (Response, error) {
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = p.model
	}
	parts := strings.Split(model, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return Response{}, NewPermanent(400, fmt.Errorf("%s: replicate model must be owner/name", p.id))
	}

	var sysPrompt strings.Builder
	var conv strings.Builder
	for _, m := range req.Messages {
		switch m.Role {
		case RoleSystem:
			if sysPrompt.Len() > 0 {
				sysPrompt.WriteString("\n")
			}
			sysPrompt.WriteString(m.Content)
		case RoleAssistant:
			fmt.Fprintf(&conv, "Assistant: %s\n", m.Content)
		default:
			fmt.Fprintf(&conv, "User: %s\n", m.Content)
		}
	}
	input := map[string]any{
		"prompt": strings.TrimSpace(conv.String()),
	}
	if sysPrompt.Len() > 0 {
		input["system_prompt"] = sysPrompt.String()
	}
	if req.MaxTokens > 0 {
		input["max_tokens"] = req.MaxTokens
	}
	payload, err := json.Marshal(map[string]any{"input": input})
	if err != nil {
		return Response{}, NewPermanent(0, fmt.Errorf("%s: marshal: %w", p.id, err))
	}

	endpoint := fmt.Sprintf("%s/models/%s/%s/predictions", p.baseURL, parts[0], parts[1])
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return Response{}, NewPermanent(0, fmt.Errorf("%s: request: %w", p.id, err))
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	httpReq.Header.Set("Prefer", "wait=15")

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
		if isTransientStatus(resp.StatusCode) {
			return Response{}, NewTransient(resp.StatusCode, 0, fmt.Errorf("%s: %s: %s", p.id, resp.Status, msg))
		}
		return Response{}, NewPermanent(resp.StatusCode, fmt.Errorf("%s: %s: %s", p.id, resp.Status, msg))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxSuccessBody))
	if err != nil {
		return Response{}, NewTransient(0, 0, fmt.Errorf("%s: read: %w", p.id, err))
	}
	var pred struct {
		Status string          `json:"status"`
		Error  string          `json:"error"`
		Output json.RawMessage `json:"output"`
	}
	if err := json.Unmarshal(raw, &pred); err != nil {
		return Response{}, NewTransient(0, 0, fmt.Errorf("%s: decode: %w", p.id, err))
	}
	if pred.Error != "" {
		return Response{}, NewPermanent(resp.StatusCode, fmt.Errorf("%s: %s", p.id, pred.Error))
	}
	text := extractReplicateOutput(pred.Output)
	if text == "" {
		return Response{}, NewTransient(resp.StatusCode, 0, fmt.Errorf("%s: %w (status=%q)", p.id, ErrEmptyCompletion, pred.Status))
	}
	return Response{Text: text, Model: model}, nil
}

func extractReplicateOutput(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return strings.TrimSpace(str)
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		return strings.TrimSpace(strings.Join(list, ""))
	}
	return ""
}
