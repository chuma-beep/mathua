package server

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/billing/paddle"
)

func paddleSignature(secret string, body []byte, at time.Time) string {
	ts := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write([]byte(":"))
	mac.Write(body)
	return "ts=" + ts + ";h1=" + hex.EncodeToString(mac.Sum(nil))
}

func postPaddleWebhook(t *testing.T, mux *http.ServeMux, secret string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/billing/webhook", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Paddle-Signature", paddleSignature(secret, body, time.Now().UTC()))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func paddleSubscriptionEvent(eventID, eventType, studentID, subID, customerID string, periodEnd time.Time) []byte {
	body, _ := json.Marshal(map[string]any{
		"event_id":    eventID,
		"event_type":  eventType,
		"occurred_at": time.Now().UTC().Format(time.RFC3339),
		"data": map[string]any{
			"id":            subID,
			"status":        "active",
			"customer_id":   customerID,
			"custom_data":   map[string]string{"student_id": studentID},
			"currency_code": "USD",
			"current_billing_period": map[string]string{
				"starts_at": time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
				"ends_at":   periodEnd.Format(time.RFC3339),
			},
			"items": []map[string]any{{
				"price": map[string]string{"id": "pri_monthly_test", "product_id": "pro_test"},
			}},
		},
	})
	return body
}

func paddleTestServer(t *testing.T) (*Server, *http.ServeMux, string, string) {
	t.Helper()
	s, mux, _, token, studentID := courseMapperServer(t)
	s.paddle = paddle.New(paddle.Config{
		APIKey:        "pdl_sdbx_test",
		WebhookSecret: "paddle-test-secret",
		Environment:   "sandbox",
		MonthlyPrice:  "pri_monthly_test",
		AnnualPrice:   "pri_annual_test",
	})
	s.billingCheckoutEnabled = true
	return s, mux, token, studentID
}

func TestPaddleStatusAndSandboxCheckout(t *testing.T) {
	var requested string
	checkout := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transactions" || r.Method != http.MethodPost {
			t.Errorf("unexpected paddle request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer pdl_sdbx_test" {
			t.Errorf("missing bearer auth")
		}
		var body struct {
			Items      []map[string]any  `json:"items"`
			CustomData map[string]string `json:"custom_data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode checkout: %v", err)
		}
		if len(body.Items) != 1 || body.Items[0]["price_id"] != "pri_monthly_test" {
			t.Errorf("checkout items = %+v", body.Items)
		}
		requested = body.CustomData["student_id"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"id":"txn_01","checkout":{"url":"https://sandbox-checkout.paddle.com/txn_01"}}}`))
	}))
	defer checkout.Close()

	s, mux, token, studentID := paddleTestServer(t)
	s.paddle = paddle.New(paddle.Config{
		APIKey:        "pdl_sdbx_test",
		WebhookSecret: "paddle-test-secret",
		Environment:   "sandbox",
		MonthlyPrice:  "pri_monthly_test",
		AnnualPrice:   "pri_annual_test",
		BaseURL:       checkout.URL,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/billing/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var status billingStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &status)
	if status.Provider != "paddle" || !status.Configured || !status.CheckoutAvailable {
		t.Fatalf("paddle status = %+v", status)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/billing/checkout", bytes.NewReader([]byte(`{"plan":"monthly"}`)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("checkout = %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		URL           string `json:"checkout_url"`
		TransactionID string `json:"transaction_id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.URL == "" || out.TransactionID != "txn_01" || requested != studentID {
		t.Fatalf("checkout response = %+v requested student %q", out, requested)
	}
}

func TestPaddleWebhookActivatesDuplicateAndRenewalWithoutCustomData(t *testing.T) {
	_, mux, token, studentID := paddleTestServer(t)
	periodEnd := time.Now().UTC().Add(30 * 24 * time.Hour).Truncate(time.Second)
	body := paddleSubscriptionEvent("evt_paddle_active", "subscription.created", studentID, "sub_paddle_1", "ctm_paddle_1", periodEnd)

	rec := postPaddleWebhook(t, mux, "paddle-test-secret", body)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"applied"`)) {
		t.Fatalf("activation = %d %s", rec.Code, rec.Body.String())
	}
	ent := getEntitlements(t, mux, token)
	if !ent.Premium {
		t.Fatalf("paddle activation did not grant premium: %+v", ent)
	}

	rec = postPaddleWebhook(t, mux, "paddle-test-secret", body)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"duplicate"`)) {
		t.Fatalf("duplicate = %d %s", rec.Code, rec.Body.String())
	}

	// A renewal payload without custom_data is resolved by the stored Paddle
	// subscription id. It must not be ignored and must not move to another
	// learner.
	renewal := paddleSubscriptionEvent("evt_paddle_renew", "subscription.updated", "", "sub_paddle_1", "ctm_paddle_1", periodEnd.Add(30*24*time.Hour))
	rec = postPaddleWebhook(t, mux, "paddle-test-secret", renewal)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"applied"`)) {
		t.Fatalf("renewal = %d %s", rec.Code, rec.Body.String())
	}
}

