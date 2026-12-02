package coursemapper

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/scheduler"
)

// PlanInput is everything the planner may read. It contains no mastery writes
// and no scheduler mutation. Today is the learner's local calendar date when the
// caller knows it; it only moves the calendar start, not the scheduler clock.
type PlanInput struct {
	DAG          *concepts.DAG
	Map          *CourseMap
	Snapshots    map[string]*scheduler.ConceptSnapshot
	Now          time.Time
	Today        string
	DailyMinutes int
	ExamDate     string
	Previous     []PlanItem
	Reason       string
}

const (
	// MaxPlanDays bounds date arithmetic for a corrupt or absurd exam date.
	MaxPlanDays = 3660
	// LearnMinutes, PracticeMinutes and ReviewMinutes are the default session
	// sizes. An item larger than the daily budget is split into parts rather
	// than silently exceeding the budget.
	LearnMinutes    = 25
	PracticeMinutes = 18
	ReviewMinutes   = 12
)

// BuildPlan constructs a prerequisite-aware sequence. It never schedules a
// dependent concept before a prerequisite item, and it never presents a
// coverage percentage as a probability of passing.
//
// Oversized-item policy: when a concept needs more minutes than one day allows,
// the work is split into consecutive parts, each no longer than the daily
// budget. The parts share a concept and kind and carry Part and Parts so the
// dashboard can label them.
func BuildPlan(in PlanInput) *Plan {
	if in.Now.IsZero() {
		in.Now = time.Now().UTC()
	}
	daily := in.DailyMinutes
	if daily < 15 {
		daily = 30
	}
	if daily > 240 {
		daily = 240
	}
	plan := &Plan{
		DailyMinutes: daily,
		ExamDate:     in.ExamDate,
		CreatedAt:    in.Now,
		UpdatedAt:    in.Now,
	}
	if in.DAG == nil || in.Map == nil {
		plan.Feasibility = PlanFeasibility{Status: "no_deadline", Reason: "No course map is available."}
		return plan
	}

	topicByConcept := map[string]string{}
	targets := map[string]bool{}
	for _, topic := range in.Map.Topics {
		if topic.Status == TopicRejected {
			continue
		}
		if topic.ConceptID == "" {
			continue
		}
		topicByConcept[topic.ConceptID] = topic.ID
		targets[topic.ConceptID] = true
	}
	for id := range targets {
		for _, pid := range transitivePrereqIDs(in.DAG, id) {
			targets[pid] = true
		}
	}

	previousByConcept := map[string]PlanItem{}
	for _, item := range in.Previous {
		if item.CompletedAt != nil {
			previousByConcept[item.ConceptID] = item
		}
	}

	type candidate struct {
		concept     *concepts.Concept
		kind        PlanItemKind
		status      string
		minutes     int
		blocked     bool
		completed   bool
		completedAt *time.Time
		unscheduled string
	}
	var candidates []candidate
	for _, c := range in.DAG.Order() {
		if !targets[c.ID] {
			continue
		}
		snap := in.Snapshots[c.ID]
		el := scheduler.EligibilityOf(in.Snapshots, in.Now, c)
		prev, hadPrev := previousByConcept[c.ID]
		status := "not_started"
		if snap != nil {
			status = string(snap.Status)
		}
		completion := masteryTime(snap)
		if hadPrev && prev.CompletedAt != nil && snap != nil && snap.Status == mastery.StatusMastered {
			completion = prev.CompletedAt
		}
		if snap != nil && snap.Status == mastery.StatusMastered {
			kind := PlanLearn
			if hadPrev {
				kind = prev.Kind
			}
			candidates = append(candidates, candidate{
				concept: c, kind: kind, status: status, completed: true, completedAt: completion,
			})
			// A due review is a new obligation, not a continuation of the
			// completed acquisition. It is appended after the acquisition record
			// so both facts remain visible.
			if el.State == scheduler.StateDueForReview {
				candidates = append(candidates, candidate{
					concept: c, kind: PlanReview, status: status, minutes: ReviewMinutes,
				})
			}
			continue
		}
		if el.State == scheduler.StateDueForReview {
			// Defensive: a due review should normally have a mastered snapshot.
			candidates = append(candidates, candidate{
				concept: c, kind: PlanReview, status: status, minutes: ReviewMinutes,
			})
			continue
		}
		kind := PlanLearn
		minutes := LearnMinutes
		switch el.State {
		case scheduler.StateInProgress:
			kind = PlanPractice
			minutes = PracticeMinutes
		case scheduler.StateUnlocked:
			kind = PlanLearn
			minutes = LearnMinutes
		case scheduler.StateUpcoming, scheduler.StateLocked:
			kind = PlanLearn
			minutes = LearnMinutes
		}
		blocked := el.State == scheduler.StateLocked || el.State == scheduler.StateUpcoming
		if blocked {
			minutes = 0
		}
		candidates = append(candidates, candidate{
			concept: c, kind: kind, status: status, minutes: minutes, blocked: blocked,
			unscheduled: blockedReason(blocked),
		})
	}

	start := planStart(in)
	exam, hasExam, examErr := planExam(in.ExamDate, start)
	days, hasStudyWindow := studyDays(start, exam, hasExam)
	available := 0
	if hasStudyWindow {
		available = len(days)
	}
	dayUsed := make(map[int]int)
	for i := range candidates {
		c := &candidates[i]
		position := i + 1
		item := PlanItem{
			ConceptID:          c.concept.ID,
			TopicID:            topicByConcept[c.concept.ID],
			Title:              c.concept.Label,
			Kind:               c.kind,
			PrerequisiteStatus: prerequisiteStatus(in.Snapshots, c.concept, in.Now),
			MasteryStatus:      c.status,
			Minutes:            c.minutes,
			Position:           position,
			Part:               1,
			Parts:              1,
		}
		if c.blocked {
			item.PrerequisiteStatus = "missing_prerequisites"
			item.UnscheduledReason = "blocked_prerequisites"
		}
		if c.completed {
			item.CompletedAt = c.completedAt
			item.Minutes = 0
			if item.CompletedAt == nil {
				item.CompletedAt = &in.Now
			}
		}
		if c.kind == PlanReview {
			item.Href = "/review"
		} else {
			item.Href = "/learn?concept=" + c.concept.ID
		}
		if c.unscheduled != "" && !c.completed {
			item.UnscheduledReason = c.unscheduled
			if c.minutes > 0 {
				item.UnscheduledReason = c.unscheduled
			}
		}
		if c.completed || c.blocked {
			plan.Items = append(plan.Items, item)
			continue
		}
		if c.minutes <= 0 {
			item.UnscheduledReason = "invalid_duration"
			plan.Items = append(plan.Items, item)
			continue
		}
		parts := (c.minutes + daily - 1) / daily
		if parts < 1 {
			parts = 1
		}
		remaining := c.minutes
		for part := 1; part <= parts; part++ {
			partMinutes := daily
			if remaining < partMinutes {
				partMinutes = remaining
			}
			partItem := item
			partItem.Part = part
			partItem.Parts = parts
			partItem.Position = position + part - 1
			partItem.Minutes = partMinutes
			if dayIndex := firstDayWithRoom(dayUsed, &days, hasExam, partMinutes, daily, start); dayIndex >= 0 {
				partItem.TargetDate = days[dayIndex].Format("2006-01-02")
				dayUsed[dayIndex] += partMinutes
			} else {
				partItem.TargetDate = ""
				partItem.UnscheduledReason = "deadline_capacity"
			}
			plan.Items = append(plan.Items, partItem)
			remaining -= partMinutes
		}
	}

	plan.Summary = summarise(plan.Items)
	plan.Feasibility = assessFeasibility(plan.Items, start, exam, hasExam, examErr, available, daily)
	return plan
}

