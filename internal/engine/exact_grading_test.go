package engine

import (
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The exact grading kind is only useful if the engine reaches it. This builds a
// one-concept graph the way the engine sees it, so the concept's grading_type is
// what selects the grader.
func TestEngine_ExactGradingThroughConcept(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	dag, err := concepts.Build([]concepts.Concept{{
		ID:               "x",
		Label:            "Exact concept",
		Domain:           "test",
		GradingType:      string(grader.GradingExact),
		MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
	}})
	if err != nil {
		t.Fatalf("build dag: %v", err)
	}

	reg := generator.NewRegistry()
	e := New(store, dag, reg, nil, nil)
	t.Cleanup(e.Close)

	cases := []struct {
		answer string
		want   bool
		reason string
	}{
		{"2/3", true, "the key itself"},
		{"4/6", true, "an equivalent fraction"},
		{"0.6666666667", false, "a rounded decimal is not exact"},
		{"0.6", false, "a different value"},
		{"", false, "an empty answer is a miss, not a parser failure"},
	}
	for _, c := range cases {
		got := e.GradeAnswer("x", "2/3", c.answer)
		if got.Correct != c.want {
			t.Fatalf("%q: got correct=%v want %v (%s), feedback %q", c.answer, got.Correct, c.want, c.reason, got.Feedback)
		}
		if got.Unavailable {
			t.Fatalf("%q: exact grading reported unavailable, which would hide a learner miss", c.answer)
		}
	}
}

// A key that cannot be read is a defect in the question, not a wrong answer, so
// the engine must surface it as unavailable rather than as a learner miss.
func TestEngine_ExactGradingBrokenKeyIsUnavailable(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	dag, err := concepts.Build([]concepts.Concept{{
		ID:               "x",
		Label:            "Exact concept",
		Domain:           "test",
		GradingType:      string(grader.GradingExact),
		MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
	}})
	if err != nil {
		t.Fatalf("build dag: %v", err)
	}

	reg := generator.NewRegistry()
	e := New(store, dag, reg, nil, nil)
	t.Cleanup(e.Close)

	got := e.GradeAnswer("x", "one half", "1/2")
	if got.Correct {
		t.Fatalf("a malformed key must not be graded correct")
	}
	if !got.Unavailable {
		t.Fatalf("a malformed key must be unavailable, got feedback %q", got.Feedback)
	}
}
