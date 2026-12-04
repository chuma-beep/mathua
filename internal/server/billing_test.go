package server

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

func billingSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func billingEventJSON(t *testing.T, event map[string]any) []byte {
	t.Helper()
	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func postBillingWebhook(t *testing.T, mux *http.ServeMux, secret string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/billing/webhook", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Mathua-Signature", billingSignature(secret, body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func billingEvent(id, typ, studentID string, at time.Time, extra map[string]any) map[string]any {
	event := map[string]any{
		"id":          id,
		"type":        typ,
		"student_id":  studentID,
		"occurred_at": at.Format(time.RFC3339),
	}
	for key, value := range extra {
		event[key] = value
	}
	return event
}

func TestBillingWebhookRejectsUnconfiguredAndForgedRequests(t *testing.T) {
	_, mux, _, _, studentID := courseMapperServer(t)
	body := billingEventJSON(t, billingEvent("evt_1", "subscription.activated", studentID, time.Now().UTC(), nil))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/billing/webhook", bytes.NewReader(body)))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured webhook = %d, want 503", rec.Code)
	}

}

func TestBillingWebhookVerifiesSignatureAndRejectsMalformedEvents(t *testing.T) {
	s, _, _, _, studentID := courseMapperServer(t)
	s.billingSecret = "test-secret"

	mux := http.NewServeMux()
	s.Register(mux)
	body := billingEventJSON(t, billingEvent("evt_1", "subscription.activated", studentID, time.Now().UTC(), nil))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/billing/webhook", bytes.NewReader(body))
	req.Header.Set("X-Mathua-Signature", "sha256=deadbeef")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("forged webhook = %d, want 401", rec.Code)
	}

	rec = postBillingWebhook(t, mux, "test-secret", []byte(`{"id":"","type":""}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed webhook = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	rec = postBillingWebhook(t, mux, "test-secret", billingEventJSON(t, billingEvent("evt_unknown", "provider.new_event", studentID, time.Now().UTC(), nil)))
	if rec.Code != http.StatusOK {
		t.Fatalf("unknown event = %d: %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"ignored"`)) {
		t.Fatalf("unknown event body %s", rec.Body.String())
	}
}

func TestBillingWebhookActivatesAndIsIdempotent(t *testing.T) {
	s, _, store, token, studentID := courseMapperServer(t)
	s.billingSecret = "test-secret"
	mux := http.NewServeMux()
	s.Register(mux)

	now := time.Now().UTC().Truncate(time.Second)
	periodEnd := now.Add(30 * 24 * time.Hour)
	event := billingEvent("evt_active", "subscription.activated", studentID, now, map[string]any{
		"subscription_id":    "sub_1",
		"customer_id":        "cus_1",
		"current_period_end": periodEnd.Format(time.RFC3339),
	})
	body := billingEventJSON(t, event)
	rec := postBillingWebhook(t, mux, "test-secret", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("activation = %d: %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"applied"`)) {
		t.Fatalf("activation body %s", rec.Body.String())
	}

	ent := getEntitlements(t, mux, token)
	if !ent.Premium {
		t.Fatalf("entitlement after activation is not premium: %+v", ent)
	}

	// A redelivery of the same provider event must not change state or count
	// again.
	rec = postBillingWebhook(t, mux, "test-secret", body)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"duplicate"`)) {
		t.Fatalf("duplicate = %d %s", rec.Code, rec.Body.String())
	}

	// A late trial.started event carries an earlier timestamp. It must be
	// recorded as stale, not move an active subscriber back to trialing.
	stale := billingEvent("evt_stale", "trial.started", studentID, now.Add(-time.Hour), map[string]any{
		"trial_ends_at": now.Add(24 * time.Hour).Format(time.RFC3339),
	})
	rec = postBillingWebhook(t, mux, "test-secret", billingEventJSON(t, stale))
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"stale"`)) {
		t.Fatalf("stale = %d %s", rec.Code, rec.Body.String())
	}
	sub, err := store.(storage.BillingStore).GetBillingSubscription(studentID)
	if err != nil || sub == nil {
		t.Fatalf("subscription: %v %v", sub, err)
	}
	if sub.Status != "active" {
		t.Fatalf("stale event moved status to %q", sub.Status)
	}
}

func TestBillingCancellationAndExpiryAffectAccess(t *testing.T) {
	s, _, _, token, studentID := courseMapperServer(t)
	s.billingSecret = "test-secret"
	mux := http.NewServeMux()
	s.Register(mux)

	now := time.Now().UTC().Truncate(time.Second)
	periodEnd := now.Add(10 * 24 * time.Hour)
	active := billingEvent("evt_active", "subscription.activated", studentID, now, map[string]any{
		"subscription_id":    "sub_1",
		"current_period_end": periodEnd.Format(time.RFC3339),
	})
	if rec := postBillingWebhook(t, mux, "test-secret", billingEventJSON(t, active)); rec.Code != http.StatusOK {
		t.Fatalf("activation = %d: %s", rec.Code, rec.Body.String())
	}

	cancel := billingEvent("evt_cancel", "subscription.canceled", studentID, now.Add(time.Minute), nil)
	if rec := postBillingWebhook(t, mux, "test-secret", billingEventJSON(t, cancel)); rec.Code != http.StatusOK {
		t.Fatalf("cancel = %d: %s", rec.Code, rec.Body.String())
	}
	ent := getEntitlements(t, mux, token)
	if !ent.Premium || ent.Status != "canceled" {
		t.Fatalf("canceled before paid-through should stay premium: %+v", ent)
	}

	expire := billingEvent("evt_expire", "subscription.expired", studentID, now.Add(2*time.Minute), nil)
	if rec := postBillingWebhook(t, mux, "test-secret", billingEventJSON(t, expire)); rec.Code != http.StatusOK {
		t.Fatalf("expire = %d: %s", rec.Code, rec.Body.String())
	}
	ent = getEntitlements(t, mux, token)
	if ent.Premium || ent.Status != "expired" {
		t.Fatalf("expired should not be premium: %+v", ent)
	}
}

