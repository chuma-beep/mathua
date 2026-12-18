package metering

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

type fakeUsageStore struct {
	mu        sync.Mutex
	deltas    []storage.UsageDelta
	gauges    []storage.UsageGauge
	reserves  []storage.UsageReservation
	failAdd   bool
	failGauge bool
	allow     bool
}

func (f *fakeUsageStore) AddUsage(_ context.Context, deltas []storage.UsageDelta) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failAdd {
		return errors.New("store down")
	}
	f.deltas = append(f.deltas, deltas...)
	return nil
}
func (f *fakeUsageStore) SetGauges(_ context.Context, gauges []storage.UsageGauge) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failGauge {
		return errors.New("gauge store down")
	}
	f.gauges = append(f.gauges, gauges...)
	return nil
}
func (f *fakeUsageStore) ReserveUsage(_ context.Context, req storage.UsageReservation) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reserves = append(f.reserves, req)
	return f.allow, nil
}
func (f *fakeUsageStore) UsageTotals(context.Context, string, string) ([]storage.UsageTotal, error) {
	return nil, nil
}
func (f *fakeUsageStore) UsageDaily(context.Context, string, string) ([]storage.UsageDayPoint, error) {
	return nil, nil
}
func (f *fakeUsageStore) UsageMonthlyTotals(context.Context, string) ([]storage.UsageTotal, error) {
	return nil, nil
}
func (f *fakeUsageStore) LatestGauges(context.Context, string) ([]storage.UsageGaugeValue, error) {
	return nil, nil
}

func TestMeterBuffersAndFlushesSubjectAndSystem(t *testing.T) {
	store := &fakeUsageStore{}
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	m := New(store, Options{Now: func() time.Time { return now }})
	sub := Subject{Kind: SubjectUser, Hash: "abc", Plan: PlanPlus}
	m.Record(sub, MetricAPIRequests, 1)
	m.Record(sub, MetricAPIRequests, 2)
	if len(store.deltas) != 0 {
		t.Fatal("meter wrote to the store before Flush")
	}
	if err := m.Flush(context.Background()); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(store.deltas) != 2 {
		t.Fatalf("deltas = %d, want subject + system", len(store.deltas))
	}
	var user, system int64
	for _, d := range store.deltas {
		if d.Day != "2026-12-18" || d.Month != "2026-12" || d.Metric != MetricAPIRequests {
			t.Errorf("unexpected delta %+v", d)
		}
		switch d.SubjectKind {
		case SubjectUser:
			user += d.Value
		case SubjectSystem:
			system += d.Value
		}
	}
	if user != 3 || system != 3 {
		t.Errorf("user=%d system=%d, want 3 each", user, system)
	}
}

func TestMeterFailureRestoresCounters(t *testing.T) {
	store := &fakeUsageStore{failAdd: true}
	m := New(store, Options{})
	m.Record(Subject{Kind: SubjectUser, Hash: "abc", Plan: PlanFree}, MetricAIRequests, 1)
	if err := m.Flush(context.Background()); err == nil {
		t.Fatal("expected flush error")
	}
	if m.Stats().FlushErrors != 1 {
		t.Errorf("flush errors = %d, want 1", m.Stats().FlushErrors)
	}
	store.failAdd = false
	if err := m.Flush(context.Background()); err != nil {
		t.Fatalf("retry flush: %v", err)
	}
	if len(store.deltas) != 2 {
		t.Fatalf("retry deltas = %d, want 2 restored rows", len(store.deltas))
	}
}

func TestMeterGaugeReplacesAndFlushes(t *testing.T) {
	store := &fakeUsageStore{}
	m := New(store, Options{})
	sys := SystemSubject()
	m.SetGauge(sys, MetricStorageBytes, 10)
	m.SetGauge(sys, MetricStorageBytes, 25)
	if err := m.Flush(context.Background()); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(store.gauges) != 1 || store.gauges[0].Value != 25 {
		t.Fatalf("gauges = %+v, want one value 25", store.gauges)
	}
}

