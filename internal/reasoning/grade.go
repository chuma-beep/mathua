package reasoning

import (
	"fmt"
	"strings"
)

// Grade scores one public submission against the exercise's private key. It
// never returns the key. A malformed or unknown submission scores zero rather
// than becoming unavailable: the exercise exists, so the learner gets a verdict
// they can act on.
func Grade(e *Exercise, sub Submission) Result {
	return grade(e, sub, true)
}

// Replay scores a submission that is already in the catalogue's private ids.
// The server stores that form so an operator can reproduce a verdict from
// reasoning_attempts without the per-process public-id key.
func Replay(e *Exercise, sub Submission) Result {
	return grade(e, sub, false)
}

func grade(e *Exercise, sub Submission, translate bool) Result {
	if translate {
		sub = e.translate(sub)
	}
	kind := normalizeKind(sub.Kind)
	if kind == "" {
		kind = e.Kind
	}
	if kind != e.Kind {
		return Result{Feedback: "This submission is for a different kind of exercise."}
	}
	switch e.Kind {
	case KindAssumption:
		res := gradeAssumption(e, sub)
		return withExplanation(e, res)
	case KindCounterexample:
		res := gradeCounterexample(e, sub)
		return withExplanation(e, res)
	case KindProofOrder:
		res := gradeProofOrder(e, sub)
		return withExplanation(e, res)
	default:
		return Result{Feedback: "This exercise has no grader."}
	}
}

// withExplanation attaches the exercise's private reason to a correct verdict.
// A miss stays unexplained here: the server reveals the reason only after a
// second attempt, so the first try is still an honest attempt at the argument.
func withExplanation(e *Exercise, res Result) Result {
	if res.Correct {
		res.Explanation = e.Explanation
	}
	return res
}

func gradeAssumption(e *Exercise, sub Submission) Result {
	if len(sub.Order) > 0 || sub.CandidateID != "" {
		return Result{Feedback: "This exercise is answered by selecting assumptions."}
	}
	if len(sub.Selected) == 0 {
		return Result{Feedback: "Select at least one assumption."}
	}
	known := make(map[string]bool, len(e.Options))
	for _, o := range e.Options {
		known[o.ID] = true
	}
	seen := make(map[string]bool, len(sub.Selected))
	for _, id := range sub.Selected {
		if !known[id] {
			return Result{Feedback: "The selection contains an option that is not part of this exercise."}
		}
		if seen[id] {
			return Result{Feedback: "The selection contains the same option twice."}
		}
		seen[id] = true
	}

	necessaryTotal, necessaryChosen := 0, 0
	var missing, overstrong, irrelevant []string
	for _, o := range e.Options {
		role := e.AssumptionRoles[o.ID]
		if role == RoleNecessary {
			necessaryTotal++
		}
		if !seen[o.ID] {
			if role == RoleNecessary {
				missing = append(missing, o.Text)
			}
			continue
		}
		switch role {
		case RoleNecessary:
			necessaryChosen++
		case RoleSufficient:
			overstrong = append(overstrong, o.Text)
		case RoleIrrelevant:
			irrelevant = append(irrelevant, o.Text)
		}
	}

	score := 0
	if necessaryTotal > 0 {
		score = 100 * necessaryChosen / necessaryTotal
	}
	if necessaryChosen < necessaryTotal && score > 50 {
		score = 50
	}
	score -= 5 * len(overstrong)
	score -= 10 * len(irrelevant)
	score = clamp(score)

	var b strings.Builder
	fmt.Fprintf(&b, "You selected %d of %d necessary assumptions.", necessaryChosen, necessaryTotal)
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Still missing: %s.", strings.Join(missing, "; "))
	}
	if len(overstrong) > 0 {
		fmt.Fprintf(&b, " Sufficient but not necessary: %s.", strings.Join(overstrong, "; "))
	}
	if len(irrelevant) > 0 {
		fmt.Fprintf(&b, " Irrelevant to the conclusion: %s.", strings.Join(irrelevant, "; "))
	}
	if score == 100 {
		b.WriteString(" That is the complete classification.")
	}
	return Result{Correct: score == 100, Score: score, Feedback: b.String()}
}

func gradeCounterexample(e *Exercise, sub Submission) Result {
	if len(sub.Selected) > 0 || len(sub.Order) > 0 {
		return Result{Feedback: "This exercise is answered by choosing one example."}
	}
	if strings.TrimSpace(sub.CandidateID) == "" {
		return Result{Feedback: "Choose one example."}
	}
	verdict, ok := e.CounterexampleVerdicts[sub.CandidateID]
	if !ok {
		return Result{Feedback: "That example is not part of this exercise."}
	}
	if sub.CandidateID == e.CounterexampleAnswer {
		return Result{Correct: true, Score: 100, Feedback: "This example satisfies the hypotheses and the conclusion fails, so it is a counterexample."}
	}
	if !verdict.HypothesesHold {
		return Result{Score: 0, Feedback: "This example does not satisfy the hypotheses, so it cannot disprove the claim."}
	}
	return Result{Score: 0, Feedback: "This example satisfies the hypotheses and the conclusion still holds, so it is not a counterexample."}
}

func gradeProofOrder(e *Exercise, sub Submission) Result {
	if len(sub.Selected) > 0 || sub.CandidateID != "" {
		return Result{Feedback: "This exercise is answered by ordering the steps."}
	}
	known := make(map[string]bool, len(e.Steps))
	for _, s := range e.Steps {
		known[s.ID] = true
	}
	seen := make(map[string]bool, len(sub.Order))
	var unexpected, repeated []string
	for _, id := range sub.Order {
		if !known[id] {
			unexpected = append(unexpected, strings.TrimPrefix(id, unknownPublicID))
			continue
		}
		if seen[id] {
			repeated = append(repeated, stepText(e, id))
			continue
		}
		seen[id] = true
	}
	var missing []string
	for _, s := range e.Steps {
		if !seen[s.ID] {
			missing = append(missing, s.Text)
		}
	}
	if len(missing) > 0 || len(unexpected) > 0 || len(repeated) > 0 {
		var b strings.Builder
		b.WriteString("The order is not a complete proof.")
		if len(missing) > 0 {
			fmt.Fprintf(&b, " Still missing: %s.", strings.Join(missing, "; "))
		}
		if len(unexpected) > 0 {
			fmt.Fprintf(&b, " Not part of this proof: %s.", strings.Join(unexpected, "; "))
		}
		if len(repeated) > 0 {
			fmt.Fprintf(&b, " Repeated: %s.", strings.Join(repeated, "; "))
		}
		return Result{Score: 0, Feedback: b.String()}
	}
	position := make(map[string]int, len(sub.Order))
	for i, id := range sub.Order {
		position[id] = i
	}
	respected := 0
	var reversed []string
	for _, d := range e.Dependencies {
		if position[d.From] < position[d.To] {
			respected++
			continue
		}
		reversed = append(reversed, stepText(e, d.From)+" before "+stepText(e, d.To))
	}
	score := 100
	if len(e.Dependencies) > 0 {
		score = 100 * respected / len(e.Dependencies)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "You respected %d of %d dependencies.", respected, len(e.Dependencies))
	if len(reversed) > 0 {
		fmt.Fprintf(&b, " These dependencies are reversed: %s.", strings.Join(reversed, "; "))
	}
	if score == 100 {
		b.WriteString(" The order is a valid proof.")
	}
	return Result{Correct: score == 100, Score: score, Feedback: b.String()}
}

func stepText(e *Exercise, id string) string {
	for _, s := range e.Steps {
		if s.ID == id {
			return s.Text
		}
	}
	return id
}

func clamp(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}