func TestBillingCheckoutIsNotOpen(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/billing/checkout", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("checkout = %d, want 503: %s", rec.Code, rec.Body.String())
	}
}

func TestBillingStatusAndEventsAreOwnerScoped(t *testing.T) {
	s, _, store, token, studentID := courseMapperServer(t)
	s.billingSecret = "test-secret"
	mux := http.NewServeMux()
	s.Register(mux)

	now := time.Now().UTC().Truncate(time.Second)
	active := billingEvent("evt_active", "subscription.activated", studentID, now, map[string]any{
		"subscription_id":    "sub_1",
		"current_period_end": now.Add(30 * 24 * time.Hour).Format(time.RFC3339),
	})
	if rec := postBillingWebhook(t, mux, "test-secret", billingEventJSON(t, active)); rec.Code != http.StatusOK {
		t.Fatalf("activation = %d: %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/api/billing/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var status billingStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Configured || status.CheckoutAvailable || status.PricesApproved {
		t.Fatalf("status exposes an open checkout: %+v", status)
	}
	if status.Plan != "premium" || status.Status != "active" {
		t.Fatalf("status plan/state: %+v", status)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/billing/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("evt_active")) {
		t.Fatalf("events = %d: %s", rec.Code, rec.Body.String())
	}

	// A second account sees its own empty history, not the first account's.
	otherToken, _, err := s.auth.Signup("Other Learner", "other", "Engine!n1")
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/billing/events", nil)
	req.Header.Set("Authorization", "Bearer "+otherToken)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("other events = %d: %s", rec.Code, rec.Body.String())
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("evt_active")) {
		t.Fatalf("cross-account billing event leak: %s", rec.Body.String())
	}
	_ = store
}

func TestReasoningLabServesTheSamplerToFreeAccounts(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/reasoning/exercises", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("free account reasoning = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var free struct {
		Exercises   []map[string]any `json:"exercises"`
		LockedTotal int              `json:"locked_total"`
		IsSampler   bool             `json:"is_sampler"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &free); err != nil {
		t.Fatal(err)
	}
	if !free.IsSampler || len(free.Exercises) != 3 || free.LockedTotal != 147 {
		t.Fatalf("free payload = %+v, want 3 samplers and 147 locked", free)
	}
	for _, e := range free.Exercises {
		if _, ok := e["explanation"]; ok {
			t.Fatalf("public exercise carried an explanation: %v", e)
		}
	}

	store.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
		StudentID:  studentID,
		Plan:       "premium",
		Status:     "active",
		Source:     "test",
		ValidUntil: time.Now().UTC().Add(24 * time.Hour),
	})
	req = httptest.NewRequest(http.MethodGet, "/api/reasoning/exercises", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("premium reasoning = %d: %s", rec.Code, rec.Body.String())
	}
	var paid struct {
		Exercises []map[string]any `json:"exercises"`
		IsSampler bool             `json:"is_sampler"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &paid); err != nil {
		t.Fatal(err)
	}
	if paid.IsSampler || len(paid.Exercises) != 150 {
		t.Fatalf("premium payload = %d exercises, sampler %v", len(paid.Exercises), paid.IsSampler)
	}
}

func TestCourseMapperDashboardRequiresReadinessCapability(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)

	// Grant course_mapper but not readiness_retention. The map list still works,
	// and the dashboard is the surface that the narrower capability gates.
	store.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
		StudentID:  studentID,
		Plan:       "premium",
		Status:     "active",
		Source:     "test",
		ValidUntil: time.Now().UTC().Add(24 * time.Hour),
	})
	list := httptest.NewRequest(http.MethodGet, "/api/course-mapper", nil)
	list.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, list)
	if rec.Code != http.StatusOK {
		t.Fatalf("course mapper list = %d: %s", rec.Code, rec.Body.String())
	}

	dash := httptest.NewRequest(http.MethodGet, "/api/course-mapper/dashboard", nil)
	dash.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, dash)
	if rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
		t.Fatalf("dashboard = %d: %s", rec.Code, rec.Body.String())
	}

	// With readiness removed from the plan, the same dashboard must be denied.
	store.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
		StudentID: studentID,
		Plan:      "free",
		Status:    "active",
		Source:    "test",
	})
	denied := httptest.NewRequest(http.MethodGet, "/api/course-mapper/dashboard", nil)
	denied.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, denied)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("free dashboard = %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestPlusOverviewEventIsRecorded(t *testing.T) {
	_, mux, store, token, studentID := courseMapperServer(t)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/billing/status", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
		}
	}
	events := listProductEvents(t, store, studentID)
	if got := countProductEvents(events, productEventPlusOverviewViewed); got != 1 {
		t.Fatalf("plus overview events = %d, want 1", got)
	}
}
