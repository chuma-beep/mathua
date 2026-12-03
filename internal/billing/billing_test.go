package billing

import (
	"errors"
	"testing"
	"time"
)

func baseEvent(typ EventType, at time.Time) Event {
	return Event{
		ID:         "evt_1",
		Provider:   "manual",
		Type:       typ,
		StudentID:  "student-1",
		OccurredAt: at,
	}
}

func TestApplyRequiresIdentity(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	cases := []Event{
		{Type: EventSubscriptionActive, StudentID: "s"},
		{ID: "evt", Type: EventSubscriptionActive},
	}
	for _, event := range cases {
		if _, err := Apply(nil, event, now); err == nil {
			t.Fatalf("Apply accepted an event without an id or student: %+v", event)
		}
	}
}

func TestApplyTrialGrantsNoAccessThenConversionActivates(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	event := baseEvent(EventTrialStarted, now)
	event.TrialEndsAt = now.Add(7 * 24 * time.Hour)
	decision, err := Apply(nil, event, now)
	if err != nil {
		t.Fatal(err)
	}
	if decision.Subscription.Status != "trialing" || decision.State.Status != "trialing" {
		t.Fatalf("unexpected trial state: %+v", decision)
	}
	// Mathua sells no trial. The event is recorded, but nothing is granted
	// until a payment produces a paid-through date.
	if !decision.State.ValidUntil.IsZero() {
		t.Fatalf("trial granted access until %s", decision.State.ValidUntil)
	}

	convert := baseEvent(EventTrialConverted, now.Add(time.Hour))
	convert.CurrentPeriodEnd = now.Add(30 * 24 * time.Hour)
	decision, err = Apply(&decision.Subscription, convert, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.Subscription.Status != "active" || decision.State.Status != "active" {
		t.Fatalf("conversion did not activate: %+v", decision)
	}
	if !decision.State.ValidUntil.Equal(convert.CurrentPeriodEnd) {
		t.Fatalf("active valid until %s, want %s", decision.State.ValidUntil, convert.CurrentPeriodEnd)
	}
}

func TestApplyCancellationKeepsPaidThroughDate(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	periodEnd := now.Add(20 * 24 * time.Hour)
	active := baseEvent(EventSubscriptionActive, now)
	active.CurrentPeriodEnd = periodEnd
	decision, err := Apply(nil, active, now)
	if err != nil {
		t.Fatal(err)
	}

	cancel := baseEvent(EventSubscriptionCancel, now.Add(time.Hour))
	decision, err = Apply(&decision.Subscription, cancel, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.State.Status != "canceled" {
		t.Fatalf("status %q, want canceled", decision.State.Status)
	}
	if !decision.State.ValidUntil.Equal(periodEnd) {
		t.Fatalf("valid until %s, want paid-through %s", decision.State.ValidUntil, periodEnd)
	}
	if !decision.Subscription.CanceledAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("canceled at %s", decision.Subscription.CanceledAt)
	}
}

func TestApplyPaymentFailureUsesBoundedGrace(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	periodEnd := now.Add(10 * 24 * time.Hour)
	active := baseEvent(EventSubscriptionActive, now)
	active.CurrentPeriodEnd = periodEnd
	decision, err := Apply(nil, active, now)
	if err != nil {
		t.Fatal(err)
	}

	failed := baseEvent(EventPaymentFailed, now.Add(time.Hour))
	decision, err = Apply(&decision.Subscription, failed, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.State.Status != "past_due" {
		t.Fatalf("status %q, want past_due", decision.State.Status)
	}
	if !decision.State.GraceUntil.Equal(now.Add(time.Hour).Add(GracePeriod)) {
		t.Fatalf("grace until %s, want %s", decision.State.GraceUntil, now.Add(time.Hour).Add(GracePeriod))
	}
}

func TestApplyRefundAndChargebackRevokeImmediately(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	for _, typ := range []EventType{EventRefundIssued, EventChargebackOpened} {
		active := baseEvent(EventSubscriptionActive, now)
		active.CurrentPeriodEnd = now.Add(30 * 24 * time.Hour)
		decision, err := Apply(nil, active, now)
		if err != nil {
			t.Fatal(err)
		}
		event := baseEvent(typ, now.Add(time.Hour))
		decision, err = Apply(&decision.Subscription, event, now.Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		if decision.State.Status != "expired" {
			t.Fatalf("%s status %q, want expired", typ, decision.State.Status)
		}
		if decision.State.ValidUntil.After(now.Add(time.Hour)) {
			t.Fatalf("%s left access after the event: %s", typ, decision.State.ValidUntil)
		}
	}
}

func TestApplyUnknownEventIsIgnored(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	decision, err := Apply(nil, baseEvent("provider.something_new", now), now)
	if !errors.Is(err, ErrUnknownEvent) {
		t.Fatalf("err %v, want ErrUnknownEvent", err)
	}
	if decision.Outcome != "ignored" {
		t.Fatalf("outcome %q, want ignored", decision.Outcome)
	}
}

func TestApplyPreservesProviderIdentityAcrossEvents(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	first := baseEvent(EventTrialStarted, now)
	first.Provider = "paddle"
	first.TrialEndsAt = now.Add(7 * 24 * time.Hour)
	first.CustomerID = "cus_1"
	first.SubscriptionID = "sub_1"
	decision, err := Apply(nil, first, now)
	if err != nil {
		t.Fatal(err)
	}
	if decision.Subscription.Provider != "paddle" {
		t.Fatalf("provider %q, want paddle", decision.Subscription.Provider)
	}
	next := baseEvent(EventTrialConverted, now.Add(time.Hour))
	next.Provider = ""
	next.CurrentPeriodEnd = now.Add(30 * 24 * time.Hour)
	decision, err = Apply(&decision.Subscription, next, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.Subscription.Provider != "paddle" {
		t.Fatalf("provider changed to %q", decision.Subscription.Provider)
	}
	if decision.Subscription.ProviderCustomerID != "cus_1" || decision.Subscription.ProviderSubscriptionID != "sub_1" {
		t.Fatalf("provider ids were lost: %+v", decision.Subscription)
	}
}

// A retry after the grace window has passed must not silently grant a second
// 72 hours. That turned a bounded courtesy into indefinite access.
func TestApplyPaymentFailureDoesNotResetAnExpiredGrace(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	periodEnd := now.Add(10 * 24 * time.Hour)
	active := baseEvent(EventSubscriptionActive, now)
	active.CurrentPeriodEnd = periodEnd
	decision, err := Apply(nil, active, now)
	if err != nil {
		t.Fatal(err)
	}

	failed := baseEvent(EventPaymentFailed, now.Add(time.Hour))
	decision, err = Apply(&decision.Subscription, failed, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	firstGrace := decision.State.GraceUntil

	late := eventWithID(failed, "evt_retry")
	late.OccurredAt = now.Add(10 * 24 * time.Hour)
	decision, err = Apply(&decision.Subscription, late, now.Add(10*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !decision.State.GraceUntil.Equal(firstGrace) {
		t.Fatalf("grace moved from %s to %s on retry", firstGrace, decision.State.GraceUntil)
	}
}

// A scheduled cancellation is not a cancellation yet: access continues to the
// paid-through date and the pending cancel date is shown rather than wiped.
func TestApplyScheduledCancellationKeepsAccess(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	periodEnd := now.Add(30 * 24 * time.Hour)
	active := baseEvent(EventSubscriptionActive, now)
	active.CurrentPeriodEnd = periodEnd
	decision, err := Apply(nil, active, now)
	if err != nil {
		t.Fatal(err)
	}

	scheduled := baseEvent(EventSubscriptionCancelScheduled, now.Add(time.Hour))
	scheduled.CancelAt = periodEnd
	decision, err = Apply(&decision.Subscription, scheduled, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.State.Status != "active" {
		t.Fatalf("status %q, want active", decision.State.Status)
	}
	if !decision.State.ValidUntil.Equal(periodEnd) {
		t.Fatalf("valid until %s, want %s", decision.State.ValidUntil, periodEnd)
	}
	if !decision.Subscription.CancelAt.Equal(periodEnd) {
		t.Fatalf("cancel_at %s, want %s", decision.Subscription.CancelAt, periodEnd)
	}
}

// The merchant winning a chargeback means the money was never returned, so the
// paid period is restored.
func TestApplyChargebackReversedRestoresAccess(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	periodEnd := now.Add(30 * 24 * time.Hour)
	active := baseEvent(EventSubscriptionActive, now)
	active.CurrentPeriodEnd = periodEnd
	decision, err := Apply(nil, active, now)
	if err != nil {
		t.Fatal(err)
	}

	opened := baseEvent(EventChargebackOpened, now.Add(time.Hour))
	decision, err = Apply(&decision.Subscription, opened, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.State.Status != "expired" {
		t.Fatalf("chargeback status %q, want expired", decision.State.Status)
	}

	reversed := baseEvent(EventChargebackReversed, now.Add(2*time.Hour))
	decision, err = Apply(&decision.Subscription, reversed, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if decision.State.Status != "active" {
		t.Fatalf("reversed status %q, want active", decision.State.Status)
	}
	if !decision.State.ValidUntil.Equal(periodEnd) {
		t.Fatalf("reversed valid until %s, want %s", decision.State.ValidUntil, periodEnd)
	}
}

func eventWithID(e Event, id string) Event {
	e.ID = id
	return e
}
