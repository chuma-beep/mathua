// Package agent is the read-only tool gateway for the integrations assistant.
//
// The model never touches the database, the blob store or a provider token. It
// may only name a tool and supply arguments; this package decides whether the
// name is allowed, builds the call from the authenticated learner rather than
// from the model, runs it and returns text with page citations. There is no
// write path in this package, and adding one would be a design change that has
// to pass the Phase 5 gate.
package agent

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	// ErrUnknownTool is returned for a name that is not in the registry. The
	// registry is an allowlist, so a model-invented name fails here rather than
	// reaching an implementation.
	ErrUnknownTool = errors.New("agent: unknown tool")
	// ErrUnauthorised means the call had no learner. A tool never falls back to
	// a request-supplied id, because that is how one learner reads another's
	// document.
	ErrUnauthorised = errors.New("agent: a learner is required")
	// ErrInvalidArgs means the arguments do not match the tool's schema.
	ErrInvalidArgs = errors.New("agent: invalid arguments")
	// ErrNotFound means the learner has no such document. It is deliberately
	// distinct from "no text yet", because the two deserve different answers.
	ErrNotFound = errors.New("agent: not found")
)

// Citation is the provenance every answer must carry. It names the document,
// the extraction version it was read from and the page, so a learner can check
// the claim against the source it came from.
type Citation struct {
	DocumentID        string `json:"document_id"`
	DocumentName      string `json:"document_name"`
	ExtractionVersion int    `json:"extraction_version"`
	Page              int    `json:"page"`
	Ordinal           int    `json:"ordinal"`
	Heading           string `json:"heading,omitempty"`
	SHA256            string `json:"sha256"`
}

// Call is one tool invocation. StudentID comes from the authenticated session
// and is never read out of Args.
type Call struct {
	StudentID string
	Args      map[string]any
}

// Result is what a tool returns. Content is plain text for the model; Citations
// are for the learner and are rendered beside the answer, not by the model.
type Result struct {
	Content   string     `json:"content"`
	Citations []Citation `json:"citations,omitempty"`
	// Truncated is true when the tool returned less than the full source, so an
	// answer cannot quietly claim to have read everything.
	Truncated bool `json:"truncated,omitempty"`
}

// Tool is one read-only capability.
type Tool interface {
	Name() string
	Description() string
	// Args describes the accepted arguments. It is a short human sentence, not
	// a JSON schema: the prompt builder uses it and the registry validates keys.
	Args() string
	Run(ctx context.Context, call Call) (Result, error)
}

// ToolInfo is the catalogue entry a prompt and the settings screen may show.
type ToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Args        string `json:"args"`
}

// Registry is the allowlist. It is built once at startup and is immutable
// afterwards, so a request cannot add a tool.
type Registry struct {
	tools map[string]Tool
}

// NewRegistry validates a fixed set of tools. A duplicate name is a programming
// error, not something to resolve at runtime.
func NewRegistry(tools ...Tool) (*Registry, error) {
	r := &Registry{tools: make(map[string]Tool, len(tools))}
	for _, tool := range tools {
		if tool == nil {
			return nil, errors.New("agent: nil tool")
		}
		name := strings.TrimSpace(tool.Name())
		if name == "" || len(name) > 64 {
			return nil, fmt.Errorf("agent: invalid tool name %q", tool.Name())
		}
		if _, exists := r.tools[name]; exists {
			return nil, fmt.Errorf("agent: duplicate tool %q", name)
		}
		r.tools[name] = tool
	}
	return r, nil
}

// Describe returns the catalogue in stable order.
func (r *Registry) Describe() []ToolInfo {
	if r == nil {
		return nil
	}
	out := make([]ToolInfo, 0, len(r.tools))
	for _, tool := range r.tools {
		out = append(out, ToolInfo{Name: tool.Name(), Description: tool.Description(), Args: tool.Args()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Run executes one allowlisted tool. The learner is checked here, so a tool
// implementation cannot forget it.
func (r *Registry) Run(ctx context.Context, name string, call Call) (Result, error) {
	if strings.TrimSpace(call.StudentID) == "" {
		return Result{}, ErrUnauthorised
	}
	if r == nil {
		return Result{}, ErrUnknownTool
	}
	tool, ok := r.tools[strings.TrimSpace(name)]
	if !ok {
		return Result{}, fmt.Errorf("%w: %s", ErrUnknownTool, name)
	}
	if len(call.Args) > 8 {
		return Result{}, fmt.Errorf("%w: too many arguments", ErrInvalidArgs)
	}
	result, err := tool.Run(ctx, call)
	if err != nil {
		return Result{}, err
	}
	if result.Content == "" && len(result.Citations) == 0 {
		result.Content = "No matching text was found."
	}
	return result, nil
}

// DocumentSummary is the list row the bookmark tool reports. It carries no bytes
// and no blob key.
type DocumentSummary struct {
	ID                string
	Name              string
	ContentType       string
	ExtractionVersion string
	UpdatedAt         time.Time
}

// Page is one citable unit of extracted text.
type Page struct {
	Number  int
	Ordinal int
	Heading string
	Text    string
	SHA256  string
}

// ExtractionView is one recorded extraction version of one document.
type ExtractionView struct {
	DocumentID   string
	DocumentName string
	Version      int
	Algorithm    string
	Pages        []Page
}

// Library is the learner's own document source. An implementation must scope
// every read to studentID; the tools pass the authenticated id and never an
// argument-derived one.
type Library interface {
	Documents(ctx context.Context, studentID string, limit int) ([]DocumentSummary, error)
	Extraction(ctx context.Context, studentID, documentID string) (*ExtractionView, error)
}
