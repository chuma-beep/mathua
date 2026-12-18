package storage

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// EffortStats is the aggregate of one task's effort signals that the XP policy
// reads. Computing it in SQL avoids serializing and decoding every signal as
// JSON on every submitted answer.
type EffortStats struct {
	Attempts     int
	Correct      int
	FastWrong    int
	SameWrong    int
	FastCorrect  int
	LegacyFired  bool
	MaxDiff      float64
	TotalElapsed float64
	XPEarned     int
}

// AnswerAuxContext is the per-answer read the study path needs besides the
// learner's progress: the recent attempts that feed the mastery evidence
// window, the effort aggregates that feed accountability, and the XP facts.
type AnswerAuxContext struct {
	RecentAttempts          []AttemptEntry
	EffortStats             EffortStats
	PerformanceStats        EffortStats
	ExpectedCorrect         float64
	RecentFarmingFast       int
	SameWrongSignatureCount int
	XPTotal                 int
	XPDeductions            int
}

// AnswerAuxQuery names the task and windows the answer aux read needs.
type AnswerAuxQuery struct {
	StudentID          string
	ConceptID          string
	TaskKind           string
	TaskID             string
	AttemptsLimit      int
	SignalsSince       time.Time
	DeductionsSince    time.Time
	FarmingSince       time.Time
	FastAnswerSeconds  float64
	FarmingFastSeconds float64
	SameWrongSeconds   float64
	AnswerSignature    string
}

type attemptAuxJSON struct {
	ID             int64    `json:"id"`
	SessionID      string   `json:"session_id"`
	StudentID      string   `json:"student_id"`
	ConceptID      string   `json:"concept_id"`
	Answer         string   `json:"answer"`
	Expected       string   `json:"expected"`
	Correct        int      `json:"correct"`
	ElapsedSeconds float64  `json:"elapsed_seconds"`
	Timestamp      string   `json:"timestamp"`
	Question       string   `json:"question"`
	Source         string   `json:"source"`
	Explanation    string   `json:"explanation"`
	Difficulty     *float64 `json:"difficulty"`
}

const answerAuxEffortStatsSQL = `
	COUNT(*) AS attempts,
	COALESCE(SUM(CASE WHEN correct <> 0 THEN 1 ELSE 0 END), 0) AS correct,
	COALESCE(SUM(CASE WHEN correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0 AND elapsed_seconds < $FAST_ANSWER THEN 1 ELSE 0 END), 0) AS fast_wrong,
	COALESCE(SUM(CASE WHEN correct <> 0 AND elapsed_seconds >= 0 AND elapsed_seconds < $FARMING_FAST THEN 1 ELSE 0 END), 0) AS fast_correct,
	COALESCE(MAX(CASE WHEN legacy_penalty <> 0 THEN 1 ELSE 0 END), 0) AS legacy_fired,
	COALESCE(MAX(difficulty), 0) AS max_diff,
	COALESCE(SUM(elapsed_seconds), 0) AS total_elapsed,
	COALESCE(SUM(CASE WHEN xp_earned > 0 THEN xp_earned ELSE 0 END), 0) AS xp_earned`