// ApplyProgress overlays current learner evidence on a stored plan for the
// dashboard. It never writes mastery, XP or progress. It preserves the original
// target dates so overdue work remains overdue, marks acquisition completed from
// mastery and adds missing due-review obligations.
func ApplyProgress(plan *Plan, in PlanInput) *Plan {
	if plan == nil {
		return nil
	}
	if in.Now.IsZero() {
		in.Now = time.Now().UTC()
	}
	live := *plan
	live.Items = make([]PlanItem, 0, len(plan.Items))
	hasCompleted := map[string]bool{}
	for _, original := range plan.Items {
		item := original
		c := conceptFor(in.DAG, item.ConceptID)
		if c == nil {
			continue
		}
		el := scheduler.EligibilityOf(in.Snapshots, in.Now, c)
		snap := in.Snapshots[item.ConceptID]
		if item.Kind == PlanReview {
			if el.State != scheduler.StateDueForReview {
				continue
			}
			if item.TargetDate == "" {
				item.TargetDate = startOfDay(in.Now).Format("2006-01-02")
			}
			if item.Minutes <= 0 {
				item.Minutes = ReviewMinutes
			}
			item.UnscheduledReason = ""
			live.Items = append(live.Items, item)
			continue
		}
		if snap != nil && snap.Status == mastery.StatusMastered {
			// Completion is authoritative. A split acquisition item collapses to
			// one completed record, because the learner completed the concept,
			// not each calendar fragment separately.
			if hasCompleted[item.ConceptID] {
				continue
			}
			if item.CompletedAt == nil {
				item.CompletedAt = masteryTime(snap)
			}
			if item.CompletedAt == nil {
				item.CompletedAt = &in.Now
			}
			item.Minutes = 0
			item.TargetDate = ""
			item.UnscheduledReason = ""
			item.MasteryStatus = string(mastery.StatusMastered)
			item.Part = 1
			item.Parts = 1
			hasCompleted[item.ConceptID] = true
			live.Items = append(live.Items, item)
			continue
		}
		if item.CompletedAt != nil {
			// Progress is authoritative. A completed plan item without mastery
			// evidence becomes active again rather than staying falsely complete.
			item.CompletedAt = nil
			item.Minutes = defaultMinutes(item.Kind)
			item.UnscheduledReason = ""
		}
		if item.PrerequisiteStatus == "missing_prerequisites" {
			item.Minutes = 0
			item.UnscheduledReason = "blocked_prerequisites"
		}
		live.Items = append(live.Items, item)
	}
	// A mastered concept that predates the plan must still be visible as
	// completed work.
	if in.Map != nil {
		for _, topic := range in.Map.Topics {
			if topic.Status == TopicRejected || topic.ConceptID == "" || hasCompleted[topic.ConceptID] {
				continue
			}
			snap := in.Snapshots[topic.ConceptID]
			if snap == nil || snap.Status != mastery.StatusMastered {
				continue
			}
			completed := masteryTime(snap)
			if completed == nil {
				completed = &in.Now
			}
			live.Items = append(live.Items, PlanItem{
				ConceptID: topic.ConceptID, TopicID: topic.ID, Title: topic.Name,
				Kind: PlanLearn, PrerequisiteStatus: "met", MasteryStatus: string(mastery.StatusMastered),
				Minutes: 0, Position: nextPosition(live.Items), Part: 1, Parts: 1,
				CompletedAt: completed, Href: "/learn?concept=" + topic.ConceptID,
			})
			hasCompleted[topic.ConceptID] = true
		}
	}
	// A review that became due after plan creation must appear without waiting
	// for a replan. Check both mapped topics and prerequisite concepts that are
	// already in the plan, because a prerequisite can become due too.
	conceptMeta := map[string]struct {
		title   string
		topicID string
	}{}
	if in.Map != nil {
		for _, topic := range in.Map.Topics {
			if topic.Status == TopicRejected || topic.ConceptID == "" {
				continue
			}
			conceptMeta[topic.ConceptID] = struct {
				title   string
				topicID string
			}{title: topic.Name, topicID: topic.ID}
		}
	}
	for _, item := range plan.Items {
		if item.ConceptID == "" {
			continue
		}
		if _, ok := conceptMeta[item.ConceptID]; !ok {
			conceptMeta[item.ConceptID] = struct {
				title   string
				topicID string
			}{title: item.Title, topicID: item.TopicID}
		}
	}
	seenReview := map[string]bool{}
	for _, item := range live.Items {
		if item.Kind == PlanReview {
			seenReview[item.ConceptID] = true
		}
	}
	for conceptID, meta := range conceptMeta {
		if seenReview[conceptID] {
			continue
		}
		c := conceptFor(in.DAG, conceptID)
		if c == nil {
			continue
		}
		if scheduler.EligibilityOf(in.Snapshots, in.Now, c).State != scheduler.StateDueForReview {
			continue
		}
		live.Items = append(live.Items, PlanItem{
			ConceptID: conceptID, TopicID: meta.topicID, Title: meta.title,
			Kind: PlanReview, PrerequisiteStatus: "met", MasteryStatus: string(mastery.StatusMastered),
			Minutes: ReviewMinutes, TargetDate: planStart(in).Format("2006-01-02"),
			Position: nextPosition(live.Items), Part: 1, Parts: 1,
			Href: "/review",
		})
		seenReview[conceptID] = true
	}
	live.Summary = summarise(live.Items)
	start := planStart(in)
	exam, hasExam, examErr := planExam(live.ExamDate, start)
	days, hasStudyWindow := studyDays(start, exam, hasExam)
	available := 0
	if hasStudyWindow {
		available = len(days)
	}
	_ = days
	live.Feasibility = assessFeasibility(live.Items, start, exam, hasExam, examErr, available, live.DailyMinutes)
	return &live
}

