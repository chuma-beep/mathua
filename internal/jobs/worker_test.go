package jobs

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type workerTestStore struct {
	queued    []Job
	completed []string
	failed    map[string]string
}

func (s *workerTestStore) Enqueue(context.Context, EnqueueRequest) (*Job, error) {
	return nil, errors.New("not used")
}

func (s *workerTestStore) Claim(_ context.Context, worker string, _ time.Time, _ time.Duration) (*Job, error) {
	if len(s.queued) == 0 {
		return nil, ErrNoJob
	}
	job := s.queued[0]
	s.queued = s.queued[1:]
	job.Status = StatusRunning
	job.Attempts++
	job.Worker = worker
	return &job, nil
}

func (s *workerTestStore) Complete(_ context.Context, jobID, _ string, _ time.Time) error {
	s.completed = append(s.completed, jobID)
	return nil
}

func (s *workerTestStore) Fail(_ context.Context, jobID, _, reason string, _ time.Time) error {
	if s.failed == nil {
		s.failed = make(map[string]string)
	}
	s.failed[jobID] = reason
	return nil
}

func (s *workerTestStore) Reap(context.Context, time.Time) (int, error) {
	return 0, nil
}

func (s *workerTestStore) List(context.Context, string, int) ([]*Job, error) {
	return nil, nil
}

func newTestWorker(t *testing.T, store Store, handlers map[string]Handler, timeout time.Duration) *Worker {
	t.Helper()
	worker, err := NewWorker(store, WorkerOptions{
		WorkerID:   "worker-1",
		Handlers:   handlers,
		Lease:      time.Second,
		JobTimeout: timeout,
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	return worker
}

func TestWorkerCompletesSuccessfulJob(t *testing.T) {
	store := &workerTestStore{queued: []Job{{ID: "j1", Kind: "demo", MaxAttempts: 2}}}
	seen := ""
	worker := newTestWorker(t, store, map[string]Handler{
		"demo": func(_ context.Context, job Job) error {
			seen = job.ID
			return nil
		},
	}, 100*time.Millisecond)

	ran, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if !ran {
		t.Fatal("expected a claimed job")
	}
	if seen != "j1" {
		t.Fatalf("handler saw %q, want j1", seen)
	}
	if len(store.completed) != 1 || store.completed[0] != "j1" {
		t.Fatalf("completed = %v, want [j1]", store.completed)
	}
	if len(store.failed) != 0 {
		t.Fatalf("failed = %v, want none", store.failed)
	}
}

func TestWorkerRecordsHandlerFailure(t *testing.T) {
	store := &workerTestStore{queued: []Job{{ID: "j1", Kind: "demo", MaxAttempts: 2}}}
	worker := newTestWorker(t, store, map[string]Handler{
		"demo": func(context.Context, Job) error { return errors.New("provider unavailable") },
	}, 100*time.Millisecond)

	ran, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if !ran {
		t.Fatal("expected a claimed job")
	}
	if got := store.failed["j1"]; got != "provider unavailable" {
		t.Fatalf("failure reason = %q, want provider unavailable", got)
	}
	if len(store.completed) != 0 {
		t.Fatalf("completed = %v, want none", store.completed)
	}
}

func TestWorkerContainsPanicAndUnknownKinds(t *testing.T) {
	for _, tc := range []struct {
		name     string
		kind     string
		handlers map[string]Handler
		want     string
	}{
		{
			name: "panic",
			kind: "demo",
			handlers: map[string]Handler{
				"demo": func(context.Context, Job) error {
					empty := make([]int, 0)
					_ = empty[len(empty)]
					return nil
				},
			},
			want: "panicked",
		},
		{
			name:     "unknown kind",
			kind:     "other",
			handlers: map[string]Handler{"demo": func(context.Context, Job) error { return nil }},
			want:     "no handler",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &workerTestStore{queued: []Job{{ID: "j1", Kind: tc.kind, MaxAttempts: 2}}}
			worker := newTestWorker(t, store, tc.handlers, 100*time.Millisecond)
			ran, err := worker.RunOnce(context.Background())
			if err != nil {
				t.Fatalf("RunOnce: %v", err)
			}
			if !ran {
				t.Fatal("expected a claimed job")
			}
			if got := store.failed["j1"]; !strings.Contains(got, tc.want) {
				t.Fatalf("failure reason = %q, want it to contain %q", got, tc.want)
			}
			if len(store.completed) != 0 {
				t.Fatalf("completed = %v, want none", store.completed)
			}
		})
	}
}

func TestWorkerTimeoutIsRecordedAsFailure(t *testing.T) {
	store := &workerTestStore{queued: []Job{{ID: "j1", Kind: "slow", MaxAttempts: 2}}}
	worker := newTestWorker(t, store, map[string]Handler{
		"slow": func(ctx context.Context, _ Job) error {
			<-ctx.Done()
			return ctx.Err()
		},
	}, 10*time.Millisecond)

	ran, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if !ran {
		t.Fatal("expected a claimed job")
	}
	if got := store.failed["j1"]; got != "job timed out" {
		t.Fatalf("failure reason = %q, want job timed out", got)
	}
}

func TestWorkerValidatesRegistryAndTiming(t *testing.T) {
	store := &workerTestStore{}
	if _, err := NewWorker(nil, WorkerOptions{}); err == nil {
		t.Fatal("expected nil store to fail")
	}
	if _, err := NewWorker(store, WorkerOptions{WorkerID: "w", Handlers: nil}); err == nil {
		t.Fatal("expected empty handler registry to fail")
	}
	if _, err := NewWorker(store, WorkerOptions{
		WorkerID: "w",
		Handlers: map[string]Handler{"Demo": func(context.Context, Job) error { return nil }},
	}); err == nil {
		t.Fatal("expected an upper-case kind to fail")
	}
	if _, err := NewWorker(store, WorkerOptions{
		WorkerID:   "w",
		Handlers:   map[string]Handler{"demo": func(context.Context, Job) error { return nil }},
		Lease:      time.Second,
		JobTimeout: time.Second,
	}); err == nil {
		t.Fatal("expected a timeout equal to the lease to fail")
	}
}
