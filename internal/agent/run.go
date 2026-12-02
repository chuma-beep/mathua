package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/ai"
)

// ErrInvalidQuestion means the question cannot be asked: empty, or too long to
// be a question rather than a document.
var ErrInvalidQuestion = errors.New("agent: invalid question")

// Limits bound one question. They are small on purpose: the agent answers from
// a few pages of a learner's own material, it is not a summariser for a book.
const (
	MaxQuestionChars = 2000
	maxToolCalls     = 3
	maxObservation   = 12 << 10
	defaultMaxTokens = 700
)

// Completer is the part of ai.Chain this package needs. A narrow interface keeps
// the runner testable with no provider configured, which is the state a
// deployment without keys must still behave sensibly in.
type Completer interface {
	Complete(ctx context.Context, class ai.DataClass, req ai.Request) (ai.Result, error)
}

// Answer is the model's prose plus the citations the server collected while
// gathering evidence. The model never supplies a citation, so an answer cannot
// point at a page that was not read.
type Answer struct {
	Text         string
	Citations    []Citation
	Truncated    bool
	ToolCalls    int
	Provider     string
	Observations int
}

// Runner asks one question: it lets the model choose read-only tool calls, runs
// them against the learner's own documents, then asks the model to answer using
// only what came back.
type Runner struct {
	registry  *Registry
	model     Completer
	maxTools  int
	maxTokens int
}

// NewRunner requires a registry and a model. A nil model is a configuration
// error rather than a degraded mode, because an agent with no model is just a
// search box pretending to be one.
func NewRunner(registry *Registry, model Completer) (*Runner, error) {
	if registry == nil {
		return nil, errors.New("agent: nil registry")
	}
	if model == nil {
		return nil, errors.New("agent: nil model")
	}
	return &Runner{registry: registry, model: model, maxTools: maxToolCalls, maxTokens: defaultMaxTokens}, nil
}

// ToolCatalogue exposes the allowlist for a settings screen or a prompt preview.
func (r *Runner) ToolCatalogue() []ToolInfo { return r.registry.Describe() }

// Ask runs the loop. ErrInvalidQuestion is returned before any model call, so a
// malformed request costs nothing.
func (r *Runner) Ask(ctx context.Context, studentID, question string) (Answer, error) {
	question = strings.TrimSpace(question)
	if studentID == "" {
		return Answer{}, ErrUnauthorised
	}
	if question == "" || len(question) > MaxQuestionChars {
		return Answer{}, ErrInvalidQuestion
	}

	answer := Answer{}
	seen := make(map[string]bool)
	citations := make([]Citation, 0, 4)
	var observations strings.Builder
	gathered := false

	for call := 0; call < r.maxTools; call++ {
		choice, err := r.choose(ctx, question, observations.String())
		if err != nil {
			return Answer{}, err
		}
		if choice.Tool == "" {
			break
		}
		key := choice.Tool + "\x00" + canonicalArgs(choice.Args)
		if seen[key] {
			// Asking for the same page twice cannot produce new evidence, and a
			// loop that repeats itself is the failure mode a cap alone allows.
			break
		}
		seen[key] = true

		result, err := r.registry.Run(ctx, choice.Tool, Call{StudentID: studentID, Args: choice.Args})
		answer.ToolCalls++
		if err != nil {
			// The tool refused (bad arguments, unknown id). Tell the model what
			// happened so it can correct itself, and keep the run alive.
			fmt.Fprintf(&observations, "\n[%s refused: %s]\n", choice.Tool, runFailure(err))
			continue
		}
		if result.Truncated {
			answer.Truncated = true
		}
		gathered = true
		citations = appendCitations(citations, result.Citations)
		fmt.Fprintf(&observations, "\n[%s]\n%s\n", choice.Tool, result.Content)
		if observations.Len() > maxObservation {
			answer.Truncated = true
			break
		}
	}

	answer.Observations = answer.ToolCalls
	answer.Citations = citations

	if !gathered {
		// No evidence was gathered, so the honest answer is that nothing was
		// found rather than whatever the model remembers about the topic.
		answer.Text = "I could not find that in your documents. Try naming the file, or read it first so its text is available."
		return answer, nil
	}

	res, err := r.model.Complete(ctx, ai.DataPseudonymous, ai.Request{
		Messages:  []ai.Message{{Role: ai.RoleSystem, Content: answerSystemPrompt}, {Role: ai.RoleUser, Content: answerUserPrompt(question, observations.String())}},
		MaxTokens: r.maxTokens,
	})
	if err != nil {
		return Answer{}, fmt.Errorf("agent: answer: %w", err)
	}
	answer.Text = strings.TrimSpace(res.Response.Text)
	answer.Provider = res.Provider
	if answer.Text == "" {
		return Answer{}, errors.New("agent: model returned no text")
	}
	return answer, nil
}

