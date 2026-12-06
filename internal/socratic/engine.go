package socratic

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/ai"
)

const (
	SurfaceConcept = "concept"
	SurfaceCustom  = "custom"

	PhaseDiagnostic      = "diagnostic"
	PhaseSkillMap        = "skill_map"
	PhaseTeaching        = "teaching"
	PhaseSpacedReview    = "spaced_review"
	PhaseFinalAssessment = "final_assessment"
	PhaseCompleted       = "completed"

	MaxSessionTurns        = 60
	SessionMaxOutputTokens = 480
	SessionHistoryWindow   = 12
)

// SourceRef links a Socratic tutoring session back to its originating Mathua
// entity so the UI can offer verified links without mutating official mastery.
type SourceRef struct {
	ConceptID  string `json:"concept_id,omitempty"`
	ExerciseID string `json:"exercise_id,omitempty"`
	MapID      string `json:"map_id,omitempty"`
	TopicID    string `json:"topic_id,omitempty"`
}

// Subskill tracks one concrete subskill on the 0-5 mastery ladder.
// 0 unaware, 1 heard of it, 2 can follow along, 3 can do with help,
// 4 can do independently, 5 can teach it and handle edge cases.
type Subskill struct {
	ID                     string   `json:"id"`
	Title                  string   `json:"title"`
	ConceptID              string   `json:"concept_id,omitempty"`
	Level                  int      `json:"level"`
	ChecksPassed           int      `json:"checks_passed"`
	UnpromptedRecallPassed bool     `json:"unprompted_recall_passed"`
	EdgeCasePassed         bool     `json:"edge_case_passed"`
	TeachBackPassed        bool     `json:"teach_back_passed"`
	ConsecutiveMisses      int      `json:"consecutive_misses"`
	MustRetest             bool     `json:"must_retest"`
	Misconceptions         []string `json:"misconceptions,omitempty"`
}

