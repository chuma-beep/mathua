// Grading for structured proof items.
//
// The grader is deliberately separate from the rest of the grading stack: it
// takes a validated public payload, its private answer key and the learner's
// submission, and returns an integer score out of 100. It never renders, never
// reaches the database and never calls the numeric, exact or SymPy graders.
//
// This grades structure, not prose. It can tell whether the steps a learner
// selected are the required ones, whether their order respects the recorded
// dependencies, whether they accepted the assumptions the theorem needs and
// whether the object they chose is a counterexample. It cannot read a
// free-form proof and must never claim to.
package proof

import (
	"fmt"
	"strings"
)

// Result mirrors the shape the rest of the grading stack reports, without
// importing it. A later stage adapts this to grader.Result; keeping the types
// apart means this package can be tested on its own and the grader package
// never depends on the proof contract.
type Result struct {
	Correct bool
	// Score is the integer score divided by 100, so it is always in [0, 1]
	// and a full-credit attempt is exactly 1.
	Score       float64
	Feedback    string
	Unavailable bool
}

// Grade scores one submission against one item.
//
// A malformed public payload or malformed key is Unavailable: the fault is
// ours and the attempt must not be recorded as a miss. A malformed submission
// is a zero-score attempt, because the learner is the one who supplied it.
func Grade(item *PublicItem, key *AnswerKey, sub *Submission) Result {
	if err := ValidatePublic(item); err != nil {
		return Result{Unavailable: true, Feedback: "This item could not be read."}
	}
	if err := ValidateKey(item, key); err != nil {
		return Result{Unavailable: true, Feedback: "The answer key for this item could not be read."}
	}
	if err := ValidateSubmission(item, sub); err != nil {
		return Result{Feedback: "This attempt could not be read as an answer to this item."}
	}
	if sub.Kind != key.Kind {
		return Result{Feedback: "This attempt is for a different kind of item."}
	}

	budget := DefaultPoints(key.Kind)
	if key.Points != nil {
		budget = *key.Points
	}

	var points int
	var feedback string
	switch key.Kind {
	case KindSteps:
		points, feedback = gradeSteps(item, key, sub, budget)
	case KindOrder:
		points, feedback = gradeOrder(item, key, sub, budget)
	case KindAssumption:
		points, feedback = gradeAssumption(item, key, sub, budget)
	case KindCounterexample:
		points, feedback = gradeCounterexample(item, key, sub, budget)
	}

	points = clampPoints(points)
	return Result{
		Correct:  points == 100,
		Score:    float64(points) / 100,
		Feedback: feedback,
	}
}

// gradeSteps awards the selection budget in proportion to the required steps
// selected and subtracts ten points for every distractor, then clamps.
func gradeSteps(item *PublicItem, key *AnswerKey, sub *Submission, budget Points) (int, string) {
	required := setOf(key.RequiredSteps)
	chosen := setOf(sub.Selected)

	selected := 0
	var missing []string
	for _, id := range key.RequiredSteps {
		if chosen[id] {
			selected++
		} else {
			missing = append(missing, id)
		}
	}

	var misplaced []string
	for _, id := range sub.Selected {
		if !required[id] {
			misplaced = append(misplaced, id)
		}
	}

	points := 0
	if len(key.RequiredSteps) > 0 {
		points = (budget.Selection * selected) / len(key.RequiredSteps)
	}
	points -= 10 * len(misplaced)

	var b strings.Builder
	fmt.Fprintf(&b, "You selected %d of %d required steps.", selected, len(key.RequiredSteps))
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Still missing: %s.", describeSteps(item, missing))
	}
	if len(misplaced) > 0 {
		fmt.Fprintf(&b, " Not part of this proof: %s.", describeSteps(item, misplaced))
	}
	return points, b.String()
}

