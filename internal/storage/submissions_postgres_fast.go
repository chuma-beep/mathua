package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// commitStudySubmissionPostgresFast writes the common study answer path in one
// statement. A transaction with ten sequential statements costs ten network
// round trips to a managed Postgres; the same durable rows can be written by
// data-modifying CTEs in one atomic statement. Replay, payload mismatch and
// in-progress errors keep the same contract as commitStudySubmissionTx.
func commitStudySubmissionPostgresFast(db *sql.DB, c StudySubmissionCommit) (StudySubmissionOutcome, error) {
	if c.StudentID == "" || c.SubmissionID == "" || c.Operation == "" {
		return StudySubmissionOutcome{}, fmt.Errorf("study submission: missing scope")
	}
	if c.RequestHash == "" {
		return StudySubmissionOutcome{}, fmt.Errorf("study submission: missing request hash")
	}
	now := time.Now().UTC().UnixNano()
	args := make([]any, 0, 48)
	ph := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	ctes := []string{
		`seq AS (SELECT nextval(pg_get_serial_sequence('attempts','id'))::bigint AS id)`,
		fmt.Sprintf(`ins_sub AS (
			INSERT INTO answer_submissions
				(student_id, operation, submission_id, request_hash, response_json, attempt_id, created_at)
			SELECT %s, %s, %s, %s, %s, seq.id, %s FROM seq
			ON CONFLICT (student_id, operation, submission_id) DO NOTHING
			RETURNING attempt_id
		)`, ph(c.StudentID), ph(c.Operation), ph(c.SubmissionID), ph(c.RequestHash), ph(c.ResponseJSON), ph(now)),
		fmt.Sprintf(`ins_attempt AS (
			INSERT INTO attempts
				(id, session_id, student_id, concept_id, answer, expected,
				 correct, elapsed_seconds, timestamp, question, source, explanation, difficulty)
			SELECT s.attempt_id::integer, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
			FROM ins_sub s
			RETURNING id
		)`,
			ph(c.Attempt.SessionID), ph(c.Attempt.StudentID), ph(c.Attempt.ConceptID),
			ph(c.Attempt.Answer), ph(c.Attempt.Expected), ph(boolToInt(c.Attempt.Correct)),
			ph(c.Attempt.ElapsedSeconds), ph(c.Attempt.Timestamp.Format(time.RFC3339)),
			ph(c.Attempt.Question), ph(c.Attempt.Source), ph(c.Attempt.Explanation), ph(c.Attempt.Difficulty)),
	}
	if len(c.Effects) > 0 {
		var values []string
		for _, effect := range c.Effects {
			if effect.Effect == "" {
				continue
			}
			values = append(values, fmt.Sprintf("(%s, %s)", ph(effect.Effect), ph(effect.PayloadJSON)))
		}
		if len(values) > 0 {
			ctes = append(ctes, fmt.Sprintf(`ins_effects AS (
				INSERT INTO study_answer_effects
					(student_id, submission_id, effect, payload_json, created_at, next_attempt_at)
				SELECT %s, %s, v.effect, v.payload_json, %s, %s
				FROM ins_attempt
				CROSS JOIN (VALUES %s) AS v(effect, payload_json)
				ON CONFLICT (student_id, submission_id, effect) DO NOTHING
			)`, ph(c.StudentID), ph(c.SubmissionID), ph(now), ph(now), strings.Join(values, ",")))
		}
	}
	if c.Progress != nil {
		p := c.Progress
		ctes = append(ctes, fmt.Sprintf(`upsert_progress AS (
			INSERT INTO concept_progress
				(student_id, concept_id, status, streak, best_streak,
				 avg_response_time, attempts, last_attempted, last_reviewed,
				 next_review_due, sm2_repetitions, sm2_interval, sm2_efactor,
				 mastered_at, weakness_score, placement_seeded, is_provisional,
				 fsrs_stability, fsrs_difficulty, fsrs_last_review)
			SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
			FROM ins_attempt
			ON CONFLICT (student_id, concept_id) DO UPDATE SET
				status = excluded.status,
				streak = excluded.streak,
				best_streak = excluded.best_streak,
				avg_response_time = excluded.avg_response_time,
				attempts = excluded.attempts,
				last_attempted = excluded.last_attempted,
				last_reviewed = excluded.last_reviewed,
				next_review_due = excluded.next_review_due,
				sm2_repetitions = excluded.sm2_repetitions,
				sm2_interval = excluded.sm2_interval,
				sm2_efactor = excluded.sm2_efactor,
				mastered_at = excluded.mastered_at,
				weakness_score = excluded.weakness_score,
				placement_seeded = excluded.placement_seeded,
				is_provisional = excluded.is_provisional,
				fsrs_stability = excluded.fsrs_stability,
				fsrs_difficulty = excluded.fsrs_difficulty,
				fsrs_last_review = excluded.fsrs_last_review
		)`,
			ph(p.StudentID), ph(p.ConceptID), ph(p.Status), ph(p.Streak), ph(p.BestStreak),
			ph(p.AvgResponseTime), ph(p.Attempts), ph(nullTime(p.LastAttempted)), ph(nullTime(p.LastReviewed)),
			ph(nullTime(p.NextReviewDue)), ph(p.SM2Repetitions), ph(p.SM2Interval), ph(p.SM2EFactor),
			ph(nullTime(p.MasteredAt)), ph(p.WeaknessScore), ph(boolToInt(p.PlacementSeeded)), ph(boolToInt(p.IsProvisional)),
			ph(nullFloat(p.FSRSStability)), ph(nullFloat(p.FSRSDifficulty)), ph(nullTime(p.FSRSLastReview))))
	}
	if c.TopicSpeed != nil {
		ts := *c.TopicSpeed
		if ts.LearningSpeed < 0.5 {
			ts.LearningSpeed = 0.5
		}
		if ts.LearningSpeed > 2.0 {
			ts.LearningSpeed = 2.0
		}
		if ts.EFactor == 0 {
			ts.EFactor = 2.5
		}
		ctes = append(ctes, fmt.Sprintf(`upsert_speed AS (
			INSERT INTO student_topic_speed
				(student_id, concept_id, efactor, interval, repetitions, learning_speed, updated_at)
			SELECT %s, %s, %s, %s, %s, %s, %s FROM ins_attempt
			ON CONFLICT (student_id, concept_id) DO UPDATE SET
				efactor = excluded.efactor,
				interval = excluded.interval,
				repetitions = excluded.repetitions,
				learning_speed = excluded.learning_speed,
				updated_at = excluded.updated_at
		)`, ph(ts.StudentID), ph(ts.ConceptID), ph(ts.EFactor), ph(ts.Interval), ph(ts.Repetitions), ph(ts.LearningSpeed), ph(time.Now().UTC().Format("2006-01-02 15:04:05"))))
	}
	if c.XPAmount != 0 {
		amountPh := ph(c.XPAmount)
		todayPh := ph(time.Now().UTC().Format("2006-01-02"))
		ctes = append(ctes,
			fmt.Sprintf(`ins_xp AS (
				INSERT INTO xp_events (student_id, amount, reason, event_key, created_at)
				SELECT %s, %s, %s, 'attempt:' || a.id::text, %s
				FROM ins_attempt a
				WHERE %s <> 0
				ON CONFLICT (student_id, event_key) DO NOTHING
				RETURNING 1
			)`, ph(c.StudentID), amountPh, ph(c.XPReason), ph(now), amountPh),
			fmt.Sprintf(`upd_student AS (
				UPDATE students
				SET xp_total = xp_total + %s,
				    xp_today = CASE WHEN xp_date = %s THEN xp_today + %s ELSE %s END,
				    xp_date = %s
				WHERE id = %s AND EXISTS (SELECT 1 FROM ins_xp)
			)`, amountPh, todayPh, amountPh, amountPh, todayPh, ph(c.StudentID)))
	}
	if c.EffortSignal != nil {
		sig := *c.EffortSignal
		ctes = append(ctes, fmt.Sprintf(`ins_effort AS (
			INSERT INTO effort_signals
				(student_id, task_kind, task_id, review_run_id, concept_id, attempt_key, correct,
				 dont_know, mastered, legacy_penalty, elapsed_seconds, difficulty,
				 xp_earned, answer_signature, created_at)
			SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s FROM ins_attempt
			ON CONFLICT (student_id, task_kind, task_id, attempt_key) DO NOTHING
		)`, ph(sig.StudentID), ph(sig.TaskKind), ph(sig.TaskID), ph(sig.ReviewRunID), ph(sig.ConceptID),
			ph(sig.AttemptKey), ph(boolToInt(sig.Correct)), ph(boolToInt(sig.DontKnow)),
			ph(boolToInt(sig.Mastered)), ph(boolToInt(sig.LegacyPenalty)), ph(sig.ElapsedSeconds),
			ph(sig.Difficulty), ph(sig.XPEarned), ph(sig.AnswerSignature), ph(signalTime(sig.CreatedAt))))
	}
	if c.RemoveRemedialConceptID != "" {
		ctes = append(ctes, fmt.Sprintf(`del_remedial AS (
			DELETE FROM student_remedial_queue
			WHERE student_id = %s AND concept_id = %s
			  AND EXISTS (SELECT 1 FROM ins_attempt)
		)`, ph(c.StudentID), ph(c.RemoveRemedialConceptID)))
	}
	if c.AnalyticsEventName != "" && c.AnalyticsDedupKey != "" {
		ctes = append(ctes, fmt.Sprintf(`ins_event AS (
			INSERT INTO product_events (student_id, event_name, dedup_key, occurred_at, concept_id, source, value)
			SELECT %s, %s, %s, %s, %s, %s, %s FROM ins_attempt
			ON CONFLICT(student_id, dedup_key) DO NOTHING
		)`, ph(c.StudentID), ph(c.AnalyticsEventName), ph(c.AnalyticsDedupKey), ph(now),
			ph(c.AnalyticsConceptID), ph(c.AnalyticsSource), ph(c.AnalyticsValue)))
	}
	query := "WITH " + strings.Join(ctes, ",\n") + `
		SELECT EXISTS (SELECT 1 FROM ins_sub) AS inserted,
		       COALESCE((SELECT id FROM ins_attempt), 0) AS attempt_id`
	var inserted bool
	var attemptID int64
	if err := db.QueryRow(query, args...).Scan(&inserted, &attemptID); err != nil {
		return StudySubmissionOutcome{}, fmt.Errorf("study submission: fast commit: %w", err)
	}
	if !inserted {
		existing, err := getStudySubmission(db, rebindDollars, c.StudentID, c.Operation, c.SubmissionID)
		if err != nil {
			return StudySubmissionOutcome{}, err
		}
		if existing == nil {
			return StudySubmissionOutcome{}, ErrStudySubmissionInProgress
		}
		if existing.RequestHash != c.RequestHash {
			return StudySubmissionOutcome{}, ErrStudySubmissionPayloadMismatch
		}
		if existing.ResponseJSON == "" {
			return StudySubmissionOutcome{}, ErrStudySubmissionInProgress
		}
		return StudySubmissionOutcome{
			Replayed:     true,
			ResponseJSON: existing.ResponseJSON,
			AttemptID:    existing.AttemptID,
		}, nil
	}
	return StudySubmissionOutcome{
		ResponseJSON: c.ResponseJSON,
		AttemptID:    attemptID,
	}, nil
}
