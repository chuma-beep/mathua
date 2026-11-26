package engine

import (
	"fmt"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The numeric and exact golden snapshot agreed before Stage 3 integration.
// These are the results of GradeAnswer before proof grading was wired in, and
// they must not move: proof is a new grading kind, so every existing kind keeps
// its answer, feedback and diagnosis byte for byte. The 1/3 rows pin the
// documented numeric leniency (a long decimal is accepted, a short one is not),
// and the exact rows pin that a rounded decimal is rejected where an equivalent
// fraction or terminating decimal is accepted.
func TestNumericAndExactSnapshotIsUnchanged(t *testing.T) {
	cases := []struct {
		name     string
		concept  string
		expected string
		answer   string
		want     grader.Result
	}{
		{"numeric exact match", "n", "4", "4", grader.Result{Correct: true, Score: 1}},
		{"numeric off by one", "n", "4", "5", grader.Result{
			Feedback:  "Incorrect",
			Diagnosis: "You are exactly one away, so a count or a boundary is off by one.",
		}},
		{"numeric long decimal for a fraction", "n", "1/3", "0.3333333333", grader.Result{Correct: true, Score: 1}},
		{"numeric short decimal for a fraction", "n", "1/3", "0.333", grader.Result{Feedback: "Incorrect"}},
		{"numeric trailing zero", "n", "0.60", "0.6", grader.Result{Correct: true, Score: 1}},
		{"numeric empty answer", "n", "4", "", grader.Result{Feedback: "Answer must not be empty"}},
		{"numeric unparseable expected", "n", "x", "1", grader.Result{Feedback: "Could not parse numeric values"}},
		{"exact equivalent fraction", "e", "2/3", "4/6", grader.Result{Correct: true, Score: 1}},
		{"exact long rounded decimal", "e", "2/3", "0.6666666667", grader.Result{
			Feedback: "Equivalent fractions and terminating decimals are accepted. A rounded decimal is not the exact value.",
		}},
		{"exact short rounded decimal", "e", "2/3", "0.666", grader.Result{
			Feedback: "Equivalent fractions and terminating decimals are accepted. A rounded decimal is not the exact value.",
		}},
		{"exact terminating decimal", "e", "3/5", "0.6", grader.Result{Correct: true, Score: 1}},
		{"exact broken key", "e", "one half", "1/2", grader.Result{
			Feedback:    "The answer key for this question could not be read.",
			Unavailable: true,
		}},
	}

	dag, err := concepts.Build([]concepts.Concept{
		{ID: "n", Label: "N", Domain: "arithmetic", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "e", Label: "E", Domain: "arithmetic", GradingType: "exact", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	e := New(store, dag, generator.NewRegistry(), nil, nil)
	t.Cleanup(e.Close)

	for _, c := range cases {
		got := e.GradeAnswer(c.concept, c.expected, c.answer)
		if got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, snapshotString(got), snapshotString(c.want))
		}
	}
}

// snapshotString renders a result so a mismatch reports every field that moved,
// including the distinction between "incorrect" and "could not grade".
func snapshotString(r grader.Result) string {
	return fmt.Sprintf("correct=%v score=%v unavailable=%v feedback=%q diagnosis=%q",
		r.Correct, r.Score, r.Unavailable, r.Feedback, r.Diagnosis)
}
