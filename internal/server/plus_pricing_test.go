package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/billing/paddle"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The pricing page is public, so its numbers must be reachable without a
// session. If this block went missing the page would show nothing, and if it
// disagreed with the checkout the page would be lying.
func TestConfigPublishesThePlusPriceList(t *testing.T) {
	_, mux, _, _, _ := courseMapperServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Pricing struct {
			Currency          string `json:"currency"`
			Monthly           int64  `json:"monthly_minor"`
			Annual            int64  `json:"annual_minor"`
			MonthlyEquivalent int64  `json:"annual_monthly_equivalent_minor"`
			Savings           int    `json:"savings_percent"`
			Upfront           bool   `json:"annual_billed_upfront"`
			TrialDays         int    `json:"trial_days"`
		} `json:"plus_pricing"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	got := body.Pricing
	if got.Currency != "USD" || got.Monthly != 1000 || got.Annual != 8400 {
		t.Fatalf("price list = %+v", got)
	}
	if got.MonthlyEquivalent != 700 || got.Savings != 30 || !got.Upfront || got.TrialDays != 0 {
		t.Fatalf("price list terms = %+v", got)
	}
}

// A trial row is not a payment. The resolver must answer Free even when the
// provider reports the subscription as trialing, because no money has arrived.
func TestTrialingSubscriptionGrantsFree(t *testing.T) {
	s, _, store, _, studentID := courseMapperServer(t)
	now := time.Now().UTC().Truncate(time.Second)
	bs := store.(storage.BillingStore)
	_, _, err := bs.ApplyBillingEvent(
		storage.BillingSubscriptionRecord{
			StudentID: studentID, Provider: "paddle", ProviderSubscriptionID: "sub_trial",
			PriceID: "pri_monthly", Status: "trialing", TrialEndsAt: now.Add(7 * 24 * time.Hour),
			LastEventAt: now, UpdatedAt: now,
		},
		storage.BillingEventRecord{
			Provider: "paddle", EventID: "evt_trial", EventType: "trial.started",
			StudentID: studentID, ProviderSubscriptionID: "sub_trial",
			OccurredAt: now, ReceivedAt: now,
		},
		storage.EntitlementRecord{
			StudentID: studentID, Plan: "premium", Status: "trialing", Source: "paddle",
			UpdatedAt: now, // no ValidUntil: nothing was paid for
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if ent := s.entitlementForStudent(studentID); ent.Premium {
		t.Fatalf("a trial granted Plus: %+v", ent)
	}
}

// The checkout body is a plan name. A browser that adds an amount or a price id
// must not influence what Paddle charges.
func TestCheckoutIgnoresClientAmountAndPrice(t *testing.T) {
	s, _, _, token, _ := courseMapperServer(t)
	var gotBody map[string]any
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"data":{"id":"txn_9","checkout":{"url":"https://sandbox-checkout.paddle.com/txn_9"}}}`))
	}))
	defer fake.Close()
	s.paddle = paddle.New(paddle.Config{
		APIKey: "pdl_sdbx_test", WebhookSecret: "secret", Environment: "sandbox",
		MonthlyPrice: "pri_monthly", AnnualPrice: "pri_annual", BaseURL: fake.URL,
	})
	s.billingCheckoutEnabled = true
	mux := http.NewServeMux()
	s.Register(mux)
	body := `{"plan":"monthly","amount":1,"price_id":"pri_evil","currency":"USD"}`
	req := httptest.NewRequest(http.MethodPost, "/api/billing/checkout", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	items, _ := gotBody["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items = %+v", gotBody)
	}
	item := items[0].(map[string]any)
	if item["price_id"] != "pri_monthly" {
		t.Fatalf("price = %v, want the configured monthly id", item["price_id"])
	}
	if _, present := gotBody["amount"]; present {
		t.Fatalf("client amount reached the provider: %+v", gotBody)
	}
}
