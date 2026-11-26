package grader

import "github.com/chuma-beep/mathua/internal/proof"

// gradeProof scores a structured proof item. The expected answer is the
// persisted proof envelope, which carries the public payload and the private key
// together; the learner's answer is the submission JSON.
//
// Three outcomes are kept distinct on purpose. An unreadable or inconsistent
// envelope is Unavailable, because the item cannot be graded and the learner
// must not be marked wrong for an authoring defect. A malformed or unknown
// submission is an incorrect attempt worth zero, because that is what the
// learner actually sent. A valid submission scores against the key, and partial
// credit never becomes full credit: Correct is true only at the full budget.
func gradeProof(expected, answer string) Result {
	env, err := proof.ParseEnvelope([]byte(expected))
	if err != nil {
		return proofKeyUnavailable()
	}
	if err := proof.ValidateEnvelope(env); err != nil {
		return proofKeyUnavailable()
	}
	sub, err := proof.ParseSubmission([]byte(answer))
	if err != nil {
		return proofSubmissionInvalid()
	}
	if err := proof.ValidateSubmission(&env.Public, sub); err != nil {
		return proofSubmissionInvalid()
	}
	res := proof.Grade(&env.Public, &env.Key, sub)
	return Result{
		Correct:     res.Correct,
		Score:       res.Score,
		Feedback:    res.Feedback,
		Unavailable: res.Unavailable,
	}
}

func proofKeyUnavailable() Result {
	return Result{
		Unavailable: true,
		Feedback:    "The answer key for this question could not be read.",
	}
}

func proofSubmissionInvalid() Result {
	return Result{
		Feedback: "Enter the proof as the item asks: select steps, order them, or choose a candidate.",
	}
}
