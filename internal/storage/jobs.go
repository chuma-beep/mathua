package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/jobs"
)

// backgroundJobAccess is the SQL adapter for the durable job queue. The
// repository is intentionally not the only boundary: every statement includes
// the owner, and Claim is atomic so two workers cannot take one row.
type backgroundJobAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

// Jobs exposes the durable queue for the concrete stores.
func (s *SQLiteStore) Jobs() jobs.Store {
	return backgroundJobAccess{db: s.db, rebind: rebindQuestion}
}

// Jobs exposes the durable queue for the concrete stores.
func (s *PostgresStore) Jobs() jobs.Store {
	return backgroundJobAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

func (a backgroundJobAccess) Enqueue(ctx context.Context, req jobs.EnqueueRequest) (*jobs.Job, error) {
	job, err := jobs.NewJob(req, time.Now())
	if err != nil {
		return nil, err
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, a.rebind(`
		INSERT INTO background_jobs
			(id, student_id, kind, idempotency_key, payload, status, attempts, max_attempts,
			 run_after, lease_until, worker, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, '', '', ?, ?)
		ON CONFLICT DO NOTHING
	`), job.ID, job.StudentID, job.Kind, job.IdempotencyKey, job.Payload, job.Status,
		job.Attempts, job.MaxAttempts, job.RunAfter.UnixNano(), job.CreatedAt.UnixNano(), job.UpdatedAt.UnixNano())
	if err != nil {
		return nil, fmt.Errorf("jobs: insert: %w", err)
	}
	// ON CONFLICT can leave the generated row unused. Resolve the idempotency
	// key to the row that already exists, so a retry of the same request gets
	// the same job rather than a duplicate.
	if job.IdempotencyKey != "" {
		existing, err := jobByKey(ctx, tx, a.rebind, job.StudentID, job.Kind, job.IdempotencyKey)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			return existing, nil
		}
	}
	stored, err := jobByID(ctx, tx, a.rebind, job.ID)
	if err != nil {
		return nil, err
	}
	if stored == nil {
		return nil, errors.New("jobs: inserted row is missing")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return stored, nil
}

func (a backgroundJobAccess) Claim(ctx context.Context, worker string, now time.Time, lease time.Duration) (*jobs.Job, error) {
	if worker == "" || lease <= 0 {
		return nil, fmt.Errorf("%w: worker and lease are required", jobs.ErrInvalidJob)
	}
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	until := now.Add(lease).UnixNano()

	if a.postgres {
		row := a.db.QueryRowContext(ctx, a.rebind(`
			WITH candidate AS (
				SELECT id FROM background_jobs
				WHERE status = ? AND run_after <= ?
				ORDER BY run_after, created_at
				FOR UPDATE SKIP LOCKED
				LIMIT 1
			)
			UPDATE background_jobs AS j
			SET status = ?, attempts = j.attempts + 1, worker = ?, lease_until = ?, updated_at = ?
			FROM candidate c
			WHERE j.id = c.id
			RETURNING j.id, j.student_id, j.kind, j.idempotency_key, j.payload, j.status,
				j.attempts, j.max_attempts, j.run_after, j.lease_until, j.worker, j.last_error,
				j.created_at, j.updated_at
		`), jobs.StatusQueued, now.UnixNano(), jobs.StatusRunning, worker, until, now.UnixNano())
		job, err := scanJob(row)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, jobs.ErrNoJob
		}
		if err != nil {
			return nil, err
		}
		return job, nil
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, a.rebind(`
		SELECT id FROM background_jobs
		WHERE status = ? AND run_after <= ?
		ORDER BY run_after, created_at
		LIMIT 1
	`), jobs.StatusQueued, now.UnixNano()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, jobs.ErrNoJob
	}
	if err != nil {
		return nil, err
	}
	res, err := tx.ExecContext(ctx, a.rebind(`
		UPDATE background_jobs
		SET status = ?, attempts = attempts + 1, worker = ?, lease_until = ?, updated_at = ?
		WHERE id = ? AND status = ?
	`), jobs.StatusRunning, worker, until, now.UnixNano(), id, jobs.StatusQueued)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, jobs.ErrNoJob
	}
	job, err := jobByID(ctx, tx, a.rebind, id)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, jobs.ErrNoJob
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return job, nil
}

func (a backgroundJobAccess) Complete(ctx context.Context, jobID, worker string, now time.Time) error {
	if now.IsZero() {
		now = time.Now()
	}
	res, err := a.db.ExecContext(ctx, a.rebind(`
		UPDATE background_jobs
		SET status = ?, worker = '', lease_until = 0, updated_at = ?
		WHERE id = ? AND worker = ? AND status = ?
	`), jobs.StatusSucceeded, now.UTC().UnixNano(), jobID, worker, jobs.StatusRunning)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return jobs.ErrLeaseLost
	}
	return nil
}