// gradeOrder splits the budget between having the required steps at all and
// respecting the dependency edges. A missing step costs its share of selection
// and also costs its share of the order budget, because the order fraction is
// measured against the whole dependency graph; edges with a missing endpoint
// are skipped rather than counted as violations, and the feedback says how
// many were checkable so the denominator is not read as a count of mistakes.
// With no edges at all, full selection earns the order budget and anything less
// earns none of it.
func gradeOrder(item *PublicItem, key *AnswerKey, sub *Submission, budget Points) (int, string) {
	required := setOf(key.RequiredSteps)
	position := make(map[string]int, len(sub.Order))
	for i, id := range sub.Order {
		if _, seen := position[id]; !seen {
			position[id] = i
		}
	}

	selected := 0
	var missing []string
	for _, id := range key.RequiredSteps {
		if _, ok := position[id]; ok {
			selected++
		} else {
			missing = append(missing, id)
		}
	}
	misplaced := 0
	var misplacedIDs []string
	for _, id := range sub.Order {
		if !required[id] {
			misplaced++
			misplacedIDs = append(misplacedIDs, id)
		}
	}

	points := (budget.Selection * selected) / len(key.RequiredSteps)

	respected := 0
	checked := 0
	var violated []string
	for _, dep := range key.Dependencies {
		from, okFrom := position[dep.From]
		to, okTo := position[dep.To]
		if !okFrom || !okTo {
			continue
		}
		checked++
		if from < to {
			respected++
		} else {
			violated = append(violated, fmt.Sprintf("you placed %s before %s, but the reverse dependency is required",
				describeStep(item, dep.To), describeStep(item, dep.From)))
		}
	}

	if len(key.Dependencies) == 0 {
		if selected == len(key.RequiredSteps) {
			points += budget.Order
		}
	} else {
		points += (budget.Order * respected) / len(key.Dependencies)
	}
	points -= 10 * misplaced

	var b strings.Builder
	fmt.Fprintf(&b, "You placed %d of %d required steps.", selected, len(key.RequiredSteps))
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Still missing: %s.", describeSteps(item, missing))
	}
	if len(key.Dependencies) > 0 {
		fmt.Fprintf(&b, " %d of %d dependencies respected.", respected, checked)
		if skipped := len(key.Dependencies) - checked; skipped > 0 {
			fmt.Fprintf(&b, " %d could not be checked because a step was missing; a skipped edge earns no order credit.", skipped)
		}
		if len(violated) > 0 {
			fmt.Fprintf(&b, " Reversed: %s.", strings.Join(violated, "; "))
		}
	}
	if misplaced > 0 {
		fmt.Fprintf(&b, " %d statement(s) are not needed: %s. Each costs 10 points.", misplaced, describeSteps(item, misplacedIDs))
	}
	if points < 100 {
		fmt.Fprintf(&b, " Selection is worth %d points and order %d. A required statement you leave out loses its share of both; each extra statement you submit costs 10. Partial credit does not count toward mastery.",
			budget.Selection, budget.Order)
	}
	return points, b.String()
}

// gradeAssumption awards the assumption budget in proportion to the required
// assumptions accepted. Missing any required assumption caps the base at 50,
// so a partially sound proof cannot read as complete, and every extra
// assumption costs twenty points.
func gradeAssumption(item *PublicItem, key *AnswerKey, sub *Submission, budget Points) (int, string) {
	if len(key.AssumptionRoles) > 0 {
		return gradeAssumptionRoles(item, key, sub, budget)
	}
	required := setOf(key.RequiredAssumptions)
	chosen := setOf(sub.Selected)

	accepted := 0
	var missing []string
	for _, id := range key.RequiredAssumptions {
		if chosen[id] {
			accepted++
		} else {
			missing = append(missing, id)
		}
	}

	var extra []string
	for _, id := range sub.Selected {
		if !required[id] {
			extra = append(extra, id)
		}
	}

	points := 0
	if len(key.RequiredAssumptions) > 0 {
		points = (budget.Assumption * accepted) / len(key.RequiredAssumptions)
	}
	if len(missing) > 0 && points > 50 {
		points = 50
	}
	points -= 20 * len(extra)

	var b strings.Builder
	fmt.Fprintf(&b, "You accepted %d of %d required assumptions.", accepted, len(key.RequiredAssumptions))
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Still needed: %s.", describeAssumptions(item, missing))
	}
	if len(extra) > 0 {
		fmt.Fprintf(&b, " Not needed: %s.", describeAssumptions(item, extra))
	}
	return points, b.String()
}