func defaultMinutes(kind PlanItemKind) int {
	switch kind {
	case PlanReview:
		return ReviewMinutes
	case PlanPractice:
		return PracticeMinutes
	default:
		return LearnMinutes
	}
}

func masteryTime(snap *scheduler.ConceptSnapshot) *time.Time {
	if snap == nil {
		return nil
	}
	for _, t := range []time.Time{snap.MasteredAt, snap.LastReviewed, snap.LastAttempted} {
		if !t.IsZero() {
			v := t
			return &v
		}
	}
	return nil
}

func conceptFor(dag *concepts.DAG, id string) *concepts.Concept {
	if dag == nil {
		return nil
	}
	return dag.Concept(id)
}

func nextPosition(items []PlanItem) int {
	max := 0
	for _, item := range items {
		if item.Position > max {
			max = item.Position
		}
	}
	return max + 1
}

func blockedReason(blocked bool) string {
	if blocked {
		return "blocked_prerequisites"
	}
	return ""
}

// studyDays returns the calendar days before the exam, or no fixed list when no
// deadline exists. The exam day is reserved for assessment, so it is never a
// study day.
func studyDays(start, exam time.Time, hasExam bool) ([]time.Time, bool) {
	if !hasExam {
		return nil, false
	}
	if !exam.After(start) {
		return nil, true
	}
	n := int(exam.Sub(start).Hours() / 24)
	if n > MaxPlanDays {
		n = MaxPlanDays
	}
	if n < 0 {
		n = 0
	}
	days := make([]time.Time, 0, n)
	for i := 0; i < n; i++ {
		days = append(days, start.AddDate(0, 0, i))
	}
	return days, true
}