func TestMeterBoundedKeys(t *testing.T) {
	store := &fakeUsageStore{}
	m := New(store, Options{MaxKeys: shardCount})
	for i := 0; i < 100; i++ {
		m.Record(Subject{Kind: SubjectUser, Hash: string(rune('a' + i%26)), Plan: PlanFree}, MetricAPIRequests, 1)
	}
	if m.Stats().Dropped == 0 {
		t.Error("expected dropped counters once the key cap was reached")
	}
}

func TestQuotaReservePassesCapsAndSkipsUnlimited(t *testing.T) {
	store := &fakeUsageStore{allow: true}
	q := NewQuota(store).WithClock(func() time.Time {
		return time.Date(2026, 12, 18, 23, 59, 0, 0, time.UTC)
	})
	ok, err := q.Reserve(context.Background(), Subject{Kind: SubjectUser, Hash: "u1", Plan: PlanFree}, MetricAIRequests, 5, 100, 800)
	if err != nil || !ok {
		t.Fatalf("reserve: ok=%v err=%v", ok, err)
	}
	if len(store.reserves) != 1 {
		t.Fatalf("reserves = %d, want 1", len(store.reserves))
	}
	got := store.reserves[0]
	if got.Day != "2026-12-18" || got.Month != "2026-12" || got.DailyCap != 5 || got.MonthlyCap != 100 || got.GlobalDailyCap != 800 {
		t.Errorf("reservation = %+v", got)
	}
	if ok, err := q.Reserve(context.Background(), Subject{Kind: SubjectUser, Hash: "u1"}, MetricExpensiveOps, 0, 0, 0); err != nil || !ok {
		t.Fatalf("unlimited reserve: ok=%v err=%v", ok, err)
	}
	if len(store.reserves) != 1 {
		t.Errorf("unlimited reserve wrote to store")
	}
}

func TestQuotaResetUsesNewDayAndMonthKeys(t *testing.T) {
	store := &fakeUsageStore{allow: true}
	now := time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC)
	q := NewQuota(store).WithClock(func() time.Time { return now })
	sub := Subject{Kind: SubjectUser, Hash: "u1", Plan: PlanFree}
	for i := 0; i < 2; i++ {
		if ok, err := q.Reserve(context.Background(), sub, MetricAIRequests, 5, 100, 800); err != nil || !ok {
			t.Fatalf("reserve %d: ok=%v err=%v", i, ok, err)
		}
	}
	if len(store.reserves) != 2 {
		t.Fatalf("reserves = %d, want 2", len(store.reserves))
	}
	if store.reserves[0].Day != "2026-12-31" || store.reserves[0].Month != "2026-12" {
		t.Errorf("first period = %s/%s", store.reserves[0].Day, store.reserves[0].Month)
	}
	now = time.Date(2027, 1, 1, 0, 0, 1, 0, time.UTC)
	if ok, err := q.Reserve(context.Background(), sub, MetricAIRequests, 5, 100, 800); err != nil || !ok {
		t.Fatalf("new year reserve: ok=%v err=%v", ok, err)
	}
	last := store.reserves[len(store.reserves)-1]
	if last.Day != "2027-01-01" || last.Month != "2027-01" {
		t.Errorf("reset period = %s/%s", last.Day, last.Month)
	}
}

func TestHashIDIsStableAndKeyed(t *testing.T) {
	a := HashID([]byte("secret"), SubjectUser, "student-1")
	b := HashID([]byte("secret"), SubjectUser, "student-1")
	c := HashID([]byte("other"), SubjectUser, "student-1")
	d := HashID([]byte("secret"), SubjectAnonymous, "student-1")
	if a != b || a == c || a == d || len(a) != 32 {
		t.Errorf("hash stability/keying failed: %q %q %q %q", a, b, c, d)
	}
}
