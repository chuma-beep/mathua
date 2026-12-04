package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnthropicProviderChatSuccess(t *testing.T) {
	var gotKey, gotVersion, gotSystem string
	var gotMessages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path = %q, want /v1/messages", r.URL.Path)
		}
		gotKey = r.Header.Get("x-api-key")
		gotVersion = r.Header.Get("anthropic-version")
		var body anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotSystem = body.System
		gotMessages = len(body.Messages)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model":"claude-3-5-haiku-latest",
			"stop_reason":"end_turn",
			"content":[{"type":"text","text":"{\"matches\":[]}"}],
			"usage":{"input_tokens":12,"output_tokens":7}
		}`))
	}))
	defer srv.Close()

	p, err := NewAnthropicProvider(AnthropicConfig{
		ID:      "byok-anthropic",
		BaseURL: srv.URL,
		APIKey:  "sk-ant-test-key",
		Model:   "claude-3-5-haiku-latest",
		Policy: Policy{
			MaxClass:            DataPseudonymous,
			ProductionPermitted: true,
			Retention:           RetentionTemporary,
			Source:              "learner-byok",
		},
	})
	if err != nil {
		t.Fatalf("NewAnthropicProvider: %v", err)
	}

	resp, err := p.Chat(context.Background(), Request{
		Messages: []Message{
			{Role: RoleSystem, Content: "Return JSON only."},
			{Role: RoleUser, Content: "Map vector spaces."},
		},
		MaxTokens: 256,
		JSON:      true,
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if gotKey != "sk-ant-test-key" {
		t.Errorf("x-api-key = %q, want sk-ant-test-key", gotKey)
	}
	if gotVersion != anthropicAPIVersion {
		t.Errorf("anthropic-version = %q, want %q", gotVersion, anthropicAPIVersion)
	}
	if gotSystem != "Return JSON only." {
		t.Errorf("system = %q", gotSystem)
	}
	if gotMessages != 1 {
		t.Errorf("messages len = %d, want 1", gotMessages)
	}
	if resp.Text != `{"matches":[]}` || resp.PromptTokens != 12 || resp.OutputTokens != 7 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestAnthropicProviderErrorsAndTruncation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("x-api-key") {
		case "bad-key":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid x-api-key"}}`))
		case "trunc-key":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"model":"claude","stop_reason":"max_tokens","content":[{"type":"text","text":"partial"}]}`))
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"rate limited"}}`))
		}
	}))
	defer srv.Close()

	makeProv := func(key string) *AnthropicProvider {
		p, err := NewAnthropicProvider(AnthropicConfig{
			ID:      "byok-anthropic",
			BaseURL: srv.URL,
			APIKey:  key,
			Model:   "claude-3-5-haiku-latest",
		})
		if err != nil {
			t.Fatalf("NewAnthropicProvider: %v", err)
		}
		return p
	}

	_, err := makeProv("bad-key").Chat(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hi"}}})
	if err == nil || IsTransient(err) {
		t.Errorf("401 should be permanent error, got %v", err)
	}

	_, err = makeProv("trunc-key").Chat(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hi"}}})
	if !errors.Is(err, ErrTruncated) || !IsTransient(err) {
		t.Errorf("max_tokens should return transient ErrTruncated, got %v", err)
	}

	_, err = makeProv("rate-key").Chat(context.Background(), Request{Messages: []Message{{Role: RoleUser, Content: "hi"}}})
	if err == nil || !IsTransient(err) {
		t.Errorf("429 should be transient error, got %v", err)
	}
}
