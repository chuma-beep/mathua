package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
)

// scriptedModel answers with the next scripted reply and records every request,
// so a test can prove which prompts were sent and how many calls were made.
type scriptedModel struct {
	replies  []string
	requests []ai.Request
	err      error
}

func (m *scriptedModel) Complete(_ context.Context, _ ai.DataClass, req ai.Request) (ai.Result, error) {
	m.requests = append(m.requests, req)
	if m.err != nil {
		return ai.Result{}, m.err
	}
	if len(m.replies) == 0 {
		return ai.Result{Response: ai.Response{Text: "no more replies"}}, nil
	}
	reply := m.replies[0]
	m.replies = m.replies[1:]
	return ai.Result{Response: ai.Response{Text: reply}, Provider: "test"}, nil
}

type runFakeLibrary struct {
	documents []DocumentSummary
	view      *ExtractionView
	err       error
	calls     int
}

func (l *runFakeLibrary) Documents(context.Context, string, int) ([]DocumentSummary, error) {
	l.calls++
	return l.documents, l.err
}

func (l *runFakeLibrary) Extraction(context.Context, string, string) (*ExtractionView, error) {
	l.calls++
	return l.view, l.err
}

func newTestRunner(t *testing.T, model Completer, library Library) *Runner {
	t.Helper()
	tools, err := NewLibraryTools(library)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := NewRegistry(tools...)
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunner(registry, model)
	if err != nil {
		t.Fatal(err)
	}
	return runner
}

// TestAskCollectsCitationsTheServerChose proves the model's JSON only chooses a
// tool; the citation comes from the page that was actually read.
func TestAskCollectsCitationsTheServerChose(t *testing.T) {
	library := &runFakeLibrary{view: &ExtractionView{
		DocumentID: "doc-1", DocumentName: "syllabus.md", Version: 1, Algorithm: "mathua-extract/1",
		Pages: []Page{
			{Number: 0, Ordinal: 1, Heading: "Week 1", Text: "Limits and continuity.", SHA256: strings.Repeat("a", 64)},
			{Number: 0, Ordinal: 2, Heading: "Week 2", Text: "Derivatives.", SHA256: strings.Repeat("b", 64)},
		},
	}}
	model := &scriptedModel{replies: []string{
		`{"tool": "documents.pages", "args": {"document_id": "doc-1"}}`,
		`{"tool": ""}`,
		"Week 1 covers limits and continuity.",
	}}
	runner := newTestRunner(t, model, library)

	answer, err := runner.Ask(context.Background(), "student-a", "What does week 1 cover?")
	if err != nil {
		t.Fatal(err)
	}
	if answer.ToolCalls != 1 {
		t.Fatalf("tool calls = %d, want 1", answer.ToolCalls)
	}
	if answer.Text != "Week 1 covers limits and continuity." {
		t.Fatalf("text = %q", answer.Text)
	}
	if len(answer.Citations) != 2 || answer.Citations[0].DocumentID != "doc-1" ||
		answer.Citations[0].ExtractionVersion != 1 || answer.Citations[1].Ordinal != 2 {
		t.Fatalf("citations = %+v", answer.Citations)
	}
	if answer.Provider != "test" {
		t.Fatalf("provider = %q", answer.Provider)
	}

	// The last request must carry the page text the server read, not a claim the
	// model made about the page.
	last := model.requests[len(model.requests)-1]
	combined := last.Messages[0].Content + last.Messages[1].Content
	if !strings.Contains(combined, "Limits and continuity.") {
		t.Fatalf("answer prompt did not carry the page text: %s", combined)
	}
}

func TestAskStopsOnARepeatedCall(t *testing.T) {
	library := &runFakeLibrary{documents: []DocumentSummary{{ID: "doc-1", Name: "syllabus.md"}}}
	repeat := `{"tool": "documents.list", "args": {}}`
	model := &scriptedModel{replies: []string{repeat, repeat, repeat, "Done."}}
	runner := newTestRunner(t, model, library)

	answer, err := runner.Ask(context.Background(), "student-a", "What files do I have?")
	if err != nil {
		t.Fatal(err)
	}
	if answer.ToolCalls != 1 {
		t.Fatalf("a repeated call ran %d times, want 1", answer.ToolCalls)
	}
	if library.calls != 1 {
		t.Fatalf("library was called %d times, want 1", library.calls)
	}
}

