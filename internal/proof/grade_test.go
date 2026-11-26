package proof

import (
	"reflect"
	"testing"
)

func gradeStepsItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindSteps,
		Prompt:  "Prove that the sum of two even integers is even.",
		Steps: []Step{
			{ID: "s1", Statement: "Let a = 2m and b = 2n."},
			{ID: "s2", Statement: "Then a + b = 2(m + n), which is even."},
			{ID: "s3", Statement: "Every integer is even."},
		},
	}
}

func gradeStepsKey() *AnswerKey {
	return &AnswerKey{
		Version:       Version,
		Kind:          KindSteps,
		RequiredSteps: []string{"s1", "s2"},
		Distractors:   []string{"s3"},
	}
}

func gradeOrderItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindOrder,
		Prompt:  "Put the proof in order.",
		Steps: []Step{
			{ID: "s1", Statement: "Assume n is odd."},
			{ID: "s2", Statement: "Write n = 2k + 1."},
			{ID: "s3", Statement: "Every odd number is prime."},
		},
	}
}

func gradeOrderKey() *AnswerKey {
	return &AnswerKey{
		Version:       Version,
		Kind:          KindOrder,
		RequiredSteps: []string{"s1", "s2"},
		Distractors:   []string{"s3"},
		Dependencies:  []Dependency{{From: "s1", To: "s2"}},
	}
}

func gradeAssumptionItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindAssumption,
		Prompt:  "Which hypotheses does the mean value theorem need?",
		Assumptions: []Assumption{
			{ID: "a1", Statement: "f is continuous on [a,b]."},
			{ID: "a2", Statement: "f is differentiable on (a,b)."},
			{ID: "a3", Statement: "f is bounded."},
		},
	}
}

func gradeAssumptionKey() *AnswerKey {
	return &AnswerKey{
		Version:             Version,
		Kind:                KindAssumption,
		RequiredAssumptions: []string{"a1", "a2"},
	}
}

func gradeCounterexampleItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindCounterexample,
		Prompt:  "Which map shows that continuity alone does not give differentiability?",
		Candidates: []Candidate{
			{ID: "c1", Statement: "f(x) = |x| at 0."},
			{ID: "c2", Statement: "f(x) = x^2 at 0."},
		},
	}
}

func gradeCounterexampleKey() *AnswerKey {
	return &AnswerKey{
		Version: Version,
		Kind:    KindCounterexample,
		Verdicts: []CandidateVerdict{
			{ID: "c1", HypothesesHold: true, ConclusionHolds: false},
			{ID: "c2", HypothesesHold: true, ConclusionHolds: true},
		},
	}
}

func gradeSubmit(kind Kind, selected []string) *Submission {
	return &Submission{Version: Version, Kind: kind, Selected: selected}
}

func TestGradeSteps(t *testing.T) {
	item, key := gradeStepsItem(), gradeStepsKey()
	cases := []struct {
		name     string
		sub      *Submission
		points   int
		contains string
	}{
		{"full", gradeSubmit(KindSteps, []string{"s1", "s2"}), 100, "2 of 2 required steps"},
		{"partial", gradeSubmit(KindSteps, []string{"s1"}), 50, "which is even"},
		{"distractor", gradeSubmit(KindSteps, []string{"s1", "s2", "s3"}), 90, "Not part of this proof"},
		{"empty", gradeSubmit(KindSteps, nil), 0, "0 of 2 required steps"},
		{"reordered selection", gradeSubmit(KindSteps, []string{"s2", "s1"}), 100, "2 of 2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Grade(item, key, tc.sub)
			if got.Unavailable {
				t.Fatalf("unexpected Unavailable")
			}
			if want := float64(tc.points) / 100; got.Score != want {
				t.Fatalf("score = %v, want %v (%s)", got.Score, want, got.Feedback)
			}
			if got.Correct != (tc.points == 100) {
				t.Fatalf("correct = %v at %d points", got.Correct, tc.points)
			}
			if !containsAll(got.Feedback, tc.contains) {
				t.Fatalf("feedback %q does not mention %q", got.Feedback, tc.contains)
			}
		})
	}
}

