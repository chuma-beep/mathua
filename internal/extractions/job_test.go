package extractions

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/jobs"
)

// memoryQueue is a jobs.Store that keeps rows in order and never claims them,
// so a test can inspect exactly what the service enqueued.
type memoryQueue struct {
	rows []*jobs.Job
	next int
}

func (q *memoryQueue) Enqueue(_ context.Context, req jobs.EnqueueRequest) (*jobs.Job, error) {
	for _, row := range q.rows {
		if row.StudentID == req.StudentID && row.Kind == req.Kind &&
			req.IdempotencyKey != "" && row.IdempotencyKey == req.IdempotencyKey {
			return row, nil
		}
	}
	q.next++
	job := &jobs.Job{
		ID:             "job-" + string(rune('0'+q.next)),
		StudentID:      req.StudentID,
		Kind:           req.Kind,
		IdempotencyKey: req.IdempotencyKey,
		Payload:        append([]byte(nil), req.Payload...),
		Status:         jobs.StatusQueued,
		MaxAttempts:    jobs.DefaultMaxAttempts,
	}
	q.rows = append(q.rows, job)
	return job, nil
}

func (q *memoryQueue) Claim(context.Context, string, time.Time, time.Duration) (*jobs.Job, error) {
	return nil, jobs.ErrNoJob
}

func (q *memoryQueue) Complete(context.Context, string, string, time.Time) error { return nil }

func (q *memoryQueue) Fail(context.Context, string, string, string, time.Time) error { return nil }

func (q *memoryQueue) Reap(context.Context, time.Time) (int, error) { return 0, nil }

func (q *memoryQueue) List(_ context.Context, studentID string, _ int) ([]*jobs.Job, error) {
	var out []*jobs.Job
	for _, row := range q.rows {
		if row.StudentID == studentID {
			out = append(out, row)
		}
	}
	return out, nil
}

func TestEnqueueNamesTheOwnerAndTheDocument(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	queue := &memoryQueue{}

	job, err := f.service.Enqueue(context.Background(), queue, "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Kind != JobKind {
		t.Fatalf("kind = %q, want %q", job.Kind, JobKind)
	}
	if job.StudentID != "student-a" {
		t.Fatalf("student = %q", job.StudentID)
	}
	if job.IdempotencyKey != document.ID+":" {
		t.Fatalf("idempotency key = %q, want %s: for an unread document", job.IdempotencyKey, document.ID)
	}
	var payload jobPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.DocumentID != document.ID {
		t.Fatalf("payload document = %q, want %q", payload.DocumentID, document.ID)
	}
	if strings.Contains(string(job.Payload), "student") {
		t.Fatalf("payload carries a student reference: %s", job.Payload)
	}

	// A second tap on the same unread document collapses into the first row.
	again, err := f.service.Enqueue(context.Background(), queue, "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != job.ID || len(queue.rows) != 1 {
		t.Fatalf("duplicate tap produced %d rows", len(queue.rows))
	}
}

func TestEnqueueUsesANewKeyOnceAVersionExists(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	queue := &memoryQueue{}
	if _, err := f.service.Enqueue(context.Background(), queue, "student-a", document.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Extract(context.Background(), "student-a", document.ID, extract.Limits{}); err != nil {
		t.Fatal(err)
	}
	job, err := f.service.Enqueue(context.Background(), queue, "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.IdempotencyKey != document.ID+":v1" {
		t.Fatalf("idempotency key after a version = %q, want %s:v1", job.IdempotencyKey, document.ID)
	}
	if len(queue.rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(queue.rows))
	}
}

func TestEnqueueRefusesDocumentsTheCallerCannotOpen(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	queue := &memoryQueue{}

	if _, err := f.service.Enqueue(context.Background(), queue, "student-b", document.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-student enqueue = %v, want ErrNotFound", err)
	}
	if _, err := f.service.Enqueue(context.Background(), queue, "student-a", "../../etc/passwd"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unsafe id = %v, want ErrInvalid", err)
	}
	if _, err := f.service.Enqueue(context.Background(), queue, "", document.ID); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty student = %v", err)
	}
	if _, err := f.service.Enqueue(context.Background(), nil, "student-a", document.ID); !errors.Is(err, ErrInvalidQueue) {
		t.Fatalf("nil queue = %v, want ErrInvalidQueue", err)
	}
	if len(queue.rows) != 0 {
		t.Fatalf("a refused request wrote %d rows", len(queue.rows))
	}
}

func TestEnqueueRefusesAQuarantinedDocument(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	quarantined := f.records.rows[document.ID]
	quarantined.State = documents.StateQuarantine
	f.records.rows[document.ID] = quarantined

	if _, err := f.service.Enqueue(context.Background(), &memoryQueue{}, "student-a", document.ID); !errors.Is(err, ErrNotReady) {
		t.Fatalf("quarantined enqueue = %v, want ErrNotReady", err)
	}
}

func TestJobHandlerExtractsForTheJobOwner(t *testing.T) {
	f := newFixture(t)
	document := f.importDocument(t, "student-a", "syllabus.md", syllabusMarkdown)
	queue := &memoryQueue{}
	job, err := f.service.Enqueue(context.Background(), queue, "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.service.JobHandler()(context.Background(), *job); err != nil {
		t.Fatal(err)
	}
	result, err := f.service.Latest(context.Background(), "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.Extraction.Version != 1 {
		t.Fatalf("version = %d, want 1", result.Extraction.Version)
	}

	// Re-running the same job is a no-op, so a retry cannot add a version.
	if err := f.service.JobHandler()(context.Background(), *job); err != nil {
		t.Fatal(err)
	}
	versions, err := f.service.Versions(context.Background(), "student-a", document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 1 {
		t.Fatalf("versions = %d, want 1", len(versions))
	}
}

func TestJobHandlerRejectsAMalformedRow(t *testing.T) {
	f := newFixture(t)
	handler := f.service.JobHandler()
	cases := []struct {
		name string
		job  jobs.Job
	}{
		{name: "wrong kind", job: jobs.Job{StudentID: "student-a", Kind: "other", Payload: []byte(`{"document_id":"doc-1"}`)}},
		{name: "no owner", job: jobs.Job{Kind: JobKind, Payload: []byte(`{"document_id":"doc-1"}`)}},
		{name: "no payload", job: jobs.Job{StudentID: "student-a", Kind: JobKind}},
		{name: "not json", job: jobs.Job{StudentID: "student-a", Kind: JobKind, Payload: []byte("document")}},
		{name: "no document", job: jobs.Job{StudentID: "student-a", Kind: JobKind, Payload: []byte(`{"document_id":""}`)}},
		{name: "unsafe document", job: jobs.Job{StudentID: "student-a", Kind: JobKind, Payload: []byte(`{"document_id":"../x"}`)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := handler(context.Background(), tc.job); !errors.Is(err, ErrInvalid) {
				t.Fatalf("handler error = %v, want ErrInvalid", err)
			}
		})
	}
}
