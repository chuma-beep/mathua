// Package approvals is the write boundary for the integrations surface.
//
// The rule this package exists to enforce is that a model may propose a write
// but may never perform one. A proposal is inert text until the learner
// approves it, and approval runs one deterministic executor the server
// registered for that kind of change. Nothing here calls a model, and nothing
// here can create a concept, an edge or a plan revision on its own.
package approvals

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Status is the lifecycle of a proposal. Only pending can become approved or
// rejected, and a decided proposal is never re-run.
type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
	StatusExpired  Status = "expired"
)

// Kind names one server-implemented action. The allowlist is built from the
// executors a deployment registers, so a proposal can never name an action
// that has no reviewed implementation behind it.
type Kind string

// KindCourseTopicConfirm confirms one suggested topic on one course map. It is
// the first approved write because it is already a learner action in the
// Course Mapper, so the approval surface adds a record, not a new capability.
const KindCourseTopicConfirm Kind = "course_topic.confirm"

// KindCourseTopicReject rejects one suggested topic on one course map.
const KindCourseTopicReject Kind = "course_topic.reject"

// KindCourseTopicRename renames one topic on one course map. It exists because
// a course outline and Mathua's catalogue do not always agree on wording, and a
// learner may want the plan to read the way their syllabus does. The executor
// changes the name only: status, concepts and prerequisites are untouched.
const KindCourseTopicRename Kind = "course_topic.rename"

// KindCourseTopicBulk confirms or rejects several topics on one course map in
// one decision. It exists because a learner reviewing a long outline makes one
// judgement about a run of topics, not twenty separate ones. The executor
// applies the whole set in one transaction, so a half-written approval is not
// possible.
const KindCourseTopicBulk Kind = "course_topic.bulk"

var (
	// ErrInvalid means the proposal cannot be stored as written.
	ErrInvalid = errors.New("approvals: invalid proposal")
	// ErrNotFound means the learner has no proposal with that id.
	ErrNotFound = errors.New("approvals: not found")
	// ErrNotPending means the proposal was already decided or has expired.
	ErrNotPending = errors.New("approvals: proposal is no longer pending")
	// ErrExpired means the proposal passed its expiry before it was decided.
	ErrExpired = errors.New("approvals: proposal expired")
	// ErrKind means the kind has no registered executor.
	ErrKind = errors.New("approvals: unsupported kind")
)

// Change is one field the learner is about to alter, written so the browser
// shows exactly what will be different. An empty Before means "nothing yet".
type Change struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
}

// Proposal is the record the learner approves. Payload is the executor's own
// input: it is never rendered to the model, and the browser shows Summary and
// Changes rather than the raw payload.
type Proposal struct {
	ID         string
	StudentID  string
	Kind       Kind
	TargetType string
	TargetID   string
	Summary    string
	Changes    []Change
	Payload    []byte
	Status     Status
	ProposedBy string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	DecidedAt  time.Time
}

// Store is the persistence boundary. Every method is scoped by student, so a
// confused implementation cannot hand one learner another learner's proposal.
type Store interface {
	Create(ctx context.Context, proposal Proposal) error
	Get(ctx context.Context, studentID, id string) (*Proposal, error)
	List(ctx context.Context, studentID string, limit int) ([]Proposal, error)
	Update(ctx context.Context, proposal Proposal) error
}

// Executor performs the approved change. It runs at most once per proposal and
// must be idempotent, because a retry after a failed status write may run it
// again with the same payload.
type Executor func(ctx context.Context, proposal Proposal) error

const (
	maxSummaryLen   = 300
	maxTargetLen    = 200
	maxChanges      = 8
	maxFieldLen     = 80
	maxValueLen     = 300
	maxPayloadBytes = 8 << 10
	maxPending      = 20
	// DefaultTTL is how long a proposal stays approvable. A stale proposal is
	// expired rather than silently applied later.
	DefaultTTL = 24 * time.Hour
)

