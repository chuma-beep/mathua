package storage

import (
	"context"
	"testing"
	"time"
)

func TestBillingTransactionsProviderNetAndDuplicatePayment(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	store := repo.(BillingRevenueStore)
	at := time.Date(2026, 12, 16, 17, 10, 52, 0, time.UTC)
	failed := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_dup", EventID: "evt_failed",
		Kind: "payment", Status: "failed", Currency: "USD",
		GrossMinor: 1150, FeeMinor: 108, NetMinor: 892, OccurredAt: at.Add(-time.Hour), Source: "test",
	}
	if inserted, err := store.RecordBillingTransaction(ctx, failed); err != nil || !inserted {
		t.Fatalf("record failed attempt: inserted=%v err=%v", inserted, err)
	}
	paid := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_dup", EventID: "evt_completed",
		Kind: "payment", Status: "completed", Currency: "USD",
		GrossMinor: 1150, FeeMinor: 108, NetMinor: 892, OccurredAt: at, Source: "test",
	}
	if inserted, err := store.RecordBillingTransaction(ctx, paid); err != nil || !inserted {
		t.Fatalf("record completed payment: inserted=%v err=%v", inserted, err)
	}
	duplicate := paid
	duplicate.EventID = "evt_paid_second_alias"
	if inserted, err := store.RecordBillingTransaction(ctx, duplicate); err != nil || inserted {
		t.Fatalf("duplicate provider transaction: inserted=%v err=%v", inserted, err)
	}
	totals, err := store.BillingTransactionTotals(ctx, at.Add(-2*time.Hour), at.Add(time.Hour))
	if err != nil || len(totals) != 1 {
		t.Fatalf("totals = %+v err=%v", totals, err)
	}
	// Net uses Paddle earnings (892), not gross - fee (1042 after tax).
	if totals[0].GrossMinor != 1150 || totals[0].FeeMinor != 108 || totals[0].NetMinor != 892 || totals[0].Payments != 1 {
		t.Fatalf("unexpected provider-net totals: %+v", totals[0])
	}
	daily, err := store.BillingTransactionDaily(ctx, at.Add(-2*time.Hour), at.Add(time.Hour))
	if err != nil || len(daily) != 1 {
		t.Fatalf("daily = %+v err=%v", daily, err)
	}
	if daily[0].GrossMinor != 1150 || daily[0].FeeMinor != 108 || daily[0].NetMinor != 892 || daily[0].Payments != 1 {
		t.Fatalf("unexpected provider-net daily: %+v", daily[0])
	}
}

func TestBillingTransactionsRecordListAndTotals(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	store, ok := repo.(BillingRevenueStore)
	if !ok {
		t.Fatalf("store %T lacks BillingRevenueStore", repo)
	}
	student, err := repo.CreateUser("Pay Learner", "pay-learner-"+time.Now().Format("150405.000000"), "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	at := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	payment := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_1", EventID: "evt_1",
		StudentID: student.ID, StudentUsername: "ignored", Kind: "payment", Status: "completed",
		Currency: "USD", GrossMinor: 1000, FeeMinor: 50, NetMinor: 950,
		OccurredAt: at, Source: "test",
	}
	if inserted, err := store.RecordBillingTransaction(ctx, payment); err != nil || !inserted {
		t.Fatalf("record payment: inserted=%v err=%v", inserted, err)
	}
	if inserted, err := store.RecordBillingTransaction(ctx, payment); err != nil || inserted {
		t.Fatalf("duplicate payment: inserted=%v err=%v", inserted, err)
	}
	refund := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "adj_1", Kind: "refund", Status: "approved",
		StudentID: student.ID, Currency: "USD", GrossMinor: 200, OccurredAt: at.Add(time.Hour),
	}
	if _, err := store.RecordBillingTransaction(ctx, refund); err != nil {
		t.Fatalf("record refund: %v", err)
	}
	failed := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_fail", Kind: "payment", Status: "failed",
		StudentID: student.ID, Currency: "USD", GrossMinor: 1000, OccurredAt: at,
	}
	if _, err := store.RecordBillingTransaction(ctx, failed); err != nil {
		t.Fatalf("record failed payment: %v", err)
	}
	totals, err := store.BillingTransactionTotals(ctx, at.Add(-time.Hour), at.Add(2*time.Hour))
	if err != nil || len(totals) != 1 {
		t.Fatalf("totals = %+v err=%v", totals, err)
	}
	total := totals[0]
	if total.Currency != "USD" || total.GrossMinor != 1000 || total.RefundMinor != 200 ||
		total.FeeMinor != 50 || total.NetMinor != 750 || total.Payments != 1 || total.Refunds != 1 {
		t.Fatalf("unexpected totals: %+v", total)
	}
	daily, err := store.BillingTransactionDaily(ctx, at.Add(-time.Hour), at.Add(2*time.Hour))
	if err != nil || len(daily) != 1 {
		t.Fatalf("daily = %+v err=%v", daily, err)
	}
	if daily[0].Day != "2026-12-18" || daily[0].Currency != "USD" ||
		daily[0].GrossMinor != 1000 || daily[0].RefundMinor != 200 ||
		daily[0].FeeMinor != 50 || daily[0].NetMinor != 750 ||
		daily[0].Payments != 1 || daily[0].Refunds != 1 {
		t.Fatalf("unexpected daily point: %+v", daily[0])
	}
	recent, err := store.ListBillingTransactions(ctx, at.Add(-time.Hour), at.Add(2*time.Hour), 10)
	if err != nil || len(recent) != 3 {
		t.Fatalf("recent = %+v err=%v", recent, err)
	}
	foundUser := false
	for _, rec := range recent {
		if rec.StudentID == student.ID && rec.StudentName == "Pay Learner" && rec.StudentUsername != "" {
			foundUser = true
		}
	}
	if !foundUser {
		t.Errorf("recent transactions did not join the learner name: %+v", recent)
	}
}
