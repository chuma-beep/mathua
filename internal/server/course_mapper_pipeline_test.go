package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/coursemapper"
)

// The AI pipeline is optional infrastructure, so its failure modes are part of
// the contract: a document must still map when the provider is off, slow, out
// of allowance or broken. These tests drive mapCourseDocument directly with a
// chain over a stub provider, which is the only way to see both branches
// without a network call.

type stubProvider struct {
	chat func(ctx context.Context, req ai.Request) (ai.Response, error)
}

func (p *stubProvider) ID() string { return "stub" }

func (p *stubProvider) Policy() ai.Policy {
	return ai.Policy{
		MaxClass:            ai.DataPseudonymous,
		ProductionPermitted: true,
		Retention:           ai.RetentionNone,
		Source:              "test",
	}
}

func (p *stubProvider) Capabilities() ai.Capabilities {
	return ai.Capabilities{ContextWindow: 8192, Models: []string{"stub"}, JSON: true}
}

func (p *stubProvider) Chat(ctx context.Context, req ai.Request) (ai.Response, error) {
	return p.chat(ctx, req)
}

func stubChain(t *testing.T, chat func(ctx context.Context, req ai.Request) (ai.Response, error)) *ai.Chain {
	t.Helper()
	reg, err := ai.NewRegistry([]ai.Provider{&stubProvider{chat: chat}}, ai.Options{AllowDev: true})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	return ai.NewChain(reg).WithDeadline(5 * time.Second)
}

// pipelineChat answers Call 1 with two topics and Call 2 with the first
// candidate offered for each, which is what a compliant model does.
func pipelineChat(extractionA, extractionB string) func(context.Context, ai.Request) (ai.Response, error) {
	return func(_ context.Context, req ai.Request) (ai.Response, error) {
		var user string
		for _, m := range req.Messages {
			if m.Role == ai.RoleUser {
				user = m.Content
			}
		}
		if strings.Contains(user, "=== PAGE 1 ===") {
			return ai.Response{Text: `{"topics":[` + extractionA + `,` + extractionB + `]}`}, nil
		}
		var payload struct {
			Topics []struct {
				ID         string `json:"topic_id"`
				Candidates []struct {
					ConceptID string `json:"concept_id"`
				} `json:"candidates"`
			} `json:"topics"`
		}
		if err := json.Unmarshal([]byte(user), &payload); err != nil {
			return ai.Response{}, err
		}
		mappings := make([]string, 0, len(payload.Topics))
		for _, topic := range payload.Topics {
			if len(topic.Candidates) == 0 {
				continue
			}
			mappings = append(mappings, `{"topic_id":"`+topic.ID+`","concept_id":"`+topic.Candidates[0].ConceptID+`","confidence":"high","rationale":"test"}`)
		}
		return ai.Response{Text: `{"mappings":[` + strings.Join(mappings, ",") + `]}`}, nil
	}
}

func pipelineDoc() *coursemapper.ExtractedDocument {
	return &coursemapper.ExtractedDocument{
		PageCount:   4,
		Digest:      "=== PAGE 1 ===\nMatrix operations\nVector spaces\n",
		Topics:      []coursemapper.ExtractedTopic{{Name: "Matrix operations", SourceLocation: "p.1"}},
		Diagnostics: []string{"extractor=local"},
	}
}

func pipelineDiagnosticsHave(diags []string, want string) bool {
	for _, d := range diags {
		if strings.Contains(d, want) {
			return true
		}
	}
	return false
}

func TestMapCourseDocumentUsesThePipeline(t *testing.T) {
	s, _, _, _, studentID := courseMapperServer(t)
	s.aiChain = stubChain(t, pipelineChat(
		`{"raw_title":"Matrix Operations","normalized_math":"matrix operations","domains":["linear_algebra"],"source_page":1}`,
		`{"raw_title":"Vector Spaces","normalized_math":"vector spaces","domains":["linear_algebra"],"source_page":1}`,
	))

	topics, diags := s.mapCourseDocument(context.Background(), studentID, pipelineDoc())
	if !pipelineDiagnosticsHave(diags, "extractor=ai_v2") {
		t.Fatalf("diagnostics = %v, want the AI extractor", diags)
	}
	if !pipelineDiagnosticsHave(diags, "ai_provider=stub") {
		t.Fatalf("diagnostics = %v, want the provider", diags)
	}
	if !pipelineDiagnosticsHave(diags, "ai_mapped=2/2") {
		t.Fatalf("diagnostics = %v, want both topics mapped", diags)
	}
	if len(topics) != 2 {
		t.Fatalf("topics = %d, want 2", len(topics))
	}
	for _, topic := range topics {
		if topic.StudentConfirmed {
			t.Fatalf("%s was confirmed by the pipeline", topic.Name)
		}
		if topic.ConceptID == "" {
			t.Fatalf("%s has no concept", topic.Name)
		}
	}
}

