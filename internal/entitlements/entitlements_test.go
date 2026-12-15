package entitlements

import (
	"reflect"
	"testing"
	"time"
)

func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

func capabilityNames(e Entitlement) []string {
	out := make([]string, len(e.Capabilities))
	for i, c := range e.Capabilities {
		out[i] = string(c)
	}
	return out
}

func TestResolveAnonymousIsFree(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	e := NewResolverWithClock(fixedClock(now)).Resolve(nil)

	if e.Plan != PlanFree {
		t.Fatalf("plan = %q, want free", e.Plan)
	}
	if e.Premium {
		t.Fatal("anonymous resolved premium")
	}
	if !e.Allows(CapabilityCoreLearning) {
		t.Fatal("anonymous lost the core learning capability")
	}
	for _, cap := range []Capability{CapabilityDiagnostic, CapabilityPractice, CapabilityMastery, CapabilityReview, CapabilityQuiz, CapabilityHistory} {
		if !e.Allows(cap) {
			t.Errorf("anonymous lost free capability %q", cap)
		}
	}
	if e.Allows(CapabilityAdvancedAnalytics) {
		t.Fatal("anonymous gained a premium capability")
	}
}

func TestResolveFreeKeepsLearningLoop(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	e := NewResolverWithClock(fixedClock(now)).Resolve(&State{
		Plan:   PlanFree,
		Status: StatusActive,
	})

	want := []Capability{
		CapabilityCoreLearning,
		CapabilityDiagnostic,
		CapabilityPractice,
		CapabilityMastery,
		CapabilityReview,
		CapabilityQuiz,
		CapabilityHistory,
	}
	if got := e.Capabilities; !reflect.DeepEqual(got, want) {
		t.Fatalf("free capabilities = %v, want %v", got, want)
	}
	if e.Premium {
		t.Fatal("free plan reported premium")
	}
}

func TestResolveInvalidOrUnavailableStateIsFree(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	resolver := NewResolverWithClock(fixedClock(now))

	cases := []struct {
		name  string
		state *State
	}{
		{name: "nil state", state: nil},
		{name: "empty plan", state: &State{Plan: "", Status: StatusActive}},
		{name: "unknown plan", state: &State{Plan: Plan("platinum"), Status: StatusActive, ValidUntil: now.Add(time.Hour)}},
		{name: "premium missing status", state: &State{Plan: PlanPremium, ValidUntil: now.Add(time.Hour)}},
		{name: "premium unknown status", state: &State{Plan: PlanPremium, Status: Status("mystery"), ValidUntil: now.Add(time.Hour)}},
		{name: "premium past_due without grace", state: &State{Plan: PlanPremium, Status: StatusPastDue, ValidUntil: now.Add(time.Hour)}},
		{name: "premium expired status", state: &State{Plan: PlanPremium, Status: StatusExpired, ValidUntil: now.Add(time.Hour)}},
		{name: "premium no valid_until", state: &State{Plan: PlanPremium, Status: StatusActive}},
		{name: "premium expired", state: &State{Plan: PlanPremium, Status: StatusActive, ValidUntil: now.Add(-time.Second)}},
		{name: "premium expiring exactly now", state: &State{Plan: PlanPremium, Status: StatusActive, ValidUntil: now}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := resolver.Resolve(tc.state)
			if e.Plan != PlanFree || e.Premium {
				t.Fatalf("resolved %q premium=%v, want free", e.Plan, e.Premium)
			}
			if e.Allows(CapabilityAdvancedAnalytics) {
				t.Fatal("invalid state granted a premium capability")
			}
			if !e.Allows(CapabilityDiagnostic) {
				t.Fatal("invalid state removed a free capability")
			}
		})
	}
}

