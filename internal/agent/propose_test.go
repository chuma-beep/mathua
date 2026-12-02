package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/approvals"
)

type fakeProposer struct {
	lastStudent, lastMap, lastTopic string
	lastConfirm                     bool
	lastRename                      string
	lastBulkIDs                     []string
	lastBulkConfirm                 bool
	proposal                        approvals.Proposal
	err                             error
}

func (p *fakeProposer) ProposeCourseTopic(_ context.Context, studentID, mapID, topicID string, confirm bool) (approvals.Proposal, error) {
	p.lastStudent, p.lastMap, p.lastTopic, p.lastConfirm = studentID, mapID, topicID, confirm
	return p.proposal, p.err
}

func (p *fakeProposer) ProposeCourseTopicRename(_ context.Context, studentID, mapID, topicID, name string) (approvals.Proposal, error) {
	p.lastStudent, p.lastMap, p.lastTopic, p.lastRename = studentID, mapID, topicID, name
	return p.proposal, p.err
}

func (p *fakeProposer) ProposeCourseTopicsBulk(_ context.Context, studentID, mapID string, topicIDs []string, confirm bool) (approvals.Proposal, error) {
	p.lastStudent, p.lastMap = studentID, mapID
	p.lastBulkIDs = append([]string(nil), topicIDs...)
	p.lastBulkConfirm = confirm
	return p.proposal, p.err
}

func proposalRegistry(t *testing.T, proposer Proposer) *Registry {
	t.Helper()
	registry, err := NewRegistry(NewProposalTools(proposer)...)
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func TestProposalToolRecordsAPendingChangeOnly(t *testing.T) {
	proposer := &fakeProposer{proposal: approvals.Proposal{Summary: `Confirm "Limits" as a course topic`}}
	registry := proposalRegistry(t, proposer)

	result, err := registry.Run(context.Background(), "course.propose_topic_change", Call{
		StudentID: "student-a",
		Args:      map[string]any{"map_id": "map-1", "topic_id": "topic-1", "action": "confirm"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if proposer.lastStudent != "student-a" || proposer.lastMap != "map-1" || proposer.lastTopic != "topic-1" || !proposer.lastConfirm {
		t.Fatalf("proposer received %+v", proposer)
	}
	if !strings.Contains(result.Content, "Nothing changed yet") || !strings.Contains(result.Content, "Limits") {
		t.Fatalf("content = %q", result.Content)
	}
	if len(result.Citations) != 0 {
		t.Fatalf("a proposal produced citations: %+v", result.Citations)
	}
}

func TestProposalToolRejectsBadActionsAndScopesOwnership(t *testing.T) {
	proposer := &fakeProposer{}
	registry := proposalRegistry(t, proposer)
	if _, err := registry.Run(context.Background(), "course.propose_topic_change", Call{StudentID: "s", Args: map[string]any{"map_id": "m", "topic_id": "t", "action": "delete"}}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("bad action = %v", err)
	}
	if _, err := registry.Run(context.Background(), "course.propose_topic_change", Call{Args: map[string]any{"map_id": "m", "topic_id": "t", "action": "confirm"}}); !errors.Is(err, ErrUnauthorised) {
		t.Fatalf("missing learner = %v", err)
	}
	if proposer.lastMap != "" {
		t.Fatal("a rejected call reached the proposer")
	}

	proposer.err = approvals.ErrNotFound
	result, err := registry.Run(context.Background(), "course.propose_topic_change", Call{StudentID: "s", Args: map[string]any{"map_id": "m", "topic_id": "t", "action": "reject"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Content, "not in one of this learner's course maps") {
		t.Fatalf("content = %q", result.Content)
	}
}

func TestProposalToolRenamesWithoutChangingStatus(t *testing.T) {
	proposer := &fakeProposer{proposal: approvals.Proposal{Summary: `Rename "Limits" to "Limits and continuity"`}}
	registry := proposalRegistry(t, proposer)
	result, err := registry.Run(context.Background(), "course.propose_topic_change", Call{
		StudentID: "student-a",
		Args:      map[string]any{"map_id": "map-1", "topic_id": "topic-1", "action": "rename", "name": "Limits and continuity"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if proposer.lastRename != "Limits and continuity" || proposer.lastConfirm {
		t.Fatalf("rename reached the proposer as %+v", proposer)
	}
	if !strings.Contains(result.Content, "Nothing changed yet") {
		t.Fatalf("content = %q", result.Content)
	}

	if _, err := registry.Run(context.Background(), "course.propose_topic_change", Call{
		StudentID: "student-a",
		Args:      map[string]any{"map_id": "map-1", "topic_id": "topic-1", "action": "rename"},
	}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("rename without a name = %v", err)
	}
	if _, err := registry.Run(context.Background(), "course.propose_topic_change", Call{
		StudentID: "student-a",
		Args:      map[string]any{"map_id": "map-1", "topic_id": "topic-1", "action": "confirm", "name": "Limits"},
	}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("confirm with a name = %v", err)
	}
}

func TestProposalToolIsAbsentWithoutAProposer(t *testing.T) {
	if tools := NewProposalTools(nil); len(tools) != 0 {
		t.Fatalf("nil proposer produced %d tools", len(tools))
	}
}

func TestProposalToolProposesARunOfTopicsInOneChange(t *testing.T) {
	proposer := &fakeProposer{proposal: approvals.Proposal{Summary: "Confirm 3 course topics"}}
	registry := proposalRegistry(t, proposer)
	result, err := registry.Run(context.Background(), "course.propose_topic_change", Call{
		StudentID: "student-a",
		Args: map[string]any{
			"map_id":    "map-1",
			"action":    "confirm_many",
			"topic_ids": "t1, t2 t3",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(proposer.lastBulkIDs) != 3 || proposer.lastBulkIDs[1] != "t2" || !proposer.lastBulkConfirm {
		t.Fatalf("bulk proposer received %+v", proposer.lastBulkIDs)
	}
	if result.Citations != nil {
		t.Fatal("a proposal produced citations")
	}
	if !strings.Contains(string(result.Content), "must approve") {
		t.Fatalf("content = %q", result.Content)
	}
}

func TestProposalToolRejectsAnUnusableRun(t *testing.T) {
	proposer := &fakeProposer{proposal: approvals.Proposal{Summary: "x"}}
	registry := proposalRegistry(t, proposer)
	cases := []map[string]any{
		{"map_id": "map-1", "action": "confirm_many"},
		{"map_id": "map-1", "action": "confirm_many", "topic_ids": "  "},
		{"map_id": "map-1", "action": "confirm_many", "topic_ids": "t1,t2", "name": "hidden rename"},
		{"map_id": "map-1", "action": "confirm_many", "topic_ids": "t1,t2", "topic_id": "t1"},
		{"map_id": "map-1", "action": "confirm_many", "topic_ids": []any{"t1", 7}},
		{"map_id": "map-1", "action": "confirm_many", "topic_ids": "t1,t2,t3,t4,t5,t6,t7,t8,t9"},
	}
	for i, args := range cases {
		if _, err := registry.Run(context.Background(), "course.propose_topic_change", Call{StudentID: "student-a", Args: args}); !errors.Is(err, ErrInvalidArgs) {
			t.Errorf("case %d: error = %v, want ErrInvalidArgs", i, err)
		}
	}
	if proposer.lastBulkIDs != nil {
		t.Fatal("an unusable run reached the proposer")
	}
}
