package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/approvals"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestBulkProposalAppliesEveryTopicOrNone proves one approval can cover a run of
// topics, that the proposal shows one diff per topic and that approval applies
// all of them.
func TestBulkProposalAppliesEveryTopicOrNone(t *testing.T) {
	srv, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("bulk proposer")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, topicB := seedApprovalMap(t, store, student.ID)
	proposer := courseProposer{service: service, store: store.CourseMapper()}

	proposal, err := proposer.ProposeCourseTopicsBulk(context.Background(), student.ID, mapID, []string{topicA, topicB}, true)
	if err != nil {
		t.Fatal(err)
	}
	if proposal.Kind != approvals.KindCourseTopicBulk || proposal.Status != approvals.StatusPending {
		t.Fatalf("proposal = %+v", proposal)
	}
	if proposal.Summary != "Confirm 2 course topics" {
		t.Fatalf("summary = %q", proposal.Summary)
	}
	if len(proposal.Changes) != 2 {
		t.Fatalf("changes = %+v", proposal.Changes)
	}
	for _, change := range proposal.Changes {
		if change.After != string(coursemapper.TopicConfirmed) {
			t.Fatalf("change = %+v", change)
		}
	}
	if topicState(t, store, student.ID, mapID, topicA).Status != string(coursemapper.TopicSuggested) {
		t.Fatal("a proposal changed a topic before approval")
	}

	rec := httptest.NewRecorder()
	srv.handleApprovalsRoute(rec, approvalRequest(http.MethodPost, "/api/approvals/"+proposal.ID+"/approve", student.ID))
	if rec.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", rec.Code, rec.Body.String())
	}
	var decided struct {
		Proposal approvals.Proposal `json:"proposal"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &decided); err != nil {
		t.Fatal(err)
	}
	if decided.Proposal.Status != approvals.StatusApproved {
		t.Fatalf("status = %q", decided.Proposal.Status)
	}
	for _, id := range []string{topicA, topicB} {
		topic := topicState(t, store, student.ID, mapID, id)
		if topic.Status != string(coursemapper.TopicConfirmed) || !topic.StudentConfirmed {
			t.Fatalf("%s = %s/%v", id, topic.Status, topic.StudentConfirmed)
		}
	}
}

// TestBulkApprovalIsAllOrNothing proves the executor refuses a set it cannot
// apply and leaves the proposal pending, so a learner can retry rather than
// receive a half-applied decision.
func TestBulkApprovalIsAllOrNothing(t *testing.T) {
	_, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("bulk atomic")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, _ := seedApprovalMap(t, store, student.ID)
	payload, err := json.Marshal(courseTopicBulkPayload{
		MapID: mapID,
		Updates: []courseTopicBulkUpdate{
			{TopicID: topicA, Confirm: true},
			{TopicID: "topic-missing", Confirm: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	proposal, err := service.Propose(context.Background(), approvals.ProposeRequest{
		StudentID:  student.ID,
		Kind:       approvals.KindCourseTopicBulk,
		TargetType: "course_map",
		TargetID:   mapID,
		Summary:    "Confirm 2 course topics",
		Changes: []approvals.Change{
			{Field: "status: Limits", Before: string(coursemapper.TopicSuggested), After: string(coursemapper.TopicConfirmed)},
		},
		Payload:    payload,
		ProposedBy: "learner",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Approve(context.Background(), student.ID, proposal.ID); err == nil {
		t.Fatal("a set with a missing topic was approved")
	}
	if topicState(t, store, student.ID, mapID, topicA).Status != string(coursemapper.TopicSuggested) {
		t.Fatal("the valid topic moved despite the failed set")
	}
	pending, err := service.Pending(context.Background(), student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].ID != proposal.ID {
		t.Fatalf("pending = %+v", pending)
	}
}

func TestBulkProposalRefusesAnUnusableRun(t *testing.T) {
	_, store, service := newApprovalServer(t)
	student, err := store.CreateStudent("bulk refusal")
	if err != nil {
		t.Fatal(err)
	}
	mapID, topicA, topicB := seedApprovalMap(t, store, student.ID)
	proposer := courseProposer{service: service, store: store.CourseMapper()}
	ctx := context.Background()

	if _, err := proposer.ProposeCourseTopicsBulk(ctx, student.ID, mapID, nil, true); !errors.Is(err, approvals.ErrInvalid) {
		t.Fatalf("empty run: %v", err)
	}
	if _, err := proposer.ProposeCourseTopicsBulk(ctx, student.ID, mapID, []string{topicA, topicA}, true); !errors.Is(err, approvals.ErrInvalid) {
		t.Fatalf("duplicate topic: %v", err)
	}
	if _, err := proposer.ProposeCourseTopicsBulk(ctx, student.ID, mapID, []string{topicA, "missing"}, true); !errors.Is(err, approvals.ErrNotFound) {
		t.Fatalf("unknown topic: %v", err)
	}
	nine := make([]string, 0, 9)
	for i := 0; i < 9; i++ {
		nine = append(nine, topicA)
	}
	if _, err := proposer.ProposeCourseTopicsBulk(ctx, student.ID, mapID, nine, true); err == nil {
		t.Fatal("nine topics were accepted")
	}
	// A run already in the target state has nothing to approve.
	if _, err := service.Propose(ctx, approvals.ProposeRequest{
		StudentID: student.ID, Kind: approvals.KindCourseTopicBulk,
		TargetType: "course_map", TargetID: mapID, Summary: "seed", ProposedBy: "learner",
		Payload: []byte(`{"map_id":"` + mapID + `","updates":[{"topic_id":"` + topicA + `","confirm":false}]}`),
		Changes: []approvals.Change{{Field: "status", Before: "suggested", After: "rejected"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.CourseMapper().SetCourseTopicState(student.ID, mapID, topicA, string(coursemapper.TopicConfirmed), true, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if _, err := proposer.ProposeCourseTopicsBulk(ctx, student.ID, mapID, []string{topicA}, true); !errors.Is(err, approvals.ErrInvalid) {
		t.Fatalf("an already-confirmed run: %v", err)
	}
	if _, err := proposer.ProposeCourseTopicsBulk(ctx, student.ID, mapID, []string{topicB}, true); err != nil {
		t.Fatalf("a viable run after a refusal: %v", err)
	}
}

// ensure the storage import stays used if the file is edited later.
var _ storage.CourseTopicStateUpdate
