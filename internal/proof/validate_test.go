package proof

import (
	"errors"
	"testing"
)

func TestValidatePublicRejectsSharedIdAcrossNamespaces(t *testing.T) {
	item := &PublicItem{
		Version:     Version,
		Kind:        KindSteps,
		Prompt:      "p",
		Steps:       []Step{{ID: "x", Statement: "s"}},
		Assumptions: []Assumption{{ID: "x", Statement: "a"}},
	}
	if err := ValidatePublic(item); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidatePublicRejectsEmptyPrompt(t *testing.T) {
	item := &PublicItem{Version: Version, Kind: KindSteps, Steps: []Step{{ID: "s1"}}}
	if err := ValidatePublic(item); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyAcceptsTheDefaultOrderBudget(t *testing.T) {
	if err := ValidateKey(orderItem(), orderKey()); err != nil {
		t.Fatalf("default order key rejected: %v", err)
	}
}

func TestValidateKeyRejectsZeroRequiredSteps(t *testing.T) {
	key := orderKey()
	key.RequiredSteps = nil
	key.Dependencies = nil
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsUnknownRequiredStep(t *testing.T) {
	key := orderKey()
	key.RequiredSteps = []string{"s1", "s9"}
	key.Dependencies = nil
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsSelfDependency(t *testing.T) {
	key := orderKey()
	key.Dependencies = []Dependency{{From: "s1", To: "s1"}}
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsDuplicateDependency(t *testing.T) {
	key := orderKey()
	key.Dependencies = []Dependency{{From: "s1", To: "s2"}, {From: "s1", To: "s2"}}
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsCyclicDependency(t *testing.T) {
	key := orderKey()
	key.Dependencies = []Dependency{{From: "s1", To: "s2"}, {From: "s2", To: "s1"}}
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsDependencyOnNonRequiredStep(t *testing.T) {
	key := orderKey()
	key.Dependencies = []Dependency{{From: "s1", To: "s3"}}
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsRequiredStepThatIsAlsoADistractor(t *testing.T) {
	key := orderKey()
	key.Distractors = []string{"s1"}
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsBudgetThatDoesNotSumToTheDenominator(t *testing.T) {
	key := orderKey()
	key.Points = &Points{Selection: 40, Order: 50}
	if err := ValidateKey(orderItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsZeroRequiredAssumptions(t *testing.T) {
	key := &AnswerKey{Version: Version, Kind: KindAssumption}
	if err := ValidateKey(assumptionItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want key error, got %v", err)
	}
}

func TestValidateKeyRejectsIncompleteOrUnusableVerdicts(t *testing.T) {
	short := &AnswerKey{
		Version: Version,
		Kind:    KindCounterexample,
		Verdicts: []CandidateVerdict{
			{ID: "c1", HypothesesHold: true, ConclusionHolds: true},
		},
	}
	if err := ValidateKey(counterexampleItem(), short); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("missing verdict accepted: %v", err)
	}

	none := &AnswerKey{
		Version: Version,
		Kind:    KindCounterexample,
		Verdicts: []CandidateVerdict{
			{ID: "c1", HypothesesHold: true, ConclusionHolds: true},
			{ID: "c2", HypothesesHold: true, ConclusionHolds: true},
		},
	}
	if err := ValidateKey(counterexampleItem(), none); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("item without a true counterexample accepted: %v", err)
	}
}

func TestValidateKeyRejectsUnknownVerdictCandidate(t *testing.T) {
	key := &AnswerKey{
		Version: Version,
		Kind:    KindCounterexample,
		Verdicts: []CandidateVerdict{
			{ID: "c1", HypothesesHold: true, ConclusionHolds: true},
			{ID: "c2", HypothesesHold: true, ConclusionHolds: false},
			{ID: "c9", HypothesesHold: true, ConclusionHolds: false},
		},
	}
	if err := ValidateKey(counterexampleItem(), key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("unknown candidate verdict accepted: %v", err)
	}
}

func TestValidateSubmissionAllowsEmptyAttempts(t *testing.T) {
	if err := ValidateSubmission(orderItem(), &Submission{Version: Version, Kind: KindOrder}); err != nil {
		t.Fatalf("empty order rejected: %v", err)
	}
	if err := ValidateSubmission(stepsItem(), &Submission{Version: Version, Kind: KindSteps}); err != nil {
		t.Fatalf("empty selection rejected: %v", err)
	}
	if err := ValidateSubmission(assumptionItem(), &Submission{Version: Version, Kind: KindAssumption}); err != nil {
		t.Fatalf("empty assumptions rejected: %v", err)
	}
}

func TestValidateSubmissionRejectsUnknownAndDuplicateIDs(t *testing.T) {
	if err := ValidateSubmission(stepsItem(), &Submission{Version: Version, Kind: KindSteps, Selected: []string{"s9"}}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("unknown step accepted: %v", err)
	}
	if err := ValidateSubmission(stepsItem(), &Submission{Version: Version, Kind: KindSteps, Selected: []string{"s1", "s1"}}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("duplicate step accepted: %v", err)
	}
	if err := ValidateSubmission(orderItem(), &Submission{Version: Version, Kind: KindOrder, Order: []string{"s1", "s1"}}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("duplicate order entry accepted: %v", err)
	}
}

func TestValidateSubmissionRejectsFieldsFromAnotherKind(t *testing.T) {
	if err := ValidateSubmission(orderItem(), &Submission{Version: Version, Kind: KindOrder, Selected: []string{"s1"}}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("order submission with selected accepted: %v", err)
	}
	if err := ValidateSubmission(counterexampleItem(), &Submission{Version: Version, Kind: KindCounterexample, Selected: []string{"c1"}}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("counterexample with selected accepted: %v", err)
	}
	if err := ValidateSubmission(counterexampleItem(), &Submission{Version: Version, Kind: KindCounterexample}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("counterexample without a candidate accepted: %v", err)
	}
	if err := ValidateSubmission(counterexampleItem(), &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c9"}); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("unknown candidate accepted: %v", err)
	}
}

// scoringCase is the frozen scoring specification. The expected points are
// the contract Stage 2 must satisfy; this test proves each fixture is
// structurally valid, so a scoring failure later is a formula failure and
// not a malformed payload.
type scoringCase struct {
	name     string
	item     *PublicItem
	key      *AnswerKey
	sub      *Submission
	expected int
}

func scoringCases() []scoringCase {
	independent := &PublicItem{
		Version: Version,
		Kind:    KindOrder,
		Prompt:  "Order three independent steps.",
		Steps: []Step{
			{ID: "s1", Statement: "A"},
			{ID: "s2", Statement: "B"},
			{ID: "s3", Statement: "C"},
		},
	}
	return []scoringCase{
		{
			name:     "empty_steps_submission",
			item:     stepsItem(),
			key:      &AnswerKey{Version: Version, Kind: KindSteps, RequiredSteps: []string{"s1", "s2"}, Distractors: []string{"s3"}},
			sub:      &Submission{Version: Version, Kind: KindSteps},
			expected: 0,
		},
		{
			name:     "one_dependency_violated",
			item:     orderItem(),
			key:      orderKey(),
			sub:      &Submission{Version: Version, Kind: KindOrder, Order: []string{"s2", "s1"}},
			expected: 40,
		},
		{
			name:     "alternative_order_of_independent_steps",
			item:     independent,
			key:      &AnswerKey{Version: Version, Kind: KindOrder, RequiredSteps: []string{"s1", "s2", "s3"}},
			sub:      &Submission{Version: Version, Kind: KindOrder, Order: []string{"s3", "s1", "s2"}},
			expected: 100,
		},
		{
			name:     "one_required_step_missing_with_no_edges",
			item:     independent,
			key:      &AnswerKey{Version: Version, Kind: KindOrder, RequiredSteps: []string{"s1", "s2"}},
			sub:      &Submission{Version: Version, Kind: KindOrder, Order: []string{"s1"}},
			expected: 20,
		},
		{
			name:     "all_assumptions_plus_one_distractor",
			item:     assumptionItem(),
			key:      &AnswerKey{Version: Version, Kind: KindAssumption, RequiredAssumptions: []string{"a1"}},
			sub:      &Submission{Version: Version, Kind: KindAssumption, Selected: []string{"a1", "a2"}},
			expected: 80,
		},
		{
			name: "valid_counterexample",
			item: counterexampleItem(),
			key: &AnswerKey{Version: Version, Kind: KindCounterexample, Verdicts: []CandidateVerdict{
				{ID: "c1", HypothesesHold: true, ConclusionHolds: true},
				{ID: "c2", HypothesesHold: true, ConclusionHolds: false},
			}},
			sub:      &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c2"},
			expected: 100,
		},
		{
			name: "invalid_counterexample",
			item: counterexampleItem(),
			key: &AnswerKey{Version: Version, Kind: KindCounterexample, Verdicts: []CandidateVerdict{
				{ID: "c1", HypothesesHold: true, ConclusionHolds: true},
				{ID: "c2", HypothesesHold: true, ConclusionHolds: false},
			}},
			sub:      &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c1"},
			expected: 0,
		},
	}
}

func TestScoringCasesAreStructurallyValid(t *testing.T) {
	for _, tc := range scoringCases() {
		if err := ValidateKey(tc.item, tc.key); err != nil {
			t.Fatalf("%s: key: %v", tc.name, err)
		}
		if err := ValidateSubmission(tc.item, tc.sub); err != nil {
			t.Fatalf("%s: submission: %v", tc.name, err)
		}
		if tc.expected < 0 || tc.expected > 100 {
			t.Fatalf("%s: expected points %d out of range", tc.name, tc.expected)
		}
	}
}

func TestValidateKeyRequiresOneRolePerAssumption(t *testing.T) {
	item := &PublicItem{
		Version: Version,
		Kind:    KindAssumption,
		Prompt:  "Select.",
		Assumptions: []Assumption{
			{ID: "a1", Statement: "first"},
			{ID: "a2", Statement: "second"},
		},
	}
	partial := &AnswerKey{
		Version: Version,
		Kind:    KindAssumption,
		AssumptionRoles: []AssumptionVerdict{
			{ID: "a1", Role: RoleNecessary},
		},
	}
	if err := ValidateKey(item, partial); err == nil {
		t.Fatal("a public assumption with no role must be rejected, not left as a free option")
	}
	full := &AnswerKey{
		Version: Version,
		Kind:    KindAssumption,
		AssumptionRoles: []AssumptionVerdict{
			{ID: "a1", Role: RoleNecessary},
			{ID: "a2", Role: RoleIrrelevant},
		},
	}
	if err := ValidateKey(item, full); err != nil {
		t.Fatalf("complete role map rejected: %v", err)
	}
}
