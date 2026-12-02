package auth

import (
	"testing"
	"time"
)

func TestSessionExchangeCodeRoundTrip(t *testing.T) {
	svc := newTestService(t)
	st, err := svc.repo.CreateStudent("Exchange Learner")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	code, err := svc.CreateSessionExchangeCode(st.ID)
	if err != nil {
		t.Fatalf("create code: %v", err)
	}
	if len(code) < 32 {
		t.Fatalf("code %q is shorter than 32 characters", code)
	}
	got, ok, err := svc.ConsumeSessionExchangeCode(code)
	if err != nil || !ok {
		t.Fatalf("consume: ok=%v err=%v", ok, err)
	}
	if got != st.ID {
		t.Fatalf("student = %q, want %q", got, st.ID)
	}
	// Single use: the second redemption must fail.
	if got, ok, err = svc.ConsumeSessionExchangeCode(code); err != nil || ok || got != "" {
		t.Fatalf("replay: got=%q ok=%v err=%v, want empty and false", got, ok, err)
	}
}

func TestSessionExchangeCodeRejectsUnknownAndEmpty(t *testing.T) {
	svc := newTestService(t)
	for _, code := range []string{"", "   ", "not-a-real-code"} {
		if _, ok, err := svc.ConsumeSessionExchangeCode(code); err != nil || ok {
			t.Errorf("code %q: ok=%v err=%v, want false", code, ok, err)
		}
	}
	if _, err := svc.CreateSessionExchangeCode("  "); err == nil {
		t.Error("minted a code without a student")
	}
}

func TestSessionExchangeCodeRejectsExpired(t *testing.T) {
	svc := newTestService(t)
	st, err := svc.repo.CreateStudent("Expired Exchange")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	if err := svc.repo.CreateLinkToken(hashExchangeCode("late"), st.ID, time.Now().UTC().Add(-time.Minute)); err != nil {
		t.Fatalf("seed expired code: %v", err)
	}
	if _, ok, err := svc.ConsumeSessionExchangeCode("late"); err != nil || ok {
		t.Fatalf("expired code: ok=%v err=%v, want false", ok, err)
	}
}

// A provider-connect link token must not redeem as a session handoff, even
// though both live in link_tokens.
func TestLinkTokenIsNotASessionExchangeCode(t *testing.T) {
	svc := newTestService(t)
	st, err := svc.repo.CreateStudent("Link Only")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	link, err := svc.CreateLinkToken(st.ID)
	if err != nil {
		t.Fatalf("create link token: %v", err)
	}
	if _, ok, err := svc.ConsumeSessionExchangeCode(link); err != nil || ok {
		t.Fatalf("link token redeemed as exchange code: ok=%v err=%v", ok, err)
	}
	// And the reverse direction, to pin both hashes apart.
	code, err := svc.CreateSessionExchangeCode(st.ID)
	if err != nil {
		t.Fatalf("create exchange code: %v", err)
	}
	if _, ok, err := svc.ConsumeLinkToken(hashResetToken(code)); err != nil || ok {
		t.Fatalf("exchange code redeemed as link token: ok=%v err=%v", ok, err)
	}
}
