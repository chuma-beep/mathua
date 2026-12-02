package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/approvals"
	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/storage"
)

const maxApprovalBody = 2 << 10

var approvalIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

// proposalResponse is the browser's view of a proposal. It deliberately omits
// the executor payload: the learner decides from the summary and the exact
// before/after rows, not from internal instructions the executor consumes.
type proposalResponse struct {
	ID         string             `json:"id"`
	Kind       string             `json:"kind"`
	TargetType string             `json:"target_type"`
	TargetID   string             `json:"target_id"`
	Summary    string             `json:"summary"`
	Changes    []approvals.Change `json:"changes"`
	Status     string             `json:"status"`
	ProposedBy string             `json:"proposed_by"`
	CreatedAt  time.Time          `json:"created_at"`
	ExpiresAt  time.Time          `json:"expires_at"`
	DecidedAt  *time.Time         `json:"decided_at,omitempty"`
}

func presentProposal(p approvals.Proposal) proposalResponse {
	changes := make([]approvals.Change, 0, len(p.Changes))
	changes = append(changes, p.Changes...)
	out := proposalResponse{
		ID:         p.ID,
		Kind:       string(p.Kind),
		TargetType: p.TargetType,
		TargetID:   p.TargetID,
		Summary:    p.Summary,
		Changes:    changes,
		Status:     string(p.Status),
		ProposedBy: p.ProposedBy,
		CreatedAt:  p.CreatedAt,
		ExpiresAt:  p.ExpiresAt,
	}
	if !p.DecidedAt.IsZero() {
		decided := p.DecidedAt
		out.DecidedAt = &decided
	}
	return out
}

