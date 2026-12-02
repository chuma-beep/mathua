// Package jobs defines the durable background-work boundary. A job is a row
// with an owner, a kind, an optional idempotency key, a payload, an attempt
// count and a lease. Workers claim one job, finish it or report a failure, and
// the store decides whether it is retried or moved to the dead letter state.
//
// The package deliberately does not start goroutines or know about HTTP. That
// keeps retry and lease rules testable without a running server, and it keeps a
// provider outage from becoming a request failure.
package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

const (
	// StatusQueued is runnable once RunAfter has passed.
	StatusQueued = "queued"
	// StatusRunning is owned by one worker until the lease expires.
	StatusRunning = "running"
	// StatusSucceeded is terminal. A succeeded job is never claimed again.
	StatusSucceeded = "succeeded"
	// StatusDead is terminal after the last allowed attempt.
	StatusDead = "dead"

	// DefaultMaxAttempts is deliberately small. A poisoned document or a
	// provider outage should stop after a few tries, not spin forever.
	DefaultMaxAttempts = 5
	maxAttempts        = 20
	maxPayload         = 64 << 10
	maxKindLen         = 64
	maxIdempotencyLen  = 128
	maxReasonLen       = 500
	maxListLimit       = 200
)

var (
	// ErrNoJob means the queue has nothing runnable.
	ErrNoJob = errors.New("jobs: no runnable job")
	// ErrLeaseLost means the caller no longer owns a running job. A worker that
	// slept past its lease must not mark someone else's work complete.
	ErrLeaseLost = errors.New("jobs: lease lost")
	// ErrInvalidJob means the enqueue request cannot become a row.
	ErrInvalidJob = errors.New("jobs: invalid job")
	// ErrNotFound means the owner has no job with that id.
	ErrNotFound = errors.New("jobs: not found")
)

// Job is one durable unit of work. Payload is private to the worker; it must
// not contain credentials and it is never returned by an HTTP handler.
type Job struct {
	ID             string
	StudentID      string
	Kind           string
	IdempotencyKey string
	Payload        []byte
	Status         string
	Attempts       int
	MaxAttempts    int
	RunAfter       time.Time
	LeaseUntil     time.Time
	Worker         string
	LastError      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// EnqueueRequest is the caller's side of a new job. StudentID comes from the
// authenticated context, never from a request body.
type EnqueueRequest struct {
	StudentID      string
	Kind           string
	IdempotencyKey string
	Payload        []byte
	MaxAttempts    int
	RunAfter       time.Time
}

// Store is the persistence boundary. Claim must be atomic: two workers must
// never receive the same job.
type Store interface {
	Enqueue(ctx context.Context, req EnqueueRequest) (*Job, error)
	Claim(ctx context.Context, worker string, now time.Time, lease time.Duration) (*Job, error)
	Complete(ctx context.Context, jobID, worker string, now time.Time) error
	Fail(ctx context.Context, jobID, worker, reason string, now time.Time) error
	Reap(ctx context.Context, now time.Time) (int, error)
	List(ctx context.Context, studentID string, limit int) ([]*Job, error)
}

// Backoff is exponential from five seconds and capped at one hour. Attempt 1
// is the first failure, so the first retry waits five seconds.
func Backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := 5 * time.Second
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= time.Hour {
			return time.Hour
		}
	}
	return d
}

// validateKind checks one job kind against the same rule stores enforce.
func validateKind(kind string) error {
	if kind == "" || len(kind) > maxKindLen {
		return fmt.Errorf("%w: kind is empty or too long", ErrInvalidJob)
	}
	for _, r := range kind {
		if !(unicode.IsLower(r) || unicode.IsDigit(r) || r == '.' || r == '_' || r == '-') {
			return fmt.Errorf("%w: kind may contain lower-case letters, digits, dot, underscore or hyphen", ErrInvalidJob)
		}
	}
	return nil
}

// Validate checks a request before it reaches a store. It is exported so a
// caller can fail early with the same rules the adapters enforce.
func Validate(req EnqueueRequest) error {
	if strings.TrimSpace(req.StudentID) == "" {
		return fmt.Errorf("%w: student is required", ErrInvalidJob)
	}
	kind := strings.TrimSpace(req.Kind)
	if err := validateKind(kind); err != nil {
		return err
	}
	if len(req.IdempotencyKey) > maxIdempotencyLen {
		return fmt.Errorf("%w: idempotency key is too long", ErrInvalidJob)
	}
	if len(req.Payload) > maxPayload {
		return fmt.Errorf("%w: payload is larger than %d bytes", ErrInvalidJob, maxPayload)
	}
	if req.MaxAttempts < 0 || req.MaxAttempts > maxAttempts {
		return fmt.Errorf("%w: max attempts must be between 1 and %d", ErrInvalidJob, maxAttempts)
	}
	return nil
}

// NewJob builds a queued job from a validated request. It is used by stores
// that need one shared shape and by tests.
func NewJob(req EnqueueRequest, now time.Time) (*Job, error) {
	if err := Validate(req); err != nil {
		return nil, err
	}
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	max := req.MaxAttempts
	if max == 0 {
		max = DefaultMaxAttempts
	}
	runAfter := req.RunAfter
	if runAfter.IsZero() {
		runAfter = now
	}
	id := newID()
	if id == "" {
		return nil, errors.New("jobs: could not generate id")
	}
	return &Job{
		ID:             id,
		StudentID:      strings.TrimSpace(req.StudentID),
		Kind:           strings.TrimSpace(req.Kind),
		IdempotencyKey: req.IdempotencyKey,
		Payload:        append([]byte(nil), req.Payload...),
		Status:         StatusQueued,
		MaxAttempts:    max,
		RunAfter:       runAfter.UTC(),
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// CleanReason bounds an error string before it is persisted. It removes
// control characters and never accepts an unbounded provider response.
func CleanReason(reason string) string {
	reason = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, reason)
	reason = strings.Join(strings.Fields(reason), " ")
	if len(reason) > maxReasonLen {
		reason = reason[:maxReasonLen]
	}
	return reason
}

// NextFailure is the state a failed attempt becomes. A job that has used its
// last attempt is dead; otherwise it waits for the backoff window.
func NextFailure(job *Job, now time.Time) (status string, runAfter time.Time) {
	if job.Attempts >= job.MaxAttempts {
		return StatusDead, job.RunAfter
	}
	return StatusQueued, now.Add(Backoff(job.Attempts)).UTC()
}

// ListLimit clamps a list request. A caller cannot ask for the whole queue.
func ListLimit(n int) int {
	if n <= 0 {
		return 50
	}
	if n > maxListLimit {
		return maxListLimit
	}
	return n
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}
