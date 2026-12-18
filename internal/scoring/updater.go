package scoring

import (
	"encoding/json"
	"math"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/levels"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
	"github.com/chuma-beep/mathua/internal/xp"
)

type Scores struct {
	LifetimePoints   int                `json:"lifetime_points"`
	WeeklyScore      int                `json:"weekly_score"`
	SpeedBonus       float64            `json:"speed_bonus"`
	ConceptsMastered int                `json:"concepts_mastered"`
	CurrentStreak    int                `json:"current_streak"`
	Level            string             `json:"level"`
	XPTotal          int                `json:"xp_total"`
	XPToday          int                `json:"xp_today"`
	DailyXPGoal      int                `json:"daily_xp_goal"`
	SpacedReps       map[string]float64 `json:"spaced_reps,omitempty"`
	AvgLearningSpeed float64            `json:"avg_learning_speed"`
	PausedUntil      string             `json:"paused_until,omitempty"`
	// Quiz gate signal: XP earned since last completed quiz.
	XPSinceQuiz int  `json:"xp_since_quiz"`
	QuizDue     bool `json:"quiz_due"`
	// QuizActive reports a live in-memory session for this learner. It is not
	// XP or history: a due check can be started, and a live check can be resumed.
	QuizActive bool `json:"quiz_active"`
	// QuizGateXP is xp.QuizGateXP, server policy. No learner surface prints it.
	QuizGateXP int `json:"quiz_gate_xp"`
}

type Updater struct {
	dag  *concepts.DAG
	repo storage.Repository
}

func NewUpdater(dag *concepts.DAG, repo storage.Repository) *Updater {
	return &Updater{dag: dag, repo: repo}
}

func (u *Updater) Compute(studentID string) (*Scores, error) {
	if ctxStore, ok := u.repo.(interface {
		GetScoreContext(studentID string) (*storage.ScoreContext, error)
	}); ok {
		ctx, err := ctxStore.GetScoreContext(studentID)
		if err != nil {
			return nil, err
		}
		return u.ComputeWithContext(studentID, ctx)
	}
	return u.computeFromRepo(studentID)
}

// ComputeWithContext is Compute for a caller that already loaded the score
// context. It avoids repeating the learner and quiz-gate reads.
func (u *Updater) ComputeWithContext(studentID string, ctx *storage.ScoreContext) (*Scores, error) {
	if ctx == nil {
		return u.Compute(studentID)
	}
	progress := ctx.Progress
	speeds := ctx.Speeds
	if len(speeds) == 0 {
		// The joined read only returns speeds that have a progress row; a
		// learner with only legacy/standalone speed rows still needs them.
		speeds, _ = u.repo.GetAllTopicSpeeds(studentID)
	}
	xpTotal, xpToday, dailyGoal, settingsRaw := ctx.XPTotal, ctx.XPToday, ctx.DailyXPGoal, ctx.Settings
	monday := weekStart(time.Now().UTC())

	mastered := 0
	weeklyCount := 0
	speedBonus := 0.0
	for _, p := range progress {
		if p.Status == string(mastery.StatusMastered) {
			mastered++
			if p.MasteredAt != nil && !p.MasteredAt.Before(monday) {
				weeklyCount++
			}
			speedBonus += computeSpeedBonus(p)
		}
	}
	weeklyScore := weeklyCount*100 + int(speedBonus)
	lifetimePoints := mastered * 100
	level := levels.Compute(mastered)
	streak := computeCurrentStreak(progress)
	if dailyGoal <= 0 {
		dailyGoal = xp.DefaultDailyGoal
	}
	spacedReps := make(map[string]float64)
	var speedSum float64
	var speedCount int
	for cid, ts := range speeds {
		dark := ts.LearningSpeed * (0.3 + float64(ts.Repetitions)*0.15)
		if dark > 1 {
			dark = 1
		}
		spacedReps[cid] = math.Round(dark*100) / 100
		speedSum += ts.LearningSpeed
		speedCount++
	}
	avgSpeed := 1.0
	if speedCount > 0 {
		avgSpeed = speedSum / float64(speedCount)
	}
	var xpSinceQuiz int
	var err error
	if ctx.HasLastQuiz {
		last := &storage.QuizCompletion{
			StudentID:   studentID,
			CompletedAt: ctx.LastQuizCompletedAt,
			XPTotal:     ctx.LastQuizXPTotal,
		}
		xpSinceQuiz, err = storage.XPSinceLastQuizWithLast(u.repo, studentID, xpTotal, last)
	} else {
		xpSinceQuiz = ctx.PositiveXPTotal
	}
	if err != nil {
		xpSinceQuiz = xpTotal
		if xpSinceQuiz < 0 {
			xpSinceQuiz = 0
		}
	}
	return &Scores{
		LifetimePoints:   lifetimePoints,
		WeeklyScore:      weeklyScore,
		SpeedBonus:       speedBonus,
		ConceptsMastered: mastered,
		CurrentStreak:    streak,
		Level:            level,
		XPTotal:          xpTotal,
		XPToday:          xpToday,
		DailyXPGoal:      dailyGoal,
		SpacedReps:       spacedReps,
		AvgLearningSpeed: math.Round(avgSpeed*100) / 100,
		PausedUntil:      pausedUntilSettings(settingsRaw),
		XPSinceQuiz:      xpSinceQuiz,
		QuizDue:          xpSinceQuiz >= xp.QuizGateXP,
		QuizGateXP:       xp.QuizGateXP,
	}, nil
}