// handleApprovalsList returns the caller's pending proposals. It never returns
// the executor payload or another learner's row.
func (s *Server) handleApprovalsList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.approvals == nil {
		writeError(w, "approvals are not enabled", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	pending, err := s.approvals.Pending(r.Context(), studentID)
	if err != nil {
		log.Printf("approvals: list: %v", err)
		writeError(w, "could not read approvals", http.StatusInternalServerError)
		return
	}
	out := make([]proposalResponse, 0, len(pending))
	for _, proposal := range pending {
		out = append(out, presentProposal(proposal))
	}
	writeJSON(w, map[string]any{"proposals": out})
}

// handleApprovalsRoute serves /api/approvals/{id}/approve and /reject. A write
// is refused while the runtime pause is engaged, because the executor changes a
// learner-visible record.
func (s *Server) handleApprovalsRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.approvals == nil {
		writeError(w, "approvals are not enabled", http.StatusNotFound)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/approvals"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || !approvalIDPattern.MatchString(parts[0]) {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	action := parts[1]
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if paused, err := s.killSwitch.Engaged(); err != nil || paused {
		writeError(w, "integrations are paused", http.StatusServiceUnavailable)
		return
	}
	switch action {
	case "approve":
		s.decideApproval(w, r, studentID, parts[0], true)
	case "reject":
		s.decideApproval(w, r, studentID, parts[0], false)
	default:
		writeError(w, "not found", http.StatusNotFound)
	}
}

func (s *Server) decideApproval(w http.ResponseWriter, r *http.Request, studentID, proposalID string, approve bool) {
	proposal, err := s.decideApprovalOnce(r.Context(), studentID, proposalID, approve)
	action := "approval.reject"
	if approve {
		action = "approval.approve"
	}
	if err != nil {
		s.recordApprovalAudit(r, studentID, action, "failed", map[string]string{"reason": approvalAuditReason(err)})
		switch {
		case errors.Is(err, approvals.ErrNotFound):
			writeError(w, "that proposal is not yours", http.StatusNotFound)
		case errors.Is(err, approvals.ErrNotPending):
			writeError(w, "that change was already decided", http.StatusConflict)
		case errors.Is(err, approvals.ErrExpired):
			writeError(w, "that proposal expired", http.StatusGone)
		default:
			log.Printf("approvals: %s %s: %v", action, proposalID, err)
			writeError(w, "the change could not be applied", http.StatusInternalServerError)
		}
		return
	}
	s.recordApprovalAudit(r, studentID, action, "ok", map[string]string{"kind": string(proposal.Kind)})
	writeJSON(w, map[string]any{"proposal": presentProposal(*proposal)})
}

func (s *Server) decideApprovalOnce(ctx context.Context, studentID, proposalID string, approve bool) (*approvals.Proposal, error) {
	if approve {
		return s.approvals.Approve(ctx, studentID, proposalID)
	}
	return s.approvals.Reject(ctx, studentID, proposalID)
}

// recordApprovalAudit writes a content-free event. The summary, the changes and
// the payload stay out of the trail; the kind is enough to explain the row.
func (s *Server) recordApprovalAudit(r *http.Request, studentID, action, outcome string, metadata map[string]string) {
	if s.audit == nil || studentID == "" {
		return
	}
	err := s.audit.Record(r.Context(), audit.Event{
		StudentID:  studentID,
		Action:     action,
		TargetType: "approval",
		Outcome:    outcome,
		Metadata:   metadata,
	})
	if err != nil {
		log.Printf("audit: %s: %v", action, err)
	}
}

func approvalAuditReason(err error) string {
	switch {
	case errors.Is(err, approvals.ErrNotFound):
		return "not_found"
	case errors.Is(err, approvals.ErrNotPending):
		return "not_pending"
	case errors.Is(err, approvals.ErrExpired):
		return "expired"
	case errors.Is(err, approvals.ErrKind):
		return "unsupported_kind"
	default:
		return "failed"
	}
}

type courseTopicPayload struct {
	MapID   string `json:"map_id"`
	TopicID string `json:"topic_id"`
}

// courseTopicRenamePayload carries the new name. The name is the only value a
// rename executor may write, and it is revalidated there rather than trusted
// from the proposal that stored it.
type courseTopicRenamePayload struct {
	MapID   string `json:"map_id"`
	TopicID string `json:"topic_id"`
	Name    string `json:"name"`
}

const maxTopicNameLen = 200

// maxBulkTopics bounds one bulk proposal. It matches the approval spine's
// change cap, so one decision carries at most eight diffs a learner can read.
const maxBulkTopics = 8

// courseTopicBulkUpdate is one topic inside a bulk decision. The boolean keeps
// the stored payload small and unambiguous: a topic is confirmed or rejected,
// never a free-form status.
type courseTopicBulkUpdate struct {
	TopicID string `json:"topic_id"`
	Confirm bool   `json:"confirm"`
}

// courseTopicBulkPayload carries the map once and the topics inside it. TargetID
// of the proposal is the map, because one decision covers several rows.
type courseTopicBulkPayload struct {
	MapID   string                  `json:"map_id"`
	Updates []courseTopicBulkUpdate `json:"updates"`
}

// courseProposer lets the assistant file a proposal. It reads the topic for the
// owning learner, writes the exact change for the learner to see and never runs
// an executor: the approval service is the only path to an applied change.
type courseProposer struct {
	service *approvals.Service
	store   storage.CourseMapperStore
}

// ProposeCourseTopic implements agent.Proposer for confirm and reject.
func (p courseProposer) ProposeCourseTopic(ctx context.Context, studentID, mapID, topicID string, confirm bool) (approvals.Proposal, error) {
	if p.service == nil || p.store == nil {
		return approvals.Proposal{}, approvals.ErrKind
	}
	if !approvalIDPattern.MatchString(mapID) || !approvalIDPattern.MatchString(topicID) {
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	topic, err := courseTopicFor(p.store, studentID, mapID, topicID)
	if err != nil {
		return approvals.Proposal{}, err
	}
	kind := approvals.KindCourseTopicReject
	after := string(coursemapper.TopicRejected)
	verb := "Reject"
	if confirm {
		if topic.ConceptID == "" {
			return approvals.Proposal{}, approvals.ErrInvalid
		}
		kind = approvals.KindCourseTopicConfirm
		after = string(coursemapper.TopicConfirmed)
		verb = "Confirm"
	}
	payload, err := json.Marshal(courseTopicPayload{MapID: mapID, TopicID: topicID})
	if err != nil {
		return approvals.Proposal{}, err
	}
	proposal, err := p.service.Propose(ctx, approvals.ProposeRequest{
		StudentID:  studentID,
		Kind:       kind,
		TargetType: "course_topic",
		TargetID:   topicID,
		Summary:    fmt.Sprintf("%s %q as a course topic", verb, topic.Name),
		Changes: []approvals.Change{
			{Field: "status", Before: topic.Status, After: after},
		},
		Payload:    payload,
		ProposedBy: "agent",
	})
	if err != nil {
		return approvals.Proposal{}, err
	}
	return *proposal, nil
}

// ProposeCourseTopicRename implements agent.Proposer for a rename. The proposal
// shows the current name and the exact new one, so the learner approves wording
// and not a hidden edit.
func (p courseProposer) ProposeCourseTopicRename(ctx context.Context, studentID, mapID, topicID, name string) (approvals.Proposal, error) {
	if p.service == nil || p.store == nil {
		return approvals.Proposal{}, approvals.ErrKind
	}
	if !approvalIDPattern.MatchString(mapID) || !approvalIDPattern.MatchString(topicID) {
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxTopicNameLen {
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	topic, err := courseTopicFor(p.store, studentID, mapID, topicID)
	if err != nil {
		return approvals.Proposal{}, err
	}
	if topic.Name == name {
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	payload, err := json.Marshal(courseTopicRenamePayload{MapID: mapID, TopicID: topicID, Name: name})
	if err != nil {
		return approvals.Proposal{}, err
	}
	proposal, err := p.service.Propose(ctx, approvals.ProposeRequest{
		StudentID:  studentID,
		Kind:       approvals.KindCourseTopicRename,
		TargetType: "course_topic",
		TargetID:   topicID,
		Summary:    fmt.Sprintf("Rename %q to %q", topic.Name, name),
		Changes: []approvals.Change{
			{Field: "name", Before: topic.Name, After: name},
		},
		Payload:    payload,
		ProposedBy: "agent",
	})
	if err != nil {
		return approvals.Proposal{}, err
	}
	return *proposal, nil
}

// ProposeCourseTopicsBulk implements agent.Proposer for a run of topics. It
// reads every named topic for the owning learner, drops topics already in the
// target state, and refuses the proposal when nothing would change or when a
// confirm names a topic with no concept match. The learner sees one change row
// per topic, so a bulk approval is still eight readable diffs and not a blob.
func (p courseProposer) ProposeCourseTopicsBulk(ctx context.Context, studentID, mapID string, topicIDs []string, confirm bool) (approvals.Proposal, error) {
	if p.service == nil || p.store == nil {
		return approvals.Proposal{}, approvals.ErrKind
	}
	if !approvalIDPattern.MatchString(mapID) {
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	if len(topicIDs) == 0 || len(topicIDs) > maxBulkTopics {
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	_, topics, err := p.store.GetCourseMap(studentID, mapID)
	if err != nil {
		return approvals.Proposal{}, approvals.ErrNotFound
	}
	byID := make(map[string]storage.CourseTopicRecord, len(topics))
	for _, topic := range topics {
		byID[topic.ID] = topic
	}
	targetStatus := string(coursemapper.TopicRejected)
	targetConfirmed := false
	verb := "Reject"
	if confirm {
		targetStatus = string(coursemapper.TopicConfirmed)
		targetConfirmed = true
		verb = "Confirm"
	}
	seen := make(map[string]struct{}, len(topicIDs))
	changes := make([]approvals.Change, 0, len(topicIDs))
	updates := make([]courseTopicBulkUpdate, 0, len(topicIDs))
	for _, id := range topicIDs {
		if !approvalIDPattern.MatchString(id) {
			return approvals.Proposal{}, approvals.ErrInvalid
		}
		if _, ok := seen[id]; ok {
			return approvals.Proposal{}, approvals.ErrInvalid
		}
		seen[id] = struct{}{}
		topic, ok := byID[id]
		if !ok {
			return approvals.Proposal{}, approvals.ErrNotFound
		}
		if confirm && topic.ConceptID == "" {
			return approvals.Proposal{}, approvals.ErrInvalid
		}
		if topic.Status == targetStatus && topic.StudentConfirmed == targetConfirmed {
			continue
		}
		changes = append(changes, approvals.Change{
			Field:  "status: " + shortTopicName(topic.Name),
			Before: topic.Status,
			After:  targetStatus,
		})
		updates = append(updates, courseTopicBulkUpdate{TopicID: id, Confirm: confirm})
	}
	if len(updates) == 0 {
		// Every named topic already holds the requested state, so there is
		// nothing to approve and the proposal is refused rather than stored as
		// a no-op.
		return approvals.Proposal{}, approvals.ErrInvalid
	}
	payload, err := json.Marshal(courseTopicBulkPayload{MapID: mapID, Updates: updates})
	if err != nil {
		return approvals.Proposal{}, err
	}
	proposal, err := p.service.Propose(ctx, approvals.ProposeRequest{
		StudentID:  studentID,
		Kind:       approvals.KindCourseTopicBulk,
		TargetType: "course_map",
		TargetID:   mapID,
		Summary:    fmt.Sprintf("%s %d course topics", verb, len(updates)),
		Changes:    changes,
		Payload:    payload,
		ProposedBy: "agent",
	})
	if err != nil {
		return approvals.Proposal{}, err
	}
	return *proposal, nil
}

// shortTopicName bounds a topic name inside a change field. The approval store
// caps a field at eighty bytes, so a long syllabus line is truncated here
// rather than rejected.
func shortTopicName(name string) string {
	name = strings.TrimSpace(name)
	if len(name) <= 60 {
		return name
	}
	return name[:57] + "..."
}

// courseTopicFor reads one topic for its owning learner. A map or topic that is
// not theirs answers not found, so a proposal cannot disclose another learner's
// outline by naming its ids.
func courseTopicFor(store storage.CourseMapperStore, studentID, mapID, topicID string) (*storage.CourseTopicRecord, error) {
	_, topics, err := store.GetCourseMap(studentID, mapID)
	if err != nil {
		return nil, approvals.ErrNotFound
	}
	for i := range topics {
		if topics[i].ID == topicID {
			return &topics[i], nil
		}
	}
	return nil, approvals.ErrNotFound
}

// CourseTopicExecutors returns the deterministic executors the approval service
// registers for course topic writes. An approval names one map and one topic;
// the executor re-reads both for the owning learner, refuses an unmatched topic
// that cannot be confirmed, and changes only that row.
func CourseTopicExecutors(store storage.CourseMapperStore) map[approvals.Kind]approvals.Executor {
	return map[approvals.Kind]approvals.Executor{
		approvals.KindCourseTopicConfirm: courseTopicExecutor(store, approvals.KindCourseTopicConfirm),
		approvals.KindCourseTopicReject:  courseTopicExecutor(store, approvals.KindCourseTopicReject),
		approvals.KindCourseTopicRename:  courseTopicRenameExecutor(store),
		approvals.KindCourseTopicBulk:    courseTopicBulkExecutor(store),
	}
}

// courseTopicBulkExecutor applies one approved run of topic decisions. It
// validates every row before it writes, skips rows already in the target state,
// and hands the remaining set to one transactional store call, so the learner
// gets all of the decision or none of it.
func courseTopicBulkExecutor(store storage.CourseMapperStore) approvals.Executor {
	return func(ctx context.Context, proposal approvals.Proposal) error {
		if store == nil {
			return errors.New("approvals: course mapper is not configured")
		}
		dec := json.NewDecoder(bytes.NewReader(proposal.Payload))
		dec.DisallowUnknownFields()
		var payload courseTopicBulkPayload
		if err := dec.Decode(&payload); err != nil {
			return fmt.Errorf("approvals: decode payload: %w", err)
		}
		if !approvalIDPattern.MatchString(payload.MapID) {
			return errors.New("approvals: payload names an unusable course map")
		}
		if payload.MapID != proposal.TargetID {
			return errors.New("approvals: payload target does not match the proposal")
		}
		if len(payload.Updates) == 0 || len(payload.Updates) > maxBulkTopics {
			return errors.New("approvals: payload names no topics or too many")
		}
		_, topics, err := store.GetCourseMap(proposal.StudentID, payload.MapID)
		if err != nil {
			return errors.New("approvals: the course map is no longer available")
		}
		byID := make(map[string]storage.CourseTopicRecord, len(topics))
		for _, topic := range topics {
			byID[topic.ID] = topic
		}
		seen := make(map[string]struct{}, len(payload.Updates))
		updates := make([]storage.CourseTopicStateUpdate, 0, len(payload.Updates))
		for _, update := range payload.Updates {
			if !approvalIDPattern.MatchString(update.TopicID) {
				return errors.New("approvals: payload names an unusable topic")
			}
			if _, ok := seen[update.TopicID]; ok {
				return errors.New("approvals: payload names one topic twice")
			}
			seen[update.TopicID] = struct{}{}
			topic, ok := byID[update.TopicID]
			if !ok {
				return errors.New("approvals: a topic is no longer in that course map")
			}
			status := string(coursemapper.TopicRejected)
			confirmed := false
			if update.Confirm {
				if topic.ConceptID == "" {
					return errors.New("approvals: an unmatched topic cannot be confirmed")
				}
				status = string(coursemapper.TopicConfirmed)
				confirmed = true
			}
			if topic.Status == status && topic.StudentConfirmed == confirmed {
				continue
			}
			updates = append(updates, storage.CourseTopicStateUpdate{
				TopicID:          update.TopicID,
				Status:           status,
				StudentConfirmed: confirmed,
			})
		}
		if len(updates) == 0 {
			return nil
		}
		return store.SetCourseTopicsState(proposal.StudentID, payload.MapID, updates, time.Now().UTC())
	}
}

// courseTopicRenameExecutor applies one approved rename. It revalidates the
// payload, re-reads the topic for the owning learner and writes only the name,
// so a proposal cannot become a way to change a status or a concept match.
func courseTopicRenameExecutor(store storage.CourseMapperStore) approvals.Executor {
	return func(ctx context.Context, proposal approvals.Proposal) error {
		if store == nil {
			return errors.New("approvals: course mapper is not configured")
		}
		dec := json.NewDecoder(bytes.NewReader(proposal.Payload))
		dec.DisallowUnknownFields()
		var payload courseTopicRenamePayload
		if err := dec.Decode(&payload); err != nil {
			return fmt.Errorf("approvals: decode payload: %w", err)
		}
		if !approvalIDPattern.MatchString(payload.MapID) || !approvalIDPattern.MatchString(payload.TopicID) {
			return errors.New("approvals: payload names an unusable map or topic")
		}
		if payload.TopicID != proposal.TargetID {
			return errors.New("approvals: payload target does not match the proposal")
		}
		name := strings.TrimSpace(payload.Name)
		if name == "" || len(name) > maxTopicNameLen {
			return errors.New("approvals: payload name is empty or too long")
		}
		topic, err := courseTopicFor(store, proposal.StudentID, payload.MapID, payload.TopicID)
		if err != nil {
			return errors.New("approvals: the topic is no longer in that course map")
		}
		if topic.Name == name {
			return nil
		}
		return store.SetCourseTopicName(proposal.StudentID, payload.MapID, payload.TopicID, name, time.Now().UTC())
	}
}

func courseTopicExecutor(store storage.CourseMapperStore, kind approvals.Kind) approvals.Executor {
	return func(ctx context.Context, proposal approvals.Proposal) error {
		if store == nil {
			return errors.New("approvals: course mapper is not configured")
		}
		dec := json.NewDecoder(bytes.NewReader(proposal.Payload))
		dec.DisallowUnknownFields()
		var payload courseTopicPayload
		if err := dec.Decode(&payload); err != nil {
			return fmt.Errorf("approvals: decode payload: %w", err)
		}
		if !approvalIDPattern.MatchString(payload.MapID) || !approvalIDPattern.MatchString(payload.TopicID) {
			return errors.New("approvals: payload names an unusable map or topic")
		}
		if payload.TopicID != proposal.TargetID {
			return errors.New("approvals: payload target does not match the proposal")
		}
		_, topics, err := store.GetCourseMap(proposal.StudentID, payload.MapID)
		if err != nil {
			return fmt.Errorf("approvals: read course map: %w", err)
		}
		var topic *storage.CourseTopicRecord
		for i := range topics {
			if topics[i].ID == payload.TopicID {
				topic = &topics[i]
				break
			}
		}
		if topic == nil {
			return errors.New("approvals: the topic is no longer in that course map")
		}
		now := time.Now().UTC()
		switch kind {
		case approvals.KindCourseTopicConfirm:
			if topic.ConceptID == "" {
				return errors.New("approvals: an unmatched topic cannot be confirmed")
			}
			if topic.Status == string(coursemapper.TopicConfirmed) && topic.StudentConfirmed {
				return nil
			}
			return store.SetCourseTopicState(proposal.StudentID, payload.MapID, payload.TopicID, string(coursemapper.TopicConfirmed), true, now)
		case approvals.KindCourseTopicReject:
			if topic.Status == string(coursemapper.TopicRejected) && !topic.StudentConfirmed {
				return nil
			}
			return store.SetCourseTopicState(proposal.StudentID, payload.MapID, payload.TopicID, string(coursemapper.TopicRejected), false, now)
		default:
			return fmt.Errorf("approvals: unsupported kind %q", kind)
		}
	}
}
