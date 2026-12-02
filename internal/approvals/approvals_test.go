package approvals

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type memoryStore struct {
	mu    sync.Mutex
	rows  map[string]Proposal
	order []string
}

func newMemoryStore() *memoryStore {
	return &memoryStore{rows: make(map[string]Proposal)}
}

func (m *memoryStore) Create(_ context.Context, proposal Proposal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[proposal.ID] = proposal
	m.order = append(m.order, proposal.ID)
	return nil
}

func (m *memoryStore) Get(_ context.Context, studentID, id string) (*Proposal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	proposal, ok := m.rows[id]
	if !ok || proposal.StudentID != studentID {
		return nil, ErrNotFound
	}
	return &proposal, nil
}

func (m *memoryStore) List(_ context.Context, studentID string, limit int) ([]Proposal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Proposal
	for i := len(m.order) - 1; i >= 0 && len(out) < limit; i-- {
		proposal := m.rows[m.order[i]]
		if proposal.StudentID == studentID {
			out = append(out, proposal)
		}
	}
	return out, nil
}

func (m *memoryStore) Update(_ context.Context, proposal Proposal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.rows[proposal.ID]; !ok {
		return ErrNotFound
	}
	m.rows[proposal.ID] = proposal
	return nil
}

type recorder struct {
	applied []Proposal
	err     error
}

func (r *recorder) run(_ context.Context, proposal Proposal) error {
	if r.err != nil {
		return r.err
	}
	r.applied = append(r.applied, proposal)
	return nil
}

func testService(t *testing.T, execs map[Kind]Executor) (*Service, *memoryStore) {
	t.Helper()
	store := newMemoryStore()
	if execs == nil {
		execs = map[Kind]Executor{KindCourseTopicConfirm: (&recorder{}).run}
	}
	service, err := NewService(store, execs)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }
	service.newID = func() (string, error) { return "p1", nil }
	return service, store
}

func request() ProposeRequest {
	return ProposeRequest{
		StudentID:  "s1",
		Kind:       KindCourseTopicConfirm,
		TargetType: "course_topic",
		TargetID:   "topic-1",
		Summary:    "Confirm Week 1: limits",
		Changes:    []Change{{Field: "status", Before: "suggested", After: "confirmed"}},
		Payload:    []byte(`{"map_id":"m1","topic_id":"topic-1"}`),
		ProposedBy: "agent",
	}
}

