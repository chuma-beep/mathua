package storage

import (
	"os"
	"testing"
	"time"
)

func billingStoreFor(t *testing.T, repo Repository) BillingStore {
	t.Helper()
	store, ok := repo.(BillingStore)
	if !ok {
		t.Fatalf("%T does not implement BillingStore", repo)
	}
	return store
}

func billingFixture(t *testing.T, repo Repository) (string, BillingStore) {
	t.Helper()
	student, err := repo.CreateStudent("billing-owner")
	if err != nil {
		t.Fatal(err)
	}
	return student.ID, billingStoreFor(t, repo)
}

func appliedBilling(t *testing.T, store BillingStore, studentID, eventID, subID, customerID string, at time.Time) (bool, string) {
	t.Helper()
	sub := BillingSubscriptionRecord{
		StudentID: studentID, Provider: "paddle", ProviderCustomerID: customerID,
		ProviderSubscriptionID: subID, PriceID: "pri_monthly", Status: "active",
		CurrentPeriodEnd: at.Add(30 * 24 * time.Hour), LastEventAt: at, UpdatedAt: at,
	}
	event := BillingEventRecord{
		Provider: "paddle", EventID: eventID, EventType: "subscription.activated",
		StudentID: studentID, ProviderSubscriptionID: subID, OccurredAt: at, ReceivedAt: at,
	}
	ent := EntitlementRecord{
		StudentID: studentID, Plan: "premium", Status: "active", Source: "billing:paddle",
		ValidUntil: sub.CurrentPeriodEnd, UpdatedAt: at,
	}
	applied, outcome, err := store.ApplyBillingEvent(sub, event, ent)
	if err != nil {
		t.Fatalf("apply billing event: %v", err)
	}
	return applied, outcome
}

func TestBillingStoreSQLiteLookupsAndIdempotency(t *testing.T) {
	repo := newTestStore(t)
	studentID, store := billingFixture(t, repo)
	now := time.Now().UTC().Truncate(time.Second)
	applied, outcome := appliedBilling(t, store, studentID, "evt_1", "sub_1", "ctm_1", now)
	if !applied || outcome != "applied" {
		t.Fatalf("apply = %v %q", applied, outcome)
	}
	sub, err := store.GetBillingSubscriptionByProvider("paddle", "sub_1")
	if err != nil || sub == nil || sub.StudentID != studentID {
		t.Fatalf("provider subscription: %+v %v", sub, err)
	}
	got, err := store.GetBillingStudentByCustomer("paddle", "ctm_1")
	if err != nil || got != studentID {
		t.Fatalf("customer lookup: %q %v", got, err)
	}
	applied, outcome = appliedBilling(t, store, studentID, "evt_1", "sub_1", "ctm_1", now)
	if applied || outcome != "duplicate" {
		t.Fatalf("duplicate = %v %q", applied, outcome)
	}
	applied, outcome = appliedBilling(t, store, studentID, "evt_old", "sub_1", "ctm_1", now.Add(-time.Hour))
	if applied || outcome != "stale" {
		t.Fatalf("stale = %v %q", applied, outcome)
	}
	if got, _ := store.GetBillingSubscriptionByProvider("paddle", "missing"); got != nil {
		t.Fatal("missing subscription returned a row")
	}
	if id, _ := store.GetBillingStudentByCustomer("paddle", "missing"); id != "" {
		t.Fatal("missing customer returned a student")
	}
}

func TestBillingStorePostgresLookupsAndIdempotency(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres billing check")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	studentID, billing := billingFixture(t, store)
	now := time.Now().UTC().Truncate(time.Second)
	if applied, outcome := appliedBilling(t, billing, studentID, "pg_evt_1", "pg_sub_1", "pg_ctm_1", now); !applied || outcome != "applied" {
		t.Fatalf("apply = %v %q", applied, outcome)
	}
	if sub, err := billing.GetBillingSubscriptionByProvider("paddle", "pg_sub_1"); err != nil || sub == nil {
		t.Fatalf("provider subscription: %+v %v", sub, err)
	}
	if id, err := billing.GetBillingStudentByCustomer("paddle", "pg_ctm_1"); err != nil || id != studentID {
		t.Fatalf("customer lookup: %q %v", id, err)
	}
	if applied, outcome := appliedBilling(t, billing, studentID, "pg_evt_1", "pg_sub_1", "pg_ctm_1", now); applied || outcome != "duplicate" {
		t.Fatalf("duplicate = %v %q", applied, outcome)
	}
}
