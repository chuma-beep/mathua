package storage

import (
	"database/sql"
	"fmt"
	"time"
)

// GetScoreProfile returns the three student-row facts the scores endpoint needs
// in one round trip instead of separate GetXP, GetStudent and GetSettings reads.
func (s *PostgresStore) GetScoreProfile(studentID string) (xpTotal, xpToday, dailyGoal int, settings string, err error) {
	var date sql.NullString
	var goal sql.NullInt64
	var cfg sql.NullString
	err = s.db.QueryRow(`SELECT xp_total, xp_today, xp_date, daily_xp_goal, settings FROM students WHERE id = $1`, studentID).
		Scan(&xpTotal, &xpToday, &date, &goal, &cfg)
	if err == sql.ErrNoRows {
		return 0, 0, 0, "{}", nil
	}
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("get score profile: %w", err)
	}
	if date.String != time.Now().UTC().Format("2006-01-02") {
		xpToday = 0
	}
	dailyGoal = int(goal.Int64)
	if cfg.String == "" {
		settings = "{}"
	} else {
		settings = cfg.String
	}
	return xpTotal, xpToday, dailyGoal, settings, nil
}

func (s *SQLiteStore) GetScoreProfile(studentID string) (xpTotal, xpToday, dailyGoal int, settings string, err error) {
	var date sql.NullString
	var goal sql.NullInt64
	var cfg sql.NullString
	err = s.db.QueryRow(`SELECT xp_total, xp_today, xp_date, daily_xp_goal, settings FROM students WHERE id = ?`, studentID).
		Scan(&xpTotal, &xpToday, &date, &goal, &cfg)
	if err == sql.ErrNoRows {
		return 0, 0, 0, "{}", nil
	}
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("get score profile: %w", err)
	}
	if date.String != time.Now().UTC().Format("2006-01-02") {
		xpToday = 0
	}
	dailyGoal = int(goal.Int64)
	if cfg.String == "" {
		settings = "{}"
	} else {
		settings = cfg.String
	}
	return xpTotal, xpToday, dailyGoal, settings, nil
}

// LearnerContext is the per-request snapshot the answer and scores hot paths
// share: progress, topic speeds, XP counters and settings in one round trip.
type LearnerContext struct {
	Progress    map[string]*ConceptProgress
	Speeds      map[string]*TopicSpeed
	XPTotal     int
	XPToday     int
	DailyXPGoal int
	Settings    string
}

const learnerContextColumns = `
	s.xp_total, s.xp_today, s.xp_date, s.daily_xp_goal, s.settings,
	CASE WHEN cp.concept_id IS NOT NULL THEN 1 ELSE 0 END,
	COALESCE(cp.student_id, ''), COALESCE(cp.concept_id, ''), COALESCE(cp.status, ''),
	COALESCE(cp.streak, 0), COALESCE(cp.best_streak, 0), COALESCE(cp.avg_response_time, 0),
	COALESCE(cp.attempts, 0), cp.last_attempted, cp.last_reviewed, cp.next_review_due,
	COALESCE(cp.sm2_repetitions, 0), COALESCE(cp.sm2_interval, 0), COALESCE(cp.sm2_efactor, 0),
	cp.mastered_at, COALESCE(cp.weakness_score, 0), COALESCE(cp.placement_seeded, 0),
	COALESCE(cp.is_provisional, 0), cp.fsrs_stability, cp.fsrs_difficulty, cp.fsrs_last_review,
	ts.efactor, ts.interval, ts.repetitions, ts.learning_speed`

const learnerContextFrom = `
	FROM students s
	LEFT JOIN concept_progress cp ON cp.student_id = s.id
	LEFT JOIN student_topic_speed ts
	  ON ts.student_id = s.id AND ts.concept_id = cp.concept_id`

func (s *PostgresStore) GetLearnerContext(studentID string) (*LearnerContext, error) {
	rows, err := s.db.Query(`SELECT `+learnerContextColumns+learnerContextFrom+`
		WHERE s.id = $1`, studentID)
	if err != nil {
		return nil, fmt.Errorf("get learner context: %w", err)
	}
	defer rows.Close()
	return collectLearnerContext(rows)
}

