package extractions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/jobs"
)

// JobKind is the durable queue kind for one document extraction. A job carries
// only the document id: the owner comes from the queue row, never from the
// payload, so a forged payload cannot read another learner's document.
const JobKind = "document.extract"

// maxJobPayload bounds the row a handler will decode. The payload is a single
// short id, so anything larger is not a job this build wrote.
const maxJobPayload = 4 << 10

var documentIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)

// jobPayload is the private body of a document.extract job.
type jobPayload struct {
	DocumentID string `json:"document_id"`
}

// ErrInvalidQueue means no durable queue is attached, so nothing can be
// enqueued. It is a configuration answer, not a learner error.
var ErrInvalidQueue = errors.New("extractions: no job queue is configured")

// Enqueue schedules one extraction for a learner's document. It checks the
// document belongs to that learner before a row is written, so a job can never
// name an id the caller could not have opened directly.
//
// The idempotency key pairs the document with the version the document points
// at. Two taps on the same unread document collapse into one row; a re-extract
// after a version exists gets a new key, because the pointer has moved.
func (s *Service) Enqueue(ctx context.Context, queue jobs.Store, studentID, documentID string) (*jobs.Job, error) {
	if queue == nil {
		return nil, ErrInvalidQueue
	}
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(documentID) == "" {
		return nil, fmt.Errorf("%w: student and document are required", ErrInvalid)
	}
	if !documentIDPattern.MatchString(documentID) {
		return nil, fmt.Errorf("%w: document id is not a library id", ErrInvalid)
	}
	document, err := s.documents.Get(ctx, studentID, documentID)
	if err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if document.State != documents.StateLibrary {
		return nil, ErrNotReady
	}
	payload, err := json.Marshal(jobPayload{DocumentID: document.ID})
	if err != nil {
		return nil, fmt.Errorf("extractions: encode job: %w", err)
	}
	return queue.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:      studentID,
		Kind:           JobKind,
		IdempotencyKey: document.ID + ":" + document.ExtractionVersion,
		Payload:        payload,
	})
}

// JobHandler returns the worker handler for this service. The handler decodes
// the payload defensively and extracts the document for the job's owner; it
// never trusts a student id or a path from the payload.
func (s *Service) JobHandler() jobs.Handler {
	return func(ctx context.Context, job jobs.Job) error {
		if job.Kind != JobKind {
			return fmt.Errorf("%w: unexpected kind %q", ErrInvalid, job.Kind)
		}
		if strings.TrimSpace(job.StudentID) == "" {
			return fmt.Errorf("%w: job has no owner", ErrInvalid)
		}
		if len(job.Payload) == 0 || len(job.Payload) > maxJobPayload {
			return fmt.Errorf("%w: job payload is empty or too large", ErrInvalid)
		}
		var payload jobPayload
		if err := json.Unmarshal(job.Payload, &payload); err != nil {
			return fmt.Errorf("%w: job payload is not JSON", ErrInvalid)
		}
		if !documentIDPattern.MatchString(payload.DocumentID) {
			return fmt.Errorf("%w: job names no usable document", ErrInvalid)
		}
		_, err := s.Extract(ctx, job.StudentID, payload.DocumentID, extract.Limits{})
		return err
	}
}
