package concepts

import "testing"

// The Stage 4 pilot is deliberately one concept. A second proof opt-in turns a
// measured pilot into a curriculum-wide change, so this test fails until the
// expansion is a decision rather than an accident.
func TestExactlyOneProofPilotConcept(t *testing.T) {
	dag, err := LoadDir("../../data/concepts")
	if err != nil {
		t.Fatalf("load concepts: %v", err)
	}
	proof := make([]string, 0, 1)
	for id, c := range dag.Concepts() {
		if c.GradingType == "proof" {
			proof = append(proof, id)
		}
	}
	if len(proof) != 1 || proof[0] != "topo.brouwer" {
		t.Fatalf("proof concepts = %v, want only topo.brouwer", proof)
	}
}