// SessionTurn is one persisted message in a structured Socratic session.
type SessionTurn struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	Phase      string `json:"phase,omitempty"`
	Move       string `json:"move,omitempty"`
	Assessment string `json:"assessment,omitempty"`
	SubskillID string `json:"subskill_id,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
}

// SessionState holds the server-enforced progression state persisted in
// socratic_sessions.state_json.
type SessionState struct {
	Subskills                []Subskill `json:"subskills"`
	DiagnosticAsked          int        `json:"diagnostic_asked"`
	DiagnosticTarget         int        `json:"diagnostic_target"`
	TeachingTurnsSinceReview int        `json:"teaching_turns_since_review"`
	ReviewSubskillID         string     `json:"review_subskill_id,omitempty"`
	FinalQueue               []string   `json:"final_queue,omitempty"`
	FinalIndex               int        `json:"final_index"`
	FinalFailedIDs           []string   `json:"final_failed_ids,omitempty"`
	CorrectStreak            int        `json:"correct_streak"`
	WeakestAreas             []string   `json:"weakest_areas,omitempty"`
	SyllabusNotes            string     `json:"syllabus_notes,omitempty"`
	MissingPrereqs           []string   `json:"missing_prereqs,omitempty"`
	ExamDate                 string     `json:"exam_date,omitempty"`
}

// DiagnosticPlacement lets the diagnostic phase place initial 0-3 subskill levels.
type DiagnosticPlacement struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
}

// ModelTurnOutput is the structured JSON contract expected from the LLM.
type ModelTurnOutput struct {
	Reply                string                `json:"reply"`
	Assessment           string                `json:"assessment"`
	Move                 string                `json:"move"`
	CheckEarned          bool                  `json:"check_earned"`
	UnpromptedRecall     bool                  `json:"unprompted_recall"`
	EdgeCasePassed       bool                  `json:"edge_case_passed"`
	TeachBackPassed      bool                  `json:"teach_back_passed"`
	Misconception        string                `json:"misconception"`
	DiagnosticPlacements []DiagnosticPlacement `json:"diagnostic_placements,omitempty"`
}

// LevelLabel returns the canonical human label for a 0-5 subskill level.
func LevelLabel(level int) string {
	switch level {
	case 0:
		return "Unaware"
	case 1:
		return "Heard of it"
	case 2:
		return "Can follow along"
	case 3:
		return "Can do with help"
	case 4:
		return "Independent"
	case 5:
		return "Can teach / edge cases"
	default:
		if level < 0 {
			return "Unaware"
		}
		return "Can teach / edge cases"
	}
}

// OverallPercent returns the overall mastery percentage (0..100) relative to
// targetLevel (4 or 5).
func OverallPercent(subskills []Subskill, targetLevel int) int {
	if len(subskills) == 0 {
		return 0
	}
	if targetLevel != 4 && targetLevel != 5 {
		targetLevel = 4
	}
	total := 0
	for _, s := range subskills {
		lvl := s.Level
		if lvl < 0 {
			lvl = 0
		}
		if lvl > targetLevel {
			lvl = targetLevel
		}
		total += lvl
	}
	return (total * 100) / (len(subskills) * targetLevel)
}

// BuildDefaultSubskills creates 4-6 grounded subskills from Mathua Knowledge
// Points, prerequisites or a custom topic title when no explicit subskills are given.
func BuildDefaultSubskills(topicTitle string, conceptID string, kpTitles []string, missingPrereqs []string, extraTopics []string) []Subskill {
	out := make([]Subskill, 0, 8)
	seen := make(map[string]bool)
	add := func(title, cid string) {
		clean := strings.TrimSpace(title)
		if clean == "" {
			return
		}
		key := strings.ToLower(clean)
		if seen[key] || len(out) >= 10 {
			return
		}
		seen[key] = true
		out = append(out, Subskill{
			ID:        fmt.Sprintf("sub_%d", len(out)+1),
			Title:     clean,
			ConceptID: cid,
			Level:     0,
		})
	}

	// Ground in missing prerequisites first (at most 2 so the map stays focused).
	for i, p := range missingPrereqs {
		if i >= 2 {
			break
		}
		add("Prerequisite: "+p, "")
	}
	for _, kp := range kpTitles {
		add(kp, conceptID)
	}
	for _, t := range extraTopics {
		add(t, "")
	}

	// Always include reasoning/application facets so a single 3-KP concept or
	// custom topic has a rich 4-6 subskill map covering definitions, edge cases
	// and counterexamples.
	if len(out) < 4 {
		topic := strings.TrimSpace(topicTitle)
		if topic == "" {
			topic = "this topic"
		}
		defaults := []string{
			"Core definitions and intuition for " + topic,
			"Exact hypotheses and boundary conditions",
			"Working through concrete examples and predictions",
			"Edge cases, counterexamples and common pitfalls",
		}
		for _, d := range defaults {
			if len(out) >= 4 {
				break
			}
			add(d, conceptID)
		}
	}
	return out
}

// ParseModelTurnOutput parses a model completion into ModelTurnOutput, tolerating
// markdown fences or surrounding prose and degrading safely to plain text.
func ParseModelTurnOutput(raw string) ModelTurnOutput {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ModelTurnOutput{Assessment: "neutral", Move: "probe"}
	}

	candidate := trimmed
	if strings.HasPrefix(candidate, "```") {
		if idx := strings.Index(candidate, "\n"); idx >= 0 {
			candidate = candidate[idx+1:]
		}
		if end := strings.LastIndex(candidate, "```"); end >= 0 {
			candidate = candidate[:end]
		}
		candidate = strings.TrimSpace(candidate)
	}
	if !strings.HasPrefix(candidate, "{") {
		start := strings.Index(candidate, "{")
		end := strings.LastIndex(candidate, "}")
		if start >= 0 && end > start {
			candidate = candidate[start : end+1]
		}
	}

	var parsed ModelTurnOutput
	if err := json.Unmarshal([]byte(candidate), &parsed); err == nil && strings.TrimSpace(parsed.Reply) != "" {
		parsed.Reply = strings.TrimSpace(parsed.Reply)
		parsed.Assessment = normalizeAssessment(parsed.Assessment)
		parsed.Move = normalizeMove(parsed.Move)
		parsed.Misconception = strings.TrimSpace(parsed.Misconception)
		return parsed
	}

	return ModelTurnOutput{
		Reply:      trimmed,
		Assessment: "neutral",
		Move:       "probe",
	}
}

func normalizeAssessment(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "correct", "partial", "wrong", "vague", "neutral":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "neutral"
	}
}

func normalizeMove(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "diagnostic", "skill_map", "probe", "expose_contradiction", "devils_advocate", "explain_and_retest", "spaced_review", "final_assessment", "summary":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "probe"
	}
}

// TurnInput describes the learner's action on one turn of a Socratic session.
type TurnInput struct {
	Message        string
	Command        string // optional: harder, easier, just_tell_me, show_progress, focus, start_teaching
	FocusSubskill  string
	TargetLevel    int
	DifficultyBias int
}

