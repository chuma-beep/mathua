package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/chuma-beep/mathua/internal/audit"
)

type auditAccess struct {
	db     *sql.DB
	rebind func(string) string
}

// AuditEvents returns the append-only audit store for this database.
func (s *SQLiteStore) AuditEvents() audit.Store {
	return auditAccess{db: s.db, rebind: rebindQuestion}
}

// AuditEvents returns the append-only audit store for this database.
func (s *PostgresStore) AuditEvents() audit.Store {
	return auditAccess{db: s.db, rebind: rebindDollars}
}

func (a auditAccess) Append(ctx context.Context, event audit.Event) error {
	if event.ID == "" || event.StudentID == "" || event.Action == "" || event.Outcome == "" {
		return fmt.Errorf("audit: incomplete event")
	}
	metadata := event.Metadata
	if metadata == nil {
		metadata = map[string]string{}
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("audit: encode metadata: %w", err)
	}
	created := event.CreatedAt
	if created.IsZero() {
		created = time.Now().UTC()
	}
	_, err = a.db.ExecContext(ctx, a.rebind(`
		INSERT INTO audit_events
			(id, student_id, action, target_type, target_id, outcome, metadata, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), event.ID, event.StudentID, event.Action, event.TargetType, event.TargetID, event.Outcome, string(encoded), created.UnixNano())
	if err != nil {
		return fmt.Errorf("audit: insert: %w", err)
	}
	return nil
}

func (a auditAccess) List(ctx context.Context, studentID string, limit int) ([]audit.Event, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT id, student_id, action, target_type, target_id, outcome, metadata, created_at
		FROM audit_events
		WHERE student_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("audit: list: %w", err)
	}
	defer rows.Close()
	var out []audit.Event
	for rows.Next() {
		var event audit.Event
		var metadata string
		var created int64
		if err := rows.Scan(&event.ID, &event.StudentID, &event.Action, &event.TargetType, &event.TargetID, &event.Outcome, &metadata, &created); err != nil {
			return nil, fmt.Errorf("audit: scan: %w", err)
		}
		if err := json.Unmarshal([]byte(metadata), &event.Metadata); err != nil {
			return nil, fmt.Errorf("audit: decode metadata: %w", err)
		}
		event.CreatedAt = time.Unix(0, created).UTC()
		out = append(out, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("audit: rows: %w", err)
	}
	return out, nil
}
