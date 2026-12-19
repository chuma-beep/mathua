package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Usage subject kinds. A subject is a stable pseudonymous identity: a
// registered account, an anonymous browser session, or the system total.
const (
	UsageSubjectUser      = "user"
	UsageSubjectAnonymous = "anonymous"
	UsageSubjectSystem    = "system"
)

// UsageDelta is one additive counter increment. Day is YYYY-MM-DD and Month is
// YYYY-MM. Both are supplied by the caller so the metering package and the
// storage layer share one UTC clock decision.
type UsageDelta struct {
	Day         string
	Month       string
	SubjectKind string
	SubjectHash string
	Plan        string
	Metric      string
	Value       int64
}

// UsageGauge is a point-in-time value such as storage bytes. Writing a gauge
// replaces the previous value for that subject, plan and metric on that day.
type UsageGauge struct {
	Day         string
	SubjectKind string
	SubjectHash string
	Plan        string
	Metric      string
	Value       int64
}

// UsageReservation is an atomic quota check and increment. The subject daily
// and monthly rows and the system totals are written in one transaction. Any
// cap above zero is enforced on the post-increment value; a zero or negative
// cap means unlimited.
type UsageReservation struct {
	Day            string
	Month          string
	SubjectKind    string
	SubjectHash    string
	Plan           string
	Metric         string
	DailyCap       int64
	MonthlyCap     int64
	GlobalDailyCap int64
	Delta          int64
}

// UsageTotal is one grouped aggregate for the admin reporting endpoint.
type UsageTotal struct {
	Metric      string
	Plan        string
	SubjectKind string
	Value       int64
	Subjects    int64
}

// UsageDayPoint is one daily series point.
type UsageDayPoint struct {
	Day    string
	Metric string
	Plan   string
	Value  int64
}

// UsageGaugeValue is one latest gauge aggregate.
type UsageGaugeValue struct {
	Metric      string
	Plan        string
	SubjectKind string
	Value       int64
}

// UsageDayActive is the distinct active learner count for one UTC day. It is
// derived from usage rows, not stored separately, so it covers the same
// metered actions as the rest of the report.
type UsageDayActive struct {
	Day        string `json:"day"`
	Registered int64  `json:"registered"`
	Anonymous  int64  `json:"anonymous"`
	Active     int64  `json:"active"`
}

// InfraUsageSample is a provider-reported usage sample imported by an
// operator. It is deliberately separate from app-measured usage: a dashboard
// must not present an import as an app measurement.
type InfraUsageSample struct {
	ID          int64
	Provider    string
	Resource    string
	Metric      string
	PeriodStart string
	PeriodEnd   string
	Value       float64
	Unit        string
	Source      string
	RecordHash  string
	ImportedAt  time.Time
}

// InfraBillingRecord is an imported provider invoice or cost record.
type InfraBillingRecord struct {
	ID          int64
	Provider    string
	PeriodStart string
	PeriodEnd   string
	Currency    string
	AmountMinor int64
	Category    string
	Source      string
	Note        string
	ImportedBy  string
	RecordHash  string
	ImportedAt  time.Time
}

// UsageStore is the metering persistence boundary. It is separate from
// Repository so minimal test doubles keep compiling and a store without
// metering simply degrades to no metering.
type UsageStore interface {
	AddUsage(ctx context.Context, deltas []UsageDelta) error
	SetGauges(ctx context.Context, gauges []UsageGauge) error
	ReserveUsage(ctx context.Context, req UsageReservation) (allowed bool, err error)
	UsageTotals(ctx context.Context, fromDay, toDay string) ([]UsageTotal, error)
	UsageDaily(ctx context.Context, fromDay, toDay string) ([]UsageDayPoint, error)
	UsageMonthlyTotals(ctx context.Context, month string) ([]UsageTotal, error)
	LatestGauges(ctx context.Context, day string) ([]UsageGaugeValue, error)
}

// InfraBillingStore stores imported provider usage and billing records.
type InfraBillingStore interface {
	RecordInfraUsageSample(ctx context.Context, sample InfraUsageSample) (bool, error)
	RecordInfraBillingRecord(ctx context.Context, rec InfraBillingRecord) (bool, error)
	ListInfraUsageSamples(ctx context.Context, fromPeriod, toPeriod string) ([]InfraUsageSample, error)
	ListInfraBillingRecords(ctx context.Context, fromPeriod, toPeriod string) ([]InfraBillingRecord, error)
}

