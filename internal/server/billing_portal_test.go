package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/billing/paddle"
)

// The portal is the only route to the card on file, so a premium learner must
// be able to reach it without support. The handler mints a session for the
// caller's own customer id and returns only the overview link.
func TestBillingPortalReturnsTheOverviewLink(t *testing.T) {
	s, mux, store, token, studentID := courseMapperServer(t)
	seedPaddleSubscription(t, store, studentID, time.Time{})

	var gotPath, gotBody string
	var calls atomic.Int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		gotPath = r.URL.Path
		raw := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(raw)
		gotBody = string(raw)
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"data":{"urls":{"general":{"overview":"https://sandbox-customer-portal.paddle.com/session/abc"},"subscriptions":[]}}}`))
	}))
	defer fake.Close()
	s.paddle = paddle.New(paddle.Config{APIKey: "test-key", Environment: "sandbox", BaseURL: fake.URL})

	req := httptest.NewRequest(http.MethodPost, "/api/billing/portal", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.URL != "https://sandbox-customer-portal.paddle.com/session/abc" {
		t.Errorf("url = %q", out.URL)
	}
	if calls.Load() != 1 {
		t.Fatalf("provider calls = %d, want 1", calls.Load())
	}
	if gotPath != "/customers/ctm_1/portal-sessions" {
		t.Errorf("path = %q", gotPath)
	}
	if !strings.Contains(gotBody, `"sub_1"`) {
		t.Errorf("body does not name the subscription: %q", gotBody)
	}
}

func TestBillingPortalRefusesAccountWithoutCustomer(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/billing/portal", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func TestBillingPortalRequiresAPost(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/billing/portal", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}
