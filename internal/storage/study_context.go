package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// StudyContext is the single read the study answer endpoint performs before
// grading and committing. It carries the learner profile, progress and speeds,
// the recent attempts for the evidence window, and the effort aggregates.
type StudyContext struct {
	Learner *LearnerContext
	Aux     *AnswerAuxContext
}

const studyProgressColumnsSQL = `
	cp.student_id, cp.concept_id, cp.status, cp.streak, cp.best_streak,
	cp.avg_response_time, cp.attempts, cp.last_attempted, cp.last_reviewed,
	cp.next_review_due, cp.sm2_repetitions, cp.sm2_interval, cp.sm2_efactor,
	cp.mastered_at, cp.weakness_score, cp.placement_seeded, cp.is_provisional,
	cp.fsrs_stability, cp.fsrs_difficulty, cp.fsrs_last_review,
	ts.efactor, ts.interval, ts.repetitions, ts.learning_speed`

const studyProgressNullsSQL = `
	NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL,
	NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL,
	NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL`

const studyAuxColumnsSQL = `
	aux.attempts_json,
	aux.es_attempts, aux.es_correct, aux.es_fast_wrong, aux.es_same_wrong,
	aux.es_fast_correct, aux.es_legacy_fired, aux.es_max_diff,
	aux.es_total_elapsed, aux.es_xp_earned,
	aux.ps_attempts, aux.ps_correct, aux.ps_fast_wrong, aux.ps_same_wrong,
	aux.ps_fast_correct, aux.ps_legacy_fired, aux.ps_max_diff,
	aux.ps_total_elapsed, aux.ps_xp_earned,
	aux.expected, aux.farming_fast, aux.deductions`

const studyAuxNullsSQL = `
	NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL,
	NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL`

func studyContextQuery() string {
	effort := answerAuxEffortStatsSQL
	effort = strings.ReplaceAll(effort, "$FAST_ANSWER", "?")
	effort = strings.ReplaceAll(effort, "$FARMING_FAST", "?")
	return `
		WITH task_sig AS (
			SELECT correct, dont_know, legacy_penalty, elapsed_seconds, difficulty, xp_earned, answer_signature
			FROM effort_signals
			WHERE student_id = ? AND task_kind = ? AND task_id = ? AND created_at >= ?
		),
		task_stats AS (
			SELECT ` + effort + `
			FROM task_sig
		),
		same_wrong AS (
			SELECT COALESCE(MAX(cnt), 0) AS same_wrong FROM (
				SELECT COUNT(*) AS cnt FROM task_sig
				WHERE correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0
				  AND elapsed_seconds < ? AND answer_signature <> ''
				GROUP BY answer_signature
			) x
		),
		perf_stats AS (
			SELECT ` + effort + `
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
			WHERE student_id = ? AND created_at >= ?
			  AND correct <> 0 AND mastered <> 0
			  AND elapsed_seconds >= 0 AND elapsed_seconds < ?
		),
		aux AS (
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
						WHERE student_id = ? AND concept_id = ?
						ORDER BY timestamp DESC, id DESC
						LIMIT ?
					) a
				), '[]'::json)::text AS attempts_json,
				ts.attempts AS es_attempts, ts.correct AS es_correct,
				ts.fast_wrong AS es_fast_wrong, sw.same_wrong AS es_same_wrong,
				ts.fast_correct AS es_fast_correct, ts.legacy_fired AS es_legacy_fired,
				ts.max_diff AS es_max_diff, ts.total_elapsed AS es_total_elapsed,
				ts.xp_earned AS es_xp_earned,
				ps.attempts AS ps_attempts, ps.correct AS ps_correct,
				ps.fast_wrong AS ps_fast_wrong, sw.same_wrong AS ps_same_wrong,
				ps.fast_correct AS ps_fast_correct, ps.legacy_fired AS ps_legacy_fired,
				ps.max_diff AS ps_max_diff, ps.total_elapsed AS ps_total_elapsed,
				ps.xp_earned AS ps_xp_earned,
				pe.expected AS expected, rf.cnt AS farming_fast,
				(SELECT COUNT(*) FROM xp_events
				 WHERE student_id = ? AND amount < 0
				   AND reason IN ('accountability:insufficient_effort',
				                  'accountability:repeated_guessing',
				                  'accountability:farming')
				   AND created_at >= ?) AS deductions
			FROM task_stats ts, same_wrong sw, perf_stats ps, perf_expected pe, recent_farming rf
		)
		SELECT
			'header' AS kind,
			s.xp_total, s.xp_today, s.xp_date, s.daily_xp_goal, s.settings,
			` + studyProgressNullsSQL + `,
			` + studyAuxColumnsSQL + `,
			(SELECT COUNT(*) FROM task_sig
			 WHERE correct = 0 AND dont_know = 0 AND elapsed_seconds >= 0
			   AND elapsed_seconds < ? AND answer_signature <> '' AND answer_signature = ?)
		FROM students s CROSS JOIN aux
		WHERE s.id = ?
		UNION ALL
		SELECT
			'progress' AS kind,
			NULL, NULL, NULL, NULL, NULL,
			` + studyProgressColumnsSQL + `,
			` + studyAuxNullsSQL + `, NULL
		FROM concept_progress cp
		LEFT JOIN student_topic_speed ts
		  ON ts.student_id = cp.student_id AND ts.concept_id = cp.concept_id
		WHERE cp.student_id = ?
	`
}

