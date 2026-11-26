package grader

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/proof"
)

func proofEnvelope(t *testing.T) string {
	t.Helper()
	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindOrder,
			Prompt:  "Order these steps into a proof.",
			Steps: []proof.Step{
				{ID: "s1", Statement: "Assume n is even."},
				{ID: "s2", Statement: "Write n = 2k."},
				{ID: "s3", Statement: "Every integer is prime."},
			},
		},
		Key: proof.AnswerKey{
			Version:       proof.Version,
			Kind:          proof.KindOrder,
			RequiredSteps: []string{"s1", "s2"},
			Dependencies:  []proof.Dependency{{From: "s1", To: "s2"}},
			Distractors:   []string{"s3"},
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func proofSubmission(t *testing.T, order ...string) string {
	t.Helper()
	data, err := json.Marshal(proof.Submission{Version: proof.Version, Kind: proof.KindOrder, Order: order})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestProofGradingThroughTheRouter(t *testing.T) {
	r := NewRouter()
	defer r.Close()
	key := proofEnvelope(t)

	full := r.Grade(GradingProof, key, proofSubmission(t, "s1", "s2"))
	if !full.Correct || full.Score != 1 || full.Unavailable {
		t.Fatalf("full order: %+v", full)
	}
	if !strings.Contains(full.Feedback, "2 of 2") {
		t.Fatalf("full order feedback does not name progress: %q", full.Feedback)
	}

	reversed := r.Grade(GradingProof, key, proofSubmission(t, "s2", "s1"))
	if reversed.Correct || reversed.Score != 0.4 || reversed.Unavailable {
		t.Fatalf("reversed order: %+v", reversed)
	}

	empty := r.Grade(GradingProof, key, proofSubmission(t))
	if empty.Correct || empty.Score != 0 || empty.Unavailable {
		t.Fatalf("empty order: %+v", empty)
	}

	unknown := r.Grade(GradingProof, key, proofSubmission(t, "s1", "nope"))
	if unknown.Correct || unknown.Score != 0 || unknown.Unavailable {
		t.Fatalf("unknown step: %+v", unknown)
	}
	if !strings.Contains(unknown.Feedback, "item asks") {
		t.Fatalf("invalid submission feedback: %q", unknown.Feedback)
	}
}

func TestProofGradingKeepsAnUnreadableKeyOutOfTheMissQueue(t *testing.T) {
	r := NewRouter()
	defer r.Close()

	malformed := r.Grade(GradingProof, `{not json`, proofSubmission(t, "s1"))
	if !malformed.Unavailable || malformed.Correct {
		t.Fatalf("malformed key: %+v", malformed)
	}

	var env proof.Envelope
	if err := json.Unmarshal([]byte(proofEnvelope(t)), &env); err != nil {
		t.Fatal(err)
	}
	env.Key.RequiredSteps = []string{"missing"}
	mismatched, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	inconsistent := r.Grade(GradingProof, string(mismatched), proofSubmission(t, "s1"))
	if !inconsistent.Unavailable || inconsistent.Correct {
		t.Fatalf("key naming an absent step: %+v", inconsistent)
	}
}

func TestProofGradingTreatsAMalformedSubmissionAsAMiss(t *testing.T) {
	r := NewRouter()
	defer r.Close()
	got := r.Grade(GradingProof, proofEnvelope(t), `{"v":1,"kind":"proof_order"`)
	if got.Unavailable || got.Correct {
		t.Fatalf("malformed submission must be a miss, not a grader failure: %+v", got)
	}
	if got.Score != 0 {
		t.Fatalf("malformed submission scored %v", got.Score)
	}
}
