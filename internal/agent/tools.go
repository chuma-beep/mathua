package agent

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	// maxListedDocuments bounds the bookmark tool. An answer that names twenty
	// documents is already more than a learner can act on.
	maxListedDocuments = 20
	// maxReadPages bounds one read call, and maxPageChars bounds one page, so a
	// model cannot be handed a whole document in one turn.
	maxReadPages = 8
	maxPageChars = 4000
)

var documentIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)

// NewLibraryTools returns the read-only tools over one learner's library.
func NewLibraryTools(library Library) ([]Tool, error) {
	if library == nil {
		return nil, errors.New("agent: nil library")
	}
	return []Tool{
		&listDocumentsTool{library: library},
		&readPagesTool{library: library},
	}, nil
}

// listDocumentsTool reports what the learner has imported. It answers "what do
// you have of mine" before any page is read.
type listDocumentsTool struct {
	library Library
}

func (t *listDocumentsTool) Name() string { return "documents.list" }

func (t *listDocumentsTool) Description() string {
	return "List the documents the learner has imported, newest first, with the extraction version when one exists."
}

func (t *listDocumentsTool) Args() string { return "No arguments." }

func (t *listDocumentsTool) Run(ctx context.Context, call Call) (Result, error) {
	if len(call.Args) > 0 {
		return Result{}, fmt.Errorf("%w: this tool takes no arguments", ErrInvalidArgs)
	}
	documents, err := t.library.Documents(ctx, call.StudentID, maxListedDocuments)
	if err != nil {
		return Result{}, err
	}
	if len(documents) == 0 {
		return Result{Content: "This learner has not imported any document."}, nil
	}
	var b strings.Builder
	b.WriteString("Imported documents, newest first:\n")
	for i, document := range documents {
		if i == maxListedDocuments {
			return Result{Content: b.String(), Truncated: true}, nil
		}
		version := "not read yet"
		if document.ExtractionVersion != "" {
			version = "text read: " + document.ExtractionVersion
		}
		fmt.Fprintf(&b, "- %s (id %s, %s, %s)\n", document.Name, document.ID, document.ContentType, version)
	}
	return Result{Content: b.String(), Truncated: len(documents) >= maxListedDocuments}, nil
}

// readPagesTool returns citable page text from one document. Every page it
// returns carries the document id, the extraction version and the page, so an
// answer built from it can be checked.
type readPagesTool struct {
	library Library
}

func (t *readPagesTool) Name() string { return "documents.pages" }

func (t *readPagesTool) Description() string {
	return "Read recorded pages from one imported document. Returns the page number, heading and text, with a citation for each page."
}

func (t *readPagesTool) Args() string {
	return `document_id (required, the id from documents.list), start (optional, 1-based page ordinal, default 1).`
}

func (t *readPagesTool) Run(ctx context.Context, call Call) (Result, error) {
	documentID, err := argString(call.Args, "document_id")
	if err != nil {
		return Result{}, err
	}
	if !documentIDPattern.MatchString(documentID) {
		return Result{}, fmt.Errorf("%w: invalid document id", ErrInvalidArgs)
	}
	start := int64(1)
	if raw, ok := call.Args["start"]; ok {
		start, err = argInt(raw)
		if err != nil {
			return Result{}, err
		}
		if start < 1 {
			return Result{}, fmt.Errorf("%w: start must be 1 or more", ErrInvalidArgs)
		}
	}
	for key := range call.Args {
		if key != "document_id" && key != "start" {
			return Result{}, fmt.Errorf("%w: unknown argument %q", ErrInvalidArgs, key)
		}
	}

	extraction, err := t.library.Extraction(ctx, call.StudentID, documentID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// Say the document is not there rather than leaking whether another
			// learner owns that id.
			return Result{Content: "No document with that id is in this learner's library."}, nil
		}
		return Result{}, err
	}
	if extraction == nil || len(extraction.Pages) == 0 {
		return Result{Content: "That document has no recorded text yet. Ask the learner to read it first."}, nil
	}
	first := int(start - 1)
	if first >= len(extraction.Pages) {
		return Result{}, fmt.Errorf("%w: start is past the last page", ErrInvalidArgs)
	}
	last := first + maxReadPages
	truncated := false
	if last < len(extraction.Pages) {
		truncated = true
	} else {
		last = len(extraction.Pages)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s, extraction version %d, pages %d to %d of %d:\n",
		extraction.DocumentName, extraction.Version, first+1, last, len(extraction.Pages))
	citations := make([]Citation, 0, last-first)
	for _, page := range extraction.Pages[first:last] {
		label := page.Heading
		if label == "" {
			if page.Number > 0 {
				label = fmt.Sprintf("page %d", page.Number)
			} else {
				label = fmt.Sprintf("section %d", page.Ordinal)
			}
		}
		text := page.Text
		if len(text) > maxPageChars {
			text = text[:maxPageChars]
			truncated = true
		}
		fmt.Fprintf(&b, "\n[%s]\n%s\n", label, text)
		citations = append(citations, Citation{
			DocumentID:        extraction.DocumentID,
			DocumentName:      extraction.DocumentName,
			ExtractionVersion: extraction.Version,
			Page:              page.Number,
			Ordinal:           page.Ordinal,
			Heading:           page.Heading,
			SHA256:            page.SHA256,
		})
	}
	return Result{Content: b.String(), Citations: citations, Truncated: truncated}, nil
}

func argString(args map[string]any, key string) (string, error) {
	raw, ok := args[key]
	if !ok {
		return "", fmt.Errorf("%w: %s is required", ErrInvalidArgs, key)
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%w: %s must be text", ErrInvalidArgs, key)
	}
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 200 {
		return "", fmt.Errorf("%w: %s is empty or too long", ErrInvalidArgs, key)
	}
	return value, nil
}

// argInt accepts the three shapes a model actually emits for a count: a JSON
// number decoded as float64, an int, and a numeric string.
func argInt(raw any) (int64, error) {
	switch value := raw.(type) {
	case int:
		return int64(value), nil
	case int64:
		return value, nil
	case float64:
		if value != float64(int64(value)) {
			return 0, fmt.Errorf("%w: expected a whole number", ErrInvalidArgs)
		}
		return int64(value), nil
	case string:
		var parsed int64
		if _, err := fmt.Sscanf(strings.TrimSpace(value), "%d", &parsed); err != nil {
			return 0, fmt.Errorf("%w: expected a whole number", ErrInvalidArgs)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("%w: expected a whole number", ErrInvalidArgs)
	}
}