// ActiveUsageStore reports distinct daily learners for the growth charts. It
// is optional so minimal usage fakes keep compiling.
type ActiveUsageStore interface {
	UsageDayActive(ctx context.Context, fromDay, toDay string) ([]UsageDayActive, error)
}

type usageAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) usage() usageAccess {
	return usageAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) usage() usageAccess {
	return usageAccess{db: s.db, rebind: rebindDollars}
}

var _ UsageStore = (*SQLiteStore)(nil)
var _ UsageStore = (*PostgresStore)(nil)
var _ InfraBillingStore = (*SQLiteStore)(nil)
var _ InfraBillingStore = (*PostgresStore)(nil)
var _ ActiveUsageStore = (*SQLiteStore)(nil)
var _ ActiveUsageStore = (*PostgresStore)(nil)

func normalizeUsageDelta(d UsageDelta) UsageDelta {
	d.Day = strings.TrimSpace(d.Day)
	d.Month = strings.TrimSpace(d.Month)
	d.SubjectKind = strings.TrimSpace(d.SubjectKind)
	d.SubjectHash = strings.TrimSpace(d.SubjectHash)
	d.Plan = strings.TrimSpace(d.Plan)
	d.Metric = strings.TrimSpace(d.Metric)
	if d.SubjectKind == "" {
		d.SubjectKind = UsageSubjectSystem
	}
	if d.Plan == "" {
		if d.SubjectKind == UsageSubjectSystem {
			d.Plan = "system"
		} else {
			d.Plan = "free"
		}
	}
	if d.Value == 0 {
		d.Value = 1
	}
	return d
}

func normalizeUsageGauge(g UsageGauge) UsageGauge {
	g.Day = strings.TrimSpace(g.Day)
	g.SubjectKind = strings.TrimSpace(g.SubjectKind)
	g.SubjectHash = strings.TrimSpace(g.SubjectHash)
	g.Plan = strings.TrimSpace(g.Plan)
	g.Metric = strings.TrimSpace(g.Metric)
	if g.SubjectKind == "" {
		g.SubjectKind = UsageSubjectSystem
	}
	if g.Plan == "" {
		if g.SubjectKind == UsageSubjectSystem {
			g.Plan = "system"
		} else {
			g.Plan = "free"
		}
	}
	return g
}