func (s *SQLiteStore) GetLearnerContext(studentID string) (*LearnerContext, error) {
	rows, err := s.db.Query(`SELECT `+learnerContextColumns+learnerContextFrom+`
		WHERE s.id = ?`, studentID)
	if err != nil {
		return nil, fmt.Errorf("get learner context: %w", err)
	}
	defer rows.Close()
	return collectLearnerContext(rows)
}

// ScoreContext adds the quiz-gate and active-quiz facts the scores endpoint
// reads to the shared learner context, still in one query.
type ScoreContext struct {
	*LearnerContext
	HasLastQuiz         bool
	LastQuizCompletedAt string
	LastQuizXPTotal     int
	PositiveXPTotal     int
	HasActiveQuiz       bool
	ActiveQuizID        string
	ActiveQuizExpires   string
}

func scanLearnerContextRow(scanner interface{ Scan(...any) error }, ctx *LearnerContext, extra ...any) (*ConceptProgress, *TopicSpeed, error) {
	var date, settings sql.NullString
	var goal sql.NullInt64
	var hasProgress int
	var p ConceptProgress
	var lastAtt, lastRev, nextRev, masterAt, fsrsLastRev sql.NullString
	var placementSeeded, isProvisional sql.NullInt64
	var fsrsStability, fsrsDifficulty sql.NullFloat64
	var efactor, learningSpeed sql.NullFloat64
	var interval, repetitions sql.NullInt64
	dests := []any{
		&ctx.XPTotal, &ctx.XPToday, &date, &goal, &settings,
		&hasProgress,
		&p.StudentID, &p.ConceptID, &p.Status, &p.Streak, &p.BestStreak,
		&p.AvgResponseTime, &p.Attempts, &lastAtt, &lastRev, &nextRev,
		&p.SM2Repetitions, &p.SM2Interval, &p.SM2EFactor, &masterAt,
		&p.WeaknessScore, &placementSeeded, &isProvisional,
		&fsrsStability, &fsrsDifficulty, &fsrsLastRev,
		&efactor, &interval, &repetitions, &learningSpeed,
	}
	dests = append(dests, extra...)
	if err := scanner.Scan(dests...); err != nil {
		return nil, nil, fmt.Errorf("scan learner context: %w", err)
	}
	if settings.Valid && settings.String != "" {
		ctx.Settings = settings.String
	}
	if date.String != time.Now().UTC().Format("2006-01-02") {
		ctx.XPToday = 0
	}
	ctx.DailyXPGoal = int(goal.Int64)
	if hasProgress == 0 {
		return nil, nil, nil
	}
	p.LastAttempted = parseDate(lastAtt)
	p.LastReviewed = parseDate(lastRev)
	p.NextReviewDue = parseDate(nextRev)
	p.MasteredAt = parseDate(masterAt)
	p.PlacementSeeded = placementSeeded.Valid && placementSeeded.Int64 == 1
	p.IsProvisional = isProvisional.Valid && isProvisional.Int64 == 1
	if fsrsStability.Valid {
		v := fsrsStability.Float64
		p.FSRSStability = &v
	}
	if fsrsDifficulty.Valid {
		v := fsrsDifficulty.Float64
		p.FSRSDifficulty = &v
	}
	p.FSRSLastReview = parseDate(fsrsLastRev)
	var ts *TopicSpeed
	if learningSpeed.Valid {
		ts = &TopicSpeed{
			StudentID:     p.StudentID,
			ConceptID:     p.ConceptID,
			EFactor:       efactor.Float64,
			Interval:      int(interval.Int64),
			Repetitions:   int(repetitions.Int64),
			LearningSpeed: learningSpeed.Float64,
		}
	}
	return &p, ts, nil
}

