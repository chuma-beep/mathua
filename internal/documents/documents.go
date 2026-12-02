// Package documents is the learner's document library. A document is a record
// of bytes that came from somewhere else, plus the evidence needed to prove
// which bytes they were: the source, the SHA-256 digest and the extraction
// version. The bytes themselves live in a blobs.Store, never in a database row.
//
// Import is deliberately one-way and idempotent. A second import of the same
// source bytes returns the existing record and stores nothing new, and a
// changed source creates a second record rather than replacing the first, so a
// learner correction cannot be erased by a later sync.
package documents

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/blobs"
)

const (
	// StateQuarantine holds bytes that were stored but not yet accepted.
	StateQuarantine = "quarantine"
	// StateLibrary holds bytes that passed the importer's checks.
	StateLibrary = "library"

	maxNameLen     = 300
	maxProviderLen = 64
	maxExternalLen = 200
	maxListLimit   = 100
)

var (
	// ErrInvalid means the import request cannot become a document.
	ErrInvalid = errors.New("documents: invalid import")
	// ErrNotFound means the learner has no document with that id.
	ErrNotFound = errors.New("documents: not found")
	// ErrLegacyWord means the file is a Word 97-2003 document. That format is a
	// binary container no text extractor here reads, so the importer refuses it
	// with a message the learner can act on rather than the generic unsupported
	// type. The modern .docx format is accepted.
	ErrLegacyWord = errors.New("documents: word 97-2003 is not supported")
)

// DefaultContentTypes is the set the importer accepts. It is small on purpose:
// a type that no extractor understands is a document that cannot be used, and
// storing it would only delay the rejection.
var DefaultContentTypes = []string{
	"application/pdf",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"text/plain",
	"text/markdown",
}

