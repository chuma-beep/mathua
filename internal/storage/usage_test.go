package storage

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestUsageAddAndAggregate(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	usage := store.(UsageStore)
	if err := usage.AddUsage(ctx, []UsageDelta{
		{Day: "2026-12-18", Month: "2026-12", SubjectKind: UsageSubjectUser, SubjectHash: "u1", Plan: "free", Metric: "api_requests", Value: 2},
		{Day: "2026-12-18", Month: "2026-12", SubjectKind: UsageSubjectUser, SubjectHash: "u2", Plan: "plus", Metric: "api_requests", Value: 3},
		{Day: "2026-12-18", Month: "2026-12", SubjectKind: UsageSubjectSystem, SubjectHash: "", Plan: "system", Metric: "api_requests", Value: 5},
	}); err != nil {
		t.Fatalf("add usage: %v", err)
	}
	if err := usage.AddUsage(ctx, []UsageDelta{
		{Day: "2026-12-18", Month: "2026-12", SubjectKind: UsageSubjectUser, SubjectHash: "u1", Plan: "free", Metric: "api_requests", Value: 4},
	}); err != nil {
		t.Fatalf("second add: %v", err)
	}
	totals, err := usage.UsageTotals(ctx, "2026-12-18", "2026-12-18")
	if err != nil {
		t.Fatalf("totals: %v", err)
	}
	var total int64
	var subjects int64
	for _, row := range totals {
		if row.Metric == "api_requests" && row.SubjectKind == UsageSubjectSystem {
			total = row.Value
			subjects = row.Subjects
		}
	}
	if total != 5 {
		t.Errorf("system total = %d, want 5", total)
	}
	if subjects != 0 {
		t.Errorf("system subjects = %d, want 0", subjects)
	}
	daily, err := usage.UsageDaily(ctx, "2026-12-18", "2026-12-18")
	if err != nil || len(daily) == 0 {
		t.Fatalf("daily: %v rows=%d", err, len(daily))
	}
	monthly, err := usage.UsageMonthlyTotals(ctx, "2026-12")
	if err != nil || len(monthly) == 0 {
		t.Fatalf("monthly: %v rows=%d", err, len(monthly))
	}
	activeStore, ok := store.(ActiveUsageStore)
	if !ok {
		t.Fatalf("store %T lacks ActiveUsageStore", store)
	}
	active, err := activeStore.UsageDayActive(ctx, "2026-12-18", "2026-12-18")
	if err != nil || len(active) != 1 {
		t.Fatalf("active daily: %+v err=%v", active, err)
	}
	if active[0].Day != "2026-12-18" || active[0].Registered != 2 || active[0].Anonymous != 0 || active[0].Active != 2 {
		t.Fatalf("unexpected active daily point: %+v", active[0])
	}
}

func TestUsageReserveDailyAndMonthlyCaps(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	usage := store.(UsageStore)
	req := UsageReservation{
		Day: "2026-12-18", Month: "2026-12",
		SubjectKind: UsageSubjectUser, SubjectHash: "u1", Plan: "free",
		Metric: "ai_requests", DailyCap: 2, MonthlyCap: 3, GlobalDailyCap: 10,
	}
	for i := 0; i < 2; i++ {
		ok, err := usage.ReserveUsage(ctx, req)
		if err != nil || !ok {
			t.Fatalf("reserve %d: ok=%v err=%v", i, ok, err)
		}
	}
	ok, err := usage.ReserveUsage(ctx, req)
	if err != nil {
		t.Fatalf("denied reserve: %v", err)
	}
	if ok {
		t.Fatal("third daily reserve was allowed past cap 2")
	}
	// A new day resets the daily cap but not the monthly cap.
	req.Day = "2026-12-19"
	ok, err = usage.ReserveUsage(ctx, req)
	if err != nil || !ok {
		t.Fatalf("next day reserve: ok=%v err=%v", ok, err)
	}
	ok, err = usage.ReserveUsage(ctx, req)
	if err != nil {
		t.Fatalf("monthly denied reserve: %v", err)
	}
	if ok {
		t.Fatal("reserve was allowed past monthly cap 3")
	}
}