func firstDayWithRoom(used map[int]int, days *[]time.Time, hasDays bool, minutes, daily int, start time.Time) int {
	if minutes <= 0 || daily <= 0 {
		return -1
	}
	for i := range *days {
		if used[i]+minutes <= daily {
			return i
		}
	}
	if hasDays {
		return -1
	}
	*days = append(*days, start.AddDate(0, 0, len(*days)))
	return len(*days) - 1
}

func assessFeasibility(items []PlanItem, start, exam time.Time, hasExam bool, examErr error, available int, daily int) PlanFeasibility {
	f := PlanFeasibility{Status: "no_deadline", AvailableStudyDays: available}
	for _, item := range items {
		if item.CompletedAt != nil || item.Minutes <= 0 {
			continue
		}
		if item.PrerequisiteStatus == "missing_prerequisites" {
			continue
		}
		f.RequiredMinutes += item.Minutes
		if item.TargetDate != "" {
			f.ScheduledMinutes += item.Minutes
		} else {
			f.UnscheduledMinutes += item.Minutes
			f.Warnings = appendUnique(f.Warnings, item.UnscheduledReason)
		}
	}
	if hasOversized(items) {
		f.Warnings = appendUnique(f.Warnings, "oversized_items_split")
	}
	if hasBlocked(items) {
		f.Warnings = appendUnique(f.Warnings, "blocked_prerequisites")
	}
	if examErr != nil {
		f.Status = "feasible_with_warnings"
		f.Reason = "The exam date could not be read, so the plan is sequenced without a deadline."
		f.Warnings = appendUnique(f.Warnings, "invalid_exam_date")
		return f
	}
	if !hasExam {
		f.Reason = "No exam date was supplied, so items are sequenced without a deadline."
		return f
	}
	f.CapacityMinutes = available * daily
	if available == 0 {
		f.Status = "infeasible"
		if !exam.After(start) {
			f.Reason = "The exam date is today or in the past, so no study day remains before it."
		} else {
			f.Reason = "No study day is available before the exam."
		}
	}
	if f.Status != "infeasible" {
		switch {
		case f.UnscheduledMinutes > 0 || f.RequiredMinutes > f.CapacityMinutes:
			f.Status = "infeasible"
			f.Reason = "The remaining workload does not fit in the study days before the exam."
		case hasBlocked(items):
			f.Status = "feasible_with_warnings"
			f.Reason = "The work fits, but some topics still have unmet prerequisites."
		default:
			f.Status = "feasible"
			f.Reason = "The remaining workload fits in the study days before the exam."
		}
	}
	return f
}