// sqliteStudyContextQuery rewrites the Postgres-only JSON aggregation calls to
// SQLite's equivalents. Both return the same column layout.
func sqliteStudyContextQuery(q string) string {
	q = strings.ReplaceAll(q, "json_agg(", "json_group_array(")
	q = strings.ReplaceAll(q, "json_build_object(", "json_object(")
	q = strings.ReplaceAll(q, ") ORDER BY a.timestamp DESC, a.id DESC)", ")")
	q = strings.ReplaceAll(q, "'[]'::json)::text", "'[]')")
	return q
}

func (s *PostgresStore) GetStudyContext(q AnswerAuxQuery) (*StudyContext, error) {
	return s.getStudyContext(rebindDollars(studyContextQuery()), studyContextArgs(q))
}

func (s *SQLiteStore) GetStudyContext(q AnswerAuxQuery) (*StudyContext, error) {
	return s.getStudyContext(sqliteStudyContextQuery(studyContextQuery()), studyContextArgs(q))
}

func studyContextArgs(q AnswerAuxQuery) []any {
	attemptsLimit := q.AttemptsLimit
	if attemptsLimit <= 0 {
		attemptsLimit = 10
	}
	// Order mirrors the sequential '?' placeholders in studyContextQuery:
	// task_sig (4), task_stats (2), same_wrong (1), perf_stats (2),
	// recent_farming (3), aux attempts (3), aux deductions (2), header (1),
	// progress (1).
	return []any{
		q.StudentID, q.TaskKind, q.TaskID, signalTime(q.SignalsSince),
		q.FastAnswerSeconds, q.FarmingFastSeconds, q.SameWrongSeconds,
		q.FastAnswerSeconds, q.FarmingFastSeconds,
		q.StudentID, signalTime(q.FarmingSince), q.FarmingFastSeconds,
		q.StudentID, q.ConceptID, attemptsLimit,
		q.StudentID, signalTime(q.DeductionsSince),
		q.SameWrongSeconds, q.AnswerSignature,
		q.StudentID,
		q.StudentID,
	}
}

func (s *PostgresStore) getStudyContext(query string, args []any) (*StudyContext, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get study context: %w", err)
	}
	defer rows.Close()
	return collectStudyContext(rows)
}

func (s *SQLiteStore) getStudyContext(query string, args []any) (*StudyContext, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get study context: %w", err)
	}
	defer rows.Close()
	return collectStudyContext(rows)
}

