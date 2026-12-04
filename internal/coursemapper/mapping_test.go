package coursemapper

import (
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
)

func TestSingularKeepsMathematicalWords(t *testing.T) {
	cases := map[string]string{
		"series":     "series",
		"analysis":   "analysis",
		"calculus":   "calculus",
		"continuous": "continuous",
		"matrices":   "matrix",
		"loci":       "locus",
	}
	for in, want := range cases {
		if got := singular(in); got != want {
			t.Fatalf("singular(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMathStemFoldsWordForms(t *testing.T) {
	pairs := [][2]string{
		{"differentiation", "derivative"},
		{"continuity", "continuous"},
		{"convergence", "convergent"},
	}
	for _, pair := range pairs {
		if mathStem(pair[0]) != mathStem(pair[1]) {
			t.Fatalf("mathStem(%q) = %q, mathStem(%q) = %q", pair[0], mathStem(pair[0]), pair[1], mathStem(pair[1]))
		}
	}
}

// A concept whose knowledge points use modifiers its label omits is still the
// concept a topic with that label names. Penalities are measured against the
// label only, so the knowledge points cannot push a correct match below the
// medium band.
func TestKnowledgePointModifiersDoNotSinkALabelMatch(t *testing.T) {
	m := &Mapper{idf: map[string]float64{}, byID: map[string]*conceptIndex{}}
	idx := &conceptIndex{
		concept:     &concepts.Concept{ID: "test.continuity", Label: "Continuity"},
		label:       "continuity",
		labelTokens: contentTokens("continuity"),
		domain:      "calc1",
		kp: []kpIndex{{
			ordinal: 1,
			tokens:  contentTokens("uniform absolute conditional bounded local"),
		}},
	}
	idx.allTokens = contentTokens("continuity uniform absolute conditional bounded local")
	score := m.scoreTopic("", contentTokens("continuity"), nil, nil, "calc1", 1, "", idx)
	if score < MediumThreshold {
		t.Fatalf("score %.2f is below the medium band %.2f", score, MediumThreshold)
	}
}

func TestShortlistPrefersTheUnitDomain(t *testing.T) {
	m := NewMapper(mustLoadDAG(t))
	got := BuildCandidateShortlist(m, ExtractedTopic{Name: "Chain rule", Parent: "Unit 2: Partial Differentiation"}, "chain rule", []string{"calc3"})
	rank := map[string]int{}
	for i, candidate := range got {
		rank[candidate.ID] = i
	}
	multi, multiOK := rank["calc.deriv.chain_multi"]
	single, singleOK := rank["calc.deriv.chain_rule"]
	if !multiOK {
		t.Fatalf("shortlist has no calc.deriv.chain_multi: %+v", got)
	}
	if singleOK && single < multi {
		t.Fatalf("calc.deriv.chain_rule ranks above calc.deriv.chain_multi: %+v", got)
	}
}