func collectLearnerContext(rows *sql.Rows) (*LearnerContext, error) {
	ctx := &LearnerContext{
		Progress: make(map[string]*ConceptProgress),
		Speeds:   make(map[string]*TopicSpeed),
		Settings: "{}",
	}
	found := false
	for rows.Next() {
		found = true
		p, ts, err := scanLearnerContextRow(rows, ctx)
		if err != nil {
			return nil, err
		}
		if p == nil {
			continue
		}
		ctx.Progress[p.ConceptID] = p
		if ts != nil {
			ctx.Speeds[ts.ConceptID] = ts
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("learner context rows: %w", err)
	}
	if !found {
		return &LearnerContext{
			Progress: make(map[string]*ConceptProgress),
			Speeds:   make(map[string]*TopicSpeed),
			Settings: "{}",
		}, nil
	}
	return ctx, nil
}

func (s *PostgresStore) GetScoreContext(studentID string) (*ScoreContext, error) {
	rows, err := s.db.Query(`SELECT `+learnerContextColumns+`,
		(SELECT qc.completed_at FROM quiz_completions qc WHERE qc.student_id = s.id ORDER BY qc.id DESC LIMIT 1),
		(SELECT qc.xp_total FROM quiz_completions qc WHERE qc.student_id = s.id ORDER BY qc.id DESC LIMIT 1),
		COALESCE((SELECT SUM(e.amount) FROM xp_events e WHERE e.student_id = s.id AND e.amount > 0), 0),
		(SELECT ss.value FROM server_sessions ss WHERE ss.kind = 'quiz_active' AND ss.key = s.id),
		(SELECT ss.expires_at FROM server_sessions ss WHERE ss.kind = 'quiz_active' AND ss.key = s.id)`+
		learnerContextFrom+`
		WHERE s.id = $1`, studentID)
	if err != nil {
		return nil, fmt.Errorf("get score context: %w", err)
	}
	defer rows.Close()
	return collectScoreContext(rows)
}

func (s *SQLiteStore) GetScoreContext(studentID string) (*ScoreContext, error) {
	rows, err := s.db.Query(`SELECT `+learnerContextColumns+`,
		(SELECT qc.completed_at FROM quiz_completions qc WHERE qc.student_id = s.id ORDER BY qc.id DESC LIMIT 1),
		(SELECT qc.xp_total FROM quiz_completions qc WHERE qc.student_id = s.id ORDER BY qc.id DESC LIMIT 1),
		COALESCE((SELECT SUM(e.amount) FROM xp_events e WHERE e.student_id = s.id AND e.amount > 0), 0),
		(SELECT ss.value FROM server_sessions ss WHERE ss.kind = 'quiz_active' AND ss.key = s.id),
		(SELECT ss.expires_at FROM server_sessions ss WHERE ss.kind = 'quiz_active' AND ss.key = s.id)`+
		learnerContextFrom+`
		WHERE s.id = ?`, studentID)
	if err != nil {
		return nil, fmt.Errorf("get score context: %w", err)
	}
	defer rows.Close()
	return collectScoreContext(rows)
}

func collectScoreContext(rows *sql.Rows) (*ScoreContext, error) {
	ctx := &ScoreContext{
		LearnerContext: &LearnerContext{
			Progress: make(map[string]*ConceptProgress),
			Speeds:   make(map[string]*TopicSpeed),
			Settings: "{}",
		},
	}
	for rows.Next() {
		var completedAt, activeID, activeExpires sql.NullString
		var lastXP, positiveXP sql.NullInt64
		p, ts, err := scanLearnerContextRow(rows, ctx.LearnerContext, &completedAt, &lastXP, &positiveXP, &activeID, &activeExpires)
		if err != nil {
			return nil, err
		}
		ctx.HasLastQuiz = completedAt.Valid
		ctx.LastQuizCompletedAt = completedAt.String
		ctx.LastQuizXPTotal = int(lastXP.Int64)
		ctx.PositiveXPTotal = int(positiveXP.Int64)
		ctx.HasActiveQuiz = activeID.Valid && activeID.String != ""
		ctx.ActiveQuizID = activeID.String
		ctx.ActiveQuizExpires = activeExpires.String
		if p == nil {
			continue
		}
		ctx.Progress[p.ConceptID] = p
		if ts != nil {
			ctx.Speeds[ts.ConceptID] = ts
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("score context rows: %w", err)
	}
	return ctx, nil
}

// GetXPWithDeductions returns the current XP balance and the effort deduction
// count in one query. The answer path otherwise reads both the student row and
// the xp_events table separately on every submission.
func (s *PostgresStore) GetXPWithDeductions(studentID string, since time.Time) (total, today, deductions int, err error) {
	var date sql.NullString
	err = s.db.QueryRow(`
		SELECT COALESCE((SELECT xp_total FROM students WHERE id = $1), 0),
		       COALESCE((SELECT xp_today FROM students WHERE id = $1), 0),
		       COALESCE((SELECT xp_date FROM students WHERE id = $1), ''),
		       (SELECT COUNT(*) FROM xp_events
		        WHERE student_id = $1 AND amount < 0
		          AND reason IN ('accountability:insufficient_effort',
		                         'accountability:repeated_guessing',
		                         'accountability:farming')
		          AND created_at >= $2)
	`, studentID, signalTime(since)).Scan(&total, &today, &date, &deductions)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("get xp with deductions: %w", err)
	}
	if date.String != time.Now().UTC().Format("2006-01-02") {
		today = 0
	}
	return total, today, deductions, nil
}

func (s *SQLiteStore) GetXPWithDeductions(studentID string, since time.Time) (total, today, deductions int, err error) {
	var date sql.NullString
	err = s.db.QueryRow(`
		SELECT COALESCE((SELECT xp_total FROM students WHERE id = ?1), 0),
		       COALESCE((SELECT xp_today FROM students WHERE id = ?1), 0),
		       COALESCE((SELECT xp_date FROM students WHERE id = ?1), ''),
		       (SELECT COUNT(*) FROM xp_events
		        WHERE student_id = ?1 AND amount < 0
		          AND reason IN ('accountability:insufficient_effort',
		                         'accountability:repeated_guessing',
		                         'accountability:farming')
		          AND created_at >= ?2)
	`, studentID, signalTime(since)).Scan(&total, &today, &date, &deductions)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("get xp with deductions: %w", err)
	}
	if date.String != time.Now().UTC().Format("2006-01-02") {
		today = 0
	}
	return total, today, deductions, nil
}