// ProposeRequest is what a caller submits. StudentID comes from the
// authenticated session, never from a model and never from the body's payload.
type ProposeRequest struct {
	StudentID  string
	Kind       Kind
	TargetType string
	TargetID   string
	Summary    string
	Changes    []Change
	Payload    []byte
	ProposedBy string
}

// Service validates, stores and decides proposals.
type Service struct {
	store     Store
	executors map[Kind]Executor
	now       func() time.Time
	ttl       time.Duration
	newID     func() (string, error)
}

// NewService requires a store and at least one executor. An executor with no
// reviewable implementation would be a write path nobody checked.
func NewService(store Store, executors map[Kind]Executor) (*Service, error) {
	if store == nil {
		return nil, errors.New("approvals: nil store")
	}
	if len(executors) == 0 {
		return nil, errors.New("approvals: no executors")
	}
	copied := make(map[Kind]Executor, len(executors))
	for kind, executor := range executors {
		if strings.TrimSpace(string(kind)) == "" {
			return nil, fmt.Errorf("%w: empty kind", ErrKind)
		}
		if executor == nil {
			return nil, fmt.Errorf("%w: nil executor for %q", ErrKind, kind)
		}
		copied[kind] = executor
	}
	return &Service{
		store:     store,
		executors: copied,
		now:       time.Now,
		ttl:       DefaultTTL,
		newID:     newID,
	}, nil
}