func (s *PostgresStore) GetAnswerAuxContext(q AnswerAuxQuery) (*AnswerAuxContext, error) {
	attemptsLimit := q.AttemptsLimit
	if attemptsLimit <= 0 {
		attemptsLimit = 10
	}
	effortStatsSQL := answerAuxEffortStatsSQL
	effortStatsSQL = strings.ReplaceAll(effortStatsSQL, "$FAST_ANSWER", "$5")
	effortStatsSQL = strings.ReplaceAll(effortStatsSQL, "$FARMING_FAST", "$6")
	perfStatsSQL := effortStatsSQL
	row := s.db.QueryRow(`
		WITH task_sig AS (
			SELECT correct, dont_know, legacy_penalty, elapsed_seconds, difficulty, xp_earned, answer_signature
			FROM effort_signals
			WHERE student_id = $1 AND task_kind = $2 AND task_id = $3 AND created_at >= $4
		),
		task_stats AS (
			SELECT `+effortStatsSQL+`
			FROM task_sig
		),
		same_wrong AS (
			SELECT COALESCE(MAX(cnt), 0) AS same_wrong FROM (
				SELECT COUNT(*) AS cnt FROM task_sig
				WHERE correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0
				  AND elapsed_seconds < $7 AND answer_signature <> ''
				GROUP BY answer_signature
			) x
		),
		perf_stats AS (
			SELECT `+perfStatsSQL+`
			FROM task_sig WHERE dont_know = 0
		),
		perf_expected AS (
			SELECT COALESCE(SUM(CASE
				WHEN difficulty IS NULL OR difficulty <= 0 THEN 0.50
				WHEN difficulty > 1 THEN 0.872
				WHEN difficulty < 0.35 THEN 0.83
				WHEN difficulty < 0.50 THEN 0.89
				WHEN difficulty < 0.575 THEN 0.944
				WHEN difficulty < 0.70 THEN 0.85
				ELSE 0.872 END), 0) AS expected
			FROM task_sig WHERE dont_know = 0
		),
		recent_farming AS (
			SELECT COUNT(*) AS cnt FROM effort_signals
			WHERE student_id = $1 AND created_at >= $8
			  AND correct <> 0 AND mastered <> 0
			  AND elapsed_seconds >= 0 AND elapsed_seconds < $6
		)
		SELECT
			COALESCE((
				SELECT json_agg(json_build_object(
					'id', a.id, 'session_id', a.session_id, 'student_id', a.student_id,
					'concept_id', a.concept_id, 'answer', a.answer, 'expected', a.expected,
					'correct', a.correct, 'elapsed_seconds', a.elapsed_seconds,
					'timestamp', a.timestamp, 'question', a.question, 'source', a.source,
					'explanation', a.explanation, 'difficulty', a.difficulty
				) ORDER BY a.timestamp DESC, a.id DESC)
				FROM (
					SELECT id, session_id, student_id, concept_id, answer, expected,
					       correct, elapsed_seconds, timestamp, question, source,
					       explanation, difficulty
					FROM attempts
					WHERE student_id = $1 AND concept_id = $9
					ORDER BY timestamp DESC, id DESC
					LIMIT $10
				) a
			), '[]'::json)::text,
			ts.attempts, ts.correct, ts.fast_wrong, sw.same_wrong, ts.fast_correct,
			ts.legacy_fired, ts.max_diff, ts.total_elapsed, ts.xp_earned,
			ps.attempts, ps.correct, ps.fast_wrong, sw.same_wrong, ps.fast_correct,
			ps.legacy_fired, ps.max_diff, ps.total_elapsed, ps.xp_earned,
			pe.expected, rf.cnt,
			COALESCE((SELECT xp_total FROM students WHERE id = $1), 0),
			(SELECT COUNT(*) FROM xp_events
			 WHERE student_id = $1 AND amount < 0
			   AND reason IN ('accountability:insufficient_effort',
			                  'accountability:repeated_guessing',
			                  'accountability:farming')
			   AND created_at >= $11),
			(SELECT COUNT(*) FROM task_sig
			 WHERE correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0
			   AND elapsed_seconds < $12 AND answer_signature <> '' AND answer_signature = $13)
		FROM task_stats ts, same_wrong sw, perf_stats ps, perf_expected pe, recent_farming rf
	`, q.StudentID, q.TaskKind, q.TaskID, signalTime(q.SignalsSince),
		q.FastAnswerSeconds, q.FarmingFastSeconds, q.SameWrongSeconds,
		signalTime(q.FarmingSince), q.ConceptID, attemptsLimit, signalTime(q.DeductionsSince),
		q.SameWrongSeconds, q.AnswerSignature)
	return scanAnswerAuxRow(row)
}