const progressWithSpeedColumns = `
	cp.student_id, cp.concept_id, cp.status, cp.streak, cp.best_streak,
	cp.avg_response_time, cp.attempts, cp.last_attempted, cp.last_reviewed,
	cp.next_review_due, cp.sm2_repetitions, cp.sm2_interval, cp.sm2_efactor,
	cp.mastered_at, cp.weakness_score, cp.placement_seeded, cp.is_provisional,
	cp.fsrs_stability, cp.fsrs_difficulty, cp.fsrs_last_review,
	ts.efactor, ts.interval, ts.repetitions, ts.learning_speed`

func scanProgressWithSpeed(scanner interface{ Scan(...interface{}) error }) (*ConceptProgress, *TopicSpeed, error) {
	p := &ConceptProgress{}
	var lastAtt, lastRev, nextRev, masterAt, fsrsLastRev sql.NullString
	var placementSeeded, isProvisional sql.NullInt64
	var fsrsStability, fsrsDifficulty sql.NullFloat64
	var efactor, learningSpeed sql.NullFloat64
	var interval, repetitions sql.NullInt64
	if err := scanner.Scan(
		&p.StudentID, &p.ConceptID, &p.Status, &p.Streak, &p.BestStreak,
		&p.AvgResponseTime, &p.Attempts, &lastAtt, &lastRev,
		&nextRev, &p.SM2Repetitions, &p.SM2Interval, &p.SM2EFactor,
		&masterAt, &p.WeaknessScore, &placementSeeded, &isProvisional,
		&fsrsStability, &fsrsDifficulty, &fsrsLastRev,
		&efactor, &interval, &repetitions, &learningSpeed,
	); err != nil {
		return nil, nil, err
	}
	p.LastAttempted = parseDate(lastAtt)
	p.LastReviewed = parseDate(lastRev)
	p.NextReviewDue = parseDate(nextRev)
	p.MasteredAt = parseDate(masterAt)
	p.PlacementSeeded = placementSeeded.Valid && placementSeeded.Int64 == 1
	p.IsProvisional = isProvisional.Valid && isProvisional.Int64 == 1
	if fsrsStability.Valid {
		v := fsrsStability.Float64
		p.FSRSStability = &v
	}
	if fsrsDifficulty.Valid {
		v := fsrsDifficulty.Float64
		p.FSRSDifficulty = &v
	}
	p.FSRSLastReview = parseDate(fsrsLastRev)
	var ts *TopicSpeed
	if learningSpeed.Valid {
		ts = &TopicSpeed{
			StudentID:     p.StudentID,
			ConceptID:     p.ConceptID,
			EFactor:       efactor.Float64,
			Interval:      int(interval.Int64),
			Repetitions:   int(repetitions.Int64),
			LearningSpeed: learningSpeed.Float64,
		}
	}
	return p, ts, nil
}

