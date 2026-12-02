package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ReasoningAttempt is one answer in the Reasoning Lab. It is deliberately
// separate from AttemptEntry: the lab awards no XP, writes no progress and is
// not tied to a study session, so reusing the learning-evidence table would
// make it look like practice.
type ReasoningAttempt struct {
	ID         int64  `json:"attempt_id"`
	StudentID  string `json:"-"`
	ExerciseID string `json:"exercise_id"`
	Kind       string `json:"kind"`
	ConceptID  string `json:"concept_id"`
	Submission string `json:"-"`
	// AttemptKey is the client's idempotency key. It is never served. An empty
	// key is allowed for older clients and records a new row each time.
	AttemptKey string    `json:"-"`
	Score      int       `json:"score"`
	Correct    bool      `json:"correct"`
	Feedback   string    `json:"feedback"`
	CreatedAt  time.Time `json:"created_at"`
}

// ReasoningSummary is one concept's attempt count, best score and latest
// attempt. It is computed from reasoning_attempts and is not a mastery record.
type ReasoningSummary struct {
	ConceptID   string    `json:"concept_id"`
	Attempts    int       `json:"attempts"`
	BestScore   int       `json:"best_score"`
	LastAttempt time.Time `json:"last_attempt"`
}

// ReasoningStore is implemented by both SQL stores. It is optional from the
// server's point of view: a test double that does not implement it simply
// cannot record lab attempts.
type ReasoningStore interface {
	// RecordReasoningAttempt returns the stored row and whether an existing row
	// with the same (student, attempt key) was returned instead of inserting.
	RecordReasoningAttempt(a ReasoningAttempt) (ReasoningAttempt, bool, error)
	GetReasoningAttempt(studentID, attemptKey string) (ReasoningAttempt, bool, error)
	ListReasoningAttempts(studentID string, limit int) ([]ReasoningAttempt, error)
	ListReasoningSummary(studentID string) ([]ReasoningSummary, error)
}

type reasoningAccess struct {
	db       *sql.DB
	rebind   func(string) string
	postgres bool
}

func (s *SQLiteStore) Reasoning() ReasoningStore {
	return reasoningAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) Reasoning() ReasoningStore {
	return reasoningAccess{db: s.db, rebind: rebindDollars, postgres: true}
}

func (a reasoningAccess) RecordReasoningAttempt(attempt ReasoningAttempt) (ReasoningAttempt, bool, error) {
	if attempt.CreatedAt.IsZero() {
		attempt.CreatedAt = time.Now().UTC()
	}
	if attempt.StudentID == "" || attempt.ExerciseID == "" || attempt.Kind == "" || attempt.ConceptID == "" {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: student, exercise, kind and concept are required")
	}
	if attempt.Score < 0 || attempt.Score > 100 {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: score %d is outside 0..100", attempt.Score)
	}
	if len(attempt.AttemptKey) > 128 {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: attempt key is too long")
	}
	if a.postgres {
		if attempt.AttemptKey == "" {
			var id int64
			err := a.db.QueryRowContext(context.Background(), a.rebind(`
				INSERT INTO reasoning_attempts
					(student_id, exercise_id, kind, concept_id, submission, attempt_key, score, correct, feedback, created_at)
				VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?)
				RETURNING id
			`), attempt.StudentID, attempt.ExerciseID, attempt.Kind, attempt.ConceptID,
				attempt.Submission, attempt.Score, attempt.Correct, attempt.Feedback,
				attempt.CreatedAt.UnixNano()).Scan(&id)
			if err != nil {
				return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: write: %w", err)
			}
			attempt.ID = id
			return attempt, false, nil
		}
		var id int64
		err := a.db.QueryRowContext(context.Background(), a.rebind(`
			INSERT INTO reasoning_attempts
				(student_id, exercise_id, kind, concept_id, submission, attempt_key, score, correct, feedback, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT DO NOTHING
			RETURNING id
		`), attempt.StudentID, attempt.ExerciseID, attempt.Kind, attempt.ConceptID,
			attempt.Submission, attempt.AttemptKey, attempt.Score, attempt.Correct, attempt.Feedback,
			attempt.CreatedAt.UnixNano()).Scan(&id)
		if err == sql.ErrNoRows {
			existing, ok, lookupErr := a.GetReasoningAttempt(attempt.StudentID, attempt.AttemptKey)
			if lookupErr != nil {
				return ReasoningAttempt{}, false, lookupErr
			}
			if !ok {
				return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: idempotency key conflicted but the stored row was not found")
			}
			return existing, true, nil
		}
		if err != nil {
			return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: write: %w", err)
		}
		attempt.ID = id
		return attempt, false, nil
	}
	if attempt.AttemptKey == "" {
		result, err := a.db.ExecContext(context.Background(), a.rebind(`
			INSERT INTO reasoning_attempts
				(student_id, exercise_id, kind, concept_id, submission, attempt_key, score, correct, feedback, created_at)
			VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?)
		`), attempt.StudentID, attempt.ExerciseID, attempt.Kind, attempt.ConceptID,
			attempt.Submission, attempt.Score, attempt.Correct, attempt.Feedback,
			attempt.CreatedAt.UnixNano())
		if err != nil {
			return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: write: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: last insert id: %w", err)
		}
		attempt.ID = id
		return attempt, false, nil
	}
	result, err := a.db.ExecContext(context.Background(), a.rebind(`
		INSERT INTO reasoning_attempts
			(student_id, exercise_id, kind, concept_id, submission, attempt_key, score, correct, feedback, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`), attempt.StudentID, attempt.ExerciseID, attempt.Kind, attempt.ConceptID,
		attempt.Submission, attempt.AttemptKey, attempt.Score, attempt.Correct, attempt.Feedback,
		attempt.CreatedAt.UnixNano())
	if err != nil {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: write: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: rows affected: %w", err)
	}
	if inserted == 0 {
		existing, ok, lookupErr := a.GetReasoningAttempt(attempt.StudentID, attempt.AttemptKey)
		if lookupErr != nil {
			return ReasoningAttempt{}, false, lookupErr
		}
		if !ok {
			return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: idempotency key conflicted but the stored row was not found")
		}
		return existing, true, nil
	}
	id, err := result.LastInsertId()
	if err != nil {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: last insert id: %w", err)
	}
	attempt.ID = id
	return attempt, false, nil
}