func gradeAssumptionRoles(item *PublicItem, key *AnswerKey, sub *Submission, budget Points) (int, string) {
	chosen := setOf(sub.Selected)
	necessary := make([]string, 0, len(key.AssumptionRoles))
	sufficient := make([]string, 0)
	irrelevant := make([]string, 0)
	for _, v := range key.AssumptionRoles {
		switch v.Role {
		case RoleNecessary:
			necessary = append(necessary, v.ID)
		case RoleSufficient:
			sufficient = append(sufficient, v.ID)
		case RoleIrrelevant:
			irrelevant = append(irrelevant, v.ID)
		}
	}

	accepted := 0
	missing := make([]string, 0, len(necessary))
	for _, id := range necessary {
		if chosen[id] {
			accepted++
		} else {
			missing = append(missing, id)
		}
	}
	var overstrong, unrelated []string
	for _, id := range sufficient {
		if chosen[id] {
			overstrong = append(overstrong, id)
		}
	}
	for _, id := range irrelevant {
		if chosen[id] {
			unrelated = append(unrelated, id)
		}
	}

	points := 0
	if len(necessary) > 0 {
		points = (budget.Assumption * accepted) / len(necessary)
	}
	if len(missing) > 0 && points > 50 {
		points = 50
	}
	points -= 5 * len(overstrong)
	points -= 10 * len(unrelated)
	points = clampPoints(points)

	var b strings.Builder
	fmt.Fprintf(&b, "You accepted %d of %d necessary assumptions.", accepted, len(necessary))
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Missing necessary assumptions: %s.", describeAssumptions(item, missing))
	}
	if len(overstrong) > 0 {
		fmt.Fprintf(&b, " Sufficient but stronger than needed: %s. Each costs 5 points.", describeAssumptions(item, overstrong))
	}
	if len(unrelated) > 0 {
		fmt.Fprintf(&b, " Irrelevant to the claim: %s. Each costs 10 points.", describeAssumptions(item, unrelated))
	}
	fmt.Fprintf(&b, " You earned %d of %d assumption points; partial credit does not count toward mastery.", points, budget.Assumption)
	return points, b.String()
}

// gradeCounterexample awards the candidate budget only for the one verdict the
// key records as hypotheses true and conclusion false. The learner submits an
// id; the verdict never travels to the client, so a crafted answer cannot
// declare its own candidate valid. The lookup is a slice scan, so no map
// iteration order can reach the score.
func gradeCounterexample(item *PublicItem, key *AnswerKey, sub *Submission, budget Points) (int, string) {
	for _, verdict := range key.Verdicts {
		if verdict.ID != sub.CandidateID {
			continue
		}
		switch {
		case verdict.HypothesesHold && !verdict.ConclusionHolds:
			return budget.Counterexample, "This candidate satisfies the hypotheses and violates the conclusion, so it is a counterexample."
		case !verdict.HypothesesHold:
			return 0, "This candidate does not satisfy the hypotheses, so it says nothing about the theorem."
		default:
			return 0, "This candidate satisfies the conclusion, so it is not a counterexample."
		}
	}
	return 0, "That candidate is not part of this item."
}

func clampPoints(points int) int {
	if points < 0 {
		return 0
	}
	if points > 100 {
		return 100
	}
	return points
}

func setOf(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

// describeStep names one entry by its statement, not its internal id. The
// learner never sees the id: the card shows position numbers and statement
// text, so feedback that says "s3" names something the learner cannot locate.
func describeStep(item *PublicItem, id string) string {
	for _, step := range item.Steps {
		if step.ID == id {
			return `"` + step.Statement + `"`
		}
	}
	for _, assumption := range item.Assumptions {
		if assumption.ID == id {
			return `"` + assumption.Statement + `"`
		}
	}
	for _, candidate := range item.Candidates {
		if candidate.ID == id {
			return `"` + candidate.Statement + `"`
		}
	}
	return `"` + id + `"`
}

// describeSteps names ids in the order they appear in the payload, so feedback
// reads in the same order the learner saw and never in map order.
func describeSteps(item *PublicItem, ids []string) string {
	wanted := setOf(ids)
	var found []string
	for _, step := range item.Steps {
		if wanted[step.ID] {
			found = append(found, describeStep(item, step.ID))
			delete(wanted, step.ID)
		}
	}
	for _, id := range ids {
		if wanted[id] {
			found = append(found, describeStep(item, id))
			delete(wanted, id)
		}
	}
	return strings.Join(found, ", ")
}

func describeAssumptions(item *PublicItem, ids []string) string {
	wanted := setOf(ids)
	var found []string
	for _, assumption := range item.Assumptions {
		if wanted[assumption.ID] {
			found = append(found, describeStep(item, assumption.ID))
			delete(wanted, assumption.ID)
		}
	}
	for _, id := range ids {
		if wanted[id] {
			found = append(found, describeStep(item, id))
			delete(wanted, id)
		}
	}
	return strings.Join(found, ", ")
}