func (s *PostgresStore) GetAllProgressWithSpeeds(studentID string) (map[string]*ConceptProgress, map[string]*TopicSpeed, error) {
	rows, err := s.db.Query(`SELECT `+progressWithSpeedColumns+`
		FROM concept_progress cp
		LEFT JOIN student_topic_speed ts
		  ON ts.student_id = cp.student_id AND ts.concept_id = cp.concept_id
		WHERE cp.student_id = $1`, studentID)
	if err != nil {
		return nil, nil, fmt.Errorf("get all progress with speeds: %w", err)
	}
	defer rows.Close()
	return collectProgressWithSpeeds(rows)
}

func (s *SQLiteStore) GetAllProgressWithSpeeds(studentID string) (map[string]*ConceptProgress, map[string]*TopicSpeed, error) {
	rows, err := s.db.Query(`SELECT `+progressWithSpeedColumns+`
		FROM concept_progress cp
		LEFT JOIN student_topic_speed ts
		  ON ts.student_id = cp.student_id AND ts.concept_id = cp.concept_id
		WHERE cp.student_id = ?`, studentID)
	if err != nil {
		return nil, nil, fmt.Errorf("get all progress with speeds: %w", err)
	}
	defer rows.Close()
	return collectProgressWithSpeeds(rows)
}

func collectProgressWithSpeeds(rows *sql.Rows) (map[string]*ConceptProgress, map[string]*TopicSpeed, error) {
	progress := make(map[string]*ConceptProgress)
	speeds := make(map[string]*TopicSpeed)
	for rows.Next() {
		p, ts, err := scanProgressWithSpeed(rows)
		if err != nil {
			return nil, nil, fmt.Errorf("scan progress with speed: %w", err)
		}
		progress[p.ConceptID] = p
		if ts != nil {
			speeds[ts.ConceptID] = ts
		}
	}
	return progress, speeds, rows.Err()
}

func (s *PostgresStore) GetEffortContext(studentID string, signalsSince time.Time, limit int, deductionsSince time.Time) ([]EffortSignal, int, int, error) {
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	rows, err := s.db.Query(`
		WITH xp AS (
			SELECT COALESCE((SELECT xp_total FROM students WHERE id = $1), 0) AS total,
			       (SELECT COUNT(*) FROM xp_events
			        WHERE student_id = $1 AND amount < 0
			          AND reason IN ('accountability:insufficient_effort',
			                         'accountability:repeated_guessing',
			                         'accountability:farming')
			          AND created_at >= $3) AS deductions
		), sigs AS (
			SELECT id, `+effortSignalColumns+`
			FROM effort_signals
			WHERE student_id = $1 AND created_at >= $2
			ORDER BY created_at DESC, id DESC
			LIMIT $4
		)
		SELECT xp.total, xp.deductions,
		       s.student_id, s.task_kind, s.task_id, s.review_run_id, s.concept_id, s.attempt_key,
		       s.correct, s.dont_know, s.mastered, s.legacy_penalty, s.elapsed_seconds, s.difficulty,
		       s.xp_earned, s.answer_signature, s.created_at
		FROM xp LEFT JOIN sigs s ON true
		ORDER BY CASE WHEN s.created_at IS NULL THEN 1 ELSE 0 END, s.created_at DESC, s.id DESC`,
		studentID, signalTime(signalsSince), signalTime(deductionsSince), limit)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("get effort context: %w", err)
	}
	defer rows.Close()
	return scanEffortContext(rows)
}