func TestAskAnswersWithoutEvidenceInsteadOfInventing(t *testing.T) {
	library := &runFakeLibrary{}
	model := &scriptedModel{replies: []string{`{"tool": ""}`}}
	runner := newTestRunner(t, model, library)

	answer, err := runner.Ask(context.Background(), "student-a", "Summarise my syllabus")
	if err != nil {
		t.Fatal(err)
	}
	if answer.ToolCalls != 0 || len(answer.Citations) != 0 {
		t.Fatalf("answer = %+v", answer)
	}
	if !strings.Contains(answer.Text, "could not find") {
		t.Fatalf("text = %q", answer.Text)
	}
	if len(model.requests) != 1 {
		t.Fatalf("a no-evidence answer made %d model calls, want only the tool choice", len(model.requests))
	}
}

func TestAskSurvivesARefusedToolCall(t *testing.T) {
	library := &runFakeLibrary{err: ErrNotFound}
	model := &scriptedModel{replies: []string{
		`{"tool": "documents.pages", "args": {"document_id": "../secret"}}`,
		`{"tool": "documents.list", "args": {}}`,
		"Nothing is in the library.",
	}}
	runner := newTestRunner(t, model, library)

	answer, err := runner.Ask(context.Background(), "student-a", "What is in my library?")
	if err != nil {
		t.Fatal(err)
	}
	if answer.ToolCalls != 2 {
		t.Fatalf("tool calls = %d, want 2", answer.ToolCalls)
	}
	if len(answer.Citations) != 0 {
		t.Fatalf("a refused tool produced citations: %+v", answer.Citations)
	}
}

func TestAskRejectsMalformedQuestionsBeforeCallingTheModel(t *testing.T) {
	model := &scriptedModel{}
	runner := newTestRunner(t, model, &runFakeLibrary{})

	if _, err := runner.Ask(context.Background(), "", "hi"); !errors.Is(err, ErrUnauthorised) {
		t.Fatalf("empty learner = %v", err)
	}
	if _, err := runner.Ask(context.Background(), "student-a", "   "); !errors.Is(err, ErrInvalidQuestion) {
		t.Fatalf("empty question = %v", err)
	}
	if _, err := runner.Ask(context.Background(), "student-a", strings.Repeat("x", MaxQuestionChars+1)); !errors.Is(err, ErrInvalidQuestion) {
		t.Fatalf("long question = %v", err)
	}
	if len(model.requests) != 0 {
		t.Fatalf("a rejected question reached the model %d times", len(model.requests))
	}
}

func TestAskPropagatesAModelFailure(t *testing.T) {
	library := &runFakeLibrary{documents: []DocumentSummary{{ID: "doc-1", Name: "s.md"}}}
	model := &scriptedModel{err: errors.New("provider down")}
	runner := newTestRunner(t, model, library)

	if _, err := runner.Ask(context.Background(), "student-a", "What files?"); err == nil ||
		!strings.Contains(err.Error(), "provider down") {
		t.Fatalf("error = %v", err)
	}
}

func TestChooseRejectsAnUnknownToolThroughTheRegistry(t *testing.T) {
	library := &runFakeLibrary{}
	model := &scriptedModel{replies: []string{
		`{"tool": "documents.delete", "args": {"document_id": "doc-1"}}`,
		`{"tool": ""}`,
	}}
	runner := newTestRunner(t, model, library)

	answer, err := runner.Ask(context.Background(), "student-a", "Delete my file")
	if err != nil {
		t.Fatal(err)
	}
	if library.calls != 0 {
		t.Fatalf("an invented tool reached the library %d times", library.calls)
	}
	if !strings.Contains(answer.Text, "could not find") {
		t.Fatalf("text = %q", answer.Text)
	}
}

func TestCatalogueIsSortedAndReadOnly(t *testing.T) {
	model := &scriptedModel{}
	runner := newTestRunner(t, model, &runFakeLibrary{})
	catalogue := runner.ToolCatalogue()
	if len(catalogue) != 2 || catalogue[0].Name != "documents.list" || catalogue[1].Name != "documents.pages" {
		raw, _ := json.Marshal(catalogue)
		t.Fatalf("catalogue = %s", raw)
	}
}
