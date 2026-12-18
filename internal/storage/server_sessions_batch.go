package storage

import (
	"fmt"
	"strings"
)

// ServerSessionWrite is one server_sessions row for a batched upsert.
type ServerSessionWrite struct {
	Kind      string
	Key       string
	Value     string
	ExpiresAt string
}

// UpsertServerSessionsBatch writes many server_sessions rows in one statement.
// Anchor persistence uses it to collapse a burst of practice serves into one
// database round trip instead of paying one per question batch.
func (s *PostgresStore) UpsertServerSessionsBatch(rows []ServerSessionWrite) error {
	if len(rows) == 0 {
		return nil
	}
	const chunkSize = 200
	for start := 0; start < len(rows); start += chunkSize {
		end := start + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		chunk := rows[start:end]
		args := make([]any, 0, len(chunk)*4)
		placeholders := make([]string, 0, len(chunk))
		for i, row := range chunk {
			base := i * 4
			placeholders = append(placeholders, fmt.Sprintf("($%d, $%d, $%d, $%d, now()::text)", base+1, base+2, base+3, base+4))
			args = append(args, row.Kind, row.Key, row.Value, row.ExpiresAt)
		}
		if _, err := s.db.Exec(`INSERT INTO server_sessions (kind, key, value, expires_at, updated_at)
			VALUES `+strings.Join(placeholders, ", ")+`
			ON CONFLICT(kind, key) DO UPDATE SET
				value = EXCLUDED.value,
				expires_at = EXCLUDED.expires_at,
				updated_at = now()::text`, args...); err != nil {
			return fmt.Errorf("upsert server sessions batch: %w", err)
		}
	}
	return nil
}