func (s *SQLiteStore) GetEffortContext(studentID string, signalsSince time.Time, limit int, deductionsSince time.Time) ([]EffortSignal, int, int, error) {
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	rows, err := s.db.Query(`
		WITH xp AS (
			SELECT COALESCE((SELECT xp_total FROM students WHERE id = ?1), 0) AS total,
			       (SELECT COUNT(*) FROM xp_events
			        WHERE student_id = ?1 AND amount < 0
			          AND reason IN ('accountability:insufficient_effort',
			                         'accountability:repeated_guessing',
			                         'accountability:farming')
			          AND created_at >= ?3) AS deductions
		), sigs AS (
			SELECT id, `+effortSignalColumns+`
			FROM effort_signals
			WHERE student_id = ?1 AND created_at >= ?2
			ORDER BY created_at DESC, id DESC
			LIMIT ?4
		)
		SELECT xp.total, xp.deductions,
		       s.student_id, s.task_kind, s.task_id, s.review_run_id, s.concept_id, s.attempt_key,
		       s.correct, s.dont_know, s.mastered, s.legacy_penalty, s.elapsed_seconds, s.difficulty,
		       s.xp_earned, s.answer_signature, s.created_at
		FROM xp LEFT JOIN sigs s ON true
		ORDER BY CASE WHEN s.created_at IS NULL THEN 1 ELSE 0 END, s.created_at DESC, s.id DESC`,
		studentID, signalTime(signalsSince), signalTime(deductionsSince), limit)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("get effort context: %w", err)
	}
	defer rows.Close()
	return scanEffortContext(rows)
}

func scanEffortContext(rows *sql.Rows) ([]EffortSignal, int, int, error) {
	var out []EffortSignal
	total, deductions := 0, 0
	for rows.Next() {
		var sig EffortSignal
		var sid, taskKind, taskID, reviewRunID, conceptID, attemptKey, answerSig sql.NullString
		var correct, dontKnow, mastered, legacy, created, xpEarned sql.NullInt64
		var elapsed, difficulty sql.NullFloat64
		if err := rows.Scan(&total, &deductions,
			&sid, &taskKind, &taskID, &reviewRunID, &conceptID, &attemptKey,
			&correct, &dontKnow, &mastered, &legacy, &elapsed, &difficulty,
			&xpEarned, &answerSig, &created); err != nil {
			return nil, 0, 0, fmt.Errorf("scan effort context: %w", err)
		}
		if !sid.Valid {
			continue
		}
		sig.StudentID = sid.String
		sig.TaskKind = taskKind.String
		sig.TaskID = taskID.String
		sig.ReviewRunID = reviewRunID.String
		sig.ConceptID = conceptID.String
		sig.AttemptKey = attemptKey.String
		sig.Correct = correct.Int64 != 0
		sig.DontKnow = dontKnow.Int64 != 0
		sig.Mastered = mastered.Int64 != 0
		sig.LegacyPenalty = legacy.Int64 != 0
		sig.ElapsedSeconds = elapsed.Float64
		sig.Difficulty = difficulty.Float64
		sig.XPEarned = int(xpEarned.Int64)
		sig.AnswerSignature = answerSig.String
		sig.CreatedAt = time.Unix(0, created.Int64).UTC()
		out = append(out, sig)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, fmt.Errorf("effort context rows: %w", err)
	}
	return out, total, deductions, nil
}
