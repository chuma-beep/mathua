// Package proof holds the versioned contract for structured proof items:
// the public payload a learner sees, the private answer key the grader
// needs and the submission a learner sends.
//
// It validates structure, and grade.go scores a submission against a key.
// The package deliberately imports no other grading code: the grader reaches
// it through one router case, so numeric, exact and SymPy grading are
// untouched by it.
package proof

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Version is the contract version carried by every payload, key and
// submission. A payload with another version is rejected rather than
// guessed at.
const Version = 1

// MaxPayload bounds a single JSON document. Proof payloads are small
// structured objects, so a generous but finite cap keeps a malformed or
// hostile body from reaching the parser in bulk.
const MaxPayload = 16 << 10

// Kind names one of the four structured item families.
type Kind string

const (
	KindSteps          Kind = "proof_steps"
	KindOrder          Kind = "proof_order"
	KindAssumption     Kind = "assumption"
	KindCounterexample Kind = "counterexample"
)

// Step is one statement a learner can select or order.
type Step struct {
	ID        string `json:"id"`
	Statement string `json:"statement"`
}

// Assumption is one hypothesis a learner can accept or reject. Required
// assumptions and distractor assumptions share this list; the answer key
// says which is which, so the public payload never reveals it.
type Assumption struct {
	ID        string `json:"id"`
	Statement string `json:"statement"`
}

// Candidate is one object offered by a counterexample item. The verdict
// for a candidate lives in the answer key, never in the public payload.
type Candidate struct {
	ID        string `json:"id"`
	Statement string `json:"statement"`
}

// PublicItem is everything the learner may see. It deliberately carries no
// required step, no dependency edge, no verdict and no weight.
type PublicItem struct {
	Version     int          `json:"v"`
	Kind        Kind         `json:"kind"`
	Prompt      string       `json:"prompt"`
	Steps       []Step       `json:"steps,omitempty"`
	Assumptions []Assumption `json:"assumptions,omitempty"`
	Candidates  []Candidate  `json:"candidates,omitempty"`
}

// Dependency says that step From must appear before step To.
type Dependency struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// CandidateVerdict is the server-side truth about one candidate. A
// counterexample item awards credit only when HypothesesHold is true and
// ConclusionHolds is false.
type CandidateVerdict struct {
	ID              string `json:"id"`
	HypothesesHold  bool   `json:"hypotheses_hold"`
	ConclusionHolds bool   `json:"conclusion_holds"`
}

// AssumptionRole is the server-side logical role of one offered assumption.
// It never travels to the client: the learner must reason about the role, not
// read it from the payload.
type AssumptionRole string

const (
	// RoleNecessary means removing the assumption breaks the claim.
	RoleNecessary AssumptionRole = "necessary"
	// RoleSufficient means the assumption is strong enough to imply the claim
	// but stronger than the claim requires.
	RoleSufficient AssumptionRole = "sufficient_unnecessary"
	// RoleIrrelevant means the assumption has no bearing on the claim.
	RoleIrrelevant AssumptionRole = "irrelevant"
)

// AssumptionVerdict records one assumption's role. A necessary assumption that
// the learner omits is a missing assumption; no separate "missing" role is
// stored because it is a property of the submission, not the item.
type AssumptionVerdict struct {
	ID   string         `json:"id"`
	Role AssumptionRole `json:"role"`
}

// Points is the optional explicit budget for an item. A nil budget means
// the documented defaults apply. When present, the field for the item's
// kind must equal the denominator and every other field must be zero.
type Points struct {
	Selection      int `json:"selection,omitempty"`
	Order          int `json:"order,omitempty"`
	Assumption     int `json:"assumption,omitempty"`
	Counterexample int `json:"counterexample,omitempty"`
}

// AnswerKey is the private contract. It is stored server-side and is
// never rendered to the learner.
type AnswerKey struct {
	Version             int                 `json:"v"`
	Kind                Kind                `json:"kind"`
	RequiredSteps       []string            `json:"required_steps,omitempty"`
	Dependencies        []Dependency        `json:"dependencies,omitempty"`
	Distractors         []string            `json:"distractors,omitempty"`
	RequiredAssumptions []string            `json:"required_assumptions,omitempty"`
	AssumptionRoles     []AssumptionVerdict `json:"assumption_roles,omitempty"`
	Verdicts            []CandidateVerdict  `json:"candidates,omitempty"`
	Points              *Points             `json:"points,omitempty"`
}

// Submission is the learner's attempt. Only the field for the declared
// kind may be populated; an empty selection or order is a valid attempt
// worth zero, while an unknown id makes the attempt invalid.
type Submission struct {
	Version     int      `json:"v"`
	Kind        Kind     `json:"kind"`
	Selected    []string `json:"selected,omitempty"`
	Order       []string `json:"order,omitempty"`
	CandidateID string   `json:"candidate_id,omitempty"`
}

// DefaultPoints returns the documented budget for a kind.
func DefaultPoints(kind Kind) Points {
	switch kind {
	case KindOrder:
		return Points{Selection: 40, Order: 60}
	case KindSteps:
		return Points{Selection: 100}
	case KindAssumption:
		return Points{Assumption: 100}
	case KindCounterexample:
		return Points{Counterexample: 100}
	default:
		return Points{}
	}
}

// ParsePublic decodes a public payload strictly: unknown fields, trailing
// data and oversized bodies are rejected.
func ParsePublic(data []byte) (*PublicItem, error) {
	var item PublicItem
	if err := decode(data, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// ParseKey decodes a private answer key strictly.
func ParseKey(data []byte) (*AnswerKey, error) {
	var key AnswerKey
	if err := decode(data, &key); err != nil {
		return nil, err
	}
	return &key, nil
}

// ParseSubmission decodes a learner submission strictly. A malformed body
// is a failed attempt, not an unavailable grader, and the caller maps it
// accordingly.
func ParseSubmission(data []byte) (*Submission, error) {
	var sub Submission
	if err := decode(data, &sub); err != nil {
		return nil, err
	}
	return &sub, nil
}

func decode(data []byte, dst any) error {
	if len(data) > MaxPayload {
		return fmt.Errorf("payload exceeds %d bytes", MaxPayload)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err == nil {
		return fmt.Errorf("decode: trailing data after the document")
	}
	return nil
}
