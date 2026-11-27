// Package entitlements owns Mathua's plan and capability policy.
//
// It is deliberately provider-agnostic: a plan is a server-side fact read from
// Mathua's own storage, never a claim made by a browser or a payment provider.
// A missing, malformed, expired or unreadable plan resolves to Free, because a
// billing problem must never remove the learning loop from a learner.
//
// The package is pure. It imports no storage, HTTP or payment code, so the
// resolver can be tested without a database and a store cannot grow a second
// interpretation of what a plan means.
package entitlements

import (
	"strings"
	"time"
)

// Plan is the paid tier a learner holds.
type Plan string

const (
	// PlanFree is the default. It keeps the complete learning loop: the
	// diagnostic, practice, mastery, XP, review, quizzes and history.
	PlanFree Plan = "free"
	// PlanPremium is the paid tier. No premium capability is wired to a route
	// yet; the tier exists so the resolver and its enforcement seam can be
	// tested before anything is sold.
	PlanPremium Plan = "premium"
)

// Status is the lifecycle state of a subscription. It is intentionally a
// plain string at the storage boundary so an unrecognised provider status does
// not fail an insert; the resolver maps it fail-closed.
type Status string

const (
	StatusActive   Status = "active"
	StatusTrialing Status = "trialing"
	// StatusPastDue grants nothing. A failed payment is a reason to keep the
	// learner's data and learning loop, not a reason to keep premium features.
	StatusPastDue  Status = "past_due"
	StatusCanceled Status = "canceled"
	StatusExpired  Status = "expired"
	StatusUnknown  Status = "unknown"
)

// Capability is one feature the server may enforce. Existing learning features
// are Free capabilities. Premium capabilities are seams with no route attached
// until a later workstream ships one.
type Capability string

const (
	// The existing learning loop. These must remain Free forever.
	CapabilityCoreLearning Capability = "core_learning"
	CapabilityDiagnostic   Capability = "diagnostic"
	CapabilityPractice     Capability = "practice"
	CapabilityMastery      Capability = "mastery"
	CapabilityReview       Capability = "review"
	CapabilityQuiz         Capability = "quiz"
	CapabilityHistory      Capability = "history"

	// Premium seams. No handler requires these yet.
	CapabilityAdvancedAnalytics Capability = "advanced_analytics"
	CapabilityUnlimitedPractice Capability = "unlimited_practice"
	CapabilityExport            Capability = "export"
)

// capabilityOrder is the stable order the API and tests see. A map iteration
// would make the capability list change between calls, which is a poor
// contract for a response a client can cache.
var capabilityOrder = []Capability{
	CapabilityCoreLearning,
	CapabilityDiagnostic,
	CapabilityPractice,
	CapabilityMastery,
	CapabilityReview,
	CapabilityQuiz,
	CapabilityHistory,
	CapabilityAdvancedAnalytics,
	CapabilityUnlimitedPractice,
	CapabilityExport,
}

// minimumPlan is the single place a capability's tier is declared. Adding a
// premium feature means adding it here once; no handler should compare plan
// strings or carry its own isPremium check.
var minimumPlan = map[Capability]Plan{
	CapabilityCoreLearning:      PlanFree,
	CapabilityDiagnostic:        PlanFree,
	CapabilityPractice:          PlanFree,
	CapabilityMastery:           PlanFree,
	CapabilityReview:            PlanFree,
	CapabilityQuiz:              PlanFree,
	CapabilityHistory:           PlanFree,
	CapabilityAdvancedAnalytics: PlanPremium,
	CapabilityUnlimitedPractice: PlanPremium,
	CapabilityExport:            PlanPremium,
}

// State is the server-side plan snapshot. ValidUntil is the end of the paid
// period; a zero value is not a lifetime grant, it is missing state and
// therefore resolves to Free.
type State struct {
	Plan       Plan
	Status     Status
	ValidUntil time.Time
}

// Entitlement is the resolved answer a handler or the client may use. It is a
// value, not a pointer: there is no partially loaded entitlement that could
// default to premium by accident.
type Entitlement struct {
	Plan         Plan         `json:"plan"`
	Status       Status       `json:"status"`
	Premium      bool         `json:"premium"`
	Capabilities []Capability `json:"capabilities"`
}

// Allows reports whether the resolved entitlement carries cap. Unknown
// capabilities are denied.
func (e Entitlement) Allows(cap Capability) bool {
	for _, c := range e.Capabilities {
		if c == cap {
			return true
		}
	}
	return false
}

// ParsePlan normalises a stored plan. Anything other than a known paid tier is
// Free. This is deliberately total: a typo in an operator's insert must not
// become an entitlement.
func ParsePlan(raw string) Plan {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(PlanPremium):
		return PlanPremium
	default:
		return PlanFree
	}
}

// ParseStatus normalises a stored status. Unrecognised values become
// StatusUnknown, which never grants a paid capability.
func ParseStatus(raw string) Status {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(StatusActive):
		return StatusActive
	case string(StatusTrialing):
		return StatusTrialing
	case string(StatusPastDue):
		return StatusPastDue
	case string(StatusCanceled):
		return StatusCanceled
	case string(StatusExpired):
		return StatusExpired
	default:
		return StatusUnknown
	}
}

// Resolver turns server-side plan state into capabilities. Its clock is
// injectable so expiry is tested without sleeping.
type Resolver struct {
	now func() time.Time
}

// NewResolver returns a resolver on the system clock.
func NewResolver() *Resolver {
	return &Resolver{now: time.Now}
}

// NewResolverWithClock returns a resolver on now. It exists for tests and for
// a caller that already has a request clock.
func NewResolverWithClock(now func() time.Time) *Resolver {
	if now == nil {
		now = time.Now
	}
	return &Resolver{now: now}
}

// Resolve is total and fail-closed. Anonymous (nil), missing, malformed,
// expired, canceled, past-due and unknown states all produce Free. A premium
// plan also requires an explicit future ValidUntil, because an open-ended paid
// grant is more likely to be a bug than a lifetime purchase.
func (r *Resolver) Resolve(state *State) Entitlement {
	if state == nil {
		return entitlementFor(PlanFree, StatusUnknown)
	}
	plan := ParsePlan(string(state.Plan))
	status := ParseStatus(string(state.Status))
	if plan == PlanPremium {
		if status != StatusActive && status != StatusTrialing {
			plan = PlanFree
		} else if state.ValidUntil.IsZero() || !r.now().Before(state.ValidUntil.UTC()) {
			plan = PlanFree
		}
	}
	return entitlementFor(plan, status)
}

func entitlementFor(plan Plan, status Status) Entitlement {
	caps := make([]Capability, 0, len(capabilityOrder))
	for _, cap := range capabilityOrder {
		if planAllows(plan, minimumPlan[cap]) {
			caps = append(caps, cap)
		}
	}
	return Entitlement{
		Plan:         plan,
		Status:       status,
		Premium:      plan == PlanPremium,
		Capabilities: caps,
	}
}

// planAllows reports whether held is at least required. Unknown capabilities
// have no entry in minimumPlan, so they are denied here as well as in Allows.
func planAllows(held, required Plan) bool {
	if required == "" {
		return false
	}
	if held == PlanPremium {
		return true
	}
	return required == PlanFree
}
