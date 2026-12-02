package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// BillingSubscriptionRecord is the last verified provider state for a learner.
// It is separate from entitlements: the subscription record is the audit trail,
// and the entitlement row is the authorization decision the resolver reads.
type BillingSubscriptionRecord struct {
	StudentID              string
	Provider               string
	ProviderCustomerID     string
	ProviderSubscriptionID string
	PriceID                string
	Status                 string
	CurrentPeriodEnd       time.Time
	TrialEndsAt            time.Time
	CancelAt               time.Time
	CanceledAt             time.Time
	GraceUntil             time.Time
	LastEventAt            time.Time
	UpdatedAt              time.Time
}

// BillingEventRecord is one authenticated webhook fact. Detail is a short
// machine-readable outcome, never a provider payload or card detail.
type BillingEventRecord struct {
	ID                     int64
	Provider               string
	EventID                string
	EventType              string
	StudentID              string
	ProviderSubscriptionID string
	OccurredAt             time.Time
	ReceivedAt             time.Time
	Outcome                string
	Detail                 string
}

// BillingStore applies verified provider events atomically. An implementation
// must insert the event, compare its timestamp with the stored subscription and
// write both the subscription and the entitlement in one transaction, so a
// crash cannot leave authorization ahead of its audit row.
type BillingStore interface {
	GetBillingSubscription(studentID string) (*BillingSubscriptionRecord, error)
	GetBillingSubscriptionByProvider(provider, subscriptionID string) (*BillingSubscriptionRecord, error)
	GetBillingStudentByCustomer(provider, customerID string) (string, error)
	// ApplyBillingEvent returns whether the event changed state and the
	// recorded outcome ("applied", "duplicate" or "stale").
	ApplyBillingEvent(sub BillingSubscriptionRecord, event BillingEventRecord, ent EntitlementRecord) (bool, string, error)
	// ApplyVerifiedBillingEvent resolves the learner, enforces provider
	// ownership, reads the stored subscription and applies the caller's
	// decision in one locked transaction.
	ApplyVerifiedBillingEvent(provider, studentID, subscriptionID, customerID string, event BillingEventRecord, decide func(studentID string, prev *BillingSubscriptionRecord) (BillingDecision, error)) (bool, string, error)
	ListBillingEvents(studentID string, limit int) ([]BillingEventRecord, error)
}

var _ BillingStore = (*SQLiteStore)(nil)
var _ BillingStore = (*PostgresStore)(nil)

func (s *SQLiteStore) billing() billingAccess {
	// SQLite has no FOR UPDATE. The driver's BEGIN IMMEDIATE (set in the DSN)
	// takes the write lock at transaction start, which is the equivalent.
	return billingAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) billing() billingAccess {
	return billingAccess{db: s.db, rebind: rebindDollars, forUpdate: " FOR UPDATE"}
}

type billingAccess struct {
	db     *sql.DB
	rebind func(string) string
	// forUpdate appends a row lock to the subscription read; empty on SQLite.
	forUpdate string
}

func (a billingAccess) getSubscription(studentID string) (*BillingSubscriptionRecord, error) {
	var (
		out                                              BillingSubscriptionRecord
		periodEnd, trialEnd, cancelAt, canceledAt, grace int64
		lastEvent, updated                               int64
	)
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT student_id, provider, provider_customer_id, provider_subscription_id, price_id, status,
		       current_period_end, trial_ends_at, cancel_at, canceled_at, grace_until, last_event_at, updated_at
		FROM billing_subscriptions WHERE student_id = ?
	`), studentID).Scan(
		&out.StudentID, &out.Provider, &out.ProviderCustomerID, &out.ProviderSubscriptionID, &out.PriceID, &out.Status,
		&periodEnd, &trialEnd, &cancelAt, &canceledAt, &grace, &lastEvent, &updated,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("billing: read subscription: %w", err)
	}
	out.CurrentPeriodEnd = billingTime(periodEnd)
	out.TrialEndsAt = billingTime(trialEnd)
	out.CancelAt = billingTime(cancelAt)
	out.CanceledAt = billingTime(canceledAt)
	out.GraceUntil = billingTime(grace)
	out.LastEventAt = billingTime(lastEvent)
	out.UpdatedAt = billingTime(updated)
	return &out, nil
}

func (a billingAccess) getSubscriptionByProvider(provider, subscriptionID string) (*BillingSubscriptionRecord, error) {
	provider = strings.TrimSpace(provider)
	subscriptionID = strings.TrimSpace(subscriptionID)
	if provider == "" || subscriptionID == "" {
		return nil, nil
	}
	var studentID string
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT student_id FROM billing_subscriptions
		WHERE provider = ? AND provider_subscription_id = ?
	`), provider, subscriptionID).Scan(&studentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("billing: read provider subscription: %w", err)
	}
	return a.getSubscription(studentID)
}