// Document is one imported source. ExtractionVersion is empty until an extractor
// has run; it exists so a re-extraction is a recorded event rather than an
// invisible overwrite.
type Document struct {
	ID                string
	StudentID         string
	Provider          string
	ExternalID        string
	Name              string
	ContentType       string
	Size              int64
	SHA256            string
	State             string
	SourceModifiedAt  time.Time
	ExtractionVersion string
	// Revision counts the versions of one source file, starting at 1. A
	// changed source is a new revision linked to the previous one, so a later
	// sync never overwrites a correction and never leaves two unrelated rows.
	Revision     int
	PreviousID   string
	SupersededBy string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Source is where the bytes came from. It is not a token and carries no URL the
// server would fetch on its own.
type Source struct {
	Provider   string
	ExternalID string
	Name       string
	ModifiedAt time.Time
}

// Store is the record boundary. Create returns created=false when an identical
// (learner, provider, source, digest) record already exists, and the existing
// row in that case.
type Store interface {
	Create(ctx context.Context, document Document) (Document, bool, error)
	Get(ctx context.Context, studentID, id string) (*Document, error)
	List(ctx context.Context, studentID string, limit int) ([]Document, error)
	Update(ctx context.Context, document Document) error
	Delete(ctx context.Context, studentID, id string) error
	// DeleteSource removes every revision of one source file for its owner and
	// returns the removed ids, so the caller can delete each set of bytes.
	// Deleting only the newest revision would leave hidden evidence behind.
	DeleteSource(ctx context.Context, studentID, provider, externalID string) ([]string, error)
}

// Limits are the service's own bounds, layered over the blob guard.
type Limits struct {
	MaxSize      int64
	ContentTypes []string
	Now          func() time.Time
}

// Service imports bytes into quarantine, records them, then promotes them to
// the library. It never reads a document back to a caller.
type Service struct {
	blobs blobs.Store
	store Store
	guard blobs.Guard
	now   func() time.Time
	newID func() (string, error)
}

// NewService requires both boundaries. A missing blob store is a programming
// error, not a degraded mode.
func NewService(store blobs.Store, records Store, limits Limits) (*Service, error) {
	if store == nil {
		return nil, errors.New("documents: nil blob store")
	}
	if records == nil {
		return nil, errors.New("documents: nil document store")
	}
	types := limits.ContentTypes
	if len(types) == 0 {
		types = DefaultContentTypes
	}
	guard := blobs.NewGuard(blobs.Limits{
		MaxSize:      limits.MaxSize,
		ContentTypes: types,
		Now:          limits.Now,
	})
	now := limits.Now
	if now == nil {
		now = time.Now
	}
	return &Service{blobs: store, store: records, guard: guard, now: now, newID: randomID}, nil
}

// ImportRequest is one download. Body is the provider's reader; the service
// closes it.
type ImportRequest struct {
	StudentID string
	Source    Source
	Body      io.ReadCloser
}

// Import stores the bytes and returns the library record. Re-importing the same
// bytes returns the existing record without writing a second object.
func (s *Service) Import(ctx context.Context, req ImportRequest) (Document, error) {
	if req.Body == nil {
		return Document{}, fmt.Errorf("%w: body is required", ErrInvalid)
	}
	defer req.Body.Close()
	if err := validateRequest(req); err != nil {
		return Document{}, err
	}
	id, err := s.newID()
	if err != nil || id == "" {
		return Document{}, errors.New("documents: could not generate document id")
	}
	quarantine := blobs.Key{TenantID: req.StudentID, State: blobs.StateQuarantine, ID: id}
	if err := quarantine.Validate(); err != nil {
		return Document{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	// A provider's declared type is advisory. The importer states the type it
	// will store, and the guard rejects anything outside the allowlist.
	if isLegacyWord(req.Source.Name) {
		return Document{}, fmt.Errorf("%w: %s", ErrLegacyWord, req.Source.Name)
	}
	contentType := normaliseType(req.Source.Name)
	if err := s.guard.Check(quarantine, contentType, 0); err != nil {
		return Document{}, err
	}
	info, err := s.blobs.Put(ctx, quarantine, req.Body, contentType)
	if err != nil {
		return Document{}, fmt.Errorf("documents: store bytes: %w", err)
	}

	now := s.now().UTC()
	document := Document{
		ID:               id,
		StudentID:        req.StudentID,
		Provider:         strings.TrimSpace(req.Source.Provider),
		ExternalID:       strings.TrimSpace(req.Source.ExternalID),
		Name:             strings.TrimSpace(req.Source.Name),
		ContentType:      info.ContentType,
		Size:             info.Size,
		SHA256:           info.SHA256,
		State:            StateQuarantine,
		SourceModifiedAt: req.Source.ModifiedAt.UTC(),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	stored, created, err := s.store.Create(ctx, document)
	if err != nil {
		// The record is the authority. Bytes without a record are orphaned.
		_ = s.blobs.Delete(ctx, quarantine)
		return Document{}, fmt.Errorf("documents: record: %w", err)
	}
	if !created {
		// Identical bytes already belong to this learner. Keep the original
		// record and discard the duplicate object rather than overwriting.
		_ = s.blobs.Delete(ctx, quarantine)
		return stored, nil
	}
	library := blobs.Key{TenantID: stored.StudentID, State: blobs.StateLibrary, ID: stored.ID}
	if err := s.blobs.Move(ctx, quarantine, library); err != nil {
		// The record stays quarantined, so the caller sees a document that is
		// not readable rather than a library entry with no bytes.
		return stored, fmt.Errorf("documents: publish: %w", err)
	}
	stored.State = StateLibrary
	stored.UpdatedAt = s.now().UTC()
	if err := s.store.Update(ctx, stored); err != nil {
		return stored, fmt.Errorf("documents: publish record: %w", err)
	}
	return stored, nil
}

// Get returns one of the learner's library documents.
func (s *Service) Get(ctx context.Context, studentID, id string) (*Document, error) {
	if studentID == "" || id == "" {
		return nil, fmt.Errorf("%w: student and id are required", ErrInvalid)
	}
	document, err := s.store.Get(ctx, studentID, id)
	if err != nil {
		return nil, err
	}
	if document == nil || document.StudentID != studentID {
		return nil, ErrNotFound
	}
	return document, nil
}

// Open returns the library bytes for one of the learner's documents. The caller
// closes the reader. Quarantined bytes are not readable: an import the service
// has not published must not be extractable.
func (s *Service) Open(ctx context.Context, studentID, id string) (io.ReadCloser, Document, error) {
	document, err := s.Get(ctx, studentID, id)
	if err != nil {
		return nil, Document{}, err
	}
	if document.State != StateLibrary {
		return nil, *document, fmt.Errorf("%w: document is not published", ErrNotFound)
	}
	reader, _, err := s.blobs.Open(ctx, blobs.Key{TenantID: studentID, State: blobs.StateLibrary, ID: id})
	if err != nil {
		if errors.Is(err, blobs.ErrNotFound) {
			return nil, *document, ErrNotFound
		}
		return nil, *document, fmt.Errorf("documents: open bytes: %w", err)
	}
	return reader, *document, nil
}

// MarkExtracted records which extraction version is current for a document. It
// changes one field and never touches the source identity, the digest or the
// state, so the record still proves which bytes were read.
func (s *Service) MarkExtracted(ctx context.Context, studentID, id, version string) (Document, error) {
	if studentID == "" || id == "" || strings.TrimSpace(version) == "" {
		return Document{}, fmt.Errorf("%w: student, id and version are required", ErrInvalid)
	}
	document, err := s.Get(ctx, studentID, id)
	if err != nil {
		return Document{}, err
	}
	if document.ExtractionVersion == version {
		return *document, nil
	}
	document.ExtractionVersion = strings.TrimSpace(version)
	document.UpdatedAt = s.now().UTC()
	if err := s.store.Update(ctx, *document); err != nil {
		return Document{}, err
	}
	return *document, nil
}

// List returns the learner's library documents, newest first. Quarantined
// records are never included: a learner cannot see bytes the importer has not
// accepted.
func (s *Service) List(ctx context.Context, studentID string, limit int) ([]Document, error) {
	if studentID == "" {
		return nil, fmt.Errorf("%w: student is required", ErrInvalid)
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	all, err := s.store.List(ctx, studentID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Document, 0, len(all))
	for _, document := range all {
		if document.State != StateLibrary {
			continue
		}
		if document.StudentID != studentID {
			continue
		}
		out = append(out, document)
	}
	return out, nil
}

// Delete removes the record and its object. It is idempotent at the storage
// level, and a missing record still returns ErrNotFound so a caller can tell
// the two apart.
func (s *Service) Delete(ctx context.Context, studentID, id string) error {
	if studentID == "" || id == "" {
		return fmt.Errorf("%w: student and id are required", ErrInvalid)
	}
	document, err := s.store.Get(ctx, studentID, id)
	if err != nil {
		return err
	}
	if document == nil || document.StudentID != studentID {
		return ErrNotFound
	}
	removed, err := s.store.DeleteSource(ctx, studentID, document.Provider, document.ExternalID)
	if err != nil {
		return err
	}
	for _, id := range removed {
		for _, state := range []string{blobs.StateQuarantine, blobs.StateLibrary} {
			if err := s.blobs.Delete(ctx, blobs.Key{TenantID: studentID, State: state, ID: id}); err != nil {
				return fmt.Errorf("documents: delete bytes: %w", err)
			}
		}
	}
	return nil
}

func validateRequest(req ImportRequest) error {
	if strings.TrimSpace(req.StudentID) == "" {
		return fmt.Errorf("%w: student is required", ErrInvalid)
	}
	source := req.Source
	if strings.TrimSpace(source.Provider) == "" || len(source.Provider) > maxProviderLen {
		return fmt.Errorf("%w: provider is required", ErrInvalid)
	}
	if strings.TrimSpace(source.ExternalID) == "" || len(source.ExternalID) > maxExternalLen {
		return fmt.Errorf("%w: external id is required", ErrInvalid)
	}
	name := strings.TrimSpace(source.Name)
	if name == "" || len(name) > maxNameLen {
		return fmt.Errorf("%w: name is required and at most %d characters", ErrInvalid, maxNameLen)
	}
	return nil
}

// isLegacyWord reports whether the filename names a Word 97-2003 document. The
// extension is the only signal: providers disagree on the declared type for the
// same file, and a .doc is never a PDF or a modern Word document.
func isLegacyWord(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".doc")
}

// normaliseType maps a filename to the type the importer will store. The
// provider's declared type is not trusted: a PDF named .pdf is still parsed by
// the PDF extractor, and an unknown extension is stored as bytes and rejected
// by the allowlist.
func normaliseType(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".pdf"):
		return "application/pdf"
	case strings.HasSuffix(lower, ".docx"):
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case strings.HasSuffix(lower, ".md"), strings.HasSuffix(lower, ".markdown"):
		return "text/markdown"
	case strings.HasSuffix(lower, ".txt"):
		return "text/plain"
	default:
		return ""
	}
}

func randomID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