func (u *Updater) computeFromRepo(studentID string) (*Scores, error) {
	var progress map[string]*storage.ConceptProgress
	var speeds map[string]*storage.TopicSpeed
	var xpTotal, xpToday, dailyGoal int
	settingsRaw := "{}"
	var err error
	if ctxStore, ok := u.repo.(interface {
		GetLearnerContext(studentID string) (*storage.LearnerContext, error)
	}); ok {
		ctx, cerr := ctxStore.GetLearnerContext(studentID)
		if cerr != nil {
			return nil, cerr
		}
		progress, speeds = ctx.Progress, ctx.Speeds
		xpTotal, xpToday, dailyGoal, settingsRaw = ctx.XPTotal, ctx.XPToday, ctx.DailyXPGoal, ctx.Settings
	} else {
		progress, err = u.repo.GetAllProgress(studentID)
		if err != nil {
			return nil, err
		}
		speeds, _ = u.repo.GetAllTopicSpeeds(studentID)
		xpTotal, xpToday, _ = u.repo.GetXP(studentID)
		if st, serr := u.repo.GetStudent(studentID); serr == nil && st != nil && st.DailyXPGoal > 0 {
			dailyGoal = st.DailyXPGoal
		}
		if settings, serr := u.repo.GetSettings(studentID); serr == nil {
			settingsRaw = settings
		}
	}
	if len(speeds) == 0 {
		// The joined read only returns speeds that have a progress row; a
		// learner with only legacy/standalone speed rows still needs them.
		speeds, _ = u.repo.GetAllTopicSpeeds(studentID)
	}
	monday := weekStart(time.Now().UTC())

	mastered := 0
	weeklyCount := 0
	speedBonus := 0.0

	for _, p := range progress {
		if p.Status == string(mastery.StatusMastered) {
			mastered++
			if p.MasteredAt != nil && !p.MasteredAt.Before(monday) {
				weeklyCount++
			}
			speedBonus += computeSpeedBonus(p)
		}
	}

	weeklyScore := weeklyCount*100 + int(speedBonus)
	lifetimePoints := mastered * 100
	level := levels.Compute(mastered)
	streak := computeCurrentStreak(progress)
	if dailyGoal <= 0 {
		dailyGoal = xp.DefaultDailyGoal
	}

	// PR 1.2: per-topic spaced-reps profile (blue-oval darkness) + avg learning speed
	spacedReps := make(map[string]float64)
	var speedSum float64
	var speedCount int
	for cid, ts := range speeds {
		// darkness = stability = repetitions * learning_speed clamped to [0,1] feel
		dark := ts.LearningSpeed * (0.3 + float64(ts.Repetitions)*0.15)
		if dark > 1 {
			dark = 1
		}
		spacedReps[cid] = math.Round(dark*100) / 100
		speedSum += ts.LearningSpeed
		speedCount++
	}
	avgSpeed := 1.0
	if speedCount > 0 {
		avgSpeed = speedSum / float64(speedCount)
	}

	// XP earned since last completed quiz drives the quiz gate. Use the same
	// storage helper as the engine so a negative lifetime balance cannot make
	// the dashboard and the actual quiz start disagree.
	xpSinceQuiz, err := storage.XPSinceLastQuizWithTotal(u.repo, studentID, xpTotal)
	if err != nil {
		xpSinceQuiz = xpTotal
		if xpSinceQuiz < 0 {
			xpSinceQuiz = 0
		}
	}

	return &Scores{
		LifetimePoints:   lifetimePoints,
		WeeklyScore:      weeklyScore,
		SpeedBonus:       speedBonus,
		ConceptsMastered: mastered,
		CurrentStreak:    streak,
		Level:            level,
		XPTotal:          xpTotal,
		XPToday:          xpToday,
		DailyXPGoal:      dailyGoal,
		SpacedReps:       spacedReps,
		AvgLearningSpeed: math.Round(avgSpeed*100) / 100,
		PausedUntil:      pausedUntilSettings(settingsRaw),
		XPSinceQuiz:      xpSinceQuiz,
		QuizDue:          xpSinceQuiz >= xp.QuizGateXP,
		QuizGateXP:       xp.QuizGateXP,
	}, nil
}

// pausedUntil reads settings.pause_until (ISO date) if still in the future.
func pausedUntil(u *Updater, studentID string) string {
	raw, err := u.repo.GetSettings(studentID)
	if err != nil {
		return ""
	}
	return pausedUntilSettings(raw)
}

func pausedUntilSettings(raw string) string {
	if raw == "" || raw == "{}" {
		return ""
	}
	var cfg struct {
		PauseUntil string `json:"pause_until"`
	}
	if json.Unmarshal([]byte(raw), &cfg) != nil || cfg.PauseUntil == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", cfg.PauseUntil)
	if err != nil || t.Before(time.Now().UTC()) {
		return ""
	}
	return cfg.PauseUntil
}

func computeSpeedBonus(p *storage.ConceptProgress) float64 {
	if p.AvgResponseTime <= 0 {
		return 0
	}
	bonus := 50.0 / p.AvgResponseTime
	if bonus > 25 {
		bonus = 25
	}
	return bonus
}

func computeCurrentStreak(progress map[string]*storage.ConceptProgress) int {
	streak := 0
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	check := today
	for {
		day := check
		found := false
		for _, p := range progress {
			if p.LastAttempted != nil {
				attemptDay := time.Date(p.LastAttempted.Year(), p.LastAttempted.Month(), p.LastAttempted.Day(), 0, 0, 0, 0, time.UTC)
				if attemptDay.Equal(day) {
					found = true
					break
				}
			}
		}
		if !found {
			break
		}
		streak++
		check = check.AddDate(0, 0, -1)
		if check.Before(today.AddDate(0, 0, -365)) {
			break
		}
	}
	return streak
}

func weekStart(t time.Time) time.Time {
	weekday := t.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	offset := int(weekday) - int(time.Monday)
	start := t.AddDate(0, 0, -offset)
	return time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
}