func (a backgroundJobAccess) Fail(ctx context.Context, jobID, worker, reason string, now time.Time) error {
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var attempts, maxAttempts int
	err = tx.QueryRowContext(ctx, a.rebind(`
		SELECT attempts, max_attempts FROM background_jobs
		WHERE id = ? AND worker = ? AND status = ?
	`), jobID, worker, jobs.StatusRunning).Scan(&attempts, &maxAttempts)
	if errors.Is(err, sql.ErrNoRows) {
		return jobs.ErrLeaseLost
	}
	if err != nil {
		return err
	}
	status, runAfter := jobs.NextFailure(&jobs.Job{Attempts: attempts, MaxAttempts: maxAttempts}, now)
	_, err = tx.ExecContext(ctx, a.rebind(`
		UPDATE background_jobs
		SET status = ?, run_after = ?, worker = '', lease_until = 0, last_error = ?, updated_at = ?
		WHERE id = ? AND worker = ? AND status = ?
	`), status, runAfter.UnixNano(), jobs.CleanReason(reason), now.UnixNano(), jobID, worker, jobs.StatusRunning)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (a backgroundJobAccess) Reap(ctx context.Context, now time.Time) (int, error) {
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	res, err := a.db.ExecContext(ctx, a.rebind(`
		UPDATE background_jobs
		SET status = CASE WHEN attempts >= max_attempts THEN ? ELSE ? END,
		    run_after = CASE WHEN attempts >= max_attempts THEN run_after ELSE ? END,
		    worker = '', lease_until = 0, last_error = 'lease expired', updated_at = ?
		WHERE status = ? AND lease_until > 0 AND lease_until < ?
	`), jobs.StatusDead, jobs.StatusQueued, now.Add(jobs.Backoff(1)).UnixNano(), now.UnixNano(), jobs.StatusRunning, now.UnixNano())
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

func (a backgroundJobAccess) List(ctx context.Context, studentID string, limit int) ([]*jobs.Job, error) {
	if studentID == "" {
		return nil, fmt.Errorf("%w: student is required", jobs.ErrInvalidJob)
	}
	limit = jobs.ListLimit(limit)
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, student_id, kind, idempotency_key, payload, status, attempts, max_attempts,
		       run_after, lease_until, worker, last_error, created_at, updated_at
		FROM background_jobs
		WHERE student_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*jobs.Job
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, rows.Err()
}

func jobByID(ctx context.Context, tx *sql.Tx, rebind func(string) string, id string) (*jobs.Job, error) {
	return queryJob(ctx, tx.QueryRowContext(ctx, rebind(`
		SELECT id, student_id, kind, idempotency_key, payload, status, attempts, max_attempts,
		       run_after, lease_until, worker, last_error, created_at, updated_at
		FROM background_jobs WHERE id = ?
	`), id))
}

func jobByKey(ctx context.Context, tx *sql.Tx, rebind func(string) string, studentID, kind, key string) (*jobs.Job, error) {
	return queryJob(ctx, tx.QueryRowContext(ctx, rebind(`
		SELECT id, student_id, kind, idempotency_key, payload, status, attempts, max_attempts,
		       run_after, lease_until, worker, last_error, created_at, updated_at
		FROM background_jobs
		WHERE student_id = ? AND kind = ? AND idempotency_key = ?
	`), studentID, kind, key))
}

func queryJob(ctx context.Context, row *sql.Row) (*jobs.Job, error) {
	job, err := scanJob(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return job, err
}

type jobRowScanner interface {
	Scan(dest ...any) error
}

func scanJob(row jobRowScanner) (*jobs.Job, error) {
	var job jobs.Job
	var payload []byte
	var runAfter, leaseUntil, created, updated int64
	if err := row.Scan(&job.ID, &job.StudentID, &job.Kind, &job.IdempotencyKey, &payload,
		&job.Status, &job.Attempts, &job.MaxAttempts, &runAfter, &leaseUntil, &job.Worker,
		&job.LastError, &created, &updated); err != nil {
		return nil, err
	}
	job.Payload = append([]byte(nil), payload...)
	job.RunAfter = timeFromNano(runAfter)
	job.LeaseUntil = timeFromNano(leaseUntil)
	job.CreatedAt = timeFromNano(created)
	job.UpdatedAt = timeFromNano(updated)
	return &job, nil
}

func timeFromNano(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n).UTC()
}
