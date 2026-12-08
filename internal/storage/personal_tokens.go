package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PersonalAccessToken stores metadata and the SHA-256 hash of a learner-owned
// API token used by external read-only MCP clients. The plaintext token is
// never stored and TokenHash is omitted from JSON serialization.
type PersonalAccessToken struct {
	ID          string     `json:"id"`
	StudentID   string     `json:"-"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"prefix"`
	TokenHash   string     `json:"-"`
	Scopes      string     `json:"scopes"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`
}

// PersonalTokenStore manages scoped personal access tokens for both SQLite and
// PostgreSQL deployments.
type PersonalTokenStore interface {
	CreatePersonalToken(rec PersonalAccessToken) error
	ListPersonalTokens(studentID string) ([]PersonalAccessToken, error)
	CountActivePersonalTokens(studentID string, now time.Time) (int, error)
	LookupPersonalTokenByHash(tokenHash string, now time.Time) (*PersonalAccessToken, error)
	TouchPersonalToken(id string, at time.Time) error
	RevokePersonalToken(studentID, id string, at time.Time) (bool, error)
	RevokePersonalTokenByHash(tokenHash string, at time.Time) (bool, error)
}

type personalTokenAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) PersonalTokens() PersonalTokenStore {
	return personalTokenAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) PersonalTokens() PersonalTokenStore {
	return personalTokenAccess{db: s.db, rebind: rebindDollars}
}

func (a personalTokenAccess) CreatePersonalToken(rec PersonalAccessToken) error {
	if rec.ID == "" || rec.StudentID == "" || rec.TokenHash == "" {
		return fmt.Errorf("personal token: id, student_id and token_hash are required")
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now().UTC()
	}
	if strings.TrimSpace(rec.Scopes) == "" {
		rec.Scopes = "read:study"
	}
	var expiresNano int64
	if rec.ExpiresAt != nil && !rec.ExpiresAt.IsZero() {
		expiresNano = rec.ExpiresAt.UTC().UnixNano()
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO personal_access_tokens
			(id, student_id, name, token_prefix, token_hash, scopes, created_at, last_used_at, expires_at, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, 0)
	`), rec.ID, rec.StudentID, rec.Name, rec.TokenPrefix, rec.TokenHash, rec.Scopes, rec.CreatedAt.UTC().UnixNano(), expiresNano)
	if err != nil {
		return fmt.Errorf("personal token: create: %w", err)
	}
	return nil
}

func (a personalTokenAccess) ListPersonalTokens(studentID string) ([]PersonalAccessToken, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, student_id, name, token_prefix, scopes, created_at, last_used_at, expires_at, revoked_at
		FROM personal_access_tokens
		WHERE student_id = ? AND revoked_at = 0
		ORDER BY created_at DESC
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("personal token: list: %w", err)
	}
	defer rows.Close()
	out := make([]PersonalAccessToken, 0)
	for rows.Next() {
		rec, err := scanPersonalToken(rows)
		if err != nil {
			return nil, fmt.Errorf("personal token: scan: %w", err)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (a personalTokenAccess) CountActivePersonalTokens(studentID string, now time.Time) (int, error) {
	var count int
	nowNano := now.UTC().UnixNano()
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT COUNT(*)
		FROM personal_access_tokens
		WHERE student_id = ? AND revoked_at = 0 AND (expires_at = 0 OR expires_at > ?)
	`), studentID, nowNano).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("personal token: count: %w", err)
	}
	return count, nil
}

func (a personalTokenAccess) LookupPersonalTokenByHash(tokenHash string, now time.Time) (*PersonalAccessToken, error) {
	if strings.TrimSpace(tokenHash) == "" {
		return nil, nil
	}
	row := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, student_id, name, token_prefix, scopes, created_at, last_used_at, expires_at, revoked_at
		FROM personal_access_tokens
		WHERE token_hash = ? AND revoked_at = 0
	`), tokenHash)
	rec, err := scanPersonalToken(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("personal token: lookup: %w", err)
	}
	if rec.ExpiresAt != nil && !rec.ExpiresAt.IsZero() && !rec.ExpiresAt.After(now.UTC()) {
		return nil, nil
	}
	return &rec, nil
}

func (a personalTokenAccess) TouchPersonalToken(id string, at time.Time) error {
	if id == "" {
		return nil
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE personal_access_tokens
		SET last_used_at = ?
		WHERE id = ? AND revoked_at = 0
	`), at.UTC().UnixNano(), id)
	return err
}

func (a personalTokenAccess) RevokePersonalToken(studentID, id string, at time.Time) (bool, error) {
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE personal_access_tokens
		SET revoked_at = ?
		WHERE id = ? AND student_id = ? AND revoked_at = 0
	`), at.UTC().UnixNano(), id, studentID)
	if err != nil {
		return false, fmt.Errorf("personal token: revoke: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (a personalTokenAccess) RevokePersonalTokenByHash(tokenHash string, at time.Time) (bool, error) {
	if tokenHash == "" {
		return false, nil
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE personal_access_tokens
		SET revoked_at = ?
		WHERE token_hash = ? AND revoked_at = 0
	`), at.UTC().UnixNano(), tokenHash)
	if err != nil {
		return false, fmt.Errorf("personal token: revoke by hash: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

type personalTokenScanner interface {
	Scan(dest ...any) error
}

func scanPersonalToken(s personalTokenScanner) (PersonalAccessToken, error) {
	var (
		rec         PersonalAccessToken
		createdNano int64
		lastNano    int64
		expiresNano int64
		revokedNano int64
	)
	if err := s.Scan(
		&rec.ID, &rec.StudentID, &rec.Name, &rec.TokenPrefix, &rec.Scopes,
		&createdNano, &lastNano, &expiresNano, &revokedNano,
	); err != nil {
		return PersonalAccessToken{}, err
	}
	rec.CreatedAt = time.Unix(0, createdNano).UTC()
	if lastNano > 0 {
		t := time.Unix(0, lastNano).UTC()
		rec.LastUsedAt = &t
	}
	if expiresNano > 0 {
		t := time.Unix(0, expiresNano).UTC()
		rec.ExpiresAt = &t
	}
	if revokedNano > 0 {
		t := time.Unix(0, revokedNano).UTC()
		rec.RevokedAt = &t
	}
	return rec, nil
}
