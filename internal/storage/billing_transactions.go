package storage

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// BillingTransactionRecord is one provider-reported money movement for a
// learner: a payment, refund, chargeback or fee adjustment. It stores no card
// data and no raw provider payload.
type BillingTransactionRecord struct {
	ID                     int64     `json:"id"`
	Provider               string    `json:"provider"`
	ProviderTransactionID  string    `json:"provider_transaction_id"`
	EventID                string    `json:"event_id"`
	StudentID              string    `json:"student_id"`
	ProviderCustomerID     string    `json:"provider_customer_id"`
	ProviderSubscriptionID string    `json:"provider_subscription_id"`
	Kind                   string    `json:"kind"`
	Status                 string    `json:"status"`
	Currency               string    `json:"currency"`
	GrossMinor             int64     `json:"gross_minor"`
	FeeMinor               int64     `json:"fee_minor"`
	NetMinor               int64     `json:"net_minor"`
	OccurredAt             time.Time `json:"occurred_at"`
	Source                 string    `json:"source"`
	Note                   string    `json:"note"`
	RecordHash             string    `json:"-"`
	CreatedAt              time.Time `json:"created_at"`
	StudentUsername        string    `json:"student_username,omitempty"`
	StudentName            string    `json:"student_name,omitempty"`
}

// BillingTransactionTotal is one currency's revenue summary for a period.
// Gross is payments only; Refund and Chargeback are positive magnitudes that
// are subtracted from Net. Payment rows use provider-reported net earnings
// after tax and provider fees; other fees and adjustments are subtracted.
type BillingTransactionTotal struct {
	Currency        string `json:"currency"`
	GrossMinor      int64  `json:"gross_minor"`
	RefundMinor     int64  `json:"refund_minor"`
	ChargebackMinor int64  `json:"chargeback_minor"`
	FeeMinor        int64  `json:"fee_minor"`
	NetMinor        int64  `json:"net_minor"`
	Payments        int    `json:"payments"`
	Refunds         int    `json:"refunds"`
	Chargebacks     int    `json:"chargebacks"`
}

// BillingTransactionDaily is one UTC day's provider-recorded payment flow in
// one currency. Gross is payments only; refunds and chargebacks are positive
// magnitudes. Net applies the same provider-earnings and subtraction rules as
// the totals report.
type BillingTransactionDaily struct {
	Day             string `json:"day"`
	Currency        string `json:"currency"`
	GrossMinor      int64  `json:"gross_minor"`
	RefundMinor     int64  `json:"refund_minor"`
	ChargebackMinor int64  `json:"chargeback_minor"`
	FeeMinor        int64  `json:"fee_minor"`
	NetMinor        int64  `json:"net_minor"`
	Payments        int    `json:"payments"`
	Refunds         int    `json:"refunds"`
	Chargebacks     int    `json:"chargebacks"`
}

// BillingSubscriptionCount is one active subscription bucket used to estimate
// recurring revenue from the configured plan price list.
type BillingSubscriptionCount struct {
	PriceID string `json:"price_id"`
	Status  string `json:"status"`
	Count   int    `json:"count"`
}

// BillingRevenueStore is the admin revenue and payment-reporting surface.
type BillingRevenueStore interface {
	RecordBillingTransaction(ctx context.Context, rec BillingTransactionRecord) (bool, error)
	ListBillingTransactions(ctx context.Context, from, to time.Time, limit int) ([]BillingTransactionRecord, error)
	BillingTransactionTotals(ctx context.Context, from, to time.Time) ([]BillingTransactionTotal, error)
	BillingTransactionDaily(ctx context.Context, from, to time.Time) ([]BillingTransactionDaily, error)
	BillingSubscriptionCounts(ctx context.Context) ([]BillingSubscriptionCount, error)
}

var _ BillingRevenueStore = (*SQLiteStore)(nil)
var _ BillingRevenueStore = (*PostgresStore)(nil)