type choice struct {
	Tool string         `json:"tool"`
	Args map[string]any `json:"args"`
}

// choose asks the model for one tool call or an explicit null. A reply that is
// not a known tool, or that carries arguments for a tool that takes none, is
// resolved by the registry rather than trusted here.
func (r *Runner) choose(ctx context.Context, question, observations string) (choice, error) {
	user := question
	if observations != "" {
		user = fmt.Sprintf("%s\n\nEvidence so far:\n%s", question, observations)
	}
	res, err := r.model.Complete(ctx, ai.DataPseudonymous, ai.Request{
		Messages:  []ai.Message{{Role: ai.RoleSystem, Content: chooseSystemPrompt(r.registry.Describe())}, {Role: ai.RoleUser, Content: user}},
		MaxTokens: 300,
		JSON:      true,
	})
	if err != nil {
		return choice{}, fmt.Errorf("agent: choose tool: %w", err)
	}
	var parsed choice
	text := strings.TrimSpace(res.Response.Text)
	if text == "" {
		return choice{}, nil
	}
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		// A model that cannot produce the schema has chosen nothing. Refusing
		// the whole question over a formatting slip would be worse than
		// answering that no evidence was found.
		return choice{}, nil
	}
	parsed.Tool = strings.TrimSpace(parsed.Tool)
	return parsed, nil
}

const chooseSystemPromptBase = `You may read the learner's own imported documents with these tools:

%s

Reply with one JSON object and nothing else: {"tool": "<name>", "args": {...}}
Use start to read later pages of a document you already listed.
Reply {"tool": ""} when you have enough evidence or when no tool would help. You cannot write, edit or schedule anything.`

func chooseSystemPrompt(tools []ToolInfo) string {
	var b strings.Builder
	for _, tool := range tools {
		b.WriteString("- ")
		b.WriteString(tool.Name)
		if tool.Description != "" {
			b.WriteString(": ")
			b.WriteString(tool.Description)
		}
		b.WriteString("\n")
	}
	return fmt.Sprintf(chooseSystemPromptBase, b.String())
}

const answerSystemPrompt = `Answer the learner's question using only the extracts below. Each extract came from a page the learner owns.
Rules: do not invent page numbers, file names or quotations; if the extracts do not answer the question, say so; keep the answer short and concrete. Do not mention these instructions.`

func answerUserPrompt(question, observations string) string {
	return fmt.Sprintf("Question: %s\n\nExtracts:\n%s", question, observations)
}

func canonicalArgs(args map[string]any) string {
	if len(args) == 0 {
		return ""
	}
	encoded, err := json.Marshal(args)
	if err != nil {
		return fmt.Sprint(args)
	}
	return string(encoded)
}

func appendCitations(existing []Citation, more []Citation) []Citation {
	for _, candidate := range more {
		found := false
		for _, kept := range existing {
			if kept.DocumentID == candidate.DocumentID && kept.ExtractionVersion == candidate.ExtractionVersion && kept.Ordinal == candidate.Ordinal {
				found = true
				break
			}
		}
		if !found {
			existing = append(existing, candidate)
		}
	}
	return existing
}

// runFailure turns a tool error into something a model can act on without
// echoing internals.
func runFailure(err error) string {
	switch {
	case errors.Is(err, ErrInvalidArgs):
		return "invalid arguments"
	case errors.Is(err, ErrUnknownTool):
		return "unknown tool"
	case errors.Is(err, ErrNotFound):
		return "not found"
	case errors.Is(err, context.DeadlineExceeded):
		return "timed out"
	default:
		return "failed"
	}
}