func (s *SQLiteStore) GetAnswerAuxContext(q AnswerAuxQuery) (*AnswerAuxContext, error) {
	attemptsLimit := q.AttemptsLimit
	if attemptsLimit <= 0 {
		attemptsLimit = 10
	}
	effortStatsSQL := answerAuxEffortStatsSQL
	effortStatsSQL = strings.ReplaceAll(effortStatsSQL, "$FAST_ANSWER", "?5")
	effortStatsSQL = strings.ReplaceAll(effortStatsSQL, "$FARMING_FAST", "?6")
	perfStatsSQL := effortStatsSQL
	row := s.db.QueryRow(`
		WITH task_sig AS (
			SELECT correct, dont_know, legacy_penalty, elapsed_seconds, difficulty, xp_earned, answer_signature
			FROM effort_signals
			WHERE student_id = ?1 AND task_kind = ?2 AND task_id = ?3 AND created_at >= ?4
		),
		task_stats AS (
			SELECT `+effortStatsSQL+`
			FROM task_sig
		),
		same_wrong AS (
			SELECT COALESCE(MAX(cnt), 0) AS same_wrong FROM (
				SELECT COUNT(*) AS cnt FROM task_sig
				WHERE correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0
				  AND elapsed_seconds < ?7 AND answer_signature <> ''
				GROUP BY answer_signature
			) x
		),
		perf_stats AS (
			SELECT `+perfStatsSQL+`
			FROM task_sig WHERE dont_know = 0
		),
		perf_expected AS (
			SELECT COALESCE(SUM(CASE
				WHEN difficulty IS NULL OR difficulty <= 0 THEN 0.50
				WHEN difficulty > 1 THEN 0.872
				WHEN difficulty < 0.35 THEN 0.83
				WHEN difficulty < 0.50 THEN 0.89
				WHEN difficulty < 0.575 THEN 0.944
				WHEN difficulty < 0.70 THEN 0.85
				ELSE 0.872 END), 0) AS expected
			FROM task_sig WHERE dont_know = 0
		),
		recent_farming AS (
			SELECT COUNT(*) AS cnt FROM effort_signals
			WHERE student_id = ?1 AND created_at >= ?8
			  AND correct <> 0 AND mastered <> 0
			  AND elapsed_seconds >= 0 AND elapsed_seconds < ?6
		)
		SELECT
			COALESCE((
				SELECT json_group_array(json_object(
					'id', a.id, 'session_id', a.session_id, 'student_id', a.student_id,
					'concept_id', a.concept_id, 'answer', a.answer, 'expected', a.expected,
					'correct', a.correct, 'elapsed_seconds', a.elapsed_seconds,
					'timestamp', a.timestamp, 'question', a.question, 'source', a.source,
					'explanation', a.explanation, 'difficulty', a.difficulty
				))
				FROM (
					SELECT id, session_id, student_id, concept_id, answer, expected,
					       correct, elapsed_seconds, timestamp, question, source,
					       explanation, difficulty
					FROM attempts
					WHERE student_id = ?1 AND concept_id = ?9
					ORDER BY timestamp DESC, id DESC
					LIMIT ?10
				) a
			), '[]'),
			ts.attempts, ts.correct, ts.fast_wrong, sw.same_wrong, ts.fast_correct,
			ts.legacy_fired, ts.max_diff, ts.total_elapsed, ts.xp_earned,
			ps.attempts, ps.correct, ps.fast_wrong, sw.same_wrong, ps.fast_correct,
			ps.legacy_fired, ps.max_diff, ps.total_elapsed, ps.xp_earned,
			pe.expected, rf.cnt,
			COALESCE((SELECT xp_total FROM students WHERE id = ?1), 0),
			(SELECT COUNT(*) FROM xp_events
			 WHERE student_id = ?1 AND amount < 0
			   AND reason IN ('accountability:insufficient_effort',
			                  'accountability:repeated_guessing',
			                  'accountability:farming')
			   AND created_at >= ?11),
			(SELECT COUNT(*) FROM task_sig
			 WHERE correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0
			   AND elapsed_seconds < ?12 AND answer_signature <> '' AND answer_signature = ?13)
		FROM task_stats ts, same_wrong sw, perf_stats ps, perf_expected pe, recent_farming rf
	`, q.StudentID, q.TaskKind, q.TaskID, signalTime(q.SignalsSince),
		q.FastAnswerSeconds, q.FarmingFastSeconds, q.SameWrongSeconds,
		signalTime(q.FarmingSince), q.ConceptID, attemptsLimit, signalTime(q.DeductionsSince),
		q.SameWrongSeconds, q.AnswerSignature)
	return scanAnswerAuxRow(row)
}

type answerAuxScanner interface {
	Scan(dest ...any) error
}

func scanAnswerAuxRow(row answerAuxScanner) (*AnswerAuxContext, error) {
	var attemptsJSON string
	var es, ps EffortStats
	var esLegacy, psLegacy int
	var expected float64
	var farming, sigWrong int
	var xpTotal, deductions int
	if err := row.Scan(
		&attemptsJSON,
		&es.Attempts, &es.Correct, &es.FastWrong, &es.SameWrong, &es.FastCorrect,
		&esLegacy, &es.MaxDiff, &es.TotalElapsed, &es.XPEarned,
		&ps.Attempts, &ps.Correct, &ps.FastWrong, &ps.SameWrong, &ps.FastCorrect,
		&psLegacy, &ps.MaxDiff, &ps.TotalElapsed, &ps.XPEarned,
		&expected, &farming, &xpTotal, &deductions, &sigWrong,
	); err != nil {
		return nil, fmt.Errorf("get answer aux context: %w", err)
	}
	es.LegacyFired = esLegacy != 0
	ps.LegacyFired = psLegacy != 0
	recent, err := decodeAttemptsJSON(attemptsJSON)
	if err != nil {
		return nil, err
	}
	return &AnswerAuxContext{
		RecentAttempts:          recent,
		EffortStats:             es,
		PerformanceStats:        ps,
		ExpectedCorrect:         expected,
		RecentFarmingFast:       farming,
		SameWrongSignatureCount: sigWrong,
		XPTotal:                 xpTotal,
		XPDeductions:            deductions,
	}, nil
}

func decodeAttemptsJSON(raw string) ([]AttemptEntry, error) {
	if raw == "" {
		return nil, nil
	}
	var attempts []attemptAuxJSON
	if err := json.Unmarshal([]byte(raw), &attempts); err != nil {
		return nil, fmt.Errorf("decode answer aux attempts: %w", err)
	}
	recent := make([]AttemptEntry, 0, len(attempts))
	for _, a := range attempts {
		recent = append(recent, AttemptEntry{
			ID:             a.ID,
			SessionID:      a.SessionID,
			StudentID:      a.StudentID,
			ConceptID:      a.ConceptID,
			Answer:         a.Answer,
			Expected:       a.Expected,
			Correct:        a.Correct != 0,
			ElapsedSeconds: a.ElapsedSeconds,
			Timestamp:      parseAttemptTimestamp(a.Timestamp),
			Question:       a.Question,
			Source:         a.Source,
			Explanation:    a.Explanation,
			Difficulty:     a.Difficulty,
		})
	}
	// The query returns newest first; the evidence window expects oldest last.
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}
	return recent, nil
}
