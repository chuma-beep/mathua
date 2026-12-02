package jobs

import (
	"strings"
	"testing"
	"time"
)

func TestBackoffIsBoundedExponential(t *testing.T) {
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{0, 5 * time.Second},
		{1, 5 * time.Second},
		{2, 10 * time.Second},
		{3, 20 * time.Second},
		{4, 40 * time.Second},
		{20, time.Hour},
		{100, time.Hour},
	}
	for _, tc := range cases {
		if got := Backoff(tc.attempt); got != tc.want {
			t.Errorf("Backoff(%d) = %s, want %s", tc.attempt, got, tc.want)
		}
	}
}

func TestValidateRejectsUnsafeJobs(t *testing.T) {
	valid := EnqueueRequest{StudentID: "s1", Kind: "integration.import", Payload: []byte(`{"x":1}`)}
	if err := Validate(valid); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	cases := []struct {
		name string
		req  EnqueueRequest
	}{
		{"empty student", EnqueueRequest{Kind: "integration.import"}},
		{"empty kind", EnqueueRequest{StudentID: "s1"}},
		{"uppercase kind", EnqueueRequest{StudentID: "s1", Kind: "Integration"}},
		{"too much payload", EnqueueRequest{StudentID: "s1", Kind: "integration.import", Payload: make([]byte, maxPayload+1)}},
		{"too many attempts", EnqueueRequest{StudentID: "s1", Kind: "integration.import", MaxAttempts: maxAttempts + 1}},
		{"long idempotency key", EnqueueRequest{StudentID: "s1", Kind: "integration.import", IdempotencyKey: strings.Repeat("a", maxIdempotencyLen+1)}},
	}
	for _, tc := range cases {
		if err := Validate(tc.req); err == nil {
			t.Errorf("%s was accepted", tc.name)
		}
	}
}

func TestNewJobDefaultsAndCopiesPayload(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	payload := []byte("private")
	job, err := NewJob(EnqueueRequest{StudentID: " s1 ", Kind: "integration.import", Payload: payload}, now)
	if err != nil {
		t.Fatal(err)
	}
	if job.StudentID != "s1" || job.Status != StatusQueued || job.MaxAttempts != DefaultMaxAttempts {
		t.Fatalf("unexpected job: %+v", job)
	}
	if !job.RunAfter.Equal(now) || !job.CreatedAt.Equal(now) {
		t.Fatalf("unexpected times: %+v", job)
	}
	payload[0] = 'X'
	if string(job.Payload) != "private" {
		t.Fatal("job payload shares caller memory")
	}
}

func TestNextFailureRetriesThenDies(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	status, runAfter := NextFailure(&Job{Attempts: 1, MaxAttempts: 3}, now)
	if status != StatusQueued || !runAfter.Equal(now.Add(5*time.Second)) {
		t.Fatalf("first failure = %s %s", status, runAfter)
	}
	status, _ = NextFailure(&Job{Attempts: 3, MaxAttempts: 3}, now)
	if status != StatusDead {
		t.Fatalf("last failure = %s, want dead", status)
	}
}

func TestCleanReasonRemovesControlCharactersAndBounds(t *testing.T) {
	got := CleanReason("provider\tfailed\nwith\x00control")
	if got != "provider failed withcontrol" {
		t.Fatalf("CleanReason = %q", got)
	}
	long := CleanReason(strings.Repeat("x", maxReasonLen+50))
	if len(long) != maxReasonLen {
		t.Fatalf("long reason length = %d", len(long))
	}
}

func TestListLimitIsBounded(t *testing.T) {
	if got := ListLimit(0); got != 50 {
		t.Fatalf("default = %d", got)
	}
	if got := ListLimit(1000); got != maxListLimit {
		t.Fatalf("max = %d", got)
	}
	if got := ListLimit(7); got != 7 {
		t.Fatalf("requested = %d", got)
	}
}