func TestResolveGraceAndPaidThrough(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	resolver := NewResolverWithClock(fixedClock(now))

	pastDue := resolver.Resolve(&State{
		Plan:       PlanPremium,
		Status:     StatusPastDue,
		ValidUntil: now.Add(-time.Hour),
		GraceUntil: now.Add(time.Hour),
	})
	if !pastDue.Premium || !pastDue.Allows(CapabilityCourseMapper) {
		t.Fatal("past_due inside the grace period lost Plus")
	}

	afterGrace := resolver.Resolve(&State{
		Plan:       PlanPremium,
		Status:     StatusPastDue,
		ValidUntil: now.Add(-time.Hour),
		GraceUntil: now.Add(-time.Second),
	})
	if afterGrace.Premium {
		t.Fatal("past_due after the grace period kept Plus")
	}

	canceled := resolver.Resolve(&State{
		Plan:       PlanPremium,
		Status:     StatusCanceled,
		ValidUntil: now.Add(24 * time.Hour),
	})
	if !canceled.Premium {
		t.Fatal("canceled before the paid-through date lost Plus")
	}

	paidThrough := resolver.Resolve(&State{
		Plan:       PlanPremium,
		Status:     StatusCanceled,
		ValidUntil: now,
	})
	if paidThrough.Premium {
		t.Fatal("canceled at the paid-through date kept Plus")
	}
}

func TestResolveActivePremium(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	resolver := NewResolverWithClock(fixedClock(now))

	for _, status := range []Status{StatusActive, StatusTrialing, StatusCanceled} {
		t.Run(string(status), func(t *testing.T) {
			e := resolver.Resolve(&State{
				Plan:       PlanPremium,
				Status:     status,
				ValidUntil: now.Add(24 * time.Hour),
			})
			if e.Plan != PlanPremium || !e.Premium {
				t.Fatalf("plan = %q premium=%v, want premium", e.Plan, e.Premium)
			}
			for _, cap := range []Capability{
				CapabilityAdvancedAnalytics,
				CapabilityUnlimitedPractice,
				CapabilityExport,
				CapabilityReasoningLab,
				CapabilityReadinessRetention,
				CapabilityCourseMapper,
				CapabilityIntegrations,
			} {
				if !e.Allows(cap) {
					t.Errorf("premium does not allow %q", cap)
				}
			}
			if !e.Allows(CapabilityCoreLearning) {
				t.Error("premium lost the free learning loop")
			}
			if len(e.Capabilities) != len(capabilityOrder) {
				t.Errorf("capability count = %d, want %d", len(e.Capabilities), len(capabilityOrder))
			}
		})
	}
}

func TestAllowsUnknownCapabilityIsDenied(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	e := NewResolverWithClock(fixedClock(now)).Resolve(&State{
		Plan:       PlanPremium,
		Status:     StatusActive,
		ValidUntil: now.Add(time.Hour),
	})
	if e.Allows(Capability("not_a_real_capability")) {
		t.Fatal("premium allowed an unknown capability")
	}
}

func TestParseHelpersAreFailClosed(t *testing.T) {
	if got := ParsePlan(" PREMIUM "); got != PlanPremium {
		t.Errorf("ParsePlan(premium) = %q", got)
	}
	for _, raw := range []string{"", "free", "gold", "enterprise"} {
		if got := ParsePlan(raw); got != PlanFree {
			t.Errorf("ParsePlan(%q) = %q, want free", raw, got)
		}
	}
	if got := ParseStatus("Trialing"); got != StatusTrialing {
		t.Errorf("ParseStatus(trialing) = %q", got)
	}
	for _, raw := range []string{"", "paid", "ACTIVE_ISH"} {
		if got := ParseStatus(raw); got != StatusUnknown {
			t.Errorf("ParseStatus(%q) = %q, want unknown", raw, got)
		}
	}
}

func TestCapabilityListIsStable(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	resolver := NewResolverWithClock(fixedClock(now))
	first := capabilityNames(resolver.Resolve(nil))
	second := capabilityNames(resolver.Resolve(nil))
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("capability list changed between calls: %v then %v", first, second)
	}
}
