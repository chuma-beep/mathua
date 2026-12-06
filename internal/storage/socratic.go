package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// SocraticSessionRecord is one persisted structured Socratic tutoring session.
// Like ReasoningAttempt, it is deliberately separate from learning evidence:
// tutoring sessions never award XP and never mutate FSRS mastery state.
type SocraticSessionRecord struct {
	ID               string    `json:"id"`
	StudentID        string    `json:"-"`
	Surface          string    `json:"surface"`
	TopicTitle       string    `json:"topic_title"`
	SourceRefJSON    string    `json:"source_ref_json"`
	Phase            string    `json:"phase"`
	TargetLevel      int       `json:"target_level"`
	DifficultyBias   int       `json:"difficulty_bias"`
	ActiveSubskillID string    `json:"active_subskill_id"`
	StateJSON        string    `json:"state_json"`
	TurnsJSON        string    `json:"turns_json"`
	SummaryNotes     string    `json:"summary_notes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// SocraticStore is implemented by both SQLiteStore and PostgresStore.
type SocraticStore interface {
	CreateSocraticSession(rec SocraticSessionRecord) (SocraticSessionRecord, error)
	GetSocraticSession(studentID, sessionID string) (*SocraticSessionRecord, error)
	UpdateSocraticSession(rec SocraticSessionRecord) error
	ListSocraticSessions(studentID string, limit int) ([]SocraticSessionRecord, error)
	DeleteSocraticSession(studentID, sessionID string) (bool, error)
}

type socraticAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) Socratic() SocraticStore {
	return socraticAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) Socratic() SocraticStore {
	return socraticAccess{db: s.db, rebind: rebindDollars}
}

func (a socraticAccess) CreateSocraticSession(rec SocraticSessionRecord) (SocraticSessionRecord, error) {
	rec.ID = strings.TrimSpace(rec.ID)
	rec.StudentID = strings.TrimSpace(rec.StudentID)
	rec.Surface = strings.TrimSpace(rec.Surface)
	rec.TopicTitle = strings.TrimSpace(rec.TopicTitle)
	rec.Phase = strings.TrimSpace(rec.Phase)
	if rec.ID == "" || rec.StudentID == "" || rec.Surface == "" || rec.TopicTitle == "" || rec.Phase == "" {
		return SocraticSessionRecord{}, fmt.Errorf("socratic session: id, student, surface, topic_title and phase are required")
	}
	if rec.TargetLevel != 4 && rec.TargetLevel != 5 {
		rec.TargetLevel = 4
	}
	if rec.SourceRefJSON == "" {
		rec.SourceRefJSON = "{}"
	}
	if rec.StateJSON == "" {
		rec.StateJSON = "{}"
	}
	if rec.TurnsJSON == "" {
		rec.TurnsJSON = "[]"
	}
	now := time.Now().UTC()
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = now
	}
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = rec.CreatedAt
	}
	_, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO socratic_sessions (
			id, student_id, surface, topic_title, source_ref_json,
			phase, target_level, difficulty_bias, active_subskill_id,
			state_json, turns_json, summary_notes, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		rec.ID, rec.StudentID, rec.Surface, rec.TopicTitle, rec.SourceRefJSON,
		rec.Phase, rec.TargetLevel, rec.DifficultyBias, rec.ActiveSubskillID,
		rec.StateJSON, rec.TurnsJSON, rec.SummaryNotes,
		rec.CreatedAt.UnixNano(), rec.UpdatedAt.UnixNano(),
	)
	if err != nil {
		return SocraticSessionRecord{}, fmt.Errorf("socratic session: create: %w", err)
	}
	return rec, nil
}

func (a socraticAccess) GetSocraticSession(studentID, sessionID string) (*SocraticSessionRecord, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(sessionID) == "" {
		return nil, nil
	}
	var rec SocraticSessionRecord
	var createdNs, updatedNs int64
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, student_id, surface, topic_title, source_ref_json,
		       phase, target_level, difficulty_bias, active_subskill_id,
		       state_json, turns_json, summary_notes, created_at, updated_at
		FROM socratic_sessions
		WHERE id = ? AND student_id = ?
	`), sessionID, studentID).Scan(
		&rec.ID, &rec.StudentID, &rec.Surface, &rec.TopicTitle, &rec.SourceRefJSON,
		&rec.Phase, &rec.TargetLevel, &rec.DifficultyBias, &rec.ActiveSubskillID,
		&rec.StateJSON, &rec.TurnsJSON, &rec.SummaryNotes, &createdNs, &updatedNs,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("socratic session: get: %w", err)
	}
	rec.CreatedAt = time.Unix(0, createdNs).UTC()
	rec.UpdatedAt = time.Unix(0, updatedNs).UTC()
	return &rec, nil
}

func (a socraticAccess) UpdateSocraticSession(rec SocraticSessionRecord) error {
	if strings.TrimSpace(rec.ID) == "" || strings.TrimSpace(rec.StudentID) == "" {
		return fmt.Errorf("socratic session: id and student_id are required")
	}
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = time.Now().UTC()
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		UPDATE socratic_sessions
		SET phase = ?,
		    target_level = ?,
		    difficulty_bias = ?,
		    active_subskill_id = ?,
		    state_json = ?,
		    turns_json = ?,
		    summary_notes = ?,
		    updated_at = ?
		WHERE id = ? AND student_id = ?
	`),
		rec.Phase, rec.TargetLevel, rec.DifficultyBias, rec.ActiveSubskillID,
		rec.StateJSON, rec.TurnsJSON, rec.SummaryNotes, rec.UpdatedAt.UnixNano(),
		rec.ID, rec.StudentID,
	)
	if err != nil {
		return fmt.Errorf("socratic session: update: %w", err)
	}
	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (a socraticAccess) ListSocraticSessions(studentID string, limit int) ([]SocraticSessionRecord, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 25
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, student_id, surface, topic_title, source_ref_json,
		       phase, target_level, difficulty_bias, active_subskill_id,
		       state_json, turns_json, summary_notes, created_at, updated_at
		FROM socratic_sessions
		WHERE student_id = ?
		ORDER BY updated_at DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("socratic session: list: %w", err)
	}
	defer rows.Close()
	out := make([]SocraticSessionRecord, 0)
	for rows.Next() {
		var rec SocraticSessionRecord
		var createdNs, updatedNs int64
		if err := rows.Scan(
			&rec.ID, &rec.StudentID, &rec.Surface, &rec.TopicTitle, &rec.SourceRefJSON,
			&rec.Phase, &rec.TargetLevel, &rec.DifficultyBias, &rec.ActiveSubskillID,
			&rec.StateJSON, &rec.TurnsJSON, &rec.SummaryNotes, &createdNs, &updatedNs,
		); err != nil {
			return nil, fmt.Errorf("socratic session: scan: %w", err)
		}
		rec.CreatedAt = time.Unix(0, createdNs).UTC()
		rec.UpdatedAt = time.Unix(0, updatedNs).UTC()
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("socratic session: iterate: %w", err)
	}
	return out, nil
}

func (a socraticAccess) DeleteSocraticSession(studentID, sessionID string) (bool, error) {
	if strings.TrimSpace(studentID) == "" || strings.TrimSpace(sessionID) == "" {
		return false, nil
	}
	res, err := a.db.ExecContext(context.Background(), a.rebind(`
		DELETE FROM socratic_sessions
		WHERE id = ? AND student_id = ?
	`), sessionID, studentID)
	if err != nil {
		return false, fmt.Errorf("socratic session: delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, nil
	}
	return rows > 0, nil
}
