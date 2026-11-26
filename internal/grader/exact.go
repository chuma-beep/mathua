package grader

import (
	"strings"

	"github.com/chuma-beep/mathua/internal/exact"
)

// gradeExact compares a rational answer exactly. The numeric grader is
// deliberately tolerant: it accepts half a unit in the last printed place and
// a flat window for fractions, so 0.3333333333 passes for 1/3. A probability, a
// posterior parameter or any other quantity with an exact value must not be
// graded that way, because accepting an approximation teaches the learner that
// the approximation is the answer.
//
// A malformed learner answer is incorrect with guidance. A malformed expected
// answer is Unavailable, so a broken answer key is never recorded as a miss.
func gradeExact(expected, answer string) Result {
	ok, err := exact.Equal(expected, answer)
	if err != nil {
		if strings.HasPrefix(err.Error(), "expected:") {
			return Result{Unavailable: true, Feedback: "The answer key for this question could not be read."}
		}
		return Result{Correct: false, Score: 0, Feedback: "Enter an exact value: an integer, a fraction such as 3/5, or a terminating decimal such as 0.6."}
	}
	if ok {
		return Result{Correct: true, Score: 1}
	}
	return Result{
		Correct:  false,
		Score:    0,
		Feedback: "Equivalent fractions and terminating decimals are accepted. A rounded decimal is not the exact value.",
	}
}
