package coursemapper

import "testing"

// Every case here is a false positive recorded during the Stage 1 audit or in
// the Stage 2 work package. A broad subject name must stay unmatched, and a
// generic phrase must not be pulled into a specific advanced theorem.
func TestMappingRejectsKnownFalsePositives(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	cases := []struct {
		topic   string
		mustNot string
		want    string // empty means the honest answer is unmatched
	}{
		{topic: "Derivatives", mustNot: "trig.hyperbolic.derivative", want: "calc.deriv.concept"},
		{topic: "Topology", mustNot: "topo.product", want: ""},
		{topic: "Calculus I", mustNot: "calc.integral.ftc", want: ""},
		{topic: "Orthogonality", mustNot: "abstract.rep.orthogonality", want: "linalg.inner_product"},
		{topic: "Group theory", mustNot: "prob.space.axioms", want: ""},
		{topic: "Galois theory", mustNot: "prob.rv.definition", want: ""},
		{topic: "Number theory", mustNot: "stat.dist.binomial", want: ""},
		{topic: "Assessment of integrals", mustNot: "calc.integral.definite", want: ""},
		{topic: "Geometrical Representation of Vectors in 1-3 dimensions", mustNot: "precalc.vector.unit", want: "precalc.vector.basics"},
		{topic: "Vectors in Space", mustNot: "linalg.space.axioms", want: "precalc.vector.three_d"},
		{topic: "Vector spaces", mustNot: "precalc.vector.three_d", want: "linalg.space.axioms"},
		{topic: "Gradient (gradient, angle of slope, and equation of a straight line)", mustNot: "", want: "geo.coord.lines"},
		{topic: "Underwater basket weaving", mustNot: "", want: ""},
	}
	for _, tc := range cases {
		got := mapper.MapTopic(ExtractedTopic{Name: tc.topic})
		if tc.mustNot != "" && got.ConceptID == tc.mustNot {
			t.Errorf("%q was mapped to the known false positive %s", tc.topic, tc.mustNot)
		}
		if got.ConceptID != tc.want {
			t.Errorf("%q mapped to %q, want %q (confidence %s)", tc.topic, got.ConceptID, tc.want, got.Confidence)
		}
		if tc.want == "" && got.Confidence != ConfidenceUnmatched {
			t.Errorf("%q should be unmatched, got confidence %s", tc.topic, got.Confidence)
		}
		if got.ConceptID != "" && got.Status != TopicSuggested {
			t.Errorf("%q has status %s; an unconfirmed mapping is a suggestion", tc.topic, got.Status)
		}
	}
}

func TestMappingAcceptsSpecificPhrases(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	cases := map[string]string{
		"Vector spaces":                       "linalg.space.axioms",
		"Definition of a group":               "abstract.group.def",
		"Binomial distribution":               "stat.dist.binomial",
		"Metric spaces":                       "ra.metric.spaces",
		"The fundamental theorem of calculus": "calc.integral.ftc",
	}
	for topic, want := range cases {
		got := mapper.MapTopic(ExtractedTopic{Name: topic})
		if got.ConceptID != want {
			t.Errorf("%q mapped to %q, want %q", topic, got.ConceptID, want)
		}
		if got.Confidence != ConfidenceHigh {
			t.Errorf("%q has confidence %s, want high", topic, got.Confidence)
		}
	}
}

func TestMappingNeverConfirmsByDefault(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	for _, name := range []string{"Derivatives", "Vector spaces", "Ring homomorphisms", "Topology"} {
		got := mapper.MapTopic(ExtractedTopic{Name: name})
		if got.StudentConfirmed {
			t.Errorf("%q was confirmed without the learner", name)
		}
	}
}