func hasBlocked(items []PlanItem) bool {
	for _, item := range items {
		if item.CompletedAt == nil && item.PrerequisiteStatus == "missing_prerequisites" {
			return true
		}
	}
	return false
}

func hasOversized(items []PlanItem) bool {
	for _, item := range items {
		if item.Parts > 1 {
			return true
		}
	}
	return false
}

func appendUnique(in []string, value string) []string {
	if value == "" {
		return in
	}
	for _, s := range in {
		if s == value {
			return in
		}
	}
	return append(in, value)
}

func summarise(items []PlanItem) PlanSummary {
	var s PlanSummary
	for _, item := range items {
		s.TotalItems++
		if item.CompletedAt != nil {
			s.CompletedItems++
			continue
		}
		if item.PrerequisiteStatus == "missing_prerequisites" {
			s.BlockedItems++
			continue
		}
		if item.TargetDate == "" {
			s.UnscheduledItems++
		}
		if item.MasteryStatus == string(mastery.StatusLearning) || item.MasteryStatus == string(mastery.StatusPracticing) {
			s.InProgressItems++
		}
		switch item.Kind {
		case PlanLearn:
			s.LearnItems++
		case PlanPractice:
			s.PracticeItems++
		case PlanReview:
			s.ReviewItems++
		}
		if item.TargetDate != "" {
			s.EstimatedMinutes += item.Minutes
		}
	}
	return s
}

func prerequisiteStatus(snapshots map[string]*scheduler.ConceptSnapshot, c *concepts.Concept, now time.Time) string {
	if c == nil {
		return "met"
	}
	for _, pid := range c.Prerequisites {
		s := snapshots[pid]
		if s == nil {
			return "missing_prerequisites"
		}
		status := mastery.EffectiveStatus(s.Status, daysSincePlan(s.LastReviewed, now), mastery.DecayDays)
		if status != mastery.StatusMastered && status != "DECAYING" && !s.Placement {
			return "missing_prerequisites"
		}
	}
	return "met"
}

