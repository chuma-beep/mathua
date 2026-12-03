// Package billing owns the provider-independent subscription state machine.
//
// It is deliberately pure: it reads no environment, calls no provider and
// writes no database. A verified provider event becomes a Subscription and an
// entitlement State, and storage applies the pair atomically. Keeping the
// transition rules here means a new provider adapter cannot invent a second
// interpretation of what "canceled" or "past due" grants.
package billing

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// GracePeriod is the default payment-failure window. It is a policy constant,
// not provider data, so a provider that omits a grace date still gets a
// predictable and documented window.
const GracePeriod = 72 * time.Hour

// EventType is the provider-neutral vocabulary. A provider adapter maps its own
// event names into these values before calling Apply.
type EventType string

const (
	EventTrialStarted        EventType = "trial.started"
	EventTrialConverted      EventType = "trial.converted"
	EventSubscriptionActive  EventType = "subscription.activated"
	EventSubscriptionRenewed EventType = "subscription.renewed"
	EventSubscriptionCancel  EventType = "subscription.canceled"
	EventSubscriptionExpired EventType = "subscription.expired"
	EventSubscriptionReact   EventType = "subscription.reactivated"
	EventInvoicePaid         EventType = "invoice.paid"
	EventPaymentFailed       EventType = "invoice.payment_failed"
	EventRefundIssued        EventType = "refund.issued"
	EventChargebackOpened    EventType = "chargeback.opened"
	// EventChargebackReversed is the merchant winning the dispute. Access is
	// restored for the paid period that was never actually refunded.
	EventChargebackReversed EventType = "chargeback.reversed"
	// EventSubscriptionCancelScheduled is an active subscription with a
	// cancellation queued for the end of the period. It is distinct from a
	// finished cancellation: access continues and CancelAt is shown in the UI.
	EventSubscriptionCancelScheduled EventType = "subscription.cancel_scheduled"
)

// Event is the verified, minimal fact a webhook delivers. It carries no card
// data and no free-form metadata. Provider adapters must not forward a whole
// provider payload into this struct.
type Event struct {
	ID               string    `json:"id"`
	Provider         string    `json:"-"`
	Type             EventType `json:"type"`
	StudentID        string    `json:"student_id"`
	SubscriptionID   string    `json:"subscription_id"`
	CustomerID       string    `json:"customer_id"`
	PriceID          string    `json:"price_id"`
	OccurredAt       time.Time `json:"occurred_at"`
	CurrentPeriodEnd time.Time `json:"current_period_end"`
	TrialEndsAt      time.Time `json:"trial_ends_at"`
	CancelAt         time.Time `json:"cancel_at"`
	GraceUntil       time.Time `json:"grace_until"`
}

// Subscription is the last applied provider state for one learner. It is a
// billing record; the entitlement table remains the authorization record.
type Subscription struct {
	StudentID              string
	Provider               string
	ProviderCustomerID     string
	ProviderSubscriptionID string
	PriceID                string
	Status                 string
	CurrentPeriodEnd       time.Time
	TrialEndsAt            time.Time
	CancelAt               time.Time
	CanceledAt             time.Time
	GraceUntil             time.Time
	LastEventAt            time.Time
	UpdatedAt              time.Time
}

// State is the entitlement-facing result of one event. Plan is always premium:
// an expired premium row is history, and the resolver still refuses to grant a
// capability from it.
type State struct {
	Plan       string
	Status     string
	ValidUntil time.Time
	GraceUntil time.Time
}

// Decision is the outcome of one event. Outcome is "applied" or "ignored".
type Decision struct {
	Outcome      string
	State        State
	Subscription Subscription
}

// ErrUnknownEvent is returned for an event type this package does not know.
// Callers record the event and return success to the provider so a retry storm
// does not follow a deliberate no-op.
var ErrUnknownEvent = errors.New("billing: unknown event type")

