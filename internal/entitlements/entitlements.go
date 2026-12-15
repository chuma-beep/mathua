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
	// PlanPremium is the paid tier. Its capabilities are declared in one place
	// below; Course Mapper is the first one enforced on production routes.
	PlanPremium Plan = "premium"
)

// Status is the lifecycle state of a subscription. It is intentionally a
// plain string at the storage boundary so an unrecognised provider status does
// not fail an insert; the resolver maps it fail-closed.
type Status string

const (
	StatusActive   Status = "active"
	StatusTrialing Status = "trialing"
	// StatusPastDue keeps access only for an explicit grace window. A failed
	// payment is a reason to keep the learner's data and learning loop, not a
	// reason to grant premium features indefinitely.
	StatusPastDue Status = "past_due"
	// StatusCanceled keeps access until ValidUntil, which is the paid-through
	// date. After that date the resolver returns Free.
	StatusCanceled Status = "canceled"
	StatusExpired  Status = "expired"
	StatusUnknown  Status = "unknown"
	// StatusContributor is a non-billing grant. It is not a subscription
	// lifecycle state and never comes from a provider.
	StatusContributor Status = "contributor"
	// StatusOwner is the non-billing grant for the platform owner account.
	StatusOwner Status = "owner"
	// StatusAdmin is the non-billing grant for platform admin accounts.
	StatusAdmin Status = "admin"
)

// Capability is one feature the server may enforce. Existing learning features
// are Free capabilities. Premium capabilities are declared here and enforced
// only on the routes that need them; an unused capability is a declared seam,
// not a claim that a route exists.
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

	// Premium seams that predate the product capability vocabulary.
	CapabilityAdvancedAnalytics Capability = "advanced_analytics"
	CapabilityUnlimitedPractice Capability = "unlimited_practice"
	CapabilityExport            Capability = "export"

	// The product capabilities of Mathua Plus. Each one is enforced on its
	// routes in internal/server. Integrations covers the learner's own AI
	// provider connections, routing and usage, which the paid page sells as
	// bring your own AI.
	CapabilityReasoningLab       Capability = "reasoning_lab"
	CapabilityReadinessRetention Capability = "readiness_retention"
	CapabilityCourseMapper       Capability = "course_mapper"
	CapabilityIntegrations       Capability = "integrations"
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
	CapabilityReasoningLab,
	CapabilityReadinessRetention,
	CapabilityCourseMapper,
	CapabilityIntegrations,
}

// minimumPlan is the single place a capability's tier is declared. Adding a
// premium feature means adding it here once; no handler should compare plan
// strings or carry its own isPremium check.
var minimumPlan = map[Capability]Plan{
	CapabilityCoreLearning:       PlanFree,
	CapabilityDiagnostic:         PlanFree,
	CapabilityPractice:           PlanFree,
	CapabilityMastery:            PlanFree,
	CapabilityReview:             PlanFree,
	CapabilityQuiz:               PlanFree,
	CapabilityHistory:            PlanFree,
	CapabilityAdvancedAnalytics:  PlanPremium,
	CapabilityUnlimitedPractice:  PlanPremium,
	CapabilityExport:             PlanPremium,
	CapabilityReasoningLab:       PlanPremium,
	CapabilityReadinessRetention: PlanPremium,
	CapabilityCourseMapper:       PlanPremium,
	CapabilityIntegrations:       PlanPremium,
}

// State is the server-side plan snapshot. ValidUntil is the end of the paid
// period; a zero value is not a lifetime grant, it is missing state and
// therefore resolves to Free. GraceUntil is the end of an explicit past-due
// grace window and is read only for StatusPastDue.
type State struct {
	Plan       Plan
	Status     Status
	ValidUntil time.Time
	GraceUntil time.Time
}

// Entitlement is the resolved answer a handler or the client may use. It is a
// value, not a pointer: there is no partially loaded entitlement that could
// default to premium by accident.
type Entitlement struct {
	Plan         Plan         `json:"plan"`
	Status       Status       `json:"status"`
	Premium      bool         `json:"premium"`
	Contributor  bool         `json:"contributor"`
	AccessSource string       `json:"access_source"`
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
// expired and unknown states all produce Free. A premium plan needs a future
// date appropriate to its status: ValidUntil for active, trialing and canceled
// rows (a canceled subscription keeps access to the paid-through date), and
// GraceUntil for a past-due row. An open-ended paid grant is more likely to be
// a bug than a lifetime purchase.
func (r *Resolver) Resolve(state *State) Entitlement {
	if state == nil {
		return entitlementFor(PlanFree, StatusUnknown)
	}
	plan := ParsePlan(string(state.Plan))
	status := ParseStatus(string(state.Status))
	if plan == PlanPremium {
		now := r.now()
		granted := false
		switch status {
		case StatusActive, StatusTrialing, StatusCanceled:
			granted = !state.ValidUntil.IsZero() && now.Before(state.ValidUntil.UTC())
		case StatusPastDue:
			granted = !state.GraceUntil.IsZero() && now.Before(state.GraceUntil.UTC())
		}
		if !granted {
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
	source := "free"
	if plan == PlanPremium {
		source = "subscription"
		if status == StatusTrialing {
			source = "trial"
		}
	}
	return Entitlement{
		Plan:         plan,
		Status:       status,
		Premium:      plan == PlanPremium,
		AccessSource: source,
		Capabilities: caps,
	}
}

// ContributorGrant is the entitlement of an approved contributor. It is not a
// stored plan and not a fake subscription: it carries every premium
// capability, including capabilities added after this code was written,
// because the capability list is read from the same declaration the resolver
// uses.
func ContributorGrant() Entitlement {
	caps := make([]Capability, 0, len(capabilityOrder))
	for _, cap := range capabilityOrder {
		caps = append(caps, cap)
	}
	return Entitlement{
		Plan:         PlanPremium,
		Status:       StatusContributor,
		Premium:      true,
		Contributor:  true,
		AccessSource: "contributor",
		Capabilities: caps,
	}
}

// OwnerGrant is the entitlement of the platform owner account. It carries
// every premium capability without a paid subscription or contributor record.
func OwnerGrant() Entitlement {
	caps := make([]Capability, 0, len(capabilityOrder))
	for _, cap := range capabilityOrder {
		caps = append(caps, cap)
	}
	return Entitlement{
		Plan:         PlanPremium,
		Status:       StatusOwner,
		Premium:      true,
		AccessSource: "owner",
		Capabilities: caps,
	}
}

// AdminGrant is the entitlement of a platform admin account. It carries
// every premium capability without a paid subscription or contributor record.
func AdminGrant() Entitlement {
	caps := make([]Capability, 0, len(capabilityOrder))
	for _, cap := range capabilityOrder {
		caps = append(caps, cap)
	}
	return Entitlement{
		Plan:         PlanPremium,
		Status:       StatusAdmin,
		Premium:      true,
		AccessSource: "admin",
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