func (a reasoningAccess) GetReasoningAttempt(studentID, attemptKey string) (ReasoningAttempt, bool, error) {
	if attemptKey == "" {
		return ReasoningAttempt{}, false, nil
	}
	var (
		attempt   ReasoningAttempt
		createdAt int64
	)
	err := a.db.QueryRowContext(context.Background(), a.rebind(`
		SELECT id, exercise_id, kind, concept_id, score, correct, feedback, created_at
		FROM reasoning_attempts
		WHERE student_id = ? AND attempt_key = ?
		LIMIT 1
	`), studentID, attemptKey).Scan(&attempt.ID, &attempt.ExerciseID, &attempt.Kind, &attempt.ConceptID,
		&attempt.Score, &attempt.Correct, &attempt.Feedback, &createdAt)
	if err == sql.ErrNoRows {
		return ReasoningAttempt{}, false, nil
	}
	if err != nil {
		return ReasoningAttempt{}, false, fmt.Errorf("reasoning attempt: lookup: %w", err)
	}
	attempt.StudentID = studentID
	attempt.AttemptKey = attemptKey
	attempt.CreatedAt = time.Unix(0, createdAt).UTC()
	return attempt, true, nil
}

func (a reasoningAccess) ListReasoningAttempts(studentID string, limit int) ([]ReasoningAttempt, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT id, exercise_id, kind, concept_id, score, correct, feedback, created_at
		FROM reasoning_attempts
		WHERE student_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`), studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("reasoning attempt: list: %w", err)
	}
	defer rows.Close()
	out := make([]ReasoningAttempt, 0)
	for rows.Next() {
		var (
			attempt   ReasoningAttempt
			createdAt int64
		)
		if err := rows.Scan(&attempt.ID, &attempt.ExerciseID, &attempt.Kind, &attempt.ConceptID,
			&attempt.Score, &attempt.Correct, &attempt.Feedback, &createdAt); err != nil {
			return nil, fmt.Errorf("reasoning attempt: scan: %w", err)
		}
		attempt.StudentID = studentID
		attempt.CreatedAt = time.Unix(0, createdAt).UTC()
		out = append(out, attempt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reasoning attempt: list: %w", err)
	}
	return out, nil
}

func (a reasoningAccess) ListReasoningSummary(studentID string) ([]ReasoningSummary, error) {
	rows, err := a.db.QueryContext(context.Background(), a.rebind(`
		SELECT concept_id, COUNT(*), MAX(score), MAX(created_at)
		FROM reasoning_attempts
		WHERE student_id = ?
		GROUP BY concept_id
		ORDER BY MAX(created_at) DESC
	`), studentID)
	if err != nil {
		return nil, fmt.Errorf("reasoning summary: query: %w", err)
	}
	defer rows.Close()
	out := make([]ReasoningSummary, 0)
	for rows.Next() {
		var (
			row       ReasoningSummary
			createdAt int64
		)
		if err := rows.Scan(&row.ConceptID, &row.Attempts, &row.BestScore, &createdAt); err != nil {
			return nil, fmt.Errorf("reasoning summary: scan: %w", err)
		}
		row.LastAttempt = time.Unix(0, createdAt).UTC()
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reasoning summary: rows: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) RecordReasoningAttempt(a ReasoningAttempt) (ReasoningAttempt, bool, error) {
	return s.Reasoning().RecordReasoningAttempt(a)
}

func (s *SQLiteStore) GetReasoningAttempt(studentID, attemptKey string) (ReasoningAttempt, bool, error) {
	return s.Reasoning().GetReasoningAttempt(studentID, attemptKey)
}

func (s *SQLiteStore) ListReasoningAttempts(studentID string, limit int) ([]ReasoningAttempt, error) {
	return s.Reasoning().ListReasoningAttempts(studentID, limit)
}

func (s *SQLiteStore) ListReasoningSummary(studentID string) ([]ReasoningSummary, error) {
	return s.Reasoning().ListReasoningSummary(studentID)
}

func (s *PostgresStore) RecordReasoningAttempt(a ReasoningAttempt) (ReasoningAttempt, bool, error) {
	return s.Reasoning().RecordReasoningAttempt(a)
}

func (s *PostgresStore) GetReasoningAttempt(studentID, attemptKey string) (ReasoningAttempt, bool, error) {
	return s.Reasoning().GetReasoningAttempt(studentID, attemptKey)
}

func (s *PostgresStore) ListReasoningAttempts(studentID string, limit int) ([]ReasoningAttempt, error) {
	return s.Reasoning().ListReasoningAttempts(studentID, limit)
}

func (s *PostgresStore) ListReasoningSummary(studentID string) ([]ReasoningSummary, error) {
	return s.Reasoning().ListReasoningSummary(studentID)
}

var (
	_ ReasoningStore = (*SQLiteStore)(nil)
	_ ReasoningStore = (*PostgresStore)(nil)
)