// TurnDirective tells the prompt builder what exact pedagogical move the server
// state machine expects for the upcoming model call.
type TurnDirective struct {
	Phase              string
	ActiveSubskill     *Subskill
	RequireExplanation bool
	RequireRetest      bool
	RequireDevilsAdv   bool
	JustTellMe         bool
	DiagnosticStep     int
	DiagnosticTotal    int
	FinalSlot          string
	DifficultyBias     int
	TargetLevel        int
}

// NextDirective computes the server's pedagogical directive BEFORE calling the LLM.
func NextDirective(phase string, activeID string, targetLevel int, difficultyBias int, state *SessionState, justTellMe bool) TurnDirective {
	if state.DiagnosticTarget < 3 || state.DiagnosticTarget > 5 {
		state.DiagnosticTarget = 3
	}
	dir := TurnDirective{
		Phase:          phase,
		DifficultyBias: difficultyBias,
		TargetLevel:    targetLevel,
		JustTellMe:     justTellMe,
	}

	switch phase {
	case PhaseDiagnostic:
		dir.DiagnosticStep = state.DiagnosticAsked + 1
		dir.DiagnosticTotal = state.DiagnosticTarget
	case PhaseSpacedReview:
		dir.ActiveSubskill = findSubskill(state.Subskills, state.ReviewSubskillID)
	case PhaseFinalAssessment:
		if state.FinalIndex >= 0 && state.FinalIndex < len(state.FinalQueue) {
			slot := state.FinalQueue[state.FinalIndex]
			dir.FinalSlot = slot
			if slot != "integrative" {
				dir.ActiveSubskill = findSubskill(state.Subskills, slot)
			}
		}
	default:
		sub := findSubskill(state.Subskills, activeID)
		if sub == nil && len(state.Subskills) > 0 {
			sub = &state.Subskills[0]
		}
		dir.ActiveSubskill = sub
		if sub != nil {
			if justTellMe || sub.ConsecutiveMisses >= 2 {
				dir.RequireExplanation = true
			}
			if sub.MustRetest {
				dir.RequireRetest = true
			}
			if !justTellMe && sub.Level >= 2 && state.CorrectStreak >= 2 {
				dir.RequireDevilsAdv = true
			}
		}
	}
	return dir
}

