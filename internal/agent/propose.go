package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/approvals"
)

// Proposer is the one write-shaped surface the assistant has, and it is not a
// write: it records a pending proposal that only a learner decision can apply.
// A model can call it, and the executor it feeds is unreachable from here.
type Proposer interface {
	ProposeCourseTopic(ctx context.Context, studentID, mapID, topicID string, confirm bool) (approvals.Proposal, error)
	ProposeCourseTopicRename(ctx context.Context, studentID, mapID, topicID, name string) (approvals.Proposal, error)
	ProposeCourseTopicsBulk(ctx context.Context, studentID, mapID string, topicIDs []string, confirm bool) (approvals.Proposal, error)
}

// proposalTool lets the assistant ask for a course topic change. It never
// carries out the change.
type proposalTool struct {
	proposer Proposer
}

// NewProposalTools returns the proposal tool, or nothing when no proposer is
// configured. A deployment without approvals then simply cannot offer it.
func NewProposalTools(proposer Proposer) []Tool {
	if proposer == nil {
		return nil
	}
	return []Tool{&proposalTool{proposer: proposer}}
}

func (t *proposalTool) Name() string { return "course.propose_topic_change" }

func (t *proposalTool) Description() string {
	return "Propose a course topic change: confirm, reject or rename one topic, or confirm or reject a run of them in one proposal. This records a pending change for the learner to approve; it changes nothing by itself."
}

func (t *proposalTool) Args() string {
	return `map_id (required, a course map id), topic_id (required for confirm, reject and rename), action (required, confirm, reject, rename, confirm_many or reject_many), name (required for rename, the new topic title), topic_ids (required for confirm_many and reject_many, up to eight topic ids inside that map, comma separated).`
}

func (t *proposalTool) Run(ctx context.Context, call Call) (Result, error) {
	if call.StudentID == "" {
		return Result{}, ErrUnauthorised
	}
	mapID, _ := call.Args["map_id"].(string)
	topicID, _ := call.Args["topic_id"].(string)
	action, _ := call.Args["action"].(string)
	name, _ := call.Args["name"].(string)
	action = strings.ToLower(strings.TrimSpace(action))
	mapID = strings.TrimSpace(mapID)
	topicID = strings.TrimSpace(topicID)

	var (
		proposal approvals.Proposal
		err      error
	)
	switch action {
	case "confirm", "reject":
		if strings.TrimSpace(name) != "" {
			return Result{}, fmt.Errorf("%w: name is only used by rename", ErrInvalidArgs)
		}
		proposal, err = t.proposer.ProposeCourseTopic(ctx, call.StudentID, mapID, topicID, action == "confirm")
	case "rename":
		name = strings.TrimSpace(name)
		if name == "" {
			return Result{}, fmt.Errorf("%w: rename needs a name", ErrInvalidArgs)
		}
		proposal, err = t.proposer.ProposeCourseTopicRename(ctx, call.StudentID, mapID, topicID, name)
	case "confirm_many", "reject_many":
		if strings.TrimSpace(name) != "" || strings.TrimSpace(topicID) != "" {
			return Result{}, fmt.Errorf("%w: a run of topics names topic_ids only", ErrInvalidArgs)
		}
		ids, parseErr := parseTopicIDs(call.Args["topic_ids"])
		if parseErr != nil {
			return Result{}, parseErr
		}
		proposal, err = t.proposer.ProposeCourseTopicsBulk(ctx, call.StudentID, mapID, ids, action == "confirm_many")
	default:
		return Result{}, fmt.Errorf("%w: action must be confirm, reject, rename, confirm_many or reject_many", ErrInvalidArgs)
	}
	if err != nil {
		if errors.Is(err, approvals.ErrNotFound) {
			return Result{Content: "That topic is not in one of this learner's course maps."}, nil
		}
		if errors.Is(err, approvals.ErrInvalid) {
			return Result{Content: "That change cannot be proposed: a topic is unmatched, already holds that state, the new name is unusable, or the run is empty."}, nil
		}
		return Result{}, err
	}
	return Result{
		Content: fmt.Sprintf("Proposed: %s Nothing changed yet. The learner must approve it on the Approvals page.", proposal.Summary),
	}, nil
}

// maxProposalTopics matches the approval spine's change cap, so one proposal
// never carries more diffs than a learner can read at a glance.
const maxProposalTopics = 8

// parseTopicIDs accepts the shapes a model actually produces: a comma or space
// separated string, a JSON list of strings, or a decoded []any. Anything else,
// an empty list or more than eight ids is a rejected argument rather than a
// guess.
func parseTopicIDs(raw any) ([]string, error) {
	var ids []string
	switch value := raw.(type) {
	case string:
		for _, part := range strings.FieldsFunc(value, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\n' || r == '\t'
		}) {
			ids = append(ids, part)
		}
	case []string:
		ids = append(ids, value...)
	case []any:
		for _, item := range value {
			text, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%w: topic_ids must be strings", ErrInvalidArgs)
			}
			ids = append(ids, text)
		}
	default:
		return nil, fmt.Errorf("%w: topic_ids is required", ErrInvalidArgs)
	}
	cleaned := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		cleaned = append(cleaned, id)
	}
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("%w: topic_ids is empty", ErrInvalidArgs)
	}
	if len(cleaned) > maxProposalTopics {
		return nil, fmt.Errorf("%w: at most %d topic ids", ErrInvalidArgs, maxProposalTopics)
	}
	return cleaned, nil
}