func normalizeBillingTransaction(rec BillingTransactionRecord) BillingTransactionRecord {
	rec.Provider = strings.ToLower(strings.TrimSpace(rec.Provider))
	rec.ProviderTransactionID = strings.TrimSpace(rec.ProviderTransactionID)
	rec.EventID = strings.TrimSpace(rec.EventID)
	rec.StudentID = strings.TrimSpace(rec.StudentID)
	rec.ProviderCustomerID = strings.TrimSpace(rec.ProviderCustomerID)
	rec.ProviderSubscriptionID = strings.TrimSpace(rec.ProviderSubscriptionID)
	rec.Kind = strings.ToLower(strings.TrimSpace(rec.Kind))
	rec.Status = strings.ToLower(strings.TrimSpace(rec.Status))
	rec.Currency = strings.ToUpper(strings.TrimSpace(rec.Currency))
	if rec.Currency == "" {
		rec.Currency = "USD"
	}
	rec.Source = strings.TrimSpace(rec.Source)
	rec.Note = strings.TrimSpace(rec.Note)
	if rec.OccurredAt.IsZero() {
		rec.OccurredAt = time.Now().UTC()
	} else {
		rec.OccurredAt = rec.OccurredAt.UTC()
	}
	if rec.NetMinor == 0 && rec.GrossMinor != 0 {
		switch rec.Kind {
		case "payment":
			rec.NetMinor = rec.GrossMinor - rec.FeeMinor
		case "refund", "chargeback":
			rec.NetMinor = rec.GrossMinor
		}
	}
	return rec
}

func billingTransactionHash(rec BillingTransactionRecord) string {
	return hashInfraRecord(
		rec.Provider, rec.ProviderTransactionID, rec.EventID, rec.StudentID,
		rec.ProviderSubscriptionID, rec.Kind, rec.Status, rec.Currency,
		fmt.Sprintf("%d", rec.GrossMinor), fmt.Sprintf("%d", rec.FeeMinor),
		fmt.Sprintf("%d", rec.NetMinor), fmt.Sprintf("%d", rec.OccurredAt.Unix()),
		rec.Source, rec.Note,
	)
}

func (a usageAccess) recordBillingTransaction(ctx context.Context, rec BillingTransactionRecord) (bool, error) {
	rec = normalizeBillingTransaction(rec)
	if rec.Provider == "" || rec.Kind == "" {
		return false, errors.New("billing transaction: provider and kind are required")
	}
	if rec.RecordHash == "" {
		rec.RecordHash = billingTransactionHash(rec)
	}
	now := time.Now().UTC().Unix()
	res, err := a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO billing_transactions
			(provider, provider_transaction_id, event_id, student_id, provider_customer_id,
			 provider_subscription_id, kind, status, currency, gross_minor, fee_minor,
			 net_minor, occurred_at, source, note, record_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`), rec.Provider, rec.ProviderTransactionID, rec.EventID, rec.StudentID,
		rec.ProviderCustomerID, rec.ProviderSubscriptionID, rec.Kind, rec.Status,
		rec.Currency, rec.GrossMinor, rec.FeeMinor, rec.NetMinor, rec.OccurredAt.Unix(),
		rec.Source, rec.Note, rec.RecordHash, now)
	if err != nil {
		return false, fmt.Errorf("billing transaction: insert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (a usageAccess) listBillingTransactions(ctx context.Context, from, to time.Time, limit int) ([]BillingTransactionRecord, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT t.id, t.provider, t.provider_transaction_id, t.event_id, t.student_id,
		       t.provider_customer_id, t.provider_subscription_id, t.kind, t.status,
		       t.currency, t.gross_minor, t.fee_minor, t.net_minor, t.occurred_at,
		       t.source, t.note, t.record_hash, t.created_at,
		       COALESCE(s.username, ''), COALESCE(s.name, '')
		FROM billing_transactions t
		LEFT JOIN students s ON s.id = t.student_id
		WHERE t.occurred_at >= ? AND t.occurred_at <= ?
		ORDER BY t.occurred_at DESC, t.id DESC
		LIMIT ?
	`), from.UTC().Unix(), to.UTC().Unix(), limit)
	if err != nil {
		return nil, fmt.Errorf("billing transaction: list: %w", err)
	}
	defer rows.Close()
	var out []BillingTransactionRecord
	for rows.Next() {
		var rec BillingTransactionRecord
		var occurred, created int64
		if err := rows.Scan(
			&rec.ID, &rec.Provider, &rec.ProviderTransactionID, &rec.EventID, &rec.StudentID,
			&rec.ProviderCustomerID, &rec.ProviderSubscriptionID, &rec.Kind, &rec.Status,
			&rec.Currency, &rec.GrossMinor, &rec.FeeMinor, &rec.NetMinor, &occurred,
			&rec.Source, &rec.Note, &rec.RecordHash, &created,
			&rec.StudentUsername, &rec.StudentName,
		); err != nil {
			return nil, fmt.Errorf("billing transaction: scan: %w", err)
		}
		rec.OccurredAt = time.Unix(occurred, 0).UTC()
		rec.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("billing transaction: rows: %w", err)
	}
	return out, nil
}

