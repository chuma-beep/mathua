package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extractions"
)

// ServiceLibrary adapts the document library and the extraction service to the
// agent's Library. It is the only place the gateway touches those packages, so
// the tools stay testable against a fake and the ownership rules stay in one
// adapter rather than in each tool.
type ServiceLibrary struct {
	documents   *documents.Service
	extractions *extractions.Service
}

// NewServiceLibrary requires both services. Extraction without the library could
// not name a document, and the library without extraction could not cite a page.
func NewServiceLibrary(library *documents.Service, extraction *extractions.Service) (*ServiceLibrary, error) {
	if library == nil {
		return nil, errors.New("agent: nil document service")
	}
	if extraction == nil {
		return nil, errors.New("agent: nil extraction service")
	}
	return &ServiceLibrary{documents: library, extractions: extraction}, nil
}

// Documents implements Library. The service already scopes by student.
func (l *ServiceLibrary) Documents(ctx context.Context, studentID string, limit int) ([]DocumentSummary, error) {
	stored, err := l.documents.List(ctx, studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("agent: list documents: %w", err)
	}
	out := make([]DocumentSummary, 0, len(stored))
	for _, document := range stored {
		out = append(out, DocumentSummary{
			ID:                document.ID,
			Name:              document.Name,
			ContentType:       document.ContentType,
			ExtractionVersion: document.ExtractionVersion,
			UpdatedAt:         document.UpdatedAt,
		})
	}
	return out, nil
}

// Extraction implements Library. A document that is not the learner's answers
// ErrNotFound, and a document with no run yet answers nil so the tool can say
// the text has not been read rather than that the file does not exist.
func (l *ServiceLibrary) Extraction(ctx context.Context, studentID, documentID string) (*ExtractionView, error) {
	document, err := l.documents.Get(ctx, studentID, documentID)
	if err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("agent: read document: %w", err)
	}
	result, err := l.extractions.Latest(ctx, studentID, documentID)
	if err != nil {
		if errors.Is(err, extractions.ErrNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("agent: read extraction: %w", err)
	}
	pages := make([]Page, 0, len(result.Pages))
	for _, page := range result.Pages {
		pages = append(pages, Page{
			Number:  page.Number,
			Ordinal: page.Ordinal,
			Heading: page.Heading,
			Text:    page.Text,
			SHA256:  page.SHA256,
		})
	}
	return &ExtractionView{
		DocumentID:   document.ID,
		DocumentName: document.Name,
		Version:      result.Extraction.Version,
		Algorithm:    result.Extraction.Algorithm,
		Pages:        pages,
	}, nil
}
