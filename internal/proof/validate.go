package proof

import (
	"errors"
	"fmt"
)

// ErrInvalidKey marks a problem with the public payload or the private
// answer key: content that cannot be graded. Callers must not record it
// as a learner miss.
var ErrInvalidKey = errors.New("invalid proof answer key")

// ErrInvalidSubmission marks a malformed or inconsistent learner attempt.
// Callers record it as an incorrect answer worth zero.
var ErrInvalidSubmission = errors.New("invalid proof submission")

func keyErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidKey, fmt.Sprintf(format, args...))
}

func subErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidSubmission, fmt.Sprintf(format, args...))
}

// ValidatePublic checks the rendered structure alone: version, kind,
// prompt, unique ids in each namespace and no id shared across
// namespaces, because a submission names ids without saying which list
// they came from.
func ValidatePublic(item *PublicItem) error {
	if item == nil {
		return keyErr("public payload is missing")
	}
	if item.Version != Version {
		return keyErr("public payload version %d, want %d", item.Version, Version)
	}
	if !validKind(item.Kind) {
		return keyErr("unknown kind %q", item.Kind)
	}
	if item.Prompt == "" {
		return keyErr("prompt is empty")
	}

	seen := map[string]string{}
	add := func(kind string, id string) error {
		if id == "" {
			return keyErr("%s id is empty", kind)
		}
		if other, ok := seen[id]; ok {
			return keyErr("id %q is used by both %s and %s", id, other, kind)
		}
		seen[id] = kind
		return nil
	}
	for _, s := range item.Steps {
		if err := add("step", s.ID); err != nil {
			return err
		}
	}
	for _, a := range item.Assumptions {
		if err := add("assumption", a.ID); err != nil {
			return err
		}
	}
	for _, c := range item.Candidates {
		if err := add("candidate", c.ID); err != nil {
			return err
		}
	}
	return nil
}

// ValidateKey checks the private key against the public payload. Every
// condition here is a content failure and produces Unavailable.
func ValidateKey(item *PublicItem, key *AnswerKey) error {
	if err := ValidatePublic(item); err != nil {
		return err
	}
	if key == nil {
		return keyErr("answer key is missing")
	}
	if key.Version != Version {
		return keyErr("answer key version %d, want %d", key.Version, Version)
	}
	if key.Kind != item.Kind {
		return keyErr("answer key kind %q does not match payload kind %q", key.Kind, item.Kind)
	}

	steps := idSetOfSteps(item)
	assumptions := idSetOfAssumptions(item)
	candidates := idSetOfCandidates(item)

	switch item.Kind {
	case KindSteps, KindOrder:
		if len(key.RequiredSteps) == 0 {
			return keyErr("no required steps, so the selection score would divide by zero")
		}
		if err := subset("required step", key.RequiredSteps, steps); err != nil {
			return err
		}
		if err := subset("distractor step", key.Distractors, steps); err != nil {
			return err
		}
		if err := disjoint(key.RequiredSteps, key.Distractors); err != nil {
			return err
		}
		if item.Kind == KindOrder {
			if err := validateDependencies(key.RequiredSteps, key.Dependencies); err != nil {
				return err
			}
		} else if len(key.Dependencies) > 0 {
			return keyErr("proof_steps keys carry no dependencies")
		}
	case KindAssumption:
		if len(key.AssumptionRoles) > 0 {
			if err := validateAssumptionRoles(assumptions, key.AssumptionRoles); err != nil {
				return err
			}
			if len(key.RequiredAssumptions) > 0 {
				return keyErr("assumption key carries both roles and required_assumptions")
			}
		} else {
			if len(key.RequiredAssumptions) == 0 {
				return keyErr("no required assumptions, so the assumption score would divide by zero")
			}
			if err := subset("required assumption", key.RequiredAssumptions, assumptions); err != nil {
				return err
			}
		}
	case KindCounterexample:
		if err := validateVerdicts(candidates, key.Verdicts); err != nil {
			return err
		}
	}

	return validatePoints(item.Kind, key.Points)
}