func (a usageAccess) addUsage(ctx context.Context, deltas []UsageDelta) error {
	if len(deltas) == 0 {
		return nil
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("usage: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Unix()
	for _, raw := range deltas {
		d := normalizeUsageDelta(raw)
		if d.Day != "" {
			if _, err := tx.ExecContext(ctx, a.rebind(`
				INSERT INTO usage_daily (day, subject_kind, subject_hash, plan, metric, value, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (day, subject_kind, subject_hash, plan, metric)
				DO UPDATE SET value = usage_daily.value + excluded.value, updated_at = excluded.updated_at
			`), d.Day, d.SubjectKind, d.SubjectHash, d.Plan, d.Metric, d.Value, now); err != nil {
				return fmt.Errorf("usage: daily upsert: %w", err)
			}
		}
		if d.Month != "" {
			if _, err := tx.ExecContext(ctx, a.rebind(`
				INSERT INTO usage_monthly (month, subject_kind, subject_hash, plan, metric, value, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (month, subject_kind, subject_hash, plan, metric)
				DO UPDATE SET value = usage_monthly.value + excluded.value, updated_at = excluded.updated_at
			`), d.Month, d.SubjectKind, d.SubjectHash, d.Plan, d.Metric, d.Value, now); err != nil {
				return fmt.Errorf("usage: monthly upsert: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("usage: commit: %w", err)
	}
	return nil
}

func (a usageAccess) setGauges(ctx context.Context, gauges []UsageGauge) error {
	if len(gauges) == 0 {
		return nil
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("usage gauge: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Unix()
	for _, raw := range gauges {
		g := normalizeUsageGauge(raw)
		if g.Day == "" || g.Metric == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, a.rebind(`
			INSERT INTO usage_gauges (day, subject_kind, subject_hash, plan, metric, value, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (day, subject_kind, subject_hash, plan, metric)
			DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
		`), g.Day, g.SubjectKind, g.SubjectHash, g.Plan, g.Metric, g.Value, now); err != nil {
			return fmt.Errorf("usage gauge: upsert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("usage gauge: commit: %w", err)
	}
	return nil
}

func (a usageAccess) addCapped(ctx context.Context, tx *sql.Tx, table, periodCol, period, kind, hash, plan, metric string, delta, cap int64, now int64) (bool, error) {
	if delta <= 0 {
		delta = 1
	}
	query := fmt.Sprintf(`
		INSERT INTO %s (%s, subject_kind, subject_hash, plan, metric, value, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (%s, subject_kind, subject_hash, plan, metric)
		DO UPDATE SET value = %s.value + excluded.value, updated_at = excluded.updated_at
	`, table, periodCol, periodCol, table)
	args := []any{period, kind, hash, plan, metric, delta, now}
	if cap > 0 {
		query += fmt.Sprintf(" WHERE %s.value + excluded.value <= ?", table)
		args = append(args, cap)
	}
	res, err := tx.ExecContext(ctx, a.rebind(query), args...)
	if err != nil {
		return false, fmt.Errorf("usage reserve %s: %w", table, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("usage reserve rows: %w", err)
	}
	return n > 0, nil
}

func (a usageAccess) reserve(ctx context.Context, req UsageReservation) (bool, error) {
	if strings.TrimSpace(req.Metric) == "" {
		return false, errors.New("usage: reservation metric is required")
	}
	if req.Day == "" || req.Month == "" {
		return false, errors.New("usage: reservation period is required")
	}
	if req.SubjectKind == "" {
		req.SubjectKind = UsageSubjectAnonymous
	}
	if req.Plan == "" {
		req.Plan = "free"
	}
	if req.Delta <= 0 {
		req.Delta = 1
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("usage reserve: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Unix()
	checks := []struct {
		table, periodCol, period string
		kind, hash, plan         string
		cap                      int64
	}{
		{"usage_daily", "day", req.Day, req.SubjectKind, req.SubjectHash, req.Plan, req.DailyCap},
		{"usage_monthly", "month", req.Month, req.SubjectKind, req.SubjectHash, req.Plan, req.MonthlyCap},
		{"usage_daily", "day", req.Day, UsageSubjectSystem, "", "system", req.GlobalDailyCap},
		{"usage_monthly", "month", req.Month, UsageSubjectSystem, "", "system", 0},
	}
	for _, c := range checks {
		ok, err := a.addCapped(ctx, tx, c.table, c.periodCol, c.period, c.kind, c.hash, c.plan, req.Metric, req.Delta, c.cap, now)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("usage reserve: commit: %w", err)
	}
	return true, nil
}

func (a usageAccess) totals(ctx context.Context, table, periodCol, period string, from, to string) ([]UsageTotal, error) {
	var (
		query string
		args  []any
	)
	if from == "" && to == "" && period != "" {
		query = fmt.Sprintf(`
			SELECT metric, plan, subject_kind, COALESCE(SUM(value), 0),
			       COUNT(DISTINCT CASE WHEN value > 0 AND subject_hash <> '' THEN subject_hash END)
			FROM %s WHERE %s = ? GROUP BY metric, plan, subject_kind
			ORDER BY metric, plan, subject_kind
		`, table, periodCol)
		args = []any{period}
	} else {
		query = fmt.Sprintf(`
			SELECT metric, plan, subject_kind, COALESCE(SUM(value), 0),
			       COUNT(DISTINCT CASE WHEN value > 0 AND subject_hash <> '' THEN subject_hash END)
			FROM %s WHERE %s >= ? AND %s <= ? GROUP BY metric, plan, subject_kind
			ORDER BY metric, plan, subject_kind
		`, table, periodCol, periodCol)
		args = []any{from, to}
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(query), args...)
	if err != nil {
		return nil, fmt.Errorf("usage totals: %w", err)
	}
	defer rows.Close()
	var out []UsageTotal
	for rows.Next() {
		var t UsageTotal
		if err := rows.Scan(&t.Metric, &t.Plan, &t.SubjectKind, &t.Value, &t.Subjects); err != nil {
			return nil, fmt.Errorf("usage totals scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usage totals rows: %w", err)
	}
	return out, nil
}

func (a usageAccess) daily(ctx context.Context, fromDay, toDay string) ([]UsageDayPoint, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT day, metric, plan, COALESCE(SUM(value), 0)
		FROM usage_daily WHERE day >= ? AND day <= ?
		GROUP BY day, metric, plan ORDER BY day, metric, plan
	`), fromDay, toDay)
	if err != nil {
		return nil, fmt.Errorf("usage daily: %w", err)
	}
	defer rows.Close()
	var out []UsageDayPoint
	for rows.Next() {
		var p UsageDayPoint
		if err := rows.Scan(&p.Day, &p.Metric, &p.Plan, &p.Value); err != nil {
			return nil, fmt.Errorf("usage daily scan: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usage daily rows: %w", err)
	}
	return out, nil
}

func (a usageAccess) usageDayActive(ctx context.Context, fromDay, toDay string) ([]UsageDayActive, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT day, subject_kind, COUNT(DISTINCT subject_hash)
		FROM usage_daily
		WHERE day >= ? AND day <= ?
		  AND subject_hash <> ''
		  AND subject_kind IN (?, ?)
		GROUP BY day, subject_kind
		ORDER BY day
	`), fromDay, toDay, UsageSubjectUser, UsageSubjectAnonymous)
	if err != nil {
		return nil, fmt.Errorf("usage active daily: %w", err)
	}
	defer rows.Close()
	byDay := make(map[string]*UsageDayActive)
	for rows.Next() {
		var day, kind string
		var count int64
		if err := rows.Scan(&day, &kind, &count); err != nil {
			return nil, fmt.Errorf("usage active daily scan: %w", err)
		}
		row := byDay[day]
		if row == nil {
			row = &UsageDayActive{Day: day}
			byDay[day] = row
		}
		switch kind {
		case UsageSubjectUser:
			row.Registered += count
		case UsageSubjectAnonymous:
			row.Anonymous += count
		}
		row.Active = row.Registered + row.Anonymous
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usage active daily rows: %w", err)
	}
	days := make([]string, 0, len(byDay))
	for day := range byDay {
		days = append(days, day)
	}
	sort.Strings(days)
	out := make([]UsageDayActive, 0, len(days))
	for _, day := range days {
		out = append(out, *byDay[day])
	}
	return out, nil
}

func (a usageAccess) latestGauges(ctx context.Context, day string) ([]UsageGaugeValue, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT metric, plan, subject_kind, COALESCE(SUM(value), 0)
		FROM usage_gauges WHERE day = ? GROUP BY metric, plan, subject_kind
		ORDER BY metric, plan, subject_kind
	`), day)
	if err != nil {
		return nil, fmt.Errorf("usage gauges: %w", err)
	}
	defer rows.Close()
	var out []UsageGaugeValue
	for rows.Next() {
		var g UsageGaugeValue
		if err := rows.Scan(&g.Metric, &g.Plan, &g.SubjectKind, &g.Value); err != nil {
			return nil, fmt.Errorf("usage gauges scan: %w", err)
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("usage gauges rows: %w", err)
	}
	return out, nil
}

func hashInfraRecord(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

func (a usageAccess) recordInfraUsageSample(ctx context.Context, sample InfraUsageSample) (bool, error) {
	sample.Provider = strings.ToLower(strings.TrimSpace(sample.Provider))
	sample.Resource = strings.TrimSpace(sample.Resource)
	sample.Metric = strings.TrimSpace(sample.Metric)
	sample.PeriodStart = strings.TrimSpace(sample.PeriodStart)
	sample.PeriodEnd = strings.TrimSpace(sample.PeriodEnd)
	sample.Unit = strings.TrimSpace(sample.Unit)
	sample.Source = strings.TrimSpace(sample.Source)
	if sample.Provider == "" || sample.Resource == "" || sample.Metric == "" || sample.PeriodStart == "" || sample.PeriodEnd == "" {
		return false, errors.New("infra usage: provider, resource, metric and period are required")
	}
	if sample.RecordHash == "" {
		sample.RecordHash = hashInfraRecord(sample.Provider, sample.Resource, sample.Metric, sample.PeriodStart, sample.PeriodEnd, sample.Unit, sample.Source, fmt.Sprintf("%.6f", sample.Value))
	}
	now := time.Now().UTC().Unix()
	res, err := a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO infra_usage_samples
			(provider, resource, metric, period_start, period_end, value, unit, source, record_hash, imported_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (record_hash) DO NOTHING
	`), sample.Provider, sample.Resource, sample.Metric, sample.PeriodStart, sample.PeriodEnd, sample.Value, sample.Unit, sample.Source, sample.RecordHash, now)
	if err != nil {
		return false, fmt.Errorf("infra usage: insert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (a usageAccess) recordInfraBilling(ctx context.Context, rec InfraBillingRecord) (bool, error) {
	rec.Provider = strings.ToLower(strings.TrimSpace(rec.Provider))
	rec.PeriodStart = strings.TrimSpace(rec.PeriodStart)
	rec.PeriodEnd = strings.TrimSpace(rec.PeriodEnd)
	rec.Currency = strings.ToUpper(strings.TrimSpace(rec.Currency))
	if rec.Currency == "" {
		rec.Currency = "USD"
	}
	rec.Category = strings.TrimSpace(rec.Category)
	rec.Source = strings.TrimSpace(rec.Source)
	rec.Note = strings.TrimSpace(rec.Note)
	rec.ImportedBy = strings.TrimSpace(rec.ImportedBy)
	if rec.Provider == "" || rec.PeriodStart == "" || rec.PeriodEnd == "" {
		return false, errors.New("infra billing: provider and period are required")
	}
	if rec.RecordHash == "" {
		rec.RecordHash = hashInfraRecord(rec.Provider, rec.PeriodStart, rec.PeriodEnd, rec.Currency, fmt.Sprintf("%d", rec.AmountMinor), rec.Category, rec.Source, rec.Note)
	}
	now := time.Now().UTC().Unix()
	res, err := a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO infra_billing_records
			(provider, period_start, period_end, currency, amount_minor, category, source, note, imported_by, record_hash, imported_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (record_hash) DO NOTHING
	`), rec.Provider, rec.PeriodStart, rec.PeriodEnd, rec.Currency, rec.AmountMinor, rec.Category, rec.Source, rec.Note, rec.ImportedBy, rec.RecordHash, now)
	if err != nil {
		return false, fmt.Errorf("infra billing: insert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (a usageAccess) listInfraUsage(ctx context.Context, fromPeriod, toPeriod string) ([]InfraUsageSample, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, provider, resource, metric, period_start, period_end, value, unit, source, record_hash, imported_at
		FROM infra_usage_samples
		WHERE period_start >= ? AND period_end <= ?
		ORDER BY period_start, provider, resource, metric
	`), fromPeriod, toPeriod)
	if err != nil {
		return nil, fmt.Errorf("infra usage: list: %w", err)
	}
	defer rows.Close()
	var out []InfraUsageSample
	for rows.Next() {
		var s InfraUsageSample
		var imported int64
		if err := rows.Scan(&s.ID, &s.Provider, &s.Resource, &s.Metric, &s.PeriodStart, &s.PeriodEnd, &s.Value, &s.Unit, &s.Source, &s.RecordHash, &imported); err != nil {
			return nil, fmt.Errorf("infra usage: scan: %w", err)
		}
		s.ImportedAt = time.Unix(imported, 0).UTC()
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("infra usage: rows: %w", err)
	}
	return out, nil
}

func (a usageAccess) listInfraBilling(ctx context.Context, fromPeriod, toPeriod string) ([]InfraBillingRecord, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, provider, period_start, period_end, currency, amount_minor, category, source, note, imported_by, record_hash, imported_at
		FROM infra_billing_records
		WHERE period_start >= ? AND period_end <= ?
		ORDER BY period_start, provider
	`), fromPeriod, toPeriod)
	if err != nil {
		return nil, fmt.Errorf("infra billing: list: %w", err)
	}
	defer rows.Close()
	var out []InfraBillingRecord
	for rows.Next() {
		var r InfraBillingRecord
		var imported int64
		if err := rows.Scan(&r.ID, &r.Provider, &r.PeriodStart, &r.PeriodEnd, &r.Currency, &r.AmountMinor, &r.Category, &r.Source, &r.Note, &r.ImportedBy, &r.RecordHash, &imported); err != nil {
			return nil, fmt.Errorf("infra billing: scan: %w", err)
		}
		r.ImportedAt = time.Unix(imported, 0).UTC()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("infra billing: rows: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) AddUsage(ctx context.Context, deltas []UsageDelta) error {
	return s.usage().addUsage(ctx, deltas)
}
func (s *SQLiteStore) SetGauges(ctx context.Context, gauges []UsageGauge) error {
	return s.usage().setGauges(ctx, gauges)
}
func (s *SQLiteStore) ReserveUsage(ctx context.Context, req UsageReservation) (bool, error) {
	return s.usage().reserve(ctx, req)
}
func (s *SQLiteStore) UsageTotals(ctx context.Context, fromDay, toDay string) ([]UsageTotal, error) {
	return s.usage().totals(ctx, "usage_daily", "day", "", fromDay, toDay)
}
func (s *SQLiteStore) UsageDaily(ctx context.Context, fromDay, toDay string) ([]UsageDayPoint, error) {
	return s.usage().daily(ctx, fromDay, toDay)
}
func (s *SQLiteStore) UsageMonthlyTotals(ctx context.Context, month string) ([]UsageTotal, error) {
	return s.usage().totals(ctx, "usage_monthly", "month", month, "", "")
}
func (s *SQLiteStore) LatestGauges(ctx context.Context, day string) ([]UsageGaugeValue, error) {
	return s.usage().latestGauges(ctx, day)
}
func (s *SQLiteStore) UsageDayActive(ctx context.Context, fromDay, toDay string) ([]UsageDayActive, error) {
	return s.usage().usageDayActive(ctx, fromDay, toDay)
}
func (s *SQLiteStore) RecordInfraUsageSample(ctx context.Context, sample InfraUsageSample) (bool, error) {
	return s.usage().recordInfraUsageSample(ctx, sample)
}
func (s *SQLiteStore) RecordInfraBillingRecord(ctx context.Context, rec InfraBillingRecord) (bool, error) {
	return s.usage().recordInfraBilling(ctx, rec)
}
func (s *SQLiteStore) ListInfraUsageSamples(ctx context.Context, fromPeriod, toPeriod string) ([]InfraUsageSample, error) {
	return s.usage().listInfraUsage(ctx, fromPeriod, toPeriod)
}
func (s *SQLiteStore) ListInfraBillingRecords(ctx context.Context, fromPeriod, toPeriod string) ([]InfraBillingRecord, error) {
	return s.usage().listInfraBilling(ctx, fromPeriod, toPeriod)
}

func (s *PostgresStore) AddUsage(ctx context.Context, deltas []UsageDelta) error {
	return s.usage().addUsage(ctx, deltas)
}
func (s *PostgresStore) SetGauges(ctx context.Context, gauges []UsageGauge) error {
	return s.usage().setGauges(ctx, gauges)
}
func (s *PostgresStore) ReserveUsage(ctx context.Context, req UsageReservation) (bool, error) {
	return s.usage().reserve(ctx, req)
}
func (s *PostgresStore) UsageTotals(ctx context.Context, fromDay, toDay string) ([]UsageTotal, error) {
	return s.usage().totals(ctx, "usage_daily", "day", "", fromDay, toDay)
}
func (s *PostgresStore) UsageDaily(ctx context.Context, fromDay, toDay string) ([]UsageDayPoint, error) {
	return s.usage().daily(ctx, fromDay, toDay)
}
func (s *PostgresStore) UsageMonthlyTotals(ctx context.Context, month string) ([]UsageTotal, error) {
	return s.usage().totals(ctx, "usage_monthly", "month", month, "", "")
}
func (s *PostgresStore) LatestGauges(ctx context.Context, day string) ([]UsageGaugeValue, error) {
	return s.usage().latestGauges(ctx, day)
}
func (s *PostgresStore) UsageDayActive(ctx context.Context, fromDay, toDay string) ([]UsageDayActive, error) {
	return s.usage().usageDayActive(ctx, fromDay, toDay)
}
func (s *PostgresStore) RecordInfraUsageSample(ctx context.Context, sample InfraUsageSample) (bool, error) {
	return s.usage().recordInfraUsageSample(ctx, sample)
}
func (s *PostgresStore) RecordInfraBillingRecord(ctx context.Context, rec InfraBillingRecord) (bool, error) {
	return s.usage().recordInfraBilling(ctx, rec)
}
func (s *PostgresStore) ListInfraUsageSamples(ctx context.Context, fromPeriod, toPeriod string) ([]InfraUsageSample, error) {
	return s.usage().listInfraUsage(ctx, fromPeriod, toPeriod)
}
func (s *PostgresStore) ListInfraBillingRecords(ctx context.Context, fromPeriod, toPeriod string) ([]InfraBillingRecord, error) {
	return s.usage().listInfraBilling(ctx, fromPeriod, toPeriod)
}
