package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ServerSessionMerge updates one server_sessions row inside a transaction. The
// callback receives the stored value (or "" when the row is new) and returns the
// merged value. Rows are locked for the transaction so two replicas cannot
// read-modify-write the same anchor blob and silently drop each other's
// questions.
type ServerSessionMerge struct {
	Kind      string
	Key       string
	ExpiresAt string
	Merge     func(existing string) (string, error)
}

// ServerSessionMerger is the optional transactional merge seam.
type ServerSessionMerger interface {
	MergeServerSessions(ctx context.Context, updates []ServerSessionMerge) ([]string, error)
}

var _ ServerSessionMerger = (*SQLiteStore)(nil)
var _ ServerSessionMerger = (*PostgresStore)(nil)

func (s *SQLiteStore) MergeServerSessions(ctx context.Context, updates []ServerSessionMerge) ([]string, error) {
	return mergeServerSessions(ctx, s.db, updates, false)
}

func (s *PostgresStore) MergeServerSessions(ctx context.Context, updates []ServerSessionMerge) ([]string, error) {
	return mergeServerSessions(ctx, s.db, updates, true)
}

func mergeServerSessions(ctx context.Context, db *sql.DB, updates []ServerSessionMerge, postgres bool) ([]string, error) {
	if len(updates) == 0 {
		return nil, nil
	}
	rebind := func(q string) string {
		if postgres {
			return rebindDollars(q)
		}
		return q
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("merge server sessions: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339)
	selectQuery := rebind(`SELECT value FROM server_sessions WHERE kind = ? AND key = ?`)
	if postgres {
		selectQuery += ` FOR UPDATE`
	}
	out := make([]string, len(updates))
	for i, u := range updates {
		if u.Kind == "" || u.Key == "" || u.Merge == nil {
			return nil, fmt.Errorf("merge server sessions: kind, key and merge callback are required")
		}
		// Ensure a row exists so the read below can lock it. SQLite's
		// BEGIN IMMEDIATE already serialises writers; Postgres locks the row.
		if _, err := tx.ExecContext(ctx, rebind(`
			INSERT INTO server_sessions (kind, key, value, expires_at, updated_at)
			VALUES (?, ?, '', ?, ?)
			ON CONFLICT (kind, key) DO NOTHING
		`), u.Kind, u.Key, u.ExpiresAt, now); err != nil {
			return nil, fmt.Errorf("merge server sessions: ensure row: %w", err)
		}
		var existing string
		if err := tx.QueryRowContext(ctx, selectQuery, u.Kind, u.Key).Scan(&existing); err != nil {
			return nil, fmt.Errorf("merge server sessions: read current: %w", err)
		}
		merged, err := u.Merge(existing)
		if err != nil {
			return nil, fmt.Errorf("merge server sessions: merge: %w", err)
		}
		if merged != existing {
			if _, err := tx.ExecContext(ctx, rebind(`
				UPDATE server_sessions SET value = ?, expires_at = ?, updated_at = ?
				WHERE kind = ? AND key = ?
			`), merged, u.ExpiresAt, now, u.Kind, u.Key); err != nil {
				return nil, fmt.Errorf("merge server sessions: update: %w", err)
			}
		}
		out[i] = merged
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("merge server sessions: commit: %w", err)
	}
	return out, nil
}
