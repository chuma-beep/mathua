package grader

import "testing"

// The exact grading kind exists so a probability answer can be marked wrong
// when it is a rounded approximation. These checks pin the approved contract
// and the boundary between exact grading and the unchanged numeric rule.
func TestExactGradingContract(t *testing.T) {
	r := NewRouter()
	defer r.Close()
	cases := []struct {
		expected string
		answer   string
		correct  bool
	}{
		{"1/2", "2/4", true},
		{"1/2", "0.5", true},
		{"1/2", "0.50", true},
		{"3/5", "0.6", true},
		{"-2/3", "-4/6", true},
		{"2", "2.0", true},
		{"0.125", "1/8", true},
		{"1/3", "0.333", false},
		{"1/3", "0.3333333333", false},
		{"1/2", "0.5000001", false},
		{"-2/3", "2/3", false},
	}
	for _, c := range cases {
		got := r.Grade(GradingExact, c.expected, c.answer)
		if got.Unavailable {
			t.Fatalf("exact %q vs %q was unavailable: %s", c.expected, c.answer, got.Feedback)
		}
		if got.Correct != c.correct {
			t.Fatalf("exact %q vs %q: correct=%v, want %v", c.expected, c.answer, got.Correct, c.correct)
		}
	}
}

func TestExactGradingRejectsMalformedAnswersAsMisses(t *testing.T) {
	r := NewRouter()
	defer r.Close()
	for _, answer := range []string{"", "x", "1/", "1.2.3", "1e3 2"} {
		got := r.Grade(GradingExact, "1/2", answer)
		if got.Unavailable {
			t.Fatalf("malformed answer %q made the grader unavailable", answer)
		}
		if got.Correct {
			t.Fatalf("malformed answer %q was accepted", answer)
		}
		if got.Feedback == "" {
			t.Fatalf("malformed answer %q produced no feedback", answer)
		}
	}
}

// A broken answer key is an infrastructure failure, not a learner miss.
func TestExactGradingTreatsABrokenKeyAsUnavailable(t *testing.T) {
	got := gradeExact("one half", "1/2")
	if !got.Unavailable {
		t.Fatalf("a malformed expected answer must be unavailable, got %+v", got)
	}
	if got.Correct {
		t.Fatalf("an unavailable result must not be correct")
	}
}

// Numeric grading keeps its documented leniency so the existing corpus does not
// change behaviour when exact grading is added beside it.
func TestNumericGradingIsUnchanged(t *testing.T) {
	r := NewRouter()
	defer r.Close()
	if got := r.Grade(GradingNumeric, "1/3", "0.3333333333"); !got.Correct {
		t.Fatalf("numeric grading used to accept a long decimal for 1/3: %+v", got)
	}
	if got := r.Grade(GradingNumeric, "1/3", "0.333"); got.Correct {
		t.Fatalf("numeric grading must keep rejecting a short decimal for 1/3")
	}
	if got := r.Grade(GradingNumeric, "0.60", "0.6"); !got.Correct {
		t.Fatalf("numeric grading must keep accepting 0.6 for 0.60")
	}
}
