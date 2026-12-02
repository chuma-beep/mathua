// Package extractions turns a stored document into citable text and keeps every
// attempt as a version. It exists so a re-extraction is a new row rather than an
// overwrite: a learner correction or a confirmed Course Map edge can point at a
// version, and re-running the extractor cannot silently change what it pointed
// at.
//
// The service reads bytes through the document library, never from a request. It
// does not execute macros, follow links or call out to a converter process.
package extractions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extract"
)

// maxSourceBytes is the largest document the service will pull into memory. It
// matches the blob store's default ceiling, so an import that was accepted can
// always be extracted.
const maxSourceBytes = 64 << 20

var (
	// ErrInvalid means the request cannot become an extraction.
	ErrInvalid = errors.New("extractions: invalid request")
	// ErrNotFound means the learner has no such document or extraction.
	ErrNotFound = errors.New("extractions: not found")
	// ErrNotReady means the document has no published bytes to read.
	ErrNotReady = errors.New("extractions: document is not published")
	// ErrTooLarge means the source bytes exceed the reader's ceiling.
	ErrTooLarge = errors.New("extractions: document is too large")
)

// Extraction is one recorded run of the extractor. SHA256 is the digest of the
// ordered page digests, so two versions can be compared without diffing text.
type Extraction struct {
	ID          string
	StudentID   string
	DocumentID  string
	Version     int
	Algorithm   string
	ContentType string
	PageCount   int
	SHA256      string
	CreatedAt   time.Time
}

// Result is an extraction together with its pages.
type Result struct {
	Extraction Extraction
	Pages      []extract.Page
}

// Store is the versioned persistence boundary. Insert is append-only: a
// document and version pair is written once and never updated.
type Store interface {
	// Insert writes one version and its pages. It returns created=false with
	// the existing extraction when this document already holds that version.
	Insert(ctx context.Context, extraction Extraction, pages []extract.Page) (Extraction, bool, error)
	// Latest returns the highest version for one document, with its pages.
	Latest(ctx context.Context, studentID, documentID string) (*Result, error)
	// Get returns one version for one document.
	Get(ctx context.Context, studentID, documentID string, version int) (*Result, error)
	// List returns the versions for one document, newest first, without pages.
	List(ctx context.Context, studentID, documentID string) ([]Extraction, error)
}

// Validate checks an extraction and its pages before a store writes them. It is
// exported so an adapter fails with the same rules the service applies.
func Validate(extraction Extraction, pages []extract.Page) error {
	if strings.TrimSpace(extraction.ID) == "" || strings.TrimSpace(extraction.StudentID) == "" ||
		strings.TrimSpace(extraction.DocumentID) == "" {
		return fmt.Errorf("%w: id, student and document are required", ErrInvalid)
	}
	if extraction.Version <= 0 {
		return fmt.Errorf("%w: version must be positive", ErrInvalid)
	}
	if strings.TrimSpace(extraction.Algorithm) == "" || strings.TrimSpace(extraction.SHA256) == "" {
		return fmt.Errorf("%w: algorithm and digest are required", ErrInvalid)
	}
	if len(pages) == 0 {
		return fmt.Errorf("%w: an extraction needs at least one page", ErrInvalid)
	}
	for _, page := range pages {
		if page.Ordinal <= 0 || strings.TrimSpace(page.SHA256) == "" {
			return fmt.Errorf("%w: page %d is missing its ordinal or digest", ErrInvalid, page.Ordinal)
		}
	}
	return nil
}

// Service extracts library documents and records each run.
type Service struct {
	documents *documents.Service
	store     Store
	now       func() time.Time
	newID     func() (string, error)
}

// NewService requires a document library and a store. Neither has a degraded
// mode: an extraction that cannot be recorded must not run.
func NewService(library *documents.Service, store Store) (*Service, error) {
	if library == nil {
		return nil, errors.New("extractions: nil document library")
	}
	if store == nil {
		return nil, errors.New("extractions: nil extraction store")
	}
	return &Service{documents: library, store: store, now: time.Now, newID: randomID}, nil
}