// ApplyTurnEvaluation enforces Jane Street's strict evaluation rules in Go
// after the model evaluates the learner's response. It returns the updated
// phase and activeSubskillID.
func ApplyTurnEvaluation(phase string, activeID string, targetLevel int, state *SessionState, out ModelTurnOutput, justTellMe bool) (string, string) {
	if targetLevel != 4 && targetLevel != 5 {
		targetLevel = 4
	}
	if state.DiagnosticTarget < 3 || state.DiagnosticTarget > 5 {
		state.DiagnosticTarget = 3
	}
	if activeID == "" && len(state.Subskills) > 0 {
		activeID = state.Subskills[0].ID
	}

	switch phase {
	case PhaseDiagnostic:
		// Apply any incremental diagnostic placements capped at 0..3.
		applyDiagnosticPlacements(state, out.DiagnosticPlacements)
		state.DiagnosticAsked++
		if state.DiagnosticAsked >= state.DiagnosticTarget {
			// Ensure every subskill has a sensible placed level (0..3) and choose
			// the weakest subskill as the proposed starting focus.
			if len(out.DiagnosticPlacements) == 0 {
				defaultLevel := 1
				if out.Assessment == "correct" {
					defaultLevel = 2
				} else if out.Assessment == "wrong" {
					defaultLevel = 0
				}
				for i := range state.Subskills {
					if state.Subskills[i].Level == 0 && defaultLevel > 0 {
						state.Subskills[i].Level = defaultLevel
					}
				}
			}
			activeID = lowestSubskillID(state.Subskills, targetLevel)
			return PhaseSkillMap, activeID
		}
		return PhaseDiagnostic, activeID

	case PhaseSkillMap:
		if activeID == "" {
			activeID = lowestSubskillID(state.Subskills, targetLevel)
		}
		return PhaseTeaching, activeID

	case PhaseTeaching:
		sub := findSubskill(state.Subskills, activeID)
		if sub == nil && len(state.Subskills) > 0 {
			sub = &state.Subskills[0]
			activeID = sub.ID
		}
		if sub == nil {
			return PhaseCompleted, ""
		}

		if justTellMe {
			// Explaining on request grants zero mastery credit and schedules an
			// immediate re-test from a fresh angle on the next turn.
			sub.ConsecutiveMisses = 0
			sub.MustRetest = true
			state.CorrectStreak = 0
			return PhaseTeaching, activeID
		}

		recordMisconception(sub, out.Misconception)

		switch out.Assessment {
		case "wrong", "vague":
			sub.ConsecutiveMisses++
			state.CorrectStreak = 0
			if sub.ConsecutiveMisses >= 2 {
				sub.MustRetest = true
			}
		case "partial":
			state.CorrectStreak = 0
		case "correct":
			if sub.MustRetest {
				// First correct answer after a direct explanation clears the re-test
				// gate and counts as one check, never an instant level jump.
				sub.MustRetest = false
				sub.ConsecutiveMisses = 0
				if sub.ChecksPassed < 1 {
					sub.ChecksPassed = 1
				}
				state.CorrectStreak = 1
			} else {
				sub.ConsecutiveMisses = 0
				state.CorrectStreak++
				if out.CheckEarned || out.Assessment == "correct" {
					sub.ChecksPassed++
				}
				if out.UnpromptedRecall || sub.ChecksPassed >= 2 {
					if out.UnpromptedRecall {
						sub.UnpromptedRecallPassed = true
					}
				}
				if out.EdgeCasePassed {
					sub.EdgeCasePassed = true
				}
				if out.TeachBackPassed {
					sub.TeachBackPassed = true
				}
				maybeAdvanceSubskillLevel(sub, targetLevel)
			}
		}

		// Check whether all subskills have reached the target level.
		if allSubskillsAtTarget(state.Subskills, targetLevel) {
			queue := make([]string, 0, len(state.Subskills)+1)
			for _, s := range state.Subskills {
				queue = append(queue, s.ID)
			}
			queue = append(queue, "integrative")
			state.FinalQueue = queue
			state.FinalIndex = 0
			state.FinalFailedIDs = nil
			return PhaseFinalAssessment, queue[0]
		}

		// If the active subskill reached target, move to the next unfinished one.
		if sub.Level >= targetLevel {
			activeID = lowestSubskillID(state.Subskills, targetLevel)
			state.CorrectStreak = 0
		}

		// Interleave spaced review every 4 teaching turns when an earlier subskill
		// is at level >= 2.
		state.TeachingTurnsSinceReview++
		if state.TeachingTurnsSinceReview >= 4 {
			if reviewID := pickSpacedReviewCandidate(state.Subskills, activeID); reviewID != "" {
				state.TeachingTurnsSinceReview = 0
				state.ReviewSubskillID = reviewID
				return PhaseSpacedReview, activeID
			}
		}
		return PhaseTeaching, activeID

	case PhaseSpacedReview:
		reviewSub := findSubskill(state.Subskills, state.ReviewSubskillID)
		state.ReviewSubskillID = ""
		if reviewSub != nil {
			recordMisconception(reviewSub, out.Misconception)
			switch out.Assessment {
			case "correct":
				reviewSub.ConsecutiveMisses = 0
				reviewSub.ChecksPassed++
				reviewSub.UnpromptedRecallPassed = true
				if out.EdgeCasePassed {
					reviewSub.EdgeCasePassed = true
				}
				if out.TeachBackPassed {
					reviewSub.TeachBackPassed = true
				}
				maybeAdvanceSubskillLevel(reviewSub, targetLevel)
			case "wrong", "vague":
				// Failed spaced review lowers the level and brings that subskill back
				// into immediate focus.
				if reviewSub.Level > 0 {
					reviewSub.Level--
				}
				reviewSub.ChecksPassed = 0
				reviewSub.UnpromptedRecallPassed = false
				reviewSub.ConsecutiveMisses = 1
				activeID = reviewSub.ID
			}
		}
		if allSubskillsAtTarget(state.Subskills, targetLevel) {
			queue := make([]string, 0, len(state.Subskills)+1)
			for _, s := range state.Subskills {
				queue = append(queue, s.ID)
			}
			queue = append(queue, "integrative")
			state.FinalQueue = queue
			state.FinalIndex = 0
			state.FinalFailedIDs = nil
			return PhaseFinalAssessment, queue[0]
		}
		return PhaseTeaching, activeID

	case PhaseFinalAssessment:
		if state.FinalIndex >= 0 && state.FinalIndex < len(state.FinalQueue) {
			slot := state.FinalQueue[state.FinalIndex]
			if out.Assessment != "correct" {
				if slot != "integrative" {
					state.FinalFailedIDs = appendUnique(state.FinalFailedIDs, slot)
				} else if len(state.Subskills) > 0 {
					state.FinalFailedIDs = appendUnique(state.FinalFailedIDs, lowestSubskillID(state.Subskills, targetLevel+1))
				}
			}
			state.FinalIndex++
		}
		if state.FinalIndex >= len(state.FinalQueue) {
			if len(state.FinalFailedIDs) == 0 {
				state.WeakestAreas = computeWeakestAreas(state.Subskills)
				return PhaseCompleted, ""
			}
			// Demote failed subskills and return to teaching.
			for _, failedID := range state.FinalFailedIDs {
				if sub := findSubskill(state.Subskills, failedID); sub != nil {
					if sub.Level >= targetLevel {
						sub.Level = targetLevel - 1
					}
					sub.ChecksPassed = 0
					sub.UnpromptedRecallPassed = false
				}
			}
			nextFocus := state.FinalFailedIDs[0]
			state.FinalQueue = nil
			state.FinalIndex = 0
			state.FinalFailedIDs = nil
			return PhaseTeaching, nextFocus
		}
		nextSlot := state.FinalQueue[state.FinalIndex]
		if nextSlot == "integrative" {
			return PhaseFinalAssessment, activeID
		}
		return PhaseFinalAssessment, nextSlot

	default:
		return phase, activeID
	}
}

