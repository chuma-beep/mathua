package proof

import (
	"encoding/json"
	"strings"
	"testing"
)

func orderItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindOrder,
		Prompt:  "Order these steps into a proof.",
		Steps: []Step{
			{ID: "s1", Statement: "Assume n is even."},
			{ID: "s2", Statement: "Write n = 2k."},
			{ID: "s3", Statement: "Every integer is prime."},
		},
	}
}

func orderKey() *AnswerKey {
	return &AnswerKey{
		Version:       Version,
		Kind:          KindOrder,
		RequiredSteps: []string{"s1", "s2"},
		Dependencies:  []Dependency{{From: "s1", To: "s2"}},
		Distractors:   []string{"s3"},
	}
}

func stepsItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindSteps,
		Prompt:  "Select the steps that prove the claim.",
		Steps: []Step{
			{ID: "s1", Statement: "Assume x > 0."},
			{ID: "s2", Statement: "Then x^2 > 0."},
			{ID: "s3", Statement: "Every set is finite."},
		},
	}
}

func assumptionItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindAssumption,
		Prompt:  "Select the hypotheses the theorem needs.",
		Assumptions: []Assumption{
			{ID: "a1", Statement: "f is continuous on [a,b]."},
			{ID: "a2", Statement: "f is differentiable everywhere."},
		},
	}
}

func counterexampleItem() *PublicItem {
	return &PublicItem{
		Version: Version,
		Kind:    KindCounterexample,
		Prompt:  "Which object satisfies the hypotheses but not the conclusion?",
		Candidates: []Candidate{
			{ID: "c1", Statement: "f(x) = x on [0,1]."},
			{ID: "c2", Statement: "f(x) = 1/x on (0,1]."},
		},
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	raw := `{"v":1,"kind":"proof_steps","prompt":"p","steps":[{"id":"s1","statement":"x","answer":"leak"}]}`
	if _, err := ParsePublic([]byte(raw)); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestParseRejectsOversizedDocument(t *testing.T) {
	raw := `{"v":1,"kind":"proof_steps","prompt":"` + strings.Repeat("x", MaxPayload) + `"}`
	if _, err := ParsePublic([]byte(raw)); err == nil {
		t.Fatal("oversized document accepted")
	}
}

func TestParseRejectsTrailingData(t *testing.T) {
	raw := `{"v":1,"kind":"proof_steps","prompt":"p"} {}`
	if _, err := ParsePublic([]byte(raw)); err == nil {
		t.Fatal("trailing document accepted")
	}
}

func TestRoundTrip(t *testing.T) {
	item := orderItem()
	key := orderKey()
	sub := &Submission{Version: Version, Kind: KindOrder, Order: []string{"s1", "s2"}}

	for name, value := range map[string]any{"public": item, "key": key, "submission": sub} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		switch name {
		case "public":
			_, err = ParsePublic(data)
		case "key":
			_, err = ParseKey(data)
		default:
			_, err = ParseSubmission(data)
		}
		if err != nil {
			t.Fatalf("%s round trip: %v", name, err)
		}
	}
}