func (a billingAccess) getStudentByCustomer(provider, customerID string) (string, error) {
	provider = strings.TrimSpace(provider)
	customerID = strings.TrimSpace(customerID)
	if provider == "" || customerID == "" {
		return "", nil
	}
	var studentID string
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT student_id FROM billing_subscriptions
		WHERE provider = ? AND provider_customer_id = ?
	`), provider, customerID).Scan(&studentID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("billing: read provider customer: %w", err)
	}
	return studentID, nil
}

func (a billingAccess) apply(sub BillingSubscriptionRecord, event BillingEventRecord, ent EntitlementRecord) (bool, string, error) {
	sub.StudentID = strings.TrimSpace(sub.StudentID)
	event.Provider = strings.TrimSpace(event.Provider)
	event.EventID = strings.TrimSpace(event.EventID)
	event.EventType = strings.TrimSpace(event.EventType)
	if sub.StudentID == "" || event.EventID == "" || event.Provider == "" {
		return false, "", errors.New("billing: student, provider and event id are required")
	}
	if event.ReceivedAt.IsZero() {
		event.ReceivedAt = time.Now().UTC()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = event.ReceivedAt
	}

	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		return false, "", fmt.Errorf("billing: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO billing_events
			(provider, event_id, event_type, student_id, provider_subscription_id, occurred_at, received_at, outcome, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'received', '')
		ON CONFLICT(provider, event_id) DO NOTHING
	`), event.Provider, event.EventID, event.EventType, event.StudentID, event.ProviderSubscriptionID,
		event.OccurredAt.UnixNano(), event.ReceivedAt.UnixNano())
	if err != nil {
		return false, "", fmt.Errorf("billing: record event: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, "", fmt.Errorf("billing: event rows affected: %w", err)
	}
	if inserted == 0 {
		if err := tx.Commit(); err != nil {
			return false, "", fmt.Errorf("billing: commit duplicate: %w", err)
		}
		return false, "duplicate", nil
	}

	var lastEvent int64
	err = tx.QueryRowContext(context.Background(), a.rebind(`
		SELECT last_event_at FROM billing_subscriptions WHERE student_id = ?
	`), sub.StudentID).Scan(&lastEvent)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, "", fmt.Errorf("billing: read last event: %w", err)
	}
	if lastEvent != 0 && event.OccurredAt.UnixNano() < lastEvent {
		if _, err := tx.ExecContext(context.Background(), a.rebind(`
			UPDATE billing_events SET outcome = 'stale', detail = 'event is older than the stored subscription'
			WHERE provider = ? AND event_id = ?
		`), event.Provider, event.EventID); err != nil {
			return false, "", fmt.Errorf("billing: mark stale: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return false, "", fmt.Errorf("billing: commit stale: %w", err)
		}
		return false, "stale", nil
	}

	if err := a.upsertSubscription(tx, sub); err != nil {
		return false, "", err
	}
	if err := a.upsertEntitlement(tx, ent); err != nil {
		return false, "", err
	}
	if _, err := tx.ExecContext(context.Background(), a.rebind(`
		UPDATE billing_events SET outcome = 'applied'
		WHERE provider = ? AND event_id = ?
	`), event.Provider, event.EventID); err != nil {
		return false, "", fmt.Errorf("billing: mark applied: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, "", fmt.Errorf("billing: commit applied: %w", err)
	}
	return true, "applied", nil
}

// BillingDecision is what the caller decides once the stored subscription has
// been read inside the transaction that will write it.
type BillingDecision struct {
	Subscription BillingSubscriptionRecord
	Entitlement  EntitlementRecord
	// Outcome "ignored" writes nothing and records the event as ignored. Any
	// other value is treated as an applied transition.
	Outcome string
}

// ErrBillingConflict marks an event whose provider subscription or customer
// already belongs to another account.
var ErrBillingConflict = errors.New("billing: provider identity belongs to another account")

// applyVerified runs resolution, ownership, the stored-state read, the caller's
// decision and the three writes in one transaction. The old shape read the
// subscription in the handler, computed a transition from it and wrote later,
// so two concurrent events could both decide against the same previous row and
// the later write won. decide is called with the row locked for the duration.
func (a billingAccess) applyVerified(provider, studentID, subscriptionID, customerID string, event BillingEventRecord, decide func(studentID string, prev *BillingSubscriptionRecord) (BillingDecision, error)) (bool, string, error) {
	ctx := context.Background()
	provider = strings.TrimSpace(provider)
	studentID = strings.TrimSpace(studentID)
	subscriptionID = strings.TrimSpace(subscriptionID)
	customerID = strings.TrimSpace(customerID)
	if provider == "" || strings.TrimSpace(event.EventID) == "" {
		return false, "", errors.New("billing: provider and event id are required")
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return false, "", fmt.Errorf("billing: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Resolve the learner inside the transaction: the ids may name a row that
	// another webhook wrote a moment ago.
	if studentID == "" && subscriptionID != "" {
		studentID, err = a.studentForSubscriptionTx(ctx, tx, provider, subscriptionID)
		if err != nil {
			return false, "", err
		}
	}
	if studentID == "" && customerID != "" {
		studentID, err = a.studentForCustomerTx(ctx, tx, provider, customerID)
		if err != nil {
			return false, "", err
		}
	}
	if studentID == "" {
		if err := tx.Commit(); err != nil {
			return false, "", fmt.Errorf("billing: commit ignored: %w", err)
		}
		return false, "ignored", nil
	}

	// Ownership is re-checked here, not only in the handler, so the gap between
	// the handler's read and this write cannot be used to attach a provider
	// identity to a second account.
	if subscriptionID != "" {
		owner, err := a.studentForSubscriptionTx(ctx, tx, provider, subscriptionID)
		if err != nil {
			return false, "", err
		}
		if owner != "" && owner != studentID {
			return false, "conflict", ErrBillingConflict
		}
	}
	if customerID != "" {
		owner, err := a.studentForCustomerTx(ctx, tx, provider, customerID)
		if err != nil {
			return false, "", err
		}
		if owner != "" && owner != studentID {
			return false, "conflict", ErrBillingConflict
		}
	}

	event.Provider = provider
	event.StudentID = studentID
	event.EventID = strings.TrimSpace(event.EventID)
	event.EventType = strings.TrimSpace(event.EventType)
	if event.ReceivedAt.IsZero() {
		event.ReceivedAt = time.Now().UTC()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = event.ReceivedAt
	}

	result, err := tx.ExecContext(ctx, a.rebind(`
		INSERT INTO billing_events
			(provider, event_id, event_type, student_id, provider_subscription_id, occurred_at, received_at, outcome, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'received', '')
		ON CONFLICT(provider, event_id) DO NOTHING
	`), event.Provider, event.EventID, event.EventType, event.StudentID, event.ProviderSubscriptionID,
		event.OccurredAt.UnixNano(), event.ReceivedAt.UnixNano())
	if err != nil {
		return false, "", fmt.Errorf("billing: record event: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, "", fmt.Errorf("billing: event rows affected: %w", err)
	}
	if inserted == 0 {
		if err := tx.Commit(); err != nil {
			return false, "", fmt.Errorf("billing: commit duplicate: %w", err)
		}
		return false, "duplicate", nil
	}

	prev, err := a.getSubscriptionTx(ctx, tx, studentID)
	if err != nil {
		return false, "", err
	}
	if prev != nil && !prev.LastEventAt.IsZero() && event.OccurredAt.Before(prev.LastEventAt) {
		if err := markBillingEvent(ctx, tx, a.rebind, event.Provider, event.EventID, "stale", "event is older than the stored subscription"); err != nil {
			return false, "", err
		}
		if err := tx.Commit(); err != nil {
			return false, "", fmt.Errorf("billing: commit stale: %w", err)
		}
		return false, "stale", nil
	}

	decision, err := decide(studentID, prev)
	if err != nil {
		return false, "", err
	}
	if strings.EqualFold(decision.Outcome, "ignored") {
		if err := markBillingEvent(ctx, tx, a.rebind, event.Provider, event.EventID, "ignored", "event carries no entitlement change"); err != nil {
			return false, "", err
		}
		if err := tx.Commit(); err != nil {
			return false, "", fmt.Errorf("billing: commit ignored: %w", err)
		}
		return false, "ignored", nil
	}

	if err := a.upsertSubscription(tx, decision.Subscription); err != nil {
		return false, "", err
	}
	if err := a.upsertEntitlement(tx, decision.Entitlement); err != nil {
		return false, "", err
	}
	if err := markBillingEvent(ctx, tx, a.rebind, event.Provider, event.EventID, "applied", ""); err != nil {
		return false, "", err
	}
	if err := tx.Commit(); err != nil {
		return false, "", fmt.Errorf("billing: commit applied: %w", err)
	}
	return true, "applied", nil
}

func markBillingEvent(ctx context.Context, tx *sql.Tx, rebind func(string) string, provider, eventID, outcome, detail string) error {
	if _, err := tx.ExecContext(ctx, rebind(`
		UPDATE billing_events SET outcome = ?, detail = ?
		WHERE provider = ? AND event_id = ?
	`), outcome, detail, provider, eventID); err != nil {
		return fmt.Errorf("billing: mark %s: %w", outcome, err)
	}
	return nil
}

func (a billingAccess) studentForSubscriptionTx(ctx context.Context, tx *sql.Tx, provider, subscriptionID string) (string, error) {
	var studentID string
	err := tx.QueryRowContext(ctx, a.rebind(`
		SELECT student_id FROM billing_subscriptions
		WHERE provider = ? AND provider_subscription_id = ?
	`), provider, subscriptionID).Scan(&studentID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("billing: read provider subscription: %w", err)
	}
	return studentID, nil
}

func (a billingAccess) studentForCustomerTx(ctx context.Context, tx *sql.Tx, provider, customerID string) (string, error) {
	var studentID string
	err := tx.QueryRowContext(ctx, a.rebind(`
		SELECT student_id FROM billing_subscriptions
		WHERE provider = ? AND provider_customer_id = ?
	`), provider, customerID).Scan(&studentID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("billing: read provider customer: %w", err)
	}
	return studentID, nil
}

// getSubscriptionTx is getSubscription inside the caller's transaction, with a
// row lock on Postgres. SQLite takes its write lock at BEGIN IMMEDIATE.
func (a billingAccess) getSubscriptionTx(ctx context.Context, tx *sql.Tx, studentID string) (*BillingSubscriptionRecord, error) {
	var (
		out                                              BillingSubscriptionRecord
		periodEnd, trialEnd, cancelAt, canceledAt, grace int64
		lastEvent, updated                               int64
	)
	err := tx.QueryRowContext(ctx, a.rebind(`
		SELECT student_id, provider, provider_customer_id, provider_subscription_id, price_id, status,
		       current_period_end, trial_ends_at, cancel_at, canceled_at, grace_until, last_event_at, updated_at
		FROM billing_subscriptions WHERE student_id = ?`+a.forUpdate), studentID).Scan(
		&out.StudentID, &out.Provider, &out.ProviderCustomerID, &out.ProviderSubscriptionID, &out.PriceID, &out.Status,
		&periodEnd, &trialEnd, &cancelAt, &canceledAt, &grace, &lastEvent, &updated,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("billing: read subscription: %w", err)
	}
	out.CurrentPeriodEnd = billingTime(periodEnd)
	out.TrialEndsAt = billingTime(trialEnd)
	out.CancelAt = billingTime(cancelAt)
	out.CanceledAt = billingTime(canceledAt)
	out.GraceUntil = billingTime(grace)
	out.LastEventAt = billingTime(lastEvent)
	out.UpdatedAt = billingTime(updated)
	return &out, nil
}

func (a billingAccess) upsertSubscription(tx *sql.Tx, sub BillingSubscriptionRecord) error {
	if sub.UpdatedAt.IsZero() {
		sub.UpdatedAt = time.Now().UTC()
	}
	_, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO billing_subscriptions
			(student_id, provider, provider_customer_id, provider_subscription_id, price_id, status,
			 current_period_end, trial_ends_at, cancel_at, canceled_at, grace_until, last_event_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(student_id) DO UPDATE SET
			provider = excluded.provider,
			provider_customer_id = excluded.provider_customer_id,
			provider_subscription_id = excluded.provider_subscription_id,
			price_id = excluded.price_id,
			status = excluded.status,
			current_period_end = excluded.current_period_end,
			trial_ends_at = excluded.trial_ends_at,
			cancel_at = excluded.cancel_at,
			canceled_at = excluded.canceled_at,
			grace_until = excluded.grace_until,
			last_event_at = excluded.last_event_at,
			updated_at = excluded.updated_at
	`), sub.StudentID, sub.Provider, sub.ProviderCustomerID, sub.ProviderSubscriptionID, sub.PriceID, sub.Status,
		billingNanos(sub.CurrentPeriodEnd), billingNanos(sub.TrialEndsAt), billingNanos(sub.CancelAt), billingNanos(sub.CanceledAt),
		billingNanos(sub.GraceUntil), billingNanos(sub.LastEventAt), sub.UpdatedAt.UnixNano())
	if err != nil {
		return fmt.Errorf("billing: write subscription: %w", err)
	}
	return nil
}

func (a billingAccess) upsertEntitlement(tx *sql.Tx, ent EntitlementRecord) error {
	ent = normalizedEntitlement(ent)
	if ent.StudentID == "" {
		return errors.New("billing: entitlement student is required")
	}
	_, err := tx.ExecContext(context.Background(), a.rebind(`
		INSERT INTO entitlements (student_id, plan, status, source, valid_until, grace_until, updated_at, revision)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1)
		ON CONFLICT(student_id) DO UPDATE SET
			plan = excluded.plan,
			status = excluded.status,
			source = excluded.source,
			valid_until = excluded.valid_until,
			grace_until = excluded.grace_until,
			updated_at = excluded.updated_at,
			revision = entitlements.revision + 1
		WHERE entitlements.plan <> excluded.plan
		   OR entitlements.status <> excluded.status
		   OR entitlements.source <> excluded.source
		   OR entitlements.valid_until <> excluded.valid_until
		   OR entitlements.grace_until <> excluded.grace_until
	`), ent.StudentID, ent.Plan, ent.Status, ent.Source, billingNanos(ent.ValidUntil), billingNanos(ent.GraceUntil), ent.UpdatedAt.UnixNano())
	if err != nil {
		return fmt.Errorf("billing: write entitlement: %w", err)
	}
	return nil
}

func (a billingAccess) listEvents(studentID string, limit int) ([]BillingEventRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, provider, event_id, event_type, student_id, provider_subscription_id,
		       occurred_at, received_at, outcome, detail
		FROM billing_events WHERE student_id = ?
		ORDER BY occurred_at DESC, id DESC LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("billing: list events: %w", err)
	}
	defer rows.Close()
	out := make([]BillingEventRecord, 0)
	for rows.Next() {
		var (
			e        BillingEventRecord
			occurred int64
			received int64
		)
		if err := rows.Scan(&e.ID, &e.Provider, &e.EventID, &e.EventType, &e.StudentID,
			&e.ProviderSubscriptionID, &occurred, &received, &e.Outcome, &e.Detail); err != nil {
			return nil, fmt.Errorf("billing: scan event: %w", err)
		}
		e.OccurredAt = billingTime(occurred)
		e.ReceivedAt = billingTime(received)
		out = append(out, e)
	}
	return out, rows.Err()
}

func billingNanos(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UTC().UnixNano()
}

func billingTime(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(0, v).UTC()
}

func (s *SQLiteStore) GetBillingSubscription(studentID string) (*BillingSubscriptionRecord, error) {
	return s.billing().getSubscription(studentID)
}

func (s *SQLiteStore) ApplyBillingEvent(sub BillingSubscriptionRecord, event BillingEventRecord, ent EntitlementRecord) (bool, string, error) {
	return s.billing().apply(sub, event, ent)
}

func (s *SQLiteStore) ApplyVerifiedBillingEvent(provider, studentID, subscriptionID, customerID string, event BillingEventRecord, decide func(studentID string, prev *BillingSubscriptionRecord) (BillingDecision, error)) (bool, string, error) {
	return s.billing().applyVerified(provider, studentID, subscriptionID, customerID, event, decide)
}

func (s *SQLiteStore) ListBillingEvents(studentID string, limit int) ([]BillingEventRecord, error) {
	return s.billing().listEvents(studentID, limit)
}

func (s *PostgresStore) GetBillingSubscription(studentID string) (*BillingSubscriptionRecord, error) {
	return s.billing().getSubscription(studentID)
}

func (s *PostgresStore) ApplyBillingEvent(sub BillingSubscriptionRecord, event BillingEventRecord, ent EntitlementRecord) (bool, string, error) {
	return s.billing().apply(sub, event, ent)
}

func (s *PostgresStore) ApplyVerifiedBillingEvent(provider, studentID, subscriptionID, customerID string, event BillingEventRecord, decide func(studentID string, prev *BillingSubscriptionRecord) (BillingDecision, error)) (bool, string, error) {
	return s.billing().applyVerified(provider, studentID, subscriptionID, customerID, event, decide)
}

func (s *PostgresStore) ListBillingEvents(studentID string, limit int) ([]BillingEventRecord, error) {
	return s.billing().listEvents(studentID, limit)
}

func (s *SQLiteStore) GetBillingSubscriptionByProvider(provider, subscriptionID string) (*BillingSubscriptionRecord, error) {
	return s.billing().getSubscriptionByProvider(provider, subscriptionID)
}
func (s *PostgresStore) GetBillingSubscriptionByProvider(provider, subscriptionID string) (*BillingSubscriptionRecord, error) {
	return s.billing().getSubscriptionByProvider(provider, subscriptionID)
}
func (s *SQLiteStore) GetBillingStudentByCustomer(provider, customerID string) (string, error) {
	return s.billing().getStudentByCustomer(provider, customerID)
}
func (s *PostgresStore) GetBillingStudentByCustomer(provider, customerID string) (string, error) {
	return s.billing().getStudentByCustomer(provider, customerID)
}

// BillingSummary is the operator view of commercial state. It contains counts
// only: no learner id, no document, no provider payload. A small deployment can
// read it without a separate analytics service.
type BillingSummary struct {
	PremiumByStatus      map[string]int
	ContributorsApproved int
	ContributorsRevoked  int
	ProductEvents        map[string]int
	BillingEvents        map[string]int
}

// BillingSummaryStore is optional, like the other reporting seams.
type BillingSummaryStore interface {
	BillingSummary(since time.Time) (BillingSummary, error)
}

var _ BillingSummaryStore = (*SQLiteStore)(nil)
var _ BillingSummaryStore = (*PostgresStore)(nil)

func (a billingAccess) summary(since time.Time) (BillingSummary, error) {
	out := BillingSummary{
		PremiumByStatus: map[string]int{}, ProductEvents: map[string]int{}, BillingEvents: map[string]int{},
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(
		`SELECT status, COUNT(*) FROM entitlements WHERE plan = 'premium' GROUP BY status`))
	if err != nil {
		return out, fmt.Errorf("billing summary: entitlements: %w", err)
	}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			rows.Close()
			return out, err
		}
		out.PremiumByStatus[status] = n
	}
	rows.Close()

	for _, q := range []struct {
		table string
		dest  *int
	}{
		{"SELECT COUNT(*) FROM contributors WHERE status = 'approved'", &out.ContributorsApproved},
		{"SELECT COUNT(*) FROM contributors WHERE status = 'revoked'", &out.ContributorsRevoked},
	} {
		if err := a.db.QueryRowContext(context.Background(), q.table).Scan(q.dest); err != nil {
			return out, fmt.Errorf("billing summary: contributors: %w", err)
		}
	}

	rows, err = a.db.QueryContext(context.Background(), a.rebind(
		`SELECT event_name, COUNT(*) FROM product_events WHERE occurred_at >= ? GROUP BY event_name`), since.UnixNano())
	if err != nil {
		return out, fmt.Errorf("billing summary: events: %w", err)
	}
	for rows.Next() {
		var name string
		var n int
		if err := rows.Scan(&name, &n); err != nil {
			rows.Close()
			return out, err
		}
		out.ProductEvents[name] = n
	}
	rows.Close()

	rows, err = a.db.QueryContext(context.Background(), a.rebind(
		`SELECT event_type, COUNT(*) FROM billing_events WHERE occurred_at >= ? GROUP BY event_type`), since.UnixNano())
	if err != nil {
		return out, fmt.Errorf("billing summary: webhooks: %w", err)
	}
	for rows.Next() {
		var name string
		var n int
		if err := rows.Scan(&name, &n); err != nil {
			rows.Close()
			return out, err
		}
		out.BillingEvents[name] = n
	}
	rows.Close()
	return out, nil
}

func (s *SQLiteStore) BillingSummary(since time.Time) (BillingSummary, error) {
	return s.billing().summary(since)
}
func (s *PostgresStore) BillingSummary(since time.Time) (BillingSummary, error) {
	return s.billing().summary(since)
}