// Extract reads one library document and records a version. Extracting the same
// bytes with the same algorithm returns the existing version instead of adding
// an identical one; a changed algorithm or different text adds the next version.
func (s *Service) Extract(ctx context.Context, studentID, documentID string, limits extract.Limits) (*Result, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(documentID) == "" {
		return nil, fmt.Errorf("%w: student and document are required", ErrInvalid)
	}
	reader, document, err := s.documents.Open(ctx, studentID, documentID)
	if err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	defer reader.Close()
	if document.State != documents.StateLibrary {
		return nil, ErrNotReady
	}
	data, err := readBounded(reader)
	if err != nil {
		return nil, err
	}
	result, err := extract.Text(data, document.ContentType, limits)
	if err != nil {
		return nil, err
	}
	digest := resultDigest(result.Pages)

	latest, err := s.store.Latest(ctx, studentID, documentID)
	if err != nil {
		return nil, err
	}
	if latest != nil && latest.Extraction.Algorithm == result.Version && latest.Extraction.SHA256 == digest {
		// The same bytes under the same algorithm produce the same text. A
		// repeated request is a no-op, so retrying cannot fill the version list
		// with identical rows.
		if _, err := s.documents.MarkExtracted(ctx, studentID, documentID, versionLabel(latest.Extraction.Version)); err != nil {
			return nil, err
		}
		return latest, nil
	}
	version := 1
	if latest != nil {
		version = latest.Extraction.Version + 1
	}
	id, err := s.newID()
	if err != nil || id == "" {
		return nil, errors.New("extractions: could not generate extraction id")
	}
	extraction := Extraction{
		ID:          id,
		StudentID:   studentID,
		DocumentID:  documentID,
		Version:     version,
		Algorithm:   result.Version,
		ContentType: result.ContentType,
		PageCount:   len(result.Pages),
		SHA256:      digest,
		CreatedAt:   s.now().UTC(),
	}
	if err := Validate(extraction, result.Pages); err != nil {
		return nil, err
	}
	stored, created, err := s.store.Insert(ctx, extraction, result.Pages)
	if err != nil {
		return nil, err
	}
	if !created {
		// Another request wrote this version first. Return its record rather
		// than pretending this attempt owns the row.
		existing, err := s.store.Get(ctx, studentID, documentID, stored.Version)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, ErrNotFound
		}
		return existing, nil
	}
	if _, err := s.documents.MarkExtracted(ctx, studentID, documentID, versionLabel(stored.Version)); err != nil {
		return &Result{Extraction: stored, Pages: result.Pages}, err
	}
	return &Result{Extraction: stored, Pages: result.Pages}, nil
}

// Latest returns the newest recorded version for one document.
func (s *Service) Latest(ctx context.Context, studentID, documentID string) (*Result, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(documentID) == "" {
		return nil, fmt.Errorf("%w: student and document are required", ErrInvalid)
	}
	result, err := s.store.Latest(ctx, studentID, documentID)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, ErrNotFound
	}
	return result, nil
}

// Version returns one recorded version for one document.
func (s *Service) Version(ctx context.Context, studentID, documentID string, version int) (*Result, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(documentID) == "" || version <= 0 {
		return nil, fmt.Errorf("%w: student, document and version are required", ErrInvalid)
	}
	result, err := s.store.Get(ctx, studentID, documentID, version)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, ErrNotFound
	}
	return result, nil
}

// Versions returns the recorded versions for one document, newest first.
func (s *Service) Versions(ctx context.Context, studentID, documentID string) ([]Extraction, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(documentID) == "" {
		return nil, fmt.Errorf("%w: student and document are required", ErrInvalid)
	}
	return s.store.List(ctx, studentID, documentID)
}

// versionLabel is the value stored on the document record. It names the version
// the document currently points at without changing the extraction rows.
func versionLabel(version int) string {
	return fmt.Sprintf("v%d", version)
}

// resultDigest hashes the ordered page digests. Two runs over the same bytes
// with the same algorithm produce the same value; a page reordering or an edited
// page changes it.
func resultDigest(pages []extract.Page) string {
	sum := sha256.New()
	for _, page := range pages {
		_, _ = io.WriteString(sum, page.SHA256)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// readBounded reads a document into memory under the service ceiling. The limit
// is enforced on the bytes actually read, not on a declared length.
func readBounded(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxSourceBytes+1))
	if err != nil {
		return nil, fmt.Errorf("extractions: read document: %w", err)
	}
	if len(data) > maxSourceBytes {
		return nil, fmt.Errorf("%w: source exceeds %d bytes", ErrTooLarge, maxSourceBytes)
	}
	return data, nil
}

func randomID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