func TestProposalIsInertUntilApproved(t *testing.T) {
	exec := &recorder{}
	service, _ := testService(t, map[Kind]Executor{KindCourseTopicConfirm: exec.run})
	ctx := context.Background()

	proposal, err := service.Propose(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if proposal.Status != StatusPending || proposal.ProposedBy != "agent" {
		t.Fatalf("proposal = %+v", proposal)
	}
	if len(exec.applied) != 0 {
		t.Fatal("proposing applied the change")
	}
	if proposal.ExpiresAt.Sub(proposal.CreatedAt) != DefaultTTL {
		t.Fatalf("ttl = %s", proposal.ExpiresAt.Sub(proposal.CreatedAt))
	}

	approved, err := service.Approve(ctx, "s1", proposal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != StatusApproved || approved.DecidedAt.IsZero() {
		t.Fatalf("approved = %+v", approved)
	}
	if len(exec.applied) != 1 || exec.applied[0].ID != "p1" {
		t.Fatalf("executor ran %d times", len(exec.applied))
	}
}

func TestApprovalRunsAtMostOnce(t *testing.T) {
	exec := &recorder{}
	service, _ := testService(t, map[Kind]Executor{KindCourseTopicConfirm: exec.run})
	ctx := context.Background()
	proposal, err := service.Propose(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, "s1", proposal.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, "s1", proposal.ID); !errors.Is(err, ErrNotPending) {
		t.Fatalf("second approve = %v, want ErrNotPending", err)
	}
	if len(exec.applied) != 1 {
		t.Fatalf("executor ran %d times, want 1", len(exec.applied))
	}
}

func TestRejectAppliesNothing(t *testing.T) {
	exec := &recorder{}
	service, _ := testService(t, map[Kind]Executor{KindCourseTopicConfirm: exec.run})
	ctx := context.Background()
	proposal, err := service.Propose(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	rejected, err := service.Reject(ctx, "s1", proposal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rejected.Status != StatusRejected {
		t.Fatalf("status = %s", rejected.Status)
	}
	if len(exec.applied) != 0 {
		t.Fatal("rejecting applied the change")
	}
	pending, err := service.Pending(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending = %+v", pending)
	}
}

func TestFailedExecutorLeavesTheProposalPending(t *testing.T) {
	exec := &recorder{err: errors.New("topic moved")}
	service, store := testService(t, map[Kind]Executor{KindCourseTopicConfirm: exec.run})
	ctx := context.Background()
	proposal, err := service.Propose(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, "s1", proposal.ID); err == nil {
		t.Fatal("expected the executor failure to surface")
	}
	stored, err := store.Get(ctx, "s1", proposal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != StatusPending {
		t.Fatalf("status after failure = %s, want pending", stored.Status)
	}
}

func TestExpiredProposalCannotBeApproved(t *testing.T) {
	exec := &recorder{}
	service, _ := testService(t, map[Kind]Executor{KindCourseTopicConfirm: exec.run})
	ctx := context.Background()
	proposal, err := service.Propose(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return proposal.ExpiresAt.Add(time.Second) }
	if _, err := service.Approve(ctx, "s1", proposal.ID); !errors.Is(err, ErrExpired) {
		t.Fatalf("approve = %v, want ErrExpired", err)
	}
	if len(exec.applied) != 0 {
		t.Fatal("an expired proposal was applied")
	}
	if _, err := service.Approve(ctx, "s1", proposal.ID); !errors.Is(err, ErrNotPending) {
		t.Fatalf("second approve = %v, want ErrNotPending", err)
	}
}

func TestProposalsAreOwnerScoped(t *testing.T) {
	service, _ := testService(t, nil)
	ctx := context.Background()
	proposal, err := service.Propose(ctx, request())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(ctx, "s2", proposal.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-learner approve = %v, want ErrNotFound", err)
	}
	pending, err := service.Pending(ctx, "s2")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("cross-learner pending = %+v", pending)
	}
}

func TestProposeValidatesInput(t *testing.T) {
	service, _ := testService(t, nil)
	ctx := context.Background()
	cases := map[string]ProposeRequest{
		"no student":   {Kind: KindCourseTopicConfirm, TargetType: "course_topic", TargetID: "t", Summary: "s"},
		"unknown kind": {StudentID: "s1", Kind: "concept.create", TargetType: "course_topic", TargetID: "t", Summary: "s"},
		"no target":    {StudentID: "s1", Kind: KindCourseTopicConfirm, Summary: "s"},
		"no summary":   {StudentID: "s1", Kind: KindCourseTopicConfirm, TargetType: "course_topic", TargetID: "t"},
		"long summary": {
			StudentID: "s1", Kind: KindCourseTopicConfirm, TargetType: "course_topic", TargetID: "t",
			Summary: strings.Repeat("x", maxSummaryLen+1),
		},
		"too many changes": {
			StudentID: "s1", Kind: KindCourseTopicConfirm, TargetType: "course_topic", TargetID: "t", Summary: "s",
			Changes: make([]Change, maxChanges+1),
		},
		"oversized payload": {
			StudentID: "s1", Kind: KindCourseTopicConfirm, TargetType: "course_topic", TargetID: "t", Summary: "s",
			Payload: make([]byte, maxPayloadBytes+1),
		},
	}
	for name, req := range cases {
		if _, err := service.Propose(ctx, req); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestProposeCapsOpenProposals(t *testing.T) {
	service, _ := testService(t, nil)
	for i := 0; i < maxPending; i++ {
		service.newID = func() (string, error) { return string(rune('a'+i)) + "-id", nil }
		if _, err := service.Propose(context.Background(), request()); err != nil {
			t.Fatalf("proposal %d: %v", i, err)
		}
	}
	if _, err := service.Propose(context.Background(), request()); err == nil {
		t.Fatal("the pending cap was not enforced")
	}
}

func TestServiceRejectsIncompleteSetup(t *testing.T) {
	if _, err := NewService(nil, map[Kind]Executor{KindCourseTopicConfirm: (&recorder{}).run}); err == nil {
		t.Fatal("expected a nil store to fail")
	}
	if _, err := NewService(newMemoryStore(), nil); err == nil {
		t.Fatal("expected an empty executor set to fail")
	}
	if _, err := NewService(newMemoryStore(), map[Kind]Executor{KindCourseTopicConfirm: nil}); err == nil {
		t.Fatal("expected a nil executor to fail")
	}
}

func TestKindsAreStable(t *testing.T) {
	service, _ := testService(t, map[Kind]Executor{
		KindCourseTopicReject:  (&recorder{}).run,
		KindCourseTopicConfirm: (&recorder{}).run,
	})
	kinds := service.Kinds()
	if len(kinds) != 2 || kinds[0] != KindCourseTopicConfirm || kinds[1] != KindCourseTopicReject {
		t.Fatalf("kinds = %v", kinds)
	}
}