func TestPaddleRejectsInvalidSignatureAndCrossAccountSubscription(t *testing.T) {
	s, mux, _, studentID := paddleTestServer(t)
	periodEnd := time.Now().UTC().Add(30 * 24 * time.Hour)
	body := paddleSubscriptionEvent("evt_paddle_cross", "subscription.created", studentID, "sub_paddle_cross", "ctm_cross", periodEnd)

	req := httptest.NewRequest(http.MethodPost, "/api/billing/webhook", bytes.NewReader(body))
	req.Header.Set("Paddle-Signature", paddleSignature("wrong-secret", body, time.Now().UTC()))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature = %d: %s", rec.Code, rec.Body.String())
	}

	if rec := postPaddleWebhook(t, mux, "paddle-test-secret", body); rec.Code != http.StatusOK {
		t.Fatalf("first activation = %d: %s", rec.Code, rec.Body.String())
	}

	_, other, err := s.auth.Signup("Other Paddle", "other_paddle", "Engine!n1")
	if err != nil {
		t.Fatal(err)
	}
	conflict := paddleSubscriptionEvent("evt_paddle_conflict", "subscription.updated", other.ID, "sub_paddle_cross", "ctm_cross", periodEnd)
	rec = postPaddleWebhook(t, mux, "paddle-test-secret", conflict)
	if rec.Code != http.StatusConflict {
		t.Fatalf("cross-account = %d, want 409: %s", rec.Code, rec.Body.String())
	}
}

func TestPaddleCheckoutStaysClosedWithoutOwnerFlag(t *testing.T) {
	s, mux, token, _ := paddleTestServer(t)
	s.billingCheckoutEnabled = false
	req := httptest.NewRequest(http.MethodPost, "/api/billing/checkout", bytes.NewReader([]byte(`{"plan":"monthly"}`)))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("closed checkout = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPaddleInvalidCheckoutPlan(t *testing.T) {
	_, mux, token, _ := paddleTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/billing/checkout", bytes.NewReader([]byte(`{"plan":"lifetime"}`)))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid plan = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPaddleProductionStatusAndCheckout(t *testing.T) {
	checkout := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer pdl_live_test" {
			t.Errorf("unexpected auth header %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"id":"txn_live_01","checkout":{"url":"https://checkout.paddle.com/txn_live_01"}}}`))
	}))
	defer checkout.Close()

	s, mux, token, _ := paddleTestServer(t)
	s.paddle = paddle.New(paddle.Config{
		APIKey:        "pdl_live_test",
		WebhookSecret: "paddle-live-secret",
		Environment:   "production",
		MonthlyPrice:  "pri_live_monthly",
		AnnualPrice:   "pri_live_annual",
		BaseURL:       checkout.URL,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/billing/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var status billingStatus
	_ = json.Unmarshal(rec.Body.Bytes(), &status)
	if !status.Configured || !status.CheckoutAvailable || !status.PricesApproved {
		t.Fatalf("production billing status = %+v", status)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/billing/checkout", bytes.NewReader([]byte(`{"plan":"monthly"}`)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("checkout = %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		TransactionID string `json:"transaction_id"`
		Environment   string `json:"environment"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.TransactionID != "txn_live_01" || out.Environment != "production" {
		t.Fatalf("production checkout = %+v", out)
	}
}