func TestGradeStepsInvalidSubmissionScoresZero(t *testing.T) {
	got := Grade(gradeStepsItem(), gradeStepsKey(), gradeSubmit(KindSteps, []string{"s9"}))
	if got.Unavailable {
		t.Fatalf("invalid submission must not be Unavailable")
	}
	if got.Correct || got.Score != 0 {
		t.Fatalf("got correct=%v score=%v, want a zero miss", got.Correct, got.Score)
	}
}

func TestGradeStepsInvalidKeyIsUnavailable(t *testing.T) {
	key := gradeStepsKey()
	key.RequiredSteps = append(key.RequiredSteps, "s9")
	got := Grade(gradeStepsItem(), key, gradeSubmit(KindSteps, []string{"s1"}))
	if !got.Unavailable {
		t.Fatalf("a key naming a step the payload lacks must be Unavailable, got %+v", got)
	}
}

func TestGradeOrder(t *testing.T) {
	item, key := gradeOrderItem(), gradeOrderKey()
	cases := []struct {
		name   string
		order  []string
		points int
	}{
		{"correct", []string{"s1", "s2"}, 100},
		{"reversed dependency", []string{"s2", "s1"}, 40},
		{"missing step", []string{"s1"}, 20},
		{"empty", nil, 0},
		{"distractor in sequence", []string{"s1", "s3", "s2"}, 90},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sub := &Submission{Version: Version, Kind: KindOrder, Order: tc.order}
			got := Grade(item, key, sub)
			if want := float64(tc.points) / 100; got.Score != want {
				t.Fatalf("score = %v, want %v (%s)", got.Score, want, got.Feedback)
			}
		})
	}
}

func TestGradeOrderWithoutDependencies(t *testing.T) {
	item := gradeOrderItem()
	key := gradeOrderKey()
	key.Dependencies = nil
	for _, order := range [][]string{{"s1", "s2"}, {"s2", "s1"}} {
		sub := &Submission{Version: Version, Kind: KindOrder, Order: order}
		if got := Grade(item, key, sub); got.Score != 1 {
			t.Fatalf("order %v scored %v, want 1 with no dependencies", order, got.Score)
		}
	}
	sub := &Submission{Version: Version, Kind: KindOrder, Order: []string{"s1"}}
	if got := Grade(item, key, sub); got.Score != 0.2 {
		t.Fatalf("one of two steps scored %v, want 0.2", got.Score)
	}
}

func TestGradeAssumption(t *testing.T) {
	item, key := gradeAssumptionItem(), gradeAssumptionKey()
	cases := []struct {
		name   string
		chosen []string
		points int
	}{
		{"all required", []string{"a1", "a2"}, 100},
		{"with decoy", []string{"a1", "a2", "a3"}, 80},
		{"missing one", []string{"a1"}, 50},
		{"empty", nil, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Grade(item, key, gradeSubmit(KindAssumption, tc.chosen))
			if want := float64(tc.points) / 100; got.Score != want {
				t.Fatalf("score = %v, want %v (%s)", got.Score, want, got.Feedback)
			}
		})
	}
}

func TestGradeCounterexampleUsesServerVerdicts(t *testing.T) {
	item, key := gradeCounterexampleItem(), gradeCounterexampleKey()
	valid := &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c1"}
	if got := Grade(item, key, valid); got.Score != 1 || !got.Correct {
		t.Fatalf("the counterexample scored %v: %s", got.Score, got.Feedback)
	}
	for name, id := range map[string]string{"conclusion holds": "c2"} {
		got := Grade(item, key, &Submission{Version: Version, Kind: KindCounterexample, CandidateID: id})
		if got.Score != 0 || got.Correct {
			t.Fatalf("%s scored %v", name, got.Score)
		}
	}
	unknown := &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c9"}
	if got := Grade(item, key, unknown); got.Score != 0 || got.Unavailable {
		t.Fatalf("unknown candidate gave %+v", got)
	}
}