func collectStudyContext(rows *sql.Rows) (*StudyContext, error) {
	ctx := &StudyContext{
		Learner: &LearnerContext{
			Progress: make(map[string]*ConceptProgress),
			Speeds:   make(map[string]*TopicSpeed),
			Settings: "{}",
		},
		Aux: &AnswerAuxContext{},
	}
	var attemptsJSON string
	for rows.Next() {
		var kind string
		var xpTotal, xpToday, dailyGoal sql.NullInt64
		var xpDate, settings sql.NullString
		var p ConceptProgress
		var lastAtt, lastRev, nextRev, masterAt, fsrsLastRev sql.NullString
		var cpStudent, cpConcept, cpStatus sql.NullString
		var streak, bestStreak, attempts, sm2Rep, sm2Int sql.NullInt64
		var avgResp, sm2EF, weakness, fsrsStab, fsrsDiff, tsEF, tsSpeed sql.NullFloat64
		var placement, provisional, tsInterval, tsRep sql.NullInt64
		var esAttempts, esCorrect, esFastWrong, esSameWrong, esFastCorrect, esLegacy, esXPEarned sql.NullInt64
		var psAttempts, psCorrect, psFastWrong, psSameWrong, psFastCorrect, psLegacy, psXPEarned sql.NullInt64
		var esMaxDiff, esTotalElapsed, psMaxDiff, psTotalElapsed, expected sql.NullFloat64
		var farming, deductions, sigWrong sql.NullInt64
		var attemptsJSONCol sql.NullString
		if err := rows.Scan(
			&kind,
			&xpTotal, &xpToday, &xpDate, &dailyGoal, &settings,
			&cpStudent, &cpConcept, &cpStatus, &streak, &bestStreak,
			&avgResp, &attempts, &lastAtt, &lastRev, &nextRev,
			&sm2Rep, &sm2Int, &sm2EF, &masterAt, &weakness,
			&placement, &provisional, &fsrsStab, &fsrsDiff, &fsrsLastRev,
			&tsEF, &tsInterval, &tsRep, &tsSpeed,
			&attemptsJSONCol,
			&esAttempts, &esCorrect, &esFastWrong, &esSameWrong, &esFastCorrect,
			&esLegacy, &esMaxDiff, &esTotalElapsed, &esXPEarned,
			&psAttempts, &psCorrect, &psFastWrong, &psSameWrong, &psFastCorrect,
			&psLegacy, &psMaxDiff, &psTotalElapsed, &psXPEarned,
			&expected, &farming, &deductions, &sigWrong,
		); err != nil {
			return nil, fmt.Errorf("scan study context: %w", err)
		}
		if kind == "header" {
			ctx.Learner.XPTotal = int(xpTotal.Int64)
			ctx.Learner.XPToday = int(xpToday.Int64)
			if xpDate.String != time.Now().UTC().Format("2006-01-02") {
				ctx.Learner.XPToday = 0
			}
			ctx.Learner.DailyXPGoal = int(dailyGoal.Int64)
			if settings.Valid && settings.String != "" {
				ctx.Learner.Settings = settings.String
			}
			attemptsJSON = attemptsJSONCol.String
			ctx.Aux.EffortStats = EffortStats{
				Attempts: int(esAttempts.Int64), Correct: int(esCorrect.Int64),
				FastWrong: int(esFastWrong.Int64), SameWrong: int(esSameWrong.Int64),
				FastCorrect: int(esFastCorrect.Int64), LegacyFired: esLegacy.Int64 != 0,
				MaxDiff: esMaxDiff.Float64, TotalElapsed: esTotalElapsed.Float64,
				XPEarned: int(esXPEarned.Int64),
			}
			ctx.Aux.PerformanceStats = EffortStats{
				Attempts: int(psAttempts.Int64), Correct: int(psCorrect.Int64),
				FastWrong: int(psFastWrong.Int64), SameWrong: int(psSameWrong.Int64),
				FastCorrect: int(psFastCorrect.Int64), LegacyFired: psLegacy.Int64 != 0,
				MaxDiff: psMaxDiff.Float64, TotalElapsed: psTotalElapsed.Float64,
				XPEarned: int(psXPEarned.Int64),
			}
			ctx.Aux.ExpectedCorrect = expected.Float64
			ctx.Aux.RecentFarmingFast = int(farming.Int64)
			ctx.Aux.SameWrongSignatureCount = int(sigWrong.Int64)
			ctx.Aux.XPTotal = ctx.Learner.XPTotal
			ctx.Aux.XPDeductions = int(deductions.Int64)
			continue
		}
		if !cpConcept.Valid || cpConcept.String == "" {
			continue
		}
		p.StudentID = cpStudent.String
		p.ConceptID = cpConcept.String
		p.Status = cpStatus.String
		p.Streak = int(streak.Int64)
		p.BestStreak = int(bestStreak.Int64)
		p.AvgResponseTime = avgResp.Float64
		p.Attempts = int(attempts.Int64)
		p.LastAttempted = parseDate(lastAtt)
		p.LastReviewed = parseDate(lastRev)
		p.NextReviewDue = parseDate(nextRev)
		p.SM2Repetitions = int(sm2Rep.Int64)
		p.SM2Interval = int(sm2Int.Int64)
		p.SM2EFactor = sm2EF.Float64
		p.MasteredAt = parseDate(masterAt)
		p.WeaknessScore = weakness.Float64
		p.PlacementSeeded = placement.Valid && placement.Int64 == 1
		p.IsProvisional = provisional.Valid && provisional.Int64 == 1
		if fsrsStab.Valid {
			v := fsrsStab.Float64
			p.FSRSStability = &v
		}
		if fsrsDiff.Valid {
			v := fsrsDiff.Float64
			p.FSRSDifficulty = &v
		}
		p.FSRSLastReview = parseDate(fsrsLastRev)
		cp := p
		ctx.Learner.Progress[cp.ConceptID] = &cp
		if tsSpeed.Valid {
			ctx.Learner.Speeds[cp.ConceptID] = &TopicSpeed{
				StudentID:     cp.StudentID,
				ConceptID:     cp.ConceptID,
				EFactor:       tsEF.Float64,
				Interval:      int(tsInterval.Int64),
				Repetitions:   int(tsRep.Int64),
				LearningSpeed: tsSpeed.Float64,
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("study context rows: %w", err)
	}
	if attemptsJSON != "" {
		recent, err := decodeAttemptsJSON(attemptsJSON)
		if err != nil {
			return nil, err
		}
		ctx.Aux.RecentAttempts = recent
	}
	return ctx, nil
}
