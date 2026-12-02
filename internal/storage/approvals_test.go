package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/approvals"
)

func approvalFixture(t *testing.T) (*approvals.Service, *SQLiteStore, approvals.Proposal, approvals.Proposal, *int) {
	t.Helper()
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("approval owner")
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	other, err := store.CreateStudent("approval other")
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	applied := 0
	service, err := approvals.NewService(store.Approvals(), map[approvals.Kind]approvals.Executor{
		approvals.KindCourseTopicConfirm: func(context.Context, approvals.Proposal) error {
			applied++
			return nil
		},
		approvals.KindCourseTopicReject: func(context.Context, approvals.Proposal) error {
			applied++
			return nil
		},
	})
	if err != nil {
		t.Fatalf("service: %v", err)
	}
	proposal, err := service.Propose(context.Background(), approvals.ProposeRequest{
		StudentID:  owner.ID,
		Kind:       approvals.KindCourseTopicConfirm,
		TargetType: "course_topic",
		TargetID:   "topic-1",
		Summary:    "Confirm Week 1: limits",
		Changes: []approvals.Change{
			{Field: "status", Before: "suggested", After: "confirmed"},
			{Field: "concept", Before: "none", After: "limits"},
		},
		Payload:    []byte(`{"topic_id":"topic-1"}`),
		ProposedBy: "agent",
	})
	if err != nil {
		t.Fatalf("propose: %v", err)
	}
	otherStudent := approvals.Proposal{StudentID: other.ID}
	return service, store, *proposal, otherStudent, &applied
}

func TestApprovalStoreRoundTripsAProposal(t *testing.T) {
	service, _, proposal, _, _ := approvalFixture(t)
	ctx := context.Background()

	pending, err := service.Pending(ctx, proposal.StudentID)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("pending: got %d proposals", len(pending))
	}
	got := pending[0]
	if got.ID != proposal.ID || got.Kind != approvals.KindCourseTopicConfirm || got.Status != approvals.StatusPending {
		t.Fatalf("proposal: got %+v", got)
	}
	if got.ProposedBy != "agent" || got.Summary != "Confirm Week 1: limits" {
		t.Fatalf("proposal metadata: got %+v", got)
	}
	if len(got.Changes) != 2 || got.Changes[0].Before != "suggested" || got.Changes[1].After != "limits" {
		t.Fatalf("changes: got %#v", got.Changes)
	}
	if string(got.Payload) != `{"topic_id":"topic-1"}` {
		t.Fatalf("payload: got %q", got.Payload)
	}
	if got.CreatedAt.IsZero() || got.ExpiresAt.IsZero() {
		t.Fatalf("timestamps: got %+v", got)
	}
	if !got.DecidedAt.IsZero() {
		t.Fatalf("undecided proposal has a decision time: %s", got.DecidedAt)
	}
}

func TestApprovalStoreApprovesOnceAndScopesToTheOwner(t *testing.T) {
	service, _, proposal, other, applied := approvalFixture(t)
	ctx := context.Background()

	if _, err := service.Approve(ctx, other.StudentID, proposal.ID); !errors.Is(err, approvals.ErrNotFound) {
		t.Fatalf("cross-learner approve: got %v, want ErrNotFound", err)
	}
	if *applied != 0 {
		t.Fatalf("a cross-learner approve ran the executor %d times", *applied)
	}
	if _, err := service.Approve(ctx, proposal.StudentID, proposal.ID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if *applied != 1 {
		t.Fatalf("executor ran %d times, want 1", *applied)
	}
	if _, err := service.Approve(ctx, proposal.StudentID, proposal.ID); !errors.Is(err, approvals.ErrNotPending) {
		t.Fatalf("second approve: got %v, want ErrNotPending", err)
	}

	pending, err := service.Pending(ctx, proposal.StudentID)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("approved proposal is still pending: %+v", pending)
	}
}

func TestApprovalStoreRejectsWithoutApplying(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("approval rejecter")
	if err != nil {
		t.Fatal(err)
	}
	service, err := approvals.NewService(store.Approvals(), map[approvals.Kind]approvals.Executor{
		approvals.KindCourseTopicReject: func(context.Context, approvals.Proposal) error {
			t.Error("rejection must not run an executor")
			return nil
		},
	})
	if err != nil {
		t.Fatalf("service: %v", err)
	}
	ctx := context.Background()
	proposal, err := service.Propose(ctx, approvals.ProposeRequest{
		StudentID:  owner.ID,
		Kind:       approvals.KindCourseTopicReject,
		TargetType: "course_topic",
		TargetID:   "topic-2",
		Summary:    "Reject the imported topic",
		Changes:    []approvals.Change{{Field: "status", Before: "suggested", After: "rejected"}},
		ProposedBy: "learner",
	})
	if err != nil {
		t.Fatalf("propose: %v", err)
	}
	if _, err := service.Reject(ctx, owner.ID, proposal.ID); err != nil {
		t.Fatalf("reject: %v", err)
	}
	if _, err := store.Approvals().Get(ctx, owner.ID, proposal.ID); err != nil {
		t.Fatalf("get after reject: %v", err)
	}
}

func TestApprovalStorePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	owner, err := store.CreateStudent("approval pg owner " + time.Now().UTC().Format("20060102150405.000000000"))
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	service, err := approvals.NewService(store.Approvals(), map[approvals.Kind]approvals.Executor{
		approvals.KindCourseTopicConfirm: func(context.Context, approvals.Proposal) error { return nil },
	})
	if err != nil {
		t.Fatalf("service: %v", err)
	}
	ctx := context.Background()
	proposal, err := service.Propose(ctx, approvals.ProposeRequest{
		StudentID:  owner.ID,
		Kind:       approvals.KindCourseTopicConfirm,
		TargetType: "course_topic",
		TargetID:   "pg-topic",
		Summary:    "Confirm a Postgres topic",
		Changes:    []approvals.Change{{Field: "status", Before: "suggested", After: "confirmed"}},
		Payload:    []byte(`{"topic_id":"pg-topic"}`),
		ProposedBy: "agent",
	})
	if err != nil {
		t.Fatalf("propose: %v", err)
	}
	pending, err := service.Pending(ctx, owner.ID)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if len(pending) != 1 || pending[0].ID != proposal.ID || len(pending[0].Changes) != 1 {
		t.Fatalf("pending: got %+v", pending)
	}
	if _, err := service.Approve(ctx, owner.ID, proposal.ID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	pending, err = service.Pending(ctx, owner.ID)
	if err != nil {
		t.Fatalf("pending after approve: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("approved proposal is still pending: %+v", pending)
	}
}