func (a usageAccess) billingTransactionTotals(ctx context.Context, from, to time.Time) ([]BillingTransactionTotal, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT currency,
		       COALESCE(SUM(CASE WHEN kind = 'payment' THEN gross_minor ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN kind = 'refund' THEN gross_minor ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN kind = 'chargeback' THEN gross_minor ELSE 0 END), 0),
		       COALESCE(SUM(fee_minor), 0),
		       COALESCE(SUM(CASE
		           WHEN kind = 'payment' THEN net_minor
		           WHEN kind IN ('refund', 'chargeback') THEN -gross_minor
		           ELSE -fee_minor END), 0),
		       SUM(CASE WHEN kind = 'payment' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN kind = 'refund' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN kind = 'chargeback' THEN 1 ELSE 0 END)
		FROM billing_transactions
		WHERE occurred_at >= ? AND occurred_at <= ?
		  AND status NOT IN ('failed', 'pending', 'rejected', 'canceled')
		GROUP BY currency
		ORDER BY currency
	`), from.UTC().Unix(), to.UTC().Unix())
	if err != nil {
		return nil, fmt.Errorf("billing transaction: totals: %w", err)
	}
	defer rows.Close()
	var out []BillingTransactionTotal
	for rows.Next() {
		var t BillingTransactionTotal
		if err := rows.Scan(&t.Currency, &t.GrossMinor, &t.RefundMinor, &t.ChargebackMinor,
			&t.FeeMinor, &t.NetMinor, &t.Payments, &t.Refunds, &t.Chargebacks); err != nil {
			return nil, fmt.Errorf("billing transaction: totals scan: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("billing transaction: totals rows: %w", err)
	}
	return out, nil
}

// billingTransactionDaily aggregates provider-recorded flows in Go so SQLite
// and PostgreSQL share one UTC day boundary. The row volume is bounded by the
// selected report window, and the totals query remains the source for the
// headline sums.
func (a usageAccess) billingTransactionDaily(ctx context.Context, from, to time.Time) ([]BillingTransactionDaily, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT occurred_at, currency, kind, gross_minor, fee_minor, net_minor
		FROM billing_transactions
		WHERE occurred_at >= ? AND occurred_at <= ?
		  AND status NOT IN ('failed', 'pending', 'rejected', 'canceled')
	`), from.UTC().Unix(), to.UTC().Unix())
	if err != nil {
		return nil, fmt.Errorf("billing transaction: daily: %w", err)
	}
	defer rows.Close()
	type dayKey struct{ day, currency string }
	byDay := make(map[dayKey]*BillingTransactionDaily)
	for rows.Next() {
		var occurred, gross, fee, net int64
		var currency, kind string
		if err := rows.Scan(&occurred, &currency, &kind, &gross, &fee, &net); err != nil {
			return nil, fmt.Errorf("billing transaction: daily scan: %w", err)
		}
		day := time.Unix(occurred, 0).UTC().Format("2006-01-02")
		key := dayKey{day: day, currency: currency}
		point := byDay[key]
		if point == nil {
			point = &BillingTransactionDaily{Day: day, Currency: currency}
			byDay[key] = point
		}
		point.FeeMinor += fee
		switch kind {
		case "payment":
			point.GrossMinor += gross
			point.NetMinor += net
			point.Payments++
		case "refund":
			point.RefundMinor += gross
			point.NetMinor -= gross
			point.Refunds++
		case "chargeback":
			point.ChargebackMinor += gross
			point.NetMinor -= gross
			point.Chargebacks++
		default:
			point.NetMinor -= fee
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("billing transaction: daily rows: %w", err)
	}
	keys := make([]dayKey, 0, len(byDay))
	for key := range byDay {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].day != keys[j].day {
			return keys[i].day < keys[j].day
		}
		return keys[i].currency < keys[j].currency
	})
	out := make([]BillingTransactionDaily, 0, len(keys))
	for _, key := range keys {
		out = append(out, *byDay[key])
	}
	return out, nil
}

