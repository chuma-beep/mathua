package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

// oauthStateAccess is the SQL half of oauth.StateStore. It stores only the
// hash of the browser state and deletes the row on the first successful
// consume, so a replayed callback cannot reuse it.
type oauthStateAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) OAuthStates() oauth.StateStore {
	return oauthStateAccess{db: s.db, rebind: rebindQuestion}
}

func (s *PostgresStore) OAuthStates() oauth.StateStore {
	return oauthStateAccess{db: s.db, rebind: rebindDollars}
}

func (a oauthStateAccess) Create(ctx context.Context, p oauth.Pending) error {
	if p.StateHash == "" || p.StudentID == "" || p.Provider == "" || p.RedirectURL == "" {
		return errors.New("oauth state: hash, student, provider and redirect URL are required")
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	if p.ExpiresAt.IsZero() || !p.ExpiresAt.After(p.CreatedAt) {
		return errors.New("oauth state: expiry must be after creation")
	}
	if _, err := a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO integration_oauth_states
			(state_hash, student_id, provider, verifier, redirect_url, return_to, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), p.StateHash, p.StudentID, p.Provider, p.Verifier, p.RedirectURL, p.ReturnTo,
		p.CreatedAt.UnixNano(), p.ExpiresAt.UnixNano()); err != nil {
		return fmt.Errorf("oauth state: create: %w", err)
	}
	return nil
}

// Consume reads and deletes the state in one transaction. A second callback
// sees a missing row even if two requests race: the loser deletes zero rows.
func (a oauthStateAccess) Consume(ctx context.Context, stateHash string) (*oauth.Pending, error) {
	if stateHash == "" {
		return nil, oauth.ErrStateNotFound
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("oauth state: begin: %w", err)
	}
	defer tx.Rollback()

	var (
		p                  oauth.Pending
		createdAt, expires int64
	)
	err = tx.QueryRowContext(ctx, a.rebind(`
		SELECT student_id, provider, verifier, redirect_url, return_to, created_at, expires_at
		FROM integration_oauth_states
		WHERE state_hash = ?
	`), stateHash).Scan(&p.StudentID, &p.Provider, &p.Verifier, &p.RedirectURL, &p.ReturnTo,
		&createdAt, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, oauth.ErrStateNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("oauth state: read: %w", err)
	}
	res, err := tx.ExecContext(ctx, a.rebind(`
		DELETE FROM integration_oauth_states WHERE state_hash = ?
	`), stateHash)
	if err != nil {
		return nil, fmt.Errorf("oauth state: consume: %w", err)
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("oauth state: rows affected: %w", err)
	}
	if deleted == 0 {
		return nil, oauth.ErrStateNotFound
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("oauth state: commit: %w", err)
	}
	p.StateHash = stateHash
	p.CreatedAt = time.Unix(0, createdAt).UTC()
	p.ExpiresAt = time.Unix(0, expires).UTC()
	return &p, nil
}

func (a oauthStateAccess) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	if before.IsZero() {
		before = time.Now().UTC()
	}
	res, err := a.db.ExecContext(ctx, a.rebind(`
		DELETE FROM integration_oauth_states WHERE expires_at < ?
	`), before.UnixNano())
	if err != nil {
		return 0, fmt.Errorf("oauth state: delete expired: %w", err)
	}
	return res.RowsAffected()
}
