package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/billing/paddle"
	"github.com/chuma-beep/mathua/internal/storage"
)

// seedPaddleSubscription writes an active Paddle subscription directly, without
// a webhook. The webhook path verifies a signature this test does not need to
// exercise, and the handler reads only the stored record.
func seedPaddleSubscription(t *testing.T, store storage.Repository, studentID string, cancelAt time.Time) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	bs, ok := store.(storage.BillingStore)
	if !ok {
		t.Fatal("store does not implement BillingStore")
	}
	_, _, err := bs.ApplyBillingEvent(
		storage.BillingSubscriptionRecord{
			StudentID:              studentID,
			Provider:               "paddle",
			ProviderSubscriptionID: "sub_1",
			ProviderCustomerID:     "ctm_1",
			PriceID:                "pri_monthly",
			Status:                 "active",
			CurrentPeriodEnd:       now.Add(15 * 24 * time.Hour),
			CancelAt:               cancelAt,
			LastEventAt:            now,
			UpdatedAt:              now,
		},
		storage.BillingEventRecord{
			Provider:               "paddle",
			EventID:                "evt_seed_cancel",
			EventType:              "subscription.activated",
			StudentID:              studentID,
			ProviderSubscriptionID: "sub_1",
			OccurredAt:             now,
			ReceivedAt:             now,
		},
		storage.EntitlementRecord{
			StudentID:  studentID,
			Plan:       "premium",
			Status:     "active",
			Source:     "paddle",
			ValidUntil: now.Add(15 * 24 * time.Hour),
			UpdatedAt:  now,
		},
	)
	if err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
}

// A learner who cancels must keep the period they paid for. Sending anything
// other than next_billing_period would end access early.
func TestBillingCancelSchedulesAtPeriodEnd(t *testing.T) {
	s, _, store, token, studentID := courseMapperServer(t)
	var path, auth, body, version string
	var calls atomic.Int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		path = r.URL.EscapedPath()
		auth = r.Header.Get("Authorization")
		version = r.Header.Get("Paddle-Version")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(`{"data":{"id":"sub_1","status":"active"}}`))
	}))
	defer fake.Close()
	s.paddle = paddle.New(paddle.Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: fake.URL})
	seedPaddleSubscription(t, store, studentID, time.Time{})
	mux := http.NewServeMux()
	s.Register(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/billing/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("provider calls = %d, want 1", calls.Load())
	}
	if path != "/subscriptions/sub_1/cancel" {
		t.Errorf("path = %q", path)
	}
	if auth != "Bearer pdl_sdbx_test" {
		t.Errorf("authorization = %q", auth)
	}
	if version != "1" {
		t.Errorf("Paddle-Version = %q", version)
	}
	if !strings.Contains(body, `"effective_from":"next_billing_period"`) {
		t.Errorf("body = %q", body)
	}
	if !strings.Contains(rec.Body.String(), "Cancellation scheduled") {
		t.Errorf("message = %s", rec.Body.String())
	}
	// The handler must not write the cancel date itself: Paddle confirms in a
	// webhook, and a local write would show a cancellation the provider can
	// refuse.
	sub, err := store.(storage.BillingStore).GetBillingSubscription(studentID)
	if err != nil || sub == nil {
		t.Fatalf("subscription: %v %v", sub, err)
	}
	if !sub.CancelAt.IsZero() {
		t.Errorf("handler wrote CancelAt = %s", sub.CancelAt)
	}
}

func TestBillingCancelRefusesWithoutASubscription(t *testing.T) {
	s, mux, _, token, _ := courseMapperServer(t)
	s.paddle = paddle.New(paddle.Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: "http://127.0.0.1:1"})

	req := httptest.NewRequest(http.MethodPost, "/api/billing/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
}

func TestBillingCancelDoesNotCallTwiceWhenAlreadyScheduled(t *testing.T) {
	s, _, store, token, studentID := courseMapperServer(t)
	var calls atomic.Int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"data":{"id":"sub_1"}}`))
	}))
	defer fake.Close()
	s.paddle = paddle.New(paddle.Config{APIKey: "pdl_sdbx_test", Environment: "sandbox", BaseURL: fake.URL})
	seedPaddleSubscription(t, store, studentID, time.Now().UTC().Add(15*24*time.Hour))
	mux := http.NewServeMux()
	s.Register(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/billing/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
	if calls.Load() != 0 {
		t.Errorf("provider called %d times for an already scheduled cancellation", calls.Load())
	}
	if !strings.Contains(rec.Body.String(), "cancel_at") {
		t.Errorf("response does not name the date: %s", rec.Body.String())
	}
}

func TestBillingCancelRequiresAPost(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/billing/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}
