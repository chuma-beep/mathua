package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Handler processes one claimed job. A returned error is recorded through
// Store.Fail and the job follows the normal backoff or dead-letter path. The
// handler must treat the payload as untrusted data, not as a command.
type Handler func(context.Context, Job) error

// WorkerOptions are the timing and identity settings for one worker.
type WorkerOptions struct {
	WorkerID     string
	Handlers     map[string]Handler
	Lease        time.Duration
	PollInterval time.Duration
	JobTimeout   time.Duration
	Now          func() time.Time
	// Observer is called after one handler run with its kind and duration. It
	// must be fast and must not fail the job.
	Observer func(kind string, dur time.Duration)
}

// Worker claims and runs one job at a time. A process can run several workers
// with different ids; Store.Claim gives each job to exactly one of them.
type Worker struct {
	store        Store
	workerID     string
	handlers     map[string]Handler
	lease        time.Duration
	pollInterval time.Duration
	jobTimeout   time.Duration
	now          func() time.Time
	observer     func(string, time.Duration)
}

// NewWorker validates the registry and timing. The job timeout must be shorter
// than the lease, otherwise a healthy handler could outlive its claim and be
// handed to a second worker.
func NewWorker(store Store, opts WorkerOptions) (*Worker, error) {
	if store == nil {
		return nil, errors.New("jobs: worker store is required")
	}
	workerID := strings.TrimSpace(opts.WorkerID)
	if workerID == "" || len(workerID) > 128 {
		return nil, errors.New("jobs: worker id is required and at most 128 characters")
	}
	if len(opts.Handlers) == 0 {
		return nil, errors.New("jobs: at least one handler is required")
	}
	handlers := make(map[string]Handler, len(opts.Handlers))
	for kind, handler := range opts.Handlers {
		if err := validateKind(kind); err != nil {
			return nil, err
		}
		if handler == nil {
			return nil, fmt.Errorf("jobs: handler for %q is nil", kind)
		}
		handlers[kind] = handler
	}
	lease := opts.Lease
	if lease <= 0 {
		lease = 2 * time.Minute
	}
	poll := opts.PollInterval
	if poll <= 0 {
		poll = 2 * time.Second
	}
	jobTimeout := opts.JobTimeout
	if jobTimeout <= 0 {
		jobTimeout = lease * 3 / 4
	}
	if jobTimeout >= lease {
		return nil, errors.New("jobs: job timeout must be shorter than the lease")
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	return &Worker{
		store:        store,
		workerID:     workerID,
		handlers:     handlers,
		lease:        lease,
		pollInterval: poll,
		jobTimeout:   jobTimeout,
		now:          now,
		observer:     opts.Observer,
	}, nil
}

// RunOnce reaps expired leases, claims at most one job and runs it. It reports
// whether a job was claimed. A store error is returned; a handler error is
// recorded and does not escape, because the job's retry state is the result.
func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	if _, err := w.store.Reap(ctx, w.now()); err != nil {
		return false, fmt.Errorf("jobs: reap: %w", err)
	}
	job, err := w.store.Claim(ctx, w.workerID, w.now(), w.lease)
	if errors.Is(err, ErrNoJob) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("jobs: claim: %w", err)
	}
	handler, ok := w.handlers[job.Kind]
	if !ok {
		reason := fmt.Sprintf("no handler for job kind %q", job.Kind)
		if err := w.store.Fail(ctx, job.ID, w.workerID, reason, w.now()); err != nil {
			return true, fmt.Errorf("jobs: fail unknown kind: %w", err)
		}
		return true, nil
	}

	runCtx, cancel := context.WithTimeout(ctx, w.jobTimeout)
	defer cancel()
	started := time.Now()
	handlerErr := runHandler(runCtx, handler, *job)
	if w.observer != nil {
		w.observer(job.Kind, time.Since(started))
	}
	if handlerErr != nil {
		reason := handlerErr.Error()
		if errors.Is(handlerErr, context.DeadlineExceeded) {
			reason = "job timed out"
		}
		if err := w.store.Fail(ctx, job.ID, w.workerID, CleanReason(reason), w.now()); err != nil {
			return true, fmt.Errorf("jobs: fail: %w", err)
		}
		return true, nil
	}
	if err := w.store.Complete(ctx, job.ID, w.workerID, w.now()); err != nil {
		return true, fmt.Errorf("jobs: complete: %w", err)
	}
	return true, nil
}

// Run polls until the context is cancelled. It stops on a store error so a
// supervisor can restart the process with a clean connection; handler failures
// do not stop the loop, because they are recorded on the job.
func (w *Worker) Run(ctx context.Context) error {
	for {
		ran, err := w.RunOnce(ctx)
		if err != nil {
			return err
		}
		if ran {
			continue
		}
		timer := time.NewTimer(w.pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

// runHandler contains a panic so one bad job cannot kill the process and leave
// its lease to expire.
func runHandler(ctx context.Context, handler Handler, job Job) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("job handler panicked: %v", recovered)
		}
	}()
	return handler(ctx, job)
}
