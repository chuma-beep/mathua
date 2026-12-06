package socratic

import (
	"strings"
	"testing"
)

func TestApplyTurnEvaluationStrictProgressionAndSpacedReview(t *testing.T) {
	state := SessionState{
		DiagnosticTarget: 3,
		Subskills: []Subskill{
			{ID: "sub_1", Title: "Continuity on [a, b]", Level: 0},
			{ID: "sub_2", Title: "Sign change hypothesis", Level: 0},
		},
	}

	// 1. Diagnostic runs 3 questions and caps placements at level 3 (never 4 or 5).
	phase, active := ApplyTurnEvaluation(PhaseDiagnostic, "sub_1", 4, &state, ModelTurnOutput{Assessment: "correct"}, false)
	if phase != PhaseDiagnostic {
		t.Fatalf("expected diagnostic after turn 1, got %s", phase)
	}
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{Assessment: "correct"}, false)
	if phase != PhaseDiagnostic {
		t.Fatalf("expected diagnostic after turn 2, got %s", phase)
	}
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{
		Assessment: "correct",
		DiagnosticPlacements: []DiagnosticPlacement{
			{ID: "sub_1", Level: 5}, // should be capped to 3
			{ID: "sub_2", Level: 2},
		},
	}, false)
	if phase != PhaseSkillMap {
		t.Fatalf("expected skill_map after 3rd diagnostic turn, got %s", phase)
	}
	if state.Subskills[0].Level != 3 {
		t.Fatalf("expected diagnostic cap at 3, got %d", state.Subskills[0].Level)
	}
	if active != "sub_2" {
		t.Fatalf("expected lowest subskill sub_2 to be active, got %s", active)
	}

	// Confirm skill map -> teaching.
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{Assessment: "neutral"}, false)
	if phase != PhaseTeaching || active != "sub_2" {
		t.Fatalf("expected teaching on sub_2, got phase=%s active=%s", phase, active)
	}

	// 2. Single correct check must NOT raise sub_2's level.
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{
		Assessment:       "correct",
		CheckEarned:      true,
		UnpromptedRecall: true,
	}, false)
	if state.Subskills[1].Level != 2 || state.Subskills[1].ChecksPassed != 1 {
		t.Fatalf("single check should not level up: %+v", state.Subskills[1])
	}

	// 3. Second independent check WITH unprompted recall raises level 2 -> 3.
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{
		Assessment:       "correct",
		CheckEarned:      true,
		UnpromptedRecall: false,
	}, false)
	if state.Subskills[1].Level != 3 {
		t.Fatalf("expected sub_2 to advance to level 3, got %+v", state.Subskills[1])
	}

	// 4. Two misses set MustRetest=true and trigger explanation directive.
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{Assessment: "wrong", Misconception: "Ignored endpoint values"}, false)
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{Assessment: "wrong"}, false)
	if !state.Subskills[1].MustRetest {
		t.Fatalf("expected MustRetest after 2 misses")
	}
	if len(state.Subskills[1].Misconceptions) != 1 {
		t.Fatalf("expected misconception recorded, got %v", state.Subskills[1].Misconceptions)
	}
	// After 4 teaching turns with sub_1 at level 3, spaced review triggers on sub_1.
	if phase != PhaseSpacedReview || state.ReviewSubskillID != "sub_1" {
		t.Fatalf("expected spaced_review on sub_1, got phase=%s review=%s", phase, state.ReviewSubskillID)
	}

	// 5. Failing spaced review lowers sub_1's level 3 -> 2 and switches focus to sub_1.
	phase, active = ApplyTurnEvaluation(phase, active, 4, &state, ModelTurnOutput{Assessment: "wrong"}, false)
	if phase != PhaseTeaching || active != "sub_1" || state.Subskills[0].Level != 2 {
		t.Fatalf("expected demotion on failed review: phase=%s active=%s level=%d", phase, active, state.Subskills[0].Level)
	}
}

func TestLevel5GateAndFinalAssessment(t *testing.T) {
	state := SessionState{
		DiagnosticTarget: 3,
		Subskills: []Subskill{
			{ID: "sub_1", Title: "Edge cases", Level: 4, ChecksPassed: 1, UnpromptedRecallPassed: true},
		},
	}

	// Without edge_case_passed and teach_back_passed, level stays at 4 even after 2 checks.
	phase, active := ApplyTurnEvaluation(PhaseTeaching, "sub_1", 5, &state, ModelTurnOutput{
		Assessment:  "correct",
		CheckEarned: true,
	}, false)
	if state.Subskills[0].Level != 4 {
		t.Fatalf("expected level 4 without edge_case + teach_back, got %d", state.Subskills[0].Level)
	}

	// Passing both edge_case and teach_back advances to 5 and enters final_assessment.
	phase, active = ApplyTurnEvaluation(phase, active, 5, &state, ModelTurnOutput{
		Assessment:      "correct",
		CheckEarned:     true,
		EdgeCasePassed:  true,
		TeachBackPassed: true,
	}, false)
	if state.Subskills[0].Level != 5 || phase != PhaseFinalAssessment {
		t.Fatalf("expected level 5 and final_assessment, got level=%d phase=%s", state.Subskills[0].Level, phase)
	}

	// Pass sub_1 question + integrative question -> completed!
	phase, active = ApplyTurnEvaluation(phase, active, 5, &state, ModelTurnOutput{Assessment: "correct"}, false)
	if phase != PhaseFinalAssessment {
		t.Fatalf("expected second final_assessment slot (integrative), got %s", phase)
	}
	phase, _ = ApplyTurnEvaluation(phase, active, 5, &state, ModelTurnOutput{Assessment: "correct"}, false)
	if phase != PhaseCompleted {
		t.Fatalf("expected completed after passing final assessment, got %s", phase)
	}
}

func TestParseModelTurnOutputAndStateBlockRoundTrip(t *testing.T) {
	raw := "```json\n{\"reply\":\"What happens at $x=0$?\",\"assessment\":\"partial\",\"move\":\"expose_contradiction\",\"check_earned\":false}\n```"
	parsed := ParseModelTurnOutput(raw)
	if parsed.Reply != "What happens at $x=0$?" || parsed.Assessment != "partial" || parsed.Move != "expose_contradiction" {
		t.Fatalf("unexpected parsed output: %+v", parsed)
	}

	block := FormatStateBlock("Intermediate Value Theorem", PhaseTeaching, 4, "sub_2", SessionState{
		Subskills: []Subskill{
			{ID: "sub_1", Title: "Continuity on [a, b]", Level: 4},
			{ID: "sub_2", Title: "Sign change", Level: 2, Misconceptions: []string{"Forgot closed endpoints"}},
		},
	})
	if !strings.Contains(block, "Intermediate Value Theorem") || !strings.Contains(block, "75%") {
		t.Fatalf("unexpected state block:\n%s", block)
	}
	topic, target, subs := ParseStateBlock(block)
	if topic != "Intermediate Value Theorem" || target != 4 || len(subs) != 2 || subs[0].Level != 4 || subs[1].Level != 2 {
		t.Fatalf("state block parse mismatch: topic=%q target=%d subs=%+v", topic, target, subs)
	}
}