func daysSincePlan(t, now time.Time) float64 {
	if t.IsZero() {
		return 999
	}
	return now.Sub(t).Hours() / 24
}

func planStart(in PlanInput) time.Time {
	if in.Today != "" {
		if t, ok := parsePlanDate(in.Today); ok {
			return t
		}
	}
	return startOfDay(in.Now)
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func planExam(raw string, start time.Time) (time.Time, bool, error) {
	if raw == "" {
		return time.Time{}, false, nil
	}
	t, err := parsePlanDateStrict(raw)
	if err != nil {
		return time.Time{}, false, err
	}
	return startOfDay(t), true, nil
}

// NormalizeExamDate validates a learner-supplied date and returns the canonical
// calendar form. It accepts the formats the extractor can produce.
func NormalizeExamDate(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	t, err := parsePlanDateStrict(raw)
	if err != nil {
		return "", err
	}
	return t.Format("2006-01-02"), nil
}

func parsePlanDate(s string) (time.Time, bool) {
	t, err := parsePlanDateStrict(s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

var ordinalDayRE = regexp.MustCompile(`(?i)\b(\d{1,2})(st|nd|rd|th)\b`)

func parsePlanDateStrict(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("exam date is empty")
	}
	s = ordinalDayRE.ReplaceAllString(s, "$1")
	for _, layout := range []string{
		"2006-01-02",
		"January 2, 2006",
		"Jan 2, 2006",
		"2 January 2006",
		"2 Jan 2006",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("exam date %q is not a recognised date", s)
}

// ReadinessFor computes separate evidence dimensions. It does not create a
// single probability of passing.
func ReadinessFor(in PlanInput, plan *Plan) Readiness {
	if in.DAG == nil || in.Map == nil {
		return Readiness{Level: "insufficient_evidence", Evidence: "No confirmed course map is available."}
	}
	mapped := 0
	unmatched := 0
	mastered := 0
	due := 0
	for _, topic := range in.Map.Topics {
		if topic.Status == TopicRejected {
			continue
		}
		if topic.ConceptID == "" {
			unmatched++
			continue
		}
		mapped++
		snap := in.Snapshots[topic.ConceptID]
		if snap == nil {
			continue
		}
		if snap.Status == mastery.StatusMastered {
			mastered++
			if snap.NextReviewDue != nil && !snap.NextReviewDue.After(in.Now) {
				due++
			}
		}
	}
	coverage := percent(mapped, mapped+unmatched)
	masteryPct := percent(mastered, mapped)
	retention := 0
	if mastered > 0 {
		retention = percent(mastered-due, mastered)
	}
	evidenceSufficient := mapped > 0 && mastered > 0
	level := "insufficient_evidence"
	switch {
	case !evidenceSufficient:
		level = "insufficient_evidence"
	case masteryPct >= 80 && retention >= 90 && unmatched == 0:
		level = "strong"
	case masteryPct >= 50:
		level = "developing"
	default:
		level = "early"
	}
	evidence := "Coverage, mastery and retention are separate evidence dimensions. A missing exam date or missing diagnostic leaves the plan flexible."
	if plan != nil && plan.Summary.BlockedItems > 0 {
		evidence = "Some mapped topics have unmet prerequisites. They remain visible and are not counted as ready."
	}
	return Readiness{
		Level:              level,
		CoveragePercent:    coverage,
		MasteryPercent:     masteryPct,
		RetentionPercent:   retention,
		UnmatchedTopics:    unmatched,
		Evidence:           evidence,
		EvidenceSufficient: evidenceSufficient,
	}
}

func percent(part, total int) int {
	if total <= 0 {
		return 0
	}
	if part < 0 {
		part = 0
	}
	if part > total {
		part = total
	}
	return int(float64(part) * 100 / float64(total))
}

// SortPlanItems keeps a deterministic order for storage and tests.
func SortPlanItems(items []PlanItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Position != items[j].Position {
			return items[i].Position < items[j].Position
		}
		return items[i].ID < items[j].ID
	})
}