func maybeAdvanceSubskillLevel(sub *Subskill, targetLevel int) {
	if sub.Level >= targetLevel || sub.Level >= 5 {
		return
	}
	if sub.Level < 4 {
		// Strict rule: raising a level requires 2+ independent checks including at
		// least one unprompted recall check.
		if sub.ChecksPassed >= 2 && sub.UnpromptedRecallPassed {
			sub.Level++
			sub.ChecksPassed = 0
			sub.UnpromptedRecallPassed = false
		}
		return
	}
	// Level 4 -> 5 requires 2+ checks, unprompted recall, edge-case defense AND teach-back.
	if sub.Level == 4 && sub.ChecksPassed >= 2 && sub.UnpromptedRecallPassed && sub.EdgeCasePassed && sub.TeachBackPassed {
		sub.Level = 5
		sub.ChecksPassed = 0
		sub.UnpromptedRecallPassed = false
	}
}

func applyDiagnosticPlacements(state *SessionState, placements []DiagnosticPlacement) {
	for _, p := range placements {
		sub := findSubskill(state.Subskills, p.ID)
		if sub == nil {
			continue
		}
		lvl := p.Level
		if lvl < 0 {
			lvl = 0
		}
		// Diagnostic placement never awards 4 or 5; those must be earned.
		if lvl > 3 {
			lvl = 3
		}
		sub.Level = lvl
	}
}

func findSubskill(subskills []Subskill, id string) *Subskill {
	for i := range subskills {
		if subskills[i].ID == id {
			return &subskills[i]
		}
	}
	return nil
}