func TestUsageReserveConcurrent(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	usage := store.(UsageStore)
	req := UsageReservation{
		Day: "2026-12-18", Month: "2026-12",
		SubjectKind: UsageSubjectUser, SubjectHash: "concurrent", Plan: "free",
		Metric: "ai_requests", DailyCap: 5, MonthlyCap: 5, GlobalDailyCap: 5,
	}
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := usage.ReserveUsage(ctx, req)
			if err != nil {
				t.Errorf("concurrent reserve: %v", err)
				return
			}
			if ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 5 {
		t.Errorf("allowed = %d, want exactly 5", got)
	}
}

func TestDBQueryObserverAndStorageUsage(t *testing.T) {
	ctx := context.Background()
	var observed int64
	SetDBQueryObserver(func(d time.Duration) { observed++ })
	defer SetDBQueryObserver(nil)
	store := newTestStore(t)
	if _, err := store.GetStudent("missing-observer-check"); err != nil {
		t.Fatalf("get student: %v", err)
	}
	if observed == 0 {
		t.Error("DB query observer saw no query")
	}
	metricsStore, ok := store.(StorageUsageStore)
	if !ok {
		t.Fatalf("store %T lacks StorageUsageStore", store)
	}
	if n, err := metricsStore.StorageUsageBytes(ctx); err != nil || n <= 0 {
		t.Errorf("storage usage = %d err=%v, want positive", n, err)
	}
}

func TestUsageGaugesAndInfraImports(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	usage := store.(UsageStore)
	billing := store.(InfraBillingStore)
	if err := usage.SetGauges(ctx, []UsageGauge{
		{Day: "2026-12-18", SubjectKind: UsageSubjectSystem, Metric: "storage_bytes", Value: 100},
	}); err != nil {
		t.Fatalf("set gauge: %v", err)
	}
	if err := usage.SetGauges(ctx, []UsageGauge{
		{Day: "2026-12-18", SubjectKind: UsageSubjectSystem, Metric: "storage_bytes", Value: 250},
	}); err != nil {
		t.Fatalf("replace gauge: %v", err)
	}
	gauges, err := usage.LatestGauges(ctx, "2026-12-18")
	if err != nil || len(gauges) != 1 || gauges[0].Value != 250 {
		t.Fatalf("gauges = %+v err=%v, want 250", gauges, err)
	}
	sample := InfraUsageSample{Provider: "neon", Resource: "postgres", Metric: "compute_cu_seconds", PeriodStart: "2026-12-01", PeriodEnd: "2026-12-18", Value: 123.5, Unit: "cu_s", Source: "test"}
	inserted, err := billing.RecordInfraUsageSample(ctx, sample)
	if err != nil || !inserted {
		t.Fatalf("insert sample: inserted=%v err=%v", inserted, err)
	}
	inserted, err = billing.RecordInfraUsageSample(ctx, sample)
	if err != nil || inserted {
		t.Fatalf("duplicate sample: inserted=%v err=%v", inserted, err)
	}
	record := InfraBillingRecord{Provider: "fly", PeriodStart: "2026-12-01", PeriodEnd: "2026-12-18", Currency: "USD", AmountMinor: 12345, Category: "compute", Source: "invoice"}
	inserted, err = billing.RecordInfraBillingRecord(ctx, record)
	if err != nil || !inserted {
		t.Fatalf("insert billing: inserted=%v err=%v", inserted, err)
	}
	inserted, err = billing.RecordInfraBillingRecord(ctx, record)
	if err != nil || inserted {
		t.Fatalf("duplicate billing: inserted=%v err=%v", inserted, err)
	}
	records, err := billing.ListInfraBillingRecords(ctx, "2026-12-01", "2026-12-18")
	if err != nil || len(records) != 1 || records[0].AmountMinor != 12345 {
		t.Fatalf("billing records = %+v err=%v", records, err)
	}
}
