package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/jobs"
)

func jobFromList(t *testing.T, list []*jobs.Job, id string) *jobs.Job {
	t.Helper()
	for _, job := range list {
		if job.ID == id {
			return job
		}
	}
	t.Fatalf("job %s not found in list", id)
	return nil
}

func TestBackgroundJobQueueLifecycle(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Queue Learner")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	q := store.Jobs()
	now := time.Now().UTC().Add(time.Minute)

	first, err := q.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:      student.ID,
		Kind:           "integration.import",
		IdempotencyKey: "request-1",
		Payload:        []byte(`{"document":"a"}`),
		MaxAttempts:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	again, err := q.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:      student.ID,
		Kind:           "integration.import",
		IdempotencyKey: "request-1",
		Payload:        []byte(`{"document":"a"}`),
		MaxAttempts:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID {
		t.Fatalf("idempotency returned a second job: %s vs %s", again.ID, first.ID)
	}
	list, err := q.List(ctx, student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("idempotency produced %d rows, want 1", len(list))
	}

	claimed, err := q.Claim(ctx, "worker-1", now, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.ID != first.ID || claimed.Status != jobs.StatusRunning || claimed.Attempts != 1 {
		t.Fatalf("unexpected claim: %+v", claimed)
	}
	if _, err := q.Claim(ctx, "worker-2", now, time.Minute); !errors.Is(err, jobs.ErrNoJob) {
		t.Fatalf("second claim = %v, want no job", err)
	}
	if err := q.Complete(ctx, claimed.ID, "worker-2", now); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatalf("wrong worker complete = %v, want lease lost", err)
	}
	if err := q.Complete(ctx, claimed.ID, "worker-1", now); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Claim(ctx, "worker-1", now, time.Minute); !errors.Is(err, jobs.ErrNoJob) {
		t.Fatalf("completed job was claimed again: %v", err)
	}

	retry, err := q.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:   student.ID,
		Kind:        "integration.import",
		Payload:     []byte(`{"document":"b"}`),
		MaxAttempts: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err = q.Claim(ctx, "worker-1", now, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.ID != retry.ID {
		t.Fatalf("claimed %s, want %s", claimed.ID, retry.ID)
	}
	if err := q.Fail(ctx, claimed.ID, "worker-1", "provider timed out", now); err != nil {
		t.Fatal(err)
	}
	list, err = q.List(ctx, student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	retried := jobFromList(t, list, retry.ID)
	if retried.Status != jobs.StatusQueued || retried.LastError != "provider timed out" {
		t.Fatalf("failed job = %+v", retried)
	}
	if retried.RunAfter.Before(now.Add(5 * time.Second)) {
		t.Fatalf("retry ran too early: %s", retried.RunAfter)
	}
	if _, err := q.Claim(ctx, "worker-1", now.Add(time.Second), time.Minute); !errors.Is(err, jobs.ErrNoJob) {
		t.Fatalf("retry was claimable during backoff: %v", err)
	}
	claimed, err = q.Claim(ctx, "worker-1", retried.RunAfter.Add(time.Second), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.Attempts != 2 {
		t.Fatalf("retry attempt = %d, want 2", claimed.Attempts)
	}
	if err := q.Fail(ctx, claimed.ID, "worker-1", "still failing", retried.RunAfter.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	list, err = q.List(ctx, student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	dead := jobFromList(t, list, retry.ID)
	if dead.Status != jobs.StatusDead {
		t.Fatalf("last attempt status = %s, want dead", dead.Status)
	}
	if _, err := q.Claim(ctx, "worker-1", now.Add(time.Hour), time.Minute); !errors.Is(err, jobs.ErrNoJob) {
		t.Fatalf("dead job was claimed: %v", err)
	}

	other, err := store.CreateStudent("Other Learner")
	if err != nil {
		t.Fatal(err)
	}
	otherJobs, err := q.List(ctx, other.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(otherJobs) != 0 {
		t.Fatalf("cross-tenant list returned %d jobs", len(otherJobs))
	}
}

func TestBackgroundJobLeaseExpiryRequeues(t *testing.T) {
	store := newSQLiteStore(t)
	student, err := store.CreateStudent("Lease Learner")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	q := store.Jobs()
	now := time.Now().UTC().Add(time.Minute)
	job, err := q.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:   student.ID,
		Kind:        "integration.sync",
		Payload:     []byte(`{}`),
		MaxAttempts: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.Claim(ctx, "worker-1", now, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	n, err := q.Reap(ctx, now.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("reaped %d jobs, want 1", n)
	}
	list, err := q.List(ctx, student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	dead := jobFromList(t, list, job.ID)
	if dead.Status != jobs.StatusDead || dead.LastError != "lease expired" {
		t.Fatalf("reaped job = %+v", dead)
	}
}

func TestBackgroundJobPostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	name := "queue_pg_" + time.Now().UTC().Format("20060102150405.000000000")
	student, err := store.CreateStudent(name)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	q := store.Jobs()
	job, err := q.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:      student.ID,
		Kind:           "integration.import",
		IdempotencyKey: name,
		Payload:        []byte(`{"document":"pg"}`),
		MaxAttempts:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	again, err := q.Enqueue(ctx, jobs.EnqueueRequest{
		StudentID:      student.ID,
		Kind:           "integration.import",
		IdempotencyKey: name,
		Payload:        []byte(`{"document":"pg"}`),
		MaxAttempts:    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != job.ID {
		t.Fatalf("postgres idempotency returned a second job")
	}
	claimed, err := q.Claim(ctx, "pg-worker", time.Now().UTC(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.ID != job.ID || claimed.Attempts != 1 {
		t.Fatalf("unexpected postgres claim: %+v", claimed)
	}
	if err := q.Complete(ctx, claimed.ID, "pg-worker", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	list, err := q.List(ctx, student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Status != jobs.StatusSucceeded {
		t.Fatalf("unexpected postgres list: %+v", list)
	}
}
