package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/metering"
	"github.com/chuma-beep/mathua/internal/storage"
)

func meteringTestServer(t *testing.T, store *storage.SQLiteStore, meter *metering.Meter, quota *metering.Quota, opts ...Option) (*Server, *http.ServeMux, storage.Repository, *auth.AuthService) {
	t.Helper()
	d, _ := concepts.Build([]concepts.Concept{
		{ID: "a", Label: "A", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})
	authSvc := auth.New(store)
	all := append([]Option{WithMetering(meter, quota)}, opts...)
	s := New(engine.New(store, d, reg, nil, nil), store, authSvc, all...)
	mux := http.NewServeMux()
	s.Register(mux)
	return s, mux, store, authSvc
}

func TestMeteringAnonymousRequestRecordsSubjectAndSystem(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(store, metering.Options{FlushInterval: time.Hour})
	_, mux, _, _ := meteringTestServer(t, store, m, metering.NewQuota(store))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/health", nil)
	req.RemoteAddr = "198.51.100.7:12345"
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("health = %d", rec.Code)
	}
	if err := m.Flush(context.Background()); err != nil {
		t.Fatalf("flush: %v", err)
	}
	rows, err := store.UsageTotals(context.Background(), time.Now().UTC().Format("2006-01-02"), time.Now().UTC().Format("2006-01-02"))
	if err != nil {
		t.Fatalf("totals: %v", err)
	}
	var anonymous, system int64
	for _, r := range rows {
		if r.Metric != metering.MetricAPIRequests {
			continue
		}
		switch r.SubjectKind {
		case storage.UsageSubjectAnonymous:
			anonymous += r.Value
		case storage.UsageSubjectSystem:
			system += r.Value
		}
	}
	if anonymous != 1 || system != 1 {
		t.Errorf("anonymous=%d system=%d, want 1 each; rows=%+v", anonymous, system, rows)
	}
}