func validateAssumptionRoles(assumptions map[string]bool, roles []AssumptionVerdict) error {
	if len(roles) != len(assumptions) {
		return keyErr("assumption key has %d roles for %d public assumptions", len(roles), len(assumptions))
	}
	seen := map[string]bool{}
	necessary := 0
	for _, r := range roles {
		if !assumptions[r.ID] {
			return keyErr("assumption role %q is not in the public payload", r.ID)
		}
		if seen[r.ID] {
			return keyErr("assumption %q has more than one role", r.ID)
		}
		seen[r.ID] = true
		switch r.Role {
		case RoleNecessary:
			necessary++
		case RoleSufficient, RoleIrrelevant:
		default:
			return keyErr("assumption %q has unknown role %q", r.ID, r.Role)
		}
	}
	if necessary == 0 {
		return keyErr("assumption key has no necessary assumption")
	}
	return nil
}

func validateDependencies(required []string, deps []Dependency) error {
	requiredSet := map[string]bool{}
	for _, id := range required {
		requiredSet[id] = true
	}
	pairs := map[[2]string]bool{}
	adj := map[string][]string{}
	indeg := map[string]int{}
	for _, id := range required {
		indeg[id] = 0
	}
	for _, d := range deps {
		if !requiredSet[d.From] || !requiredSet[d.To] {
			return keyErr("dependency %q -> %q names a step that is not required", d.From, d.To)
		}
		if d.From == d.To {
			return keyErr("dependency %q -> %q is a self-dependency", d.From, d.To)
		}
		pair := [2]string{d.From, d.To}
		if pairs[pair] {
			return keyErr("dependency %q -> %q is repeated", d.From, d.To)
		}
		pairs[pair] = true
		adj[d.From] = append(adj[d.From], d.To)
		indeg[d.To]++
	}

	queue := make([]string, 0, len(required))
	for _, id := range required {
		if indeg[id] == 0 {
			queue = append(queue, id)
		}
	}
	seen := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		seen++
		for _, next := range adj[id] {
			indeg[next]--
			if indeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if seen != len(required) {
		return keyErr("dependency graph is cyclic, so no valid order exists")
	}
	return nil
}

func validateVerdicts(candidates map[string]bool, verdicts []CandidateVerdict) error {
	if len(candidates) == 0 {
		return keyErr("counterexample key has no candidates")
	}
	seen := map[string]bool{}
	qualifying := 0
	for _, v := range verdicts {
		if !candidates[v.ID] {
			return keyErr("verdict names candidate %q, which the payload does not offer", v.ID)
		}
		if seen[v.ID] {
			return keyErr("candidate %q has two verdicts", v.ID)
		}
		seen[v.ID] = true
		if v.HypothesesHold && !v.ConclusionHolds {
			qualifying++
		}
	}
	if len(seen) != len(candidates) {
		return keyErr("every candidate needs a verdict, got %d for %d candidates", len(seen), len(candidates))
	}
	if qualifying == 0 {
		return keyErr("no candidate satisfies the hypotheses and violates the conclusion")
	}
	return nil
}

func validatePoints(kind Kind, p *Points) error {
	budget := DefaultPoints(kind)
	if p != nil {
		budget = *p
	}
	switch kind {
	case KindSteps:
		if budget.Selection != 100 || budget.Order != 0 || budget.Assumption != 0 || budget.Counterexample != 0 {
			return keyErr("proof_steps budget must put all 100 points on selection, got %+v", budget)
		}
	case KindOrder:
		if budget.Selection < 0 || budget.Order < 0 {
			return keyErr("proof_order budget has a negative component: %+v", budget)
		}
		if budget.Selection+budget.Order != 100 || budget.Assumption != 0 || budget.Counterexample != 0 {
			return keyErr("proof_order budget must split 100 points between selection and order, got %+v", budget)
		}
	case KindAssumption:
		if budget.Assumption != 100 || budget.Selection != 0 || budget.Order != 0 || budget.Counterexample != 0 {
			return keyErr("assumption budget must put all 100 points on assumptions, got %+v", budget)
		}
	case KindCounterexample:
		if budget.Counterexample != 100 || budget.Selection != 0 || budget.Order != 0 || budget.Assumption != 0 {
			return keyErr("counterexample budget must put all 100 points on the candidate, got %+v", budget)
		}
	}
	return nil
}

// ValidateSubmission checks the learner's attempt against the public
// payload. Unknown ids, duplicate ids and fields that belong to another
// kind are failed attempts worth zero, never Unavailable.
func ValidateSubmission(item *PublicItem, sub *Submission) error {
	if err := ValidatePublic(item); err != nil {
		return err
	}
	if sub == nil {
		return subErr("submission is missing")
	}
	if sub.Version != Version {
		return subErr("submission version %d, want %d", sub.Version, Version)
	}
	if sub.Kind != item.Kind {
		return subErr("submission kind %q does not match payload kind %q", sub.Kind, item.Kind)
	}

	switch item.Kind {
	case KindSteps:
		return validateSelection("step", item, sub.Selected, sub.Order, sub.CandidateID)
	case KindOrder:
		return validateSelection("step", item, sub.Order, sub.Selected, sub.CandidateID)
	case KindAssumption:
		return validateSelection("assumption", item, sub.Selected, sub.Order, sub.CandidateID)
	case KindCounterexample:
		if len(sub.Selected) > 0 || len(sub.Order) > 0 {
			return subErr("counterexample submissions carry only candidate_id")
		}
		if sub.CandidateID == "" {
			return subErr("candidate_id is empty")
		}
		if !idSetOfCandidates(item)[sub.CandidateID] {
			return subErr("candidate %q is not offered by this item", sub.CandidateID)
		}
		return nil
	default:
		return subErr("unknown kind %q", item.Kind)
	}
}

func validateSelection(noun string, item *PublicItem, ids []string, wrongOrder []string, candidateID string) error {
	if len(wrongOrder) > 0 || candidateID != "" {
		return subErr("%s submissions carry only the selected ids", noun)
	}
	set := idSetOfSteps(item)
	if noun == "assumption" {
		set = idSetOfAssumptions(item)
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !set[id] {
			return subErr("%s %q is not offered by this item", noun, id)
		}
		if seen[id] {
			return subErr("%s %q is selected twice", noun, id)
		}
		seen[id] = true
	}
	return nil
}

func validKind(kind Kind) bool {
	switch kind {
	case KindSteps, KindOrder, KindAssumption, KindCounterexample:
		return true
	default:
		return false
	}
}

func idSetOfSteps(item *PublicItem) map[string]bool {
	set := map[string]bool{}
	for _, s := range item.Steps {
		set[s.ID] = true
	}
	return set
}

func idSetOfAssumptions(item *PublicItem) map[string]bool {
	set := map[string]bool{}
	for _, a := range item.Assumptions {
		set[a.ID] = true
	}
	return set
}

func idSetOfCandidates(item *PublicItem) map[string]bool {
	set := map[string]bool{}
	for _, c := range item.Candidates {
		set[c.ID] = true
	}
	return set
}

func subset(label string, ids []string, available map[string]bool) error {
	seen := map[string]bool{}
	for _, id := range ids {
		if !available[id] {
			return keyErr("%s %q is not in the public payload", label, id)
		}
		if seen[id] {
			return keyErr("%s %q appears twice", label, id)
		}
		seen[id] = true
	}
	return nil
}

func disjoint(a []string, b []string) error {
	set := map[string]bool{}
	for _, id := range a {
		set[id] = true
	}
	for _, id := range b {
		if set[id] {
			return keyErr("step %q is both required and a distractor", id)
		}
	}
	return nil
}