func TestGradeRejectsKeysThatFailValidation(t *testing.T) {
	cases := []struct {
		name string
		item *PublicItem
		key  *AnswerKey
	}{
		{"cycle", gradeOrderItem(), &AnswerKey{
			Version: Version, Kind: KindOrder,
			RequiredSteps: []string{"s1", "s2"},
			Dependencies:  []Dependency{{From: "s1", To: "s2"}, {From: "s2", To: "s1"}},
		}},
		{"verdict for a stranger", gradeCounterexampleItem(), &AnswerKey{
			Version: Version, Kind: KindCounterexample,
			Verdicts: []CandidateVerdict{
				{ID: "c1", HypothesesHold: true, ConclusionHolds: false},
				{ID: "c2", HypothesesHold: true, ConclusionHolds: true},
				{ID: "c9"},
			},
		}},
		{"kind mismatch", gradeStepsItem(), &AnswerKey{Version: Version, Kind: KindOrder, RequiredSteps: []string{"s1"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sub := &Submission{Version: Version, Kind: tc.key.Kind}
			if got := Grade(tc.item, tc.key, sub); !got.Unavailable {
				t.Fatalf("got %+v, want Unavailable", got)
			}
		})
	}
}

func TestGradeBoundsAndDeterminism(t *testing.T) {
	submissions := []struct {
		item *PublicItem
		key  *AnswerKey
		sub  *Submission
	}{
		{gradeStepsItem(), gradeStepsKey(), gradeSubmit(KindSteps, []string{"s3"})},
		{gradeOrderItem(), gradeOrderKey(), &Submission{Version: Version, Kind: KindOrder, Order: []string{"s2", "s1", "s3"}}},
		{gradeAssumptionItem(), gradeAssumptionKey(), gradeSubmit(KindAssumption, []string{"a3"})},
		{gradeCounterexampleItem(), gradeCounterexampleKey(), &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c2"}},
	}
	for i, tc := range submissions {
		first := Grade(tc.item, tc.key, tc.sub)
		if first.Score < 0 || first.Score > 1 {
			t.Fatalf("case %d scored %v outside [0,1]", i, first.Score)
		}
		for repeat := 0; repeat < 50; repeat++ {
			if got := Grade(tc.item, tc.key, tc.sub); !reflect.DeepEqual(got, first) {
				t.Fatalf("case %d changed between runs: %+v then %+v", i, first, got)
			}
		}
	}
}

func TestGradeFullCreditIsExactlyOne(t *testing.T) {
	cases := []struct {
		item *PublicItem
		key  *AnswerKey
		sub  *Submission
	}{
		{gradeStepsItem(), gradeStepsKey(), gradeSubmit(KindSteps, []string{"s1", "s2"})},
		{gradeOrderItem(), gradeOrderKey(), &Submission{Version: Version, Kind: KindOrder, Order: []string{"s1", "s2"}}},
		{gradeAssumptionItem(), gradeAssumptionKey(), gradeSubmit(KindAssumption, []string{"a1", "a2"})},
		{gradeCounterexampleItem(), gradeCounterexampleKey(), &Submission{Version: Version, Kind: KindCounterexample, CandidateID: "c1"}},
	}
	for i, tc := range cases {
		got := Grade(tc.item, tc.key, tc.sub)
		if got.Score != 1 || !got.Correct {
			t.Fatalf("case %d did not reach full credit: %+v", i, got)
		}
	}
}

func containsAll(s, want string) bool {
	if want == "" {
		return true
	}
	return len(s) >= len(want) && (indexOf(s, want) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