// Kinds returns the supported kinds in stable order.
func (s *Service) Kinds() []Kind {
	out := make([]Kind, 0, len(s.executors))
	for kind := range s.executors {
		out = append(out, kind)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Propose validates and stores a pending proposal. It does not execute
// anything: an unapproved proposal changes no state.
func (s *Service) Propose(ctx context.Context, req ProposeRequest) (*Proposal, error) {
	if strings.TrimSpace(req.StudentID) == "" {
		return nil, fmt.Errorf("%w: student is required", ErrInvalid)
	}
	if _, ok := s.executors[req.Kind]; !ok {
		return nil, fmt.Errorf("%w: %q", ErrKind, req.Kind)
	}
	targetType := strings.TrimSpace(req.TargetType)
	targetID := strings.TrimSpace(req.TargetID)
	if targetType == "" || targetID == "" || len(targetType) > maxTargetLen || len(targetID) > maxTargetLen {
		return nil, fmt.Errorf("%w: target is required", ErrInvalid)
	}
	summary := strings.TrimSpace(req.Summary)
	if summary == "" || len(summary) > maxSummaryLen {
		return nil, fmt.Errorf("%w: summary is required and at most %d characters", ErrInvalid, maxSummaryLen)
	}
	if len(req.Changes) > maxChanges {
		return nil, fmt.Errorf("%w: at most %d changes", ErrInvalid, maxChanges)
	}
	changes := make([]Change, 0, len(req.Changes))
	for _, change := range req.Changes {
		field := strings.TrimSpace(change.Field)
		if field == "" || len(field) > maxFieldLen {
			return nil, fmt.Errorf("%w: change field is required", ErrInvalid)
		}
		if len(change.Before) > maxValueLen || len(change.After) > maxValueLen {
			return nil, fmt.Errorf("%w: change value is too long", ErrInvalid)
		}
		changes = append(changes, Change{Field: field, Before: change.Before, After: change.After})
	}
	if len(req.Payload) > maxPayloadBytes {
		return nil, fmt.Errorf("%w: payload is larger than %d bytes", ErrInvalid, maxPayloadBytes)
	}
	pending, err := s.store.List(ctx, req.StudentID, maxPending+1)
	if err != nil {
		return nil, fmt.Errorf("approvals: list pending: %w", err)
	}
	open := 0
	for _, item := range pending {
		if item.Status == StatusPending {
			open++
		}
	}
	if open >= maxPending {
		return nil, fmt.Errorf("%w: too many approvals are waiting", ErrInvalid)
	}
	id, err := s.newID()
	if err != nil || id == "" {
		return nil, errors.New("approvals: could not generate an id")
	}
	now := s.now().UTC()
	proposal := Proposal{
		ID:         id,
		StudentID:  strings.TrimSpace(req.StudentID),
		Kind:       req.Kind,
		TargetType: targetType,
		TargetID:   targetID,
		Summary:    summary,
		Changes:    changes,
		Payload:    append([]byte(nil), req.Payload...),
		Status:     StatusPending,
		ProposedBy: normaliseProposer(req.ProposedBy),
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.ttl),
	}
	if err := s.store.Create(ctx, proposal); err != nil {
		return nil, fmt.Errorf("approvals: create: %w", err)
	}
	return &proposal, nil
}

// Pending returns the learner's approvable proposals, newest first.
func (s *Service) Pending(ctx context.Context, studentID string) ([]Proposal, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, fmt.Errorf("%w: student is required", ErrInvalid)
	}
	items, err := s.store.List(ctx, studentID, maxPending)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	out := make([]Proposal, 0, len(items))
	for _, item := range items {
		if item.Status != StatusPending {
			continue
		}
		if !now.Before(item.ExpiresAt) {
			item.Status = StatusExpired
			item.DecidedAt = now
			if err := s.store.Update(ctx, item); err != nil {
				return nil, fmt.Errorf("approvals: expire: %w", err)
			}
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Approve decides a pending proposal and runs its executor. The executor runs
// before the status write, so a failed change leaves the proposal pending and
// retryable rather than marked done with nothing performed.
func (s *Service) Approve(ctx context.Context, studentID, proposalID string) (*Proposal, error) {
	proposal, err := s.load(ctx, studentID, proposalID)
	if err != nil {
		return nil, err
	}
	executor, ok := s.executors[proposal.Kind]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrKind, proposal.Kind)
	}
	if err := executor(ctx, *proposal); err != nil {
		return nil, fmt.Errorf("approvals: apply %s: %w", proposal.Kind, err)
	}
	proposal.Status = StatusApproved
	proposal.DecidedAt = s.now().UTC()
	if err := s.store.Update(ctx, *proposal); err != nil {
		return nil, fmt.Errorf("approvals: approve: %w", err)
	}
	return proposal, nil
}

// Reject decides a pending proposal without running anything.
func (s *Service) Reject(ctx context.Context, studentID, proposalID string) (*Proposal, error) {
	proposal, err := s.load(ctx, studentID, proposalID)
	if err != nil {
		return nil, err
	}
	proposal.Status = StatusRejected
	proposal.DecidedAt = s.now().UTC()
	if err := s.store.Update(ctx, *proposal); err != nil {
		return nil, fmt.Errorf("approvals: reject: %w", err)
	}
	return proposal, nil
}

// load reads one proposal and enforces the pending and expiry rules. A
// proposal that expired is written to the expired state and reported, so a
// later approval cannot resurrect it.
func (s *Service) load(ctx context.Context, studentID, proposalID string) (*Proposal, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(proposalID) == "" {
		return nil, fmt.Errorf("%w: student and proposal are required", ErrInvalid)
	}
	proposal, err := s.store.Get(ctx, studentID, proposalID)
	if err != nil {
		return nil, err
	}
	if proposal == nil || proposal.StudentID != strings.TrimSpace(studentID) {
		return nil, ErrNotFound
	}
	if proposal.Status != StatusPending {
		return nil, ErrNotPending
	}
	if !s.now().UTC().Before(proposal.ExpiresAt) {
		proposal.Status = StatusExpired
		proposal.DecidedAt = s.now().UTC()
		if err := s.store.Update(ctx, *proposal); err != nil {
			return nil, fmt.Errorf("approvals: expire: %w", err)
		}
		return nil, ErrExpired
	}
	return proposal, nil
}

func normaliseProposer(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "agent":
		return "agent"
	default:
		return "learner"
	}
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