// Apply validates one event and returns the subscription and entitlement state
// it produces. It does not compare timestamps with stored state; that ordering
// check belongs in the same transaction as the write.
func Apply(prev *Subscription, event Event, now time.Time) (Decision, error) {
	if strings.TrimSpace(event.ID) == "" {
		return Decision{}, errors.New("billing: event id is required")
	}
	if strings.TrimSpace(event.StudentID) == "" {
		return Decision{}, errors.New("billing: student id is required")
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = now
	}
	if now.IsZero() {
		now = event.OccurredAt
	}

	sub := Subscription{
		StudentID:   strings.TrimSpace(event.StudentID),
		Provider:    firstNonEmpty(event.Provider, providerName(prev), "manual"),
		PriceID:     strings.TrimSpace(event.PriceID),
		LastEventAt: event.OccurredAt.UTC(),
		UpdatedAt:   now.UTC(),
	}
	if prev != nil {
		sub.ProviderCustomerID = prev.ProviderCustomerID
		sub.ProviderSubscriptionID = prev.ProviderSubscriptionID
		sub.PriceID = firstNonEmpty(sub.PriceID, prev.PriceID)
		sub.CurrentPeriodEnd = prev.CurrentPeriodEnd
		sub.TrialEndsAt = prev.TrialEndsAt
		sub.CancelAt = prev.CancelAt
		sub.CanceledAt = prev.CanceledAt
		sub.GraceUntil = prev.GraceUntil
	}
	if v := strings.TrimSpace(event.CustomerID); v != "" {
		sub.ProviderCustomerID = v
	}
	if v := strings.TrimSpace(event.SubscriptionID); v != "" {
		sub.ProviderSubscriptionID = v
	}
	if !event.CurrentPeriodEnd.IsZero() {
		sub.CurrentPeriodEnd = event.CurrentPeriodEnd.UTC()
	}
	if !event.TrialEndsAt.IsZero() {
		sub.TrialEndsAt = event.TrialEndsAt.UTC()
	}
	if !event.CancelAt.IsZero() {
		sub.CancelAt = event.CancelAt.UTC()
	}
	if !event.GraceUntil.IsZero() {
		sub.GraceUntil = event.GraceUntil.UTC()
	}

	state := State{Plan: "premium"}
	switch event.Type {
	case EventTrialStarted:
		if sub.TrialEndsAt.IsZero() {
			return Decision{}, errors.New("billing: trial.started needs trial_ends_at")
		}
		// Mathua sells no trial. A provider that reports one is recorded, but it
		// grants nothing: ValidUntil stays zero, so the entitlement resolver
		// answers Free. Access begins only when a payment produces a period end.
		sub.Status = "trialing"
		state.Status = "trialing"
		state.ValidUntil = time.Time{}
	case EventTrialConverted, EventSubscriptionActive, EventSubscriptionRenewed, EventSubscriptionReact, EventInvoicePaid:
		if sub.CurrentPeriodEnd.IsZero() {
			return Decision{}, fmt.Errorf("billing: %s needs current_period_end", event.Type)
		}
		sub.Status = "active"
		state.Status = "active"
		state.ValidUntil = sub.CurrentPeriodEnd
		sub.GraceUntil = time.Time{}
		sub.CanceledAt = time.Time{}
		sub.CancelAt = time.Time{}
	case EventSubscriptionCancel:
		if sub.CurrentPeriodEnd.IsZero() {
			// A cancellation without a period is still a cancellation. Treat it
			// as ending now rather than granting an open-ended period.
			sub.CurrentPeriodEnd = event.OccurredAt.UTC()
		}
		sub.Status = "canceled"
		sub.CanceledAt = event.OccurredAt.UTC()
		state.Status = "canceled"
		state.ValidUntil = sub.CurrentPeriodEnd
	case EventSubscriptionExpired:
		sub.Status = "expired"
		state.Status = "expired"
		state.ValidUntil = event.OccurredAt.UTC()
	case EventPaymentFailed:
		sub.Status = "past_due"
		// Set the window once. Resetting it when it had expired turned the
		// 72-hour grace period into an indefinite one on every retry.
		if sub.GraceUntil.IsZero() {
			sub.GraceUntil = now.Add(GracePeriod).UTC()
		}
		state.Status = "past_due"
		state.ValidUntil = sub.CurrentPeriodEnd
		state.GraceUntil = sub.GraceUntil
	case EventSubscriptionCancelScheduled:
		if sub.CurrentPeriodEnd.IsZero() {
			return Decision{}, errors.New("billing: cancel_scheduled needs current_period_end")
		}
		sub.Status = "active"
		sub.CanceledAt = time.Time{}
		if sub.CancelAt.IsZero() {
			sub.CancelAt = sub.CurrentPeriodEnd.UTC()
		}
		state.Status = "active"
		state.ValidUntil = sub.CurrentPeriodEnd
	case EventChargebackReversed:
		// The money was never returned, so the paid period stands.
		if sub.CurrentPeriodEnd.IsZero() {
			return Decision{Outcome: "ignored", Subscription: sub}, nil
		}
		sub.Status = "active"
		sub.GraceUntil = time.Time{}
		state.Status = "active"
		state.ValidUntil = sub.CurrentPeriodEnd
	case EventRefundIssued, EventChargebackOpened:
		// A refund or an opened chargeback revokes Plus immediately. Keeping
		// access after the money has been returned would make the paid feature
		// free at the provider's expense.
		sub.Status = "expired"
		sub.GraceUntil = time.Time{}
		state.Status = "expired"
		state.ValidUntil = event.OccurredAt.UTC()
	default:
		return Decision{Outcome: "ignored"}, ErrUnknownEvent
	}
	return Decision{Outcome: "applied", State: state, Subscription: sub}, nil
}

func providerName(prev *Subscription) string {
	if prev != nil && strings.TrimSpace(prev.Provider) != "" {
		return strings.TrimSpace(prev.Provider)
	}
	return "manual"
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