func TestMapCourseDocumentFallsBackWhenDisabled(t *testing.T) {
	s, _, _, _, studentID := courseMapperServer(t)
	s.aiChain = stubChain(t, pipelineChat(
		`{"raw_title":"Matrix Operations","normalized_math":"matrix operations","domains":["linear_algebra"]}`,
		`{"raw_title":"Vector Spaces","normalized_math":"vector spaces","domains":["linear_algebra"]}`,
	))
	t.Setenv("MATHUA_COURSE_MAPPER_AI_PIPELINE", "0")

	doc := pipelineDoc()
	topics, diags := s.mapCourseDocument(context.Background(), studentID, doc)
	if pipelineDiagnosticsHave(diags, "extractor=ai_v2") {
		t.Fatalf("pipeline ran while disabled: %v", diags)
	}
	if len(topics) == 0 {
		t.Fatal("no topics from the deterministic mapper")
	}
}

func TestMapCourseDocumentFallsBackWhenTheProviderFails(t *testing.T) {
	s, _, _, _, studentID := courseMapperServer(t)
	s.aiChain = stubChain(t, func(context.Context, ai.Request) (ai.Response, error) {
		return ai.Response{}, &ai.Error{Kind: ai.ErrTransient}
	})

	topics, diags := s.mapCourseDocument(context.Background(), studentID, pipelineDoc())
	if !pipelineDiagnosticsHave(diags, "ai_extract=fallback:provider") {
		t.Fatalf("diagnostics = %v, want a provider fallback", diags)
	}
	if len(topics) == 0 {
		t.Fatal("no topics from the fallback mapper")
	}
}

func TestMapCourseDocumentEnforcesTheDailyCap(t *testing.T) {
	s, _, _, _, studentID := courseMapperServer(t)
	s.aiChain = stubChain(t, pipelineChat(
		`{"raw_title":"Matrix Operations","normalized_math":"matrix operations","domains":["linear_algebra"]}`,
		`{"raw_title":"Vector Spaces","normalized_math":"vector spaces","domains":["linear_algebra"]}`,
	))
	for i := 0; i < courseMapperAIDailyCapped; i++ {
		if _, diags := s.mapCourseDocument(context.Background(), studentID, pipelineDoc()); !pipelineDiagnosticsHave(diags, "extractor=ai_v2") {
			t.Fatalf("call %d did not use the pipeline: %v", i, diags)
		}
	}
	topics, diags := s.mapCourseDocument(context.Background(), studentID, pipelineDoc())
	if !pipelineDiagnosticsHave(diags, "ai_extract=fallback:daily_cap") {
		t.Fatalf("diagnostics = %v, want the daily cap fallback", diags)
	}
	if len(topics) == 0 {
		t.Fatal("the capped call produced no topics")
	}
}

func TestCourseMapperUploadRefusesWhenBusy(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	seedPremium(t, store, studentID)

	for i := 0; i < courseMapperAISlots; i++ {
		if !acquireCourseMapperSlot() {
			t.Fatal("could not take a slot")
		}
	}
	rec := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t))
	for i := 0; i < courseMapperAISlots; i++ {
		releaseCourseMapperSlot()
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("busy upload = %d, want 503: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != "5" {
		t.Fatalf("Retry-After = %q, want 5", got)
	}
}

// The chain must still report unavailable when no provider is configured, so
// the server never depends on the pipeline to answer an upload.
func TestCourseMapperUploadWorksWithoutAI(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	seedPremium(t, store, studentID)
	if rec := uploadCourseMapperDoc(t, mux, token, courseMapperDocx(t)); rec.Code != http.StatusOK {
		t.Fatalf("upload = %d: %s", rec.Code, rec.Body.String())
	}
}
