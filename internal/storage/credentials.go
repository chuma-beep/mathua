package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
)

// credentialAccess is the SQL half of credentials.Store. It only ever sees a
// sealed record: the vault encrypts before Put and decrypts after Get.
type credentialAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) Credentials() credentials.Store {
	return credentialAccess{db: s.db, rebind: rebindQuestion}
}

func (s *PostgresStore) Credentials() credentials.Store {
	return credentialAccess{db: s.db, rebind: rebindDollars}
}

// Put writes one credential row. The conflict target is the learner's provider
// account, so reconnecting the same account updates the sealed material rather
// than creating a second credential.
func (a credentialAccess) Put(ctx context.Context, record credentials.Record) error {
	if record.ID == "" || record.StudentID == "" || record.Provider == "" || record.ExternalAccountID == "" {
		return fmt.Errorf("credential: id, student, provider and external account are required")
	}
	scopes := record.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	encodedScopes, err := json.Marshal(scopes)
	if err != nil {
		return fmt.Errorf("credential: encode scopes: %w", err)
	}
	updatedAt := record.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	var expiresAt int64
	if !record.ExpiresAt.IsZero() {
		expiresAt = record.ExpiresAt.UnixNano()
	}
	_, err = a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO integration_credentials
			(id, student_id, provider, external_account_id, key_version, nonce, ciphertext,
			 scopes, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(student_id, provider, external_account_id) DO UPDATE SET
			key_version = excluded.key_version,
			nonce = excluded.nonce,
			ciphertext = excluded.ciphertext,
			scopes = excluded.scopes,
			expires_at = excluded.expires_at,
			updated_at = excluded.updated_at
	`), record.ID, record.StudentID, record.Provider, record.ExternalAccountID,
		record.Sealed.Version, record.Sealed.Nonce, record.Sealed.Ciphertext,
		string(encodedScopes), expiresAt, updatedAt.UnixNano(), updatedAt.UnixNano())
	if err != nil {
		return fmt.Errorf("credential: put: %w", err)
	}
	return nil
}

// Get reads one credential row by its owner and provider account. The vault
// re-checks the owner fields before decrypting, so a confused store cannot
// return another learner's token.
func (a credentialAccess) Get(ctx context.Context, studentID, provider, externalAccountID string) (*credentials.Record, error) {
	row := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT id, student_id, provider, external_account_id, key_version, nonce, ciphertext,
		       scopes, expires_at, updated_at
		FROM integration_credentials
		WHERE student_id = ? AND provider = ? AND external_account_id = ?
	`), studentID, provider, externalAccountID)
	var (
		record    credentials.Record
		scopes    string
		expiresAt int64
		updatedAt int64
	)
	if err := row.Scan(&record.ID, &record.StudentID, &record.Provider, &record.ExternalAccountID,
		&record.Sealed.Version, &record.Sealed.Nonce, &record.Sealed.Ciphertext,
		&scopes, &expiresAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, credentials.ErrNotFound
		}
		return nil, fmt.Errorf("credential: get: %w", err)
	}
	if scopes != "" {
		if err := json.Unmarshal([]byte(scopes), &record.Scopes); err != nil {
			return nil, fmt.Errorf("credential: decode scopes: %w", err)
		}
	}
	if expiresAt != 0 {
		record.ExpiresAt = time.Unix(0, expiresAt).UTC()
	}
	if updatedAt != 0 {
		record.UpdatedAt = time.Unix(0, updatedAt).UTC()
	}
	return &record, nil
}

// List returns every credential row for one learner. The vault re-checks the
// student id before exposing metadata, so this query is not the only isolation
// boundary.
func (a credentialAccess) List(ctx context.Context, studentID string) ([]*credentials.Record, error) {
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, student_id, provider, external_account_id, key_version, nonce, ciphertext,
		       scopes, expires_at, updated_at
		FROM integration_credentials
		WHERE student_id = ?
		ORDER BY provider, external_account_id
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("credential: list: %w", err)
	}
	defer rows.Close()
	var out []*credentials.Record
	for rows.Next() {
		var (
			record    credentials.Record
			scopes    string
			expiresAt int64
			updatedAt int64
		)
		if err := rows.Scan(&record.ID, &record.StudentID, &record.Provider, &record.ExternalAccountID,
			&record.Sealed.Version, &record.Sealed.Nonce, &record.Sealed.Ciphertext,
			&scopes, &expiresAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("credential: list scan: %w", err)
		}
		if scopes != "" {
			if err := json.Unmarshal([]byte(scopes), &record.Scopes); err != nil {
				return nil, fmt.Errorf("credential: decode scopes: %w", err)
			}
		}
		if expiresAt != 0 {
			record.ExpiresAt = time.Unix(0, expiresAt).UTC()
		}
		if updatedAt != 0 {
			record.UpdatedAt = time.Unix(0, updatedAt).UTC()
		}
		out = append(out, &record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("credential: list rows: %w", err)
	}
	return out, nil
}

func (a credentialAccess) Delete(ctx context.Context, studentID, provider, externalAccountID string) error {
	if _, err := a.db.ExecContext(ctx, a.rebind(`
		DELETE FROM integration_credentials
		WHERE student_id = ? AND provider = ? AND external_account_id = ?
	`), studentID, provider, externalAccountID); err != nil {
		return fmt.Errorf("credential: delete: %w", err)
	}
	return nil
}