func TestMeteringAuthenticatedUsesPlanAndAccount(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(store, metering.Options{FlushInterval: time.Hour})
	_, mux, repo, authSvc := meteringTestServer(t, store, m, metering.NewQuota(store))
	user, err := repo.CreateUser("Ada", "ada-meter-"+time.Now().Format("150405.000000"), "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	tok, err := authSvc.IssueSessionToken(user.ID)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	now := time.Now().UTC()
	if _, err := repo.(storage.EntitlementStore).SetEntitlement(storage.EntitlementRecord{
		StudentID: user.ID, Plan: "premium", Status: "active", ValidUntil: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("set entitlement: %v", err)
	}
	req := httptest.NewRequest("GET", "/api/entitlements", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("entitlements = %d %s", rec.Code, rec.Body.String())
	}
	if err := m.Flush(context.Background()); err != nil {
		t.Fatalf("flush: %v", err)
	}
	today := now.Format("2006-01-02")
	rows, _ := store.UsageTotals(context.Background(), today, today)
	var found bool
	for _, r := range rows {
		if r.Metric == metering.MetricAPIRequests && r.SubjectKind == storage.UsageSubjectUser && r.Plan == metering.PlanPlus && r.Value == 1 {
			found = true
		}
	}
	if !found {
		t.Errorf("no plus user usage row found: %+v", rows)
	}
}

func TestQuotaPolicyFreeVsPlusAndEnforcement(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(store, metering.Options{FlushInterval: time.Hour})
	q := metering.NewQuota(store)
	s, _, repo, authSvc := meteringTestServer(t, store, m, q, WithResourcePolicy(func(ent entitlements.Entitlement) entitlements.ResourceLimits {
		if ent.Premium {
			return entitlements.ResourceLimits{AIRequestsDaily: 3, AIRequestsMonthly: 5}
		}
		return entitlements.ResourceLimits{AIRequestsDaily: 1, AIRequestsMonthly: 1}
	}))
	freeLimits := s.limitsFor(entitlements.NewResolver().Resolve(nil))
	plusLimits := s.limitsFor(entitlements.OwnerGrant())
	if freeLimits.AIRequestsDaily >= plusLimits.AIRequestsDaily {
		t.Errorf("free limit %d must be lower than plus limit %d", freeLimits.AIRequestsDaily, plusLimits.AIRequestsDaily)
	}
	user, _ := repo.CreateUser("Quota", "quota-user-"+time.Now().Format("150405.000000"), "hash")
	tok, _ := authSvc.IssueSessionToken(user.ID)
	req := httptest.NewRequest("POST", "/api/ai/assistant", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	ctx := context.WithValue(req.Context(), authStudentKey{}, user.ID)
	ctx = context.WithValue(ctx, authGuestKey{}, false)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	if !s.reserveQuota(rec, req, metering.MetricAIRequests) {
		t.Fatalf("first quota should pass: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	if s.reserveQuota(rec, req, metering.MetricAIRequests) {
		t.Fatal("second quota should be denied by daily cap 1")
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("denied code = %d, want 429", rec.Code)
	}
}

func TestMeteringFailureDoesNotFailRequest(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(&failingUsageStore{}, metering.Options{FlushInterval: time.Hour})
	_, mux, _, _ := meteringTestServer(t, store, m, metering.NewQuota(store))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health failed when meter store is down: %d", rec.Code)
	}
	if err := m.Flush(context.Background()); err == nil {
		t.Fatal("expected flush error from failing store")
	}
}

type failingUsageStore struct{}

func (failingUsageStore) AddUsage(context.Context, []storage.UsageDelta) error {
	return errors.New("down")
}
func (failingUsageStore) SetGauges(context.Context, []storage.UsageGauge) error {
	return errors.New("down")
}
func (failingUsageStore) ReserveUsage(context.Context, storage.UsageReservation) (bool, error) {
	return false, errors.New("down")
}
func (failingUsageStore) UsageTotals(context.Context, string, string) ([]storage.UsageTotal, error) {
	return nil, nil
}
func (failingUsageStore) UsageDaily(context.Context, string, string) ([]storage.UsageDayPoint, error) {
	return nil, nil
}
func (failingUsageStore) UsageMonthlyTotals(context.Context, string) ([]storage.UsageTotal, error) {
	return nil, nil
}
func (failingUsageStore) LatestGauges(context.Context, string) ([]storage.UsageGaugeValue, error) {
	return nil, nil
}

func TestGuestRateLimitKeyUsesIPNotMintableGuestID(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/health", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	ctx := context.WithValue(req.Context(), authStudentKey{}, "guest-row-id")
	ctx = context.WithValue(ctx, authGuestKey{}, true)
	req = req.WithContext(ctx)
	if got := requestIdentityKey(req, ""); got != "ip:203.0.113.5" {
		t.Errorf("guest rate key = %q, want IP bucket", got)
	}
	ctx = context.WithValue(req.Context(), authGuestKey{}, false)
	req = req.WithContext(ctx)
	if got := requestIdentityKey(req, ""); got != "student:guest-row-id" {
		t.Errorf("registered rate key = %q, want student bucket", got)
	}
}

func TestAbuseTrackerFlagsAtThresholdAndResets(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	a := &abuseTracker{entries: map[string]abuseEntry{}, maxKeys: 10, threshold: 3, window: time.Minute, now: func() time.Time { return now }}
	for i := 0; i < 2; i++ {
		if a.Observe("ip:1") {
			t.Fatalf("flagged early at %d", i+1)
		}
	}
	if !a.Observe("ip:1") {
		t.Fatal("did not flag at threshold")
	}
	if a.Flagged() != 1 {
		t.Errorf("flagged = %d, want 1", a.Flagged())
	}
	now = now.Add(2 * time.Minute)
	if a.Observe("ip:1") {
		t.Error("window did not reset")
	}
}

type fakeAICompleter struct {
	res   ai.Result
	err   error
	calls int
}

func (f *fakeAICompleter) Complete(context.Context, ai.DataClass, ai.Request) (ai.Result, error) {
	f.calls++
	return f.res, f.err
}

func TestAITokenCeilingReservesReconcilesAndReleases(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(store, metering.Options{FlushInterval: time.Hour})
	q := metering.NewQuota(store)
	s, _, repo, authSvc := meteringTestServer(t, store, m, q, WithResourcePolicy(func(ent entitlements.Entitlement) entitlements.ResourceLimits {
		return entitlements.ResourceLimits{AITokensDaily: 700}
	}))
	user, _ := repo.CreateUser("Tokens", "token-user-"+time.Now().Format("150405.000000"), "hash")
	tok, _ := authSvc.IssueSessionToken(user.ID)
	req := httptest.NewRequest("POST", "/api/ai/assistant", strings.NewReader(`{"message":"hi"}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	ctx := context.WithValue(req.Context(), authStudentKey{}, user.ID)
	ctx = context.WithValue(ctx, authGuestKey{}, false)
	req = req.WithContext(ctx)
	aiReq := ai.Request{Messages: []ai.Message{{Role: ai.RoleUser, Content: "hi"}}, MaxTokens: 100}
	// Failed provider call releases the reserved estimate.
	failing := &fakeAICompleter{err: errors.New("provider down")}
	rec := httptest.NewRecorder()
	if _, err, handled := s.completeAI(rec, req, failing, false, aiReq); err == nil || handled {
		t.Fatalf("failing call: err=%v handled=%v", err, handled)
	}
	day := time.Now().UTC().Format("2006-01-02")
	rows, _ := store.UsageTotals(context.Background(), day, day)
	var used int64
	for _, r := range rows {
		if r.Metric == metering.MetricAITokens && r.SubjectKind == storage.UsageSubjectSystem {
			used = r.Value
		}
	}
	if used != 0 {
		t.Fatalf("failed call left %d token units reserved", used)
	}
	okComp := &fakeAICompleter{res: ai.Result{Response: ai.Response{PromptTokens: 100, OutputTokens: 50}}}
	for i := 0; i < 3; i++ {
		rec = httptest.NewRecorder()
		if _, err, handled := s.completeAI(rec, req, okComp, false, aiReq); err != nil || handled {
			t.Fatalf("call %d: err=%v handled=%v", i+1, err, handled)
		}
	}
	rows, _ = store.UsageTotals(context.Background(), day, day)
	used = 0
	for _, r := range rows {
		if r.Metric == metering.MetricAITokens && r.SubjectKind == storage.UsageSubjectSystem {
			used = r.Value
		}
	}
	if used != 450 {
		t.Fatalf("reconciled token usage = %d, want 450", used)
	}
	rec = httptest.NewRecorder()
	if _, _, handled := s.completeAI(rec, req, okComp, false, aiReq); !handled {
		t.Fatal("fourth call was not denied by token ceiling")
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("denied token call code = %d, want 429", rec.Code)
	}
}

func TestSharedAIQuotaCoversRoutedAndCourseMapPaths(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(store, metering.Options{FlushInterval: time.Hour})
	q := metering.NewQuota(store)
	s, _, repo, authSvc := meteringTestServer(t, store, m, q, WithResourcePolicy(func(ent entitlements.Entitlement) entitlements.ResourceLimits {
		return entitlements.ResourceLimits{AITokensDaily: 700, CourseAIMapsDaily: 1, CourseAIMapsMonthly: 1}
	}))
	user, _ := repo.CreateUser("Routed", "routed-user-"+time.Now().Format("150405.000000"), "hash")
	tok, _ := authSvc.IssueSessionToken(user.ID)
	_ = tok
	ctx := context.WithValue(context.Background(), authStudentKey{}, user.ID)
	comp := &fakeAICompleter{res: ai.Result{Response: ai.Response{PromptTokens: 100, OutputTokens: 50}}}
	aiReq := ai.Request{Messages: []ai.Message{{Role: ai.RoleUser, Content: "hi"}}, MaxTokens: 100}
	for i := 0; i < 2; i++ {
		if _, err := s.callSharedAIForStudent(ctx, user.ID, comp, aiReq); err != nil {
			t.Fatalf("routed shared call %d: %v", i+1, err)
		}
	}
	if comp.calls != 2 {
		t.Fatalf("completer calls = %d, want 2", comp.calls)
	}
	if ok, err := s.reserveQuotaForStudent(ctx, user.ID, metering.MetricCourseAIMaps); err != nil || !ok {
		t.Fatalf("first course map quota: ok=%v err=%v", ok, err)
	}
	if ok, err := s.reserveQuotaForStudent(ctx, user.ID, metering.MetricCourseAIMaps); err != nil || ok {
		t.Fatalf("second course map quota: ok=%v err=%v, want denial", ok, err)
	}
}

func TestAdminInfrastructureReportEmptyArrays(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	server := New(nil, store, nil)
	rec := httptest.NewRecorder()
	server.handleAdminInfrastructure(rec, httptest.NewRequest("GET", "/api/admin/infrastructure?range=30d", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("report = %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Usage struct {
			Totals  json.RawMessage `json:"totals"`
			Daily   json.RawMessage `json:"daily"`
			Monthly json.RawMessage `json:"monthly"`
			Gauges  json.RawMessage `json:"gauges"`
		} `json:"usage"`
		Cost struct {
			Actual struct {
				Records json.RawMessage `json:"records"`
			} `json:"actual_provider_reported"`
		} `json:"cost"`
		Imported json.RawMessage `json:"imported_usage_samples"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	for name, raw := range map[string]json.RawMessage{
		"usage.totals":                  body.Usage.Totals,
		"usage.daily":                   body.Usage.Daily,
		"usage.monthly":                 body.Usage.Monthly,
		"usage.gauges":                  body.Usage.Gauges,
		"cost.actual_provider_reported": body.Cost.Actual.Records,
		"imported_usage_samples":        body.Imported,
	} {
		if string(raw) != "[]" {
			t.Errorf("%s = %s, want [] not null", name, raw)
		}
	}
}

func TestAdminInfrastructureActiveDailyTrend(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	now := time.Now().UTC()
	day := now.Format("2006-01-02")
	month := now.Format("2006-01")
	ctx := context.Background()
	if err := store.AddUsage(ctx, []storage.UsageDelta{
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectUser, SubjectHash: "u1", Plan: metering.PlanFree, Metric: metering.MetricAPIRequests, Value: 2},
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectAnonymous, SubjectHash: "guest1", Metric: metering.MetricAPIRequests, Value: 1},
	}); err != nil {
		t.Fatalf("seed usage: %v", err)
	}
	server := New(nil, store, nil)
	rec := httptest.NewRecorder()
	server.handleAdminInfrastructure(rec, httptest.NewRequest("GET", "/api/admin/infrastructure?range=7d", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("report = %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Usage struct {
			ActiveDaily []storage.UsageDayActive `json:"active_daily"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Usage.ActiveDaily) != 7 {
		t.Fatalf("active_daily points = %d, want 7: %+v", len(body.Usage.ActiveDaily), body.Usage.ActiveDaily)
	}
	last := body.Usage.ActiveDaily[len(body.Usage.ActiveDaily)-1]
	if last.Day != day || last.Registered != 1 || last.Anonymous != 1 || last.Active != 2 {
		t.Errorf("last active point = %+v", last)
	}
	if body.Usage.ActiveDaily[0].Active != 0 {
		t.Errorf("first active point = %+v, want 0 active", body.Usage.ActiveDaily[0])
	}
}

func TestAdminInfrastructureReportAndImport(t *testing.T) {
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	m := metering.New(store, metering.Options{FlushInterval: time.Hour})
	s, _, _, _ := meteringTestServer(t, store, m, metering.NewQuota(store))
	ctx := context.Background()
	day := time.Now().UTC().Format("2006-01-02")
	month := time.Now().UTC().Format("2006-01")
	if err := store.AddUsage(ctx, []storage.UsageDelta{
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectUser, SubjectHash: "u1", Plan: metering.PlanFree, Metric: metering.MetricAPIRequests, Value: 10},
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectUser, SubjectHash: "u2", Plan: metering.PlanPlus, Metric: metering.MetricAPIRequests, Value: 5},
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectSystem, Metric: metering.MetricAIRequests, Value: 2},
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectSystem, Metric: metering.MetricAIPromptTokens, Value: 1000},
		{Day: day, Month: month, SubjectKind: storage.UsageSubjectSystem, Metric: metering.MetricAIOutputTokens, Value: 500},
	}); err != nil {
		t.Fatalf("seed usage: %v", err)
	}
	rec := httptest.NewRecorder()
	s.handleAdminInfrastructure(rec, httptest.NewRequest("GET", "/api/admin/infrastructure?range=30d", nil))
	if rec.Code != 200 {
		t.Fatalf("report = %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	labels, _ := body["labels"].(map[string]any)
	if labels == nil || labels["estimated"] == nil || labels["actual_provider_reported"] == nil || labels["allocated_per_user"] == nil {
		t.Errorf("report must label actual, estimated and allocated cost: %v", labels)
	}
	costBody, _ := body["cost"].(map[string]any)
	if costBody == nil || costBody["estimated_monthly"] == nil {
		t.Errorf("missing estimated cost: %v", costBody)
	}
	// Import one actual billing record and confirm the report reflects it.
	importBody := `{"provider":"fly","period_start":"` + day + `","period_end":"` + day + `","currency":"USD","amount_minor":1234,"category":"compute","source":"test invoice"}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/admin/infrastructure/billing", strings.NewReader(importBody))
	req.Header.Set("Content-Type", "application/json")
	s.handleAdminInfrastructureBilling(rec, req)
	if rec.Code != 200 {
		t.Fatalf("import billing = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.handleAdminInfrastructure(rec, httptest.NewRequest("GET", "/api/admin/infrastructure?range=30d", nil))
	var after map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &after)
	costAfter, _ := after["cost"].(map[string]any)
	actual, _ := costAfter["actual_provider_reported"].(map[string]any)
	if actual == nil || actual["amount_minor"].(float64) != 1234 {
		t.Errorf("actual billing not reflected: %v", actual)
	}
}