func (a usageAccess) billingSubscriptionCounts(ctx context.Context) ([]BillingSubscriptionCount, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT price_id, status, COUNT(*) FROM billing_subscriptions
		GROUP BY price_id, status ORDER BY price_id, status
	`))
	if err != nil {
		return nil, fmt.Errorf("billing subscriptions: counts: %w", err)
	}
	defer rows.Close()
	var out []BillingSubscriptionCount
	for rows.Next() {
		var c BillingSubscriptionCount
		if err := rows.Scan(&c.PriceID, &c.Status, &c.Count); err != nil {
			return nil, fmt.Errorf("billing subscriptions: scan: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("billing subscriptions: rows: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) RecordBillingTransaction(ctx context.Context, rec BillingTransactionRecord) (bool, error) {
	return s.usage().recordBillingTransaction(ctx, rec)
}
func (s *SQLiteStore) ListBillingTransactions(ctx context.Context, from, to time.Time, limit int) ([]BillingTransactionRecord, error) {
	return s.usage().listBillingTransactions(ctx, from, to, limit)
}
func (s *SQLiteStore) BillingTransactionTotals(ctx context.Context, from, to time.Time) ([]BillingTransactionTotal, error) {
	return s.usage().billingTransactionTotals(ctx, from, to)
}
func (s *SQLiteStore) BillingTransactionDaily(ctx context.Context, from, to time.Time) ([]BillingTransactionDaily, error) {
	return s.usage().billingTransactionDaily(ctx, from, to)
}
func (s *SQLiteStore) BillingSubscriptionCounts(ctx context.Context) ([]BillingSubscriptionCount, error) {
	return s.usage().billingSubscriptionCounts(ctx)
}

func (s *PostgresStore) RecordBillingTransaction(ctx context.Context, rec BillingTransactionRecord) (bool, error) {
	return s.usage().recordBillingTransaction(ctx, rec)
}
func (s *PostgresStore) ListBillingTransactions(ctx context.Context, from, to time.Time, limit int) ([]BillingTransactionRecord, error) {
	return s.usage().listBillingTransactions(ctx, from, to, limit)
}
func (s *PostgresStore) BillingTransactionTotals(ctx context.Context, from, to time.Time) ([]BillingTransactionTotal, error) {
	return s.usage().billingTransactionTotals(ctx, from, to)
}
func (s *PostgresStore) BillingTransactionDaily(ctx context.Context, from, to time.Time) ([]BillingTransactionDaily, error) {
	return s.usage().billingTransactionDaily(ctx, from, to)
}
func (s *PostgresStore) BillingSubscriptionCounts(ctx context.Context) ([]BillingSubscriptionCount, error) {
	return s.usage().billingSubscriptionCounts(ctx)
}

// String names the transaction without ever including a provider key.
func (r BillingTransactionRecord) String() string {
	return fmt.Sprintf("%s:%s:%s", r.Provider, r.ProviderTransactionID, r.Kind)
}
