package probability

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

func TestBayesConjugateCounterexampleIsPerItemProof(t *testing.T) {
	gen := &w6ProbRemainingGen{kind: "conjugate"}
	p := gen.Generate(generator.GeneratorContext{KPOrdinal: 2})
	if p.GradingType != "proof" {
		t.Fatalf("kp2 grading type = %q, want proof", p.GradingType)
	}
	env, err := proof.ParseEnvelope([]byte(p.Answer))
	if err != nil {
		t.Fatal(err)
	}
	if env.Public.Kind != proof.KindCounterexample {
		t.Fatalf("kind = %q, want counterexample", env.Public.Kind)
	}
	if !strings.Contains(p.Question, "sample proportion different from the prior mean") {
		t.Fatalf("claim must state the equal-means exclusion: %q", p.Question)
	}
	public, err := json.Marshal(env.Public)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"hypotheses_hold", "conclusion_holds", `"key"`} {
		if strings.Contains(string(public), forbidden) {
			t.Fatalf("public counterexample payload leaks %s: %s", forbidden, public)
		}
	}
	valid := 0
	for _, v := range env.Key.Verdicts {
		if !v.HypothesesHold || v.ConclusionHolds {
			continue
		}
		valid++
		res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindCounterexample, CandidateID: v.ID})
		if !res.Correct || res.Score != 1 || res.Unavailable {
			t.Fatalf("valid candidate %s: %+v", v.ID, res)
		}
	}
	if valid != 3 {
		t.Fatalf("valid counterexamples = %d, want 3", valid)
	}
	if p2 := gen.Generate(generator.GeneratorContext{KPOrdinal: 3}); p2.GradingType == "proof" {
		t.Fatal("kp3 should retain the numeric generator")
	}
}

func TestBayesConjugateMixesNumericAndCounterexampleItems(t *testing.T) {
	g := &w6ProbRemainingGen{kind: "conjugate"}
	proofs, numeric := 0, 0
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: 0.5})
		if p.GradingType == "proof" {
			proofs++
		} else {
			numeric++
		}
	}
	if proofs < 50 || numeric < 50 {
		t.Fatalf("distribution collapsed: proof=%d numeric=%d in 200 draws", proofs, numeric)
	}
}
