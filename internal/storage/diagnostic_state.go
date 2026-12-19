package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// DiagnosticSessionState is the durable session row plus its retry budget.
// Retry counters live beside the JSON snapshot so an older binary that rewrites
// only the original session columns during a rolling deploy cannot drop them.
type DiagnosticSessionState struct {
	Data        []byte
	RetryCounts map[string]int
	RetryTotal  int
}

// DiagnosticSessionStateStore is the mixed-version-safe diagnostic persistence
// seam. SaveDiagnosticSession restrains itself to the original columns on
// purpose; this method updates data and retry counters in one statement.
type DiagnosticSessionStateStore interface {
	LoadDiagnosticSessionState(id string) (DiagnosticSessionState, bool, error)
	SaveDiagnosticSessionState(id, studentID string, data []byte, retryCounts map[string]int, retryTotal int) error
}

var _ DiagnosticSessionStateStore = (*SQLiteStore)(nil)
var _ DiagnosticSessionStateStore = (*PostgresStore)(nil)

func encodeRetryCounts(counts map[string]int) (string, error) {
	if len(counts) == 0 {
		return "{}", nil
	}
	raw, err := json.Marshal(counts)
	if err != nil {
		return "", fmt.Errorf("encode diagnostic retry counts: %w", err)
	}
	return string(raw), nil
}

func decodeRetryCounts(raw string) (map[string]int, error) {
	if raw == "" {
		return map[string]int{}, nil
	}
	out := map[string]int{}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("decode diagnostic retry counts: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) SaveDiagnosticSessionState(id, studentID string, data []byte, retryCounts map[string]int, retryTotal int) error {
	if id == "" {
		return fmt.Errorf("save diagnostic session state: empty id")
	}
	counts, err := encodeRetryCounts(retryCounts)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO diagnostic_sessions (id, student_id, data, updated_at, retry_counts, retry_total)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   student_id   = excluded.student_id,
		   data         = excluded.data,
		   updated_at   = excluded.updated_at,
		   retry_counts = excluded.retry_counts,
		   retry_total  = excluded.retry_total`,
		id, studentID, data, time.Now().UTC().UnixNano(), counts, retryTotal)
	if err != nil {
		return fmt.Errorf("save diagnostic session state: %w", err)
	}
	return nil
}

func (s *SQLiteStore) LoadDiagnosticSessionState(id string) (DiagnosticSessionState, bool, error) {
	var out DiagnosticSessionState
	var counts string
	err := s.db.QueryRow(
		`SELECT data, retry_counts, retry_total FROM diagnostic_sessions WHERE id = ?`, id,
	).Scan(&out.Data, &counts, &out.RetryTotal)
	if errors.Is(err, sql.ErrNoRows) {
		return DiagnosticSessionState{}, false, nil
	}
	if err != nil {
		return DiagnosticSessionState{}, false, fmt.Errorf("load diagnostic session state: %w", err)
	}
	decoded, err := decodeRetryCounts(counts)
	if err != nil {
		return DiagnosticSessionState{}, false, err
	}
	out.RetryCounts = decoded
	return out, true, nil
}

func (s *PostgresStore) SaveDiagnosticSessionState(id, studentID string, data []byte, retryCounts map[string]int, retryTotal int) error {
	if id == "" {
		return fmt.Errorf("save diagnostic session state: empty id")
	}
	counts, err := encodeRetryCounts(retryCounts)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO diagnostic_sessions (id, student_id, data, updated_at, retry_counts, retry_total)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (id) DO UPDATE SET
		   student_id   = EXCLUDED.student_id,
		   data         = EXCLUDED.data,
		   updated_at   = EXCLUDED.updated_at,
		   retry_counts = EXCLUDED.retry_counts,
		   retry_total  = EXCLUDED.retry_total`,
		id, studentID, data, time.Now().UTC().UnixNano(), counts, retryTotal)
	if err != nil {
		return fmt.Errorf("save diagnostic session state: %w", err)
	}
	return nil
}

func (s *PostgresStore) LoadDiagnosticSessionState(id string) (DiagnosticSessionState, bool, error) {
	var out DiagnosticSessionState
	var counts string
	err := s.db.QueryRow(
		`SELECT data, retry_counts, retry_total FROM diagnostic_sessions WHERE id = $1`, id,
	).Scan(&out.Data, &counts, &out.RetryTotal)
	if errors.Is(err, sql.ErrNoRows) {
		return DiagnosticSessionState{}, false, nil
	}
	if err != nil {
		return DiagnosticSessionState{}, false, fmt.Errorf("load diagnostic session state: %w", err)
	}
	decoded, err := decodeRetryCounts(counts)
	if err != nil {
		return DiagnosticSessionState{}, false, err
	}
	out.RetryCounts = decoded
	return out, true, nil
}