func lowestSubskillID(subskills []Subskill, targetLevel int) string {
	bestIdx := -1
	for i := range subskills {
		if subskills[i].Level >= targetLevel {
			continue
		}
		if bestIdx == -1 || subskills[i].Level < subskills[bestIdx].Level {
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		return subskills[bestIdx].ID
	}
	if len(subskills) > 0 {
		return subskills[0].ID
	}
	return ""
}

func allSubskillsAtTarget(subskills []Subskill, targetLevel int) bool {
	if len(subskills) == 0 {
		return false
	}
	for _, s := range subskills {
		if s.Level < targetLevel {
			return false
		}
	}
	return true
}

func pickSpacedReviewCandidate(subskills []Subskill, activeID string) string {
	for _, s := range subskills {
		if s.ID == activeID {
			continue
		}
		if s.Level >= 2 {
			return s.ID
		}
	}
	return ""
}

func recordMisconception(sub *Subskill, note string) {
	clean := strings.TrimSpace(note)
	if clean == "" {
		return
	}
	for _, existing := range sub.Misconceptions {
		if strings.EqualFold(existing, clean) {
			return
		}
	}
	sub.Misconceptions = append(sub.Misconceptions, clean)
	if len(sub.Misconceptions) > 5 {
		sub.Misconceptions = sub.Misconceptions[len(sub.Misconceptions)-5:]
	}
}

func computeWeakestAreas(subskills []Subskill) []string {
	var out []string
	for _, s := range subskills {
		if len(s.Misconceptions) > 0 {
			out = append(out, fmt.Sprintf("%s (%s)", s.Title, s.Misconceptions[len(s.Misconceptions)-1]))
		}
	}
	if len(out) == 0 && len(subskills) > 0 {
		out = append(out, "All subskills cleared the final assessment with no recorded misconceptions.")
	}
	return out
}

func appendUnique(in []string, v string) []string {
	for _, item := range in {
		if item == v {
			return in
		}
	}
	return append(in, v)
}

// BuildTutorMessages constructs the strict maieutic system prompt and recent
// sliding window for one structured Socratic Tutor turn.
func BuildTutorMessages(topicTitle string, dir TurnDirective, state SessionState, turns []SessionTurn, userMessage string) []ai.Message {
	var sys strings.Builder
	sys.WriteString("You are Mathua's Socratic Tutor, a strict personal mathematics tutor using the maieutic method.\n")
	sys.WriteString("Core rules you MUST obey on every turn:\n")
	sys.WriteString("1. Ask ONE sharp question at a time. End your reply immediately after the question; do NOT add trailing hints, example answers or mini-lectures.\n")
	sys.WriteString("2. Never flatter. 'Not quite: why would X happen if Y were true?' beats 'Great try!'.\n")
	sys.WriteString("3. Treat vague or partially correct answers as NOT correct ('partial' or 'vague'). Probe until the learner explicitly states the real insight; never credit an insight they did not express.\n")
	sys.WriteString("4. Prefer questions that ask the learner to predict an outcome, explain why, spot a flaw in a plausible-but-wrong claim, apply an idea to a new case or connect two ideas.\n")
	sys.WriteString("5. Use inline LaTeX with $...$ for mathematical notation. Never invent URLs or claim to change XP or official mastery.\n")
	sys.WriteString("6. Return ONLY a valid JSON object matching this exact schema (no markdown fences, no text outside the JSON):\n")
	sys.WriteString(`{"reply":"string","assessment":"correct|partial|wrong|vague|neutral","move":"diagnostic|skill_map|probe|expose_contradiction|devils_advocate|explain_and_retest|spaced_review|final_assessment|summary","check_earned":false,"unprompted_recall":false,"edge_case_passed":false,"teach_back_passed":false,"misconception":"","diagnostic_placements":[{"id":"sub_1","level":2}]}` + "\n\n")

	fmt.Fprintf(&sys, "Topic: %s\n", topicTitle)
	fmt.Fprintf(&sys, "Current phase: %s | Target mastery level: %d/5 | Difficulty bias: %+d\n", dir.Phase, dir.TargetLevel, dir.DifficultyBias)
	if state.ExamDate != "" {
		fmt.Fprintf(&sys, "Course exam date: %s\n", state.ExamDate)
	}
	if len(state.MissingPrereqs) > 0 {
		fmt.Fprintf(&sys, "Unmastered Mathua prerequisites: %s\n", strings.Join(state.MissingPrereqs, ", "))
	}
	if state.SyllabusNotes != "" {
		fmt.Fprintf(&sys, "Course syllabus context: %s\n", state.SyllabusNotes)
	}

	sys.WriteString("Subskill map:\n")
	for _, s := range state.Subskills {
		focusMark := ""
		if dir.ActiveSubskill != nil && s.ID == dir.ActiveSubskill.ID {
			focusMark = " <- ACTIVE"
		}
		fmt.Fprintf(&sys, "- %s: %s [level %d/5, checks %d/2, recall=%v, misses=%d]%s\n",
			s.ID, s.Title, s.Level, s.ChecksPassed, s.UnpromptedRecallPassed, s.ConsecutiveMisses, focusMark)
	}
	sys.WriteString("\nPhase directive for THIS turn:\n")
	switch dir.Phase {
	case PhaseDiagnostic:
		fmt.Fprintf(&sys, "DIAGNOSTIC question %d of %d (spanning easy to hard). Do NOT teach or give answers yet. Evaluate the learner's previous message if present, populate diagnostic_placements (levels 0-3 max) on the final diagnostic turn, and ask the next short diagnostic question.", dir.DiagnosticStep, dir.DiagnosticTotal)
		if dir.DiagnosticStep >= dir.DiagnosticTotal && strings.TrimSpace(userMessage) != "" {
			sys.WriteString(" This reply completes the diagnostic: briefly state the initial placement observations and ask which subskill they want to start with (proposing the lowest-level subskill), and include diagnostic_placements for EVERY subskill id.")
		}
	case PhaseSkillMap:
		sys.WriteString("The learner is confirming the Skill Map. Launch straight into the first concise Socratic question for the active subskill.")
	case PhaseSpacedReview:
		if dir.ActiveSubskill != nil {
			fmt.Fprintf(&sys, "SPACED REVIEW (unannounced): Evaluate their previous response on '%s', or if opening the review, ask one sharp unprompted recall question on '%s' without warning.", dir.ActiveSubskill.Title, dir.ActiveSubskill.Title)
		}
	case PhaseFinalAssessment:
		if dir.FinalSlot == "integrative" {
			sys.WriteString("FINAL MIXED ASSESSMENT (integrative problem): Ask one integrative problem connecting multiple subskills. Do not give hints.")
		} else if dir.ActiveSubskill != nil {
			fmt.Fprintf(&sys, "FINAL MIXED ASSESSMENT: Test '%s' strictly with one independent question. Set assessment='correct' only if genuinely solid.", dir.ActiveSubskill.Title)
		}
	default:
		if dir.JustTellMe {
			sys.WriteString("JUST TELL ME OVERRIDE: Give a concise 2-4 sentence direct explanation of the current question only, then immediately ask a fresh question testing the same idea from a different angle (move='explain_and_retest').")
		} else if dir.RequireExplanation {
			sys.WriteString("The learner has missed 2+ attempts on this subskill. Give a crisp 2-3 sentence direct explanation exposing the gap, then immediately ask a new question testing the same idea from a different angle (move='explain_and_retest').")
		} else if dir.RequireDevilsAdv {
			sys.WriteString("DEVIL'S ADVOCATE: Even if the learner was right, challenge their answer with a plausible edge case or counter-claim ('Are you sure? What about ...?') so they must defend it under pressure (move='devils_advocate').")
		} else if dir.RequireRetest {
			sys.WriteString("RE-TEST FROM NEW ANGLE: Verify they actually retained the idea they were just shown using a new example or edge case (check_earned=true only if solid).")
		} else if dir.ActiveSubskill != nil && dir.ActiveSubskill.Level == 4 && dir.TargetLevel == 5 {
			sys.WriteString("LEVEL 5 GATE: Probe an adversarial edge case (set edge_case_passed=true if handled) or ask them to explain the concept clearly enough to teach someone else (set teach_back_passed=true if clear and rigorous).")
		} else {
			sys.WriteString("TEACHING LOOP: Evaluate the learner's last message strictly. If wrong, do NOT give the answer: ask a narrower question exposing the contradiction (move='expose_contradiction'). Set unprompted_recall=true only when they recalled or applied an idea without just being told it.")
		}
	}
	if dir.DifficultyBias > 0 {
		sys.WriteString(" Make this question noticeably harder and more adversarial.")
	} else if dir.DifficultyBias < 0 {
		sys.WriteString(" Make this question simpler and more concrete.")
	}

	// Sliding window of recent turns keeps BYOK token usage predictable.
	recent := turns
	if len(recent) > SessionHistoryWindow {
		recent = recent[len(recent)-SessionHistoryWindow:]
	}
	msgs := make([]ai.Message, 0, len(recent)+2)
	msgs = append(msgs, ai.Message{Role: ai.RoleSystem, Content: sys.String()})
	for _, t := range recent {
		role := ai.RoleUser
		if t.Role == string(ai.RoleAssistant) {
			role = ai.RoleAssistant
		}
		msgs = append(msgs, ai.Message{Role: role, Content: t.Content})
	}
	prompt := strings.TrimSpace(userMessage)
	if prompt == "" {
		prompt = "Begin the Socratic tutoring session according to the current phase directive."
	}
	msgs = append(msgs, ai.Message{Role: ai.RoleUser, Content: prompt})
	return msgs
}

// DeterministicTutorFallback provides a crisp, non-empty maieutic question when
// no AI provider or BYOK key is configured yet.
func DeterministicTutorFallback(topicTitle string, dir TurnDirective) ModelTurnOutput {
	focus := topicTitle
	if dir.ActiveSubskill != nil && dir.ActiveSubskill.Title != "" {
		focus = dir.ActiveSubskill.Title
	}
	switch dir.Phase {
	case PhaseDiagnostic:
		return ModelTurnOutput{
			Reply:      fmt.Sprintf("Diagnostic %d/%d: Before we build your skill map for %s, in your own words what is the central idea of %s and when can it fail?", dir.DiagnosticStep, dir.DiagnosticTotal, topicTitle, focus),
			Assessment: "neutral",
			Move:       "diagnostic",
		}
	case PhaseSkillMap:
		return ModelTurnOutput{
			Reply:      fmt.Sprintf("Here is your initial Skill Map for %s. Starting with %s: can you state the key condition required here without looking at notes?", topicTitle, focus),
			Assessment: "neutral",
			Move:       "skill_map",
		}
	case PhaseSpacedReview:
		return ModelTurnOutput{
			Reply:      fmt.Sprintf("Quick recall check on %s: what happens if one of its core hypotheses is dropped?", focus),
			Assessment: "neutral",
			Move:       "spaced_review",
		}
	case PhaseFinalAssessment:
		return ModelTurnOutput{
			Reply:      fmt.Sprintf("Final assessment on %s: construct a short example where the main result applies, and one boundary case where it breaks.", focus),
			Assessment: "neutral",
			Move:       "final_assessment",
		}
	default:
		return ModelTurnOutput{
			Reply:      fmt.Sprintf("Focusing on %s: what exact hypothesis must hold first, and what breaks if you remove it?", focus),
			Assessment: "neutral",
			Move:       "probe",
		}
	}
}

// FormatStateBlock renders a compact portable state summary block (ASCII bars,
// zero emoji) that learners can copy to or resume from another session.
func FormatStateBlock(topicTitle string, phase string, targetLevel int, activeID string, state SessionState) string {
	var b strings.Builder
	pct := OverallPercent(state.Subskills, targetLevel)
	filled := pct / 10
	if filled > 10 {
		filled = 10
	}
	fmt.Fprintf(&b, "MATHUA-SOCRATIC-STATE v1\n")
	fmt.Fprintf(&b, "Topic: %s | Phase: %s | Target: %d/5 | Overall: [%s%s] %d%%\n",
		topicTitle, phase, targetLevel, strings.Repeat("#", filled), strings.Repeat(".", 10-filled), pct)
	for _, s := range state.Subskills {
		bar := strings.Repeat("#", s.Level*2) + strings.Repeat(".", (5-s.Level)*2)
		marker := ""
		if s.ID == activeID {
			marker = " <- focus"
		}
		fmt.Fprintf(&b, "- %s [%s] %d/5 (%s)%s\n", s.Title, bar, s.Level, LevelLabel(s.Level), marker)
		if len(s.Misconceptions) > 0 {
			fmt.Fprintf(&b, "  misconceptions: %s\n", strings.Join(s.Misconceptions, "; "))
		}
	}
	return strings.TrimSpace(b.String())
}

// ParseStateBlock parses a pasted state block (either Mathua's format or Jane
// Street's save-state ASCII format) into a topic title, target level and subskills.
func ParseStateBlock(raw string) (topicTitle string, targetLevel int, subskills []Subskill) {
	targetLevel = 4
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		lower := strings.ToLower(trim)
		if strings.HasPrefix(lower, "topic:") {
			rest := strings.TrimSpace(trim[len("topic:"):])
			if idx := strings.Index(rest, "|"); idx >= 0 {
				topicTitle = strings.TrimSpace(rest[:idx])
			} else if idx := strings.Index(strings.ToLower(rest), "overall:"); idx >= 0 {
				topicTitle = strings.TrimSpace(rest[:idx])
			} else {
				topicTitle = rest
			}
			if strings.Contains(lower, "5/5") || strings.Contains(lower, "target: 5") {
				targetLevel = 5
			}
			continue
		}
		// Match subskill lines like "- Continuity [######....] 3/5 ..." or "subskill A [########..] 4/5"
		if strings.Contains(trim, "/5") {
			clean := strings.TrimLeft(trim, "-* ")
			bracketIdx := strings.Index(clean, "[")
			slashIdx := strings.Index(clean, "/5")
			if slashIdx > 0 {
				titlePart := clean
				if bracketIdx > 0 {
					titlePart = strings.TrimSpace(clean[:bracketIdx])
				} else {
					titlePart = strings.TrimSpace(clean[:slashIdx-1])
				}
				levelChar := clean[slashIdx-1]
				lvl := 0
				if levelChar >= '0' && levelChar <= '5' {
					lvl = int(levelChar - '0')
				}
				if titlePart != "" && !strings.HasPrefix(strings.ToLower(titlePart), "topic:") {
					subskills = append(subskills, Subskill{
						ID:    fmt.Sprintf("sub_%d", len(subskills)+1),
						Title: titlePart,
						Level: lvl,
					})
				}
			}
		}
	}
	if topicTitle == "" {
		topicTitle = "Resumed Socratic session"
	}
	return topicTitle, targetLevel, subskills
}
