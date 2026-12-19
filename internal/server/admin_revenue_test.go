package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/billing/paddle"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestAdminRevenueDailyAndPreviousPeriod(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	now := time.Now().UTC()
	recentTime := now.Add(-time.Minute)
	ctx := context.Background()
	for _, rec := range []storage.BillingTransactionRecord{
		{Provider: "paddle", ProviderTransactionID: "today_1", Kind: "payment", Status: "completed", Currency: "USD", GrossMinor: 1000, FeeMinor: 50, NetMinor: 950, OccurredAt: recentTime},
		{Provider: "paddle", ProviderTransactionID: "prior_1", Kind: "payment", Status: "completed", Currency: "USD", GrossMinor: 500, FeeMinor: 10, NetMinor: 490, OccurredAt: now.AddDate(0, 0, -7)},
	} {
		if _, err := store.RecordBillingTransaction(ctx, rec); err != nil {
			t.Fatalf("record %s: %v", rec.ProviderTransactionID, err)
		}
	}
	server := New(nil, store, nil)
	rec := httptest.NewRecorder()
	server.handleAdminBillingRevenue(rec, httptest.NewRequest("GET", "/api/admin/billing/revenue?days=7", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("revenue = %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Daily          []storage.BillingTransactionDaily `json:"daily"`
		PreviousTotals []storage.BillingTransactionTotal `json:"previous_totals"`
		PreviousRange  struct {
			Days int `json:"days"`
		} `json:"previous_range"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Daily) != 7 {
		t.Fatalf("daily points = %d, want 7: %+v", len(body.Daily), body.Daily)
	}
	last := body.Daily[len(body.Daily)-1]
	if last.GrossMinor != 1000 || last.NetMinor != 950 || last.Payments != 1 {
		t.Errorf("last daily point = %+v", last)
	}
	if body.PreviousRange.Days != 7 {
		t.Errorf("previous_range.days = %d, want 7", body.PreviousRange.Days)
	}
	if len(body.PreviousTotals) != 1 || body.PreviousTotals[0].GrossMinor != 500 || body.PreviousTotals[0].NetMinor != 490 {
		t.Errorf("previous_totals = %+v", body.PreviousTotals)
	}
}

func TestAdminRevenueReportEmptyArrays(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	server := New(nil, store, nil)
	rec := httptest.NewRecorder()
	server.handleAdminBillingRevenue(rec, httptest.NewRequest("GET", "/api/admin/billing/revenue?days=30", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("revenue = %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Totals        json.RawMessage `json:"totals"`
		Subscriptions json.RawMessage `json:"subscriptions"`
		Recent        json.RawMessage `json:"recent"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for name, raw := range map[string]json.RawMessage{
		"totals": body.Totals, "subscriptions": body.Subscriptions, "recent": body.Recent,
	} {
		if string(raw) != "[]" {
			t.Errorf("%s = %s, want [] not null", name, raw)
		}
	}
}

func TestAdminRevenueReportAndImport(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	user, err := store.CreateUser("Payer", "payer-"+time.Now().Format("150405.000000"), "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	now := time.Now().UTC()
	bs := store
	sub := storage.BillingSubscriptionRecord{
		StudentID: user.ID, Provider: "paddle", ProviderCustomerID: "ctm_1",
		ProviderSubscriptionID: "sub_1", PriceID: "pri_m", Status: "active",
		CurrentPeriodEnd: now.Add(30 * 24 * time.Hour), LastEventAt: now, UpdatedAt: now,
	}
	event := storage.BillingEventRecord{Provider: "paddle", EventID: "evt_1", EventType: "subscription.activated", StudentID: user.ID, ProviderSubscriptionID: "sub_1", OccurredAt: now, ReceivedAt: now}
	ent := storage.EntitlementRecord{StudentID: user.ID, Plan: "premium", Status: "active", Source: "billing:paddle", ValidUntil: now.Add(30 * 24 * time.Hour), UpdatedAt: now}
	if _, _, err := bs.ApplyBillingEvent(sub, event, ent); err != nil {
		t.Fatalf("apply billing: %v", err)
	}
	revenue := store
	if _, err := revenue.RecordBillingTransaction(context.Background(), storage.BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_1", StudentID: user.ID,
		Kind: "payment", Status: "completed", Currency: "USD", GrossMinor: 1000,
		FeeMinor: 50, NetMinor: 950, OccurredAt: now, Source: "test",
	}); err != nil {
		t.Fatalf("record transaction: %v", err)
	}
	server := New(nil, store, nil)
	server.paddle = paddle.New(paddle.Config{Environment: "sandbox", MonthlyPrice: "pri_m", AnnualPrice: "pri_a"})
	rec := httptest.NewRecorder()
	server.handleAdminBillingRevenue(rec, httptest.NewRequest("GET", "/api/admin/billing/revenue?days=30", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("revenue = %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Totals []storage.BillingTransactionTotal `json:"totals"`
		MRR    struct {
			EstimatedMonthlyMinor int64 `json:"estimated_monthly_minor"`
			ActiveSubscriptions   int   `json:"active_subscriptions"`
		} `json:"mrr_estimate"`
		Recent []storage.BillingTransactionRecord `json:"recent"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Totals) != 1 || body.Totals[0].GrossMinor != 1000 || body.Totals[0].NetMinor != 950 {
		t.Errorf("totals = %+v", body.Totals)
	}
	if body.MRR.EstimatedMonthlyMinor != 1000 || body.MRR.ActiveSubscriptions != 1 {
		t.Errorf("mrr = %+v", body.MRR)
	}
	if len(body.Recent) != 1 || body.Recent[0].StudentUsername == "" || body.Recent[0].StudentName != "Payer" {
		t.Errorf("recent = %+v", body.Recent)
	}
	// Import a refund and verify duplicate import is idempotent.
	importBody := `{"provider":"paddle","provider_transaction_id":"adj_1","kind":"refund","status":"approved","student_id":"` + user.ID + `","currency":"USD","gross_minor":200,"occurred_at":"` + now.Format(time.RFC3339) + `"}`
	for i := 0; i < 2; i++ {
		rec = httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/admin/billing/transactions", strings.NewReader(importBody))
		req.Header.Set("Content-Type", "application/json")
		server.handleAdminBillingTransactionImport(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("import %d = %d %s", i, rec.Code, rec.Body.String())
		}
		var res map[string]bool
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if i == 0 && !res["recorded"] {
			t.Errorf("first import did not record")
		}
		if i == 1 && !res["duplicate"] {
			t.Errorf("second import was not duplicate: %v", res)
		}
	}
	rec = httptest.NewRecorder()
	server.handleAdminBillingRevenue(rec, httptest.NewRequest("GET", "/api/admin/billing/revenue?days=30", nil))
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.Totals) != 1 || body.Totals[0].RefundMinor != 200 || body.Totals[0].NetMinor != 750 {
		t.Errorf("after refund totals = %+v", body.Totals)
	}
}
