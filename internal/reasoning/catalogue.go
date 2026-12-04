package reasoning

import "fmt"

// catalogue is the whole Reasoning Lab: one entry per subject, assembled in a
// fixed order so an exercise id names the same exercise for every learner.
//
// Every entry is an original problem statement and original wording. The
// provenance names the classical result the exercise is built on; it does not
// reproduce a textbook's text. Each exercise is mapped to a corpus concept and
// one of that concept's three knowledge points, and the tests check both.
var catalogue = assemble(
	dsaCatalogue,
	calc1Catalogue,
	calc2Catalogue,
	linearAlgebraCatalogue,
	discreteMathCatalogue,
	probabilityCatalogue,
	realAnalysisCatalogue,
	abstractAlgebraCatalogue,
)

func assemble(groups ...[]Exercise) []Exercise {
	total := 0
	for _, group := range groups {
		total += len(group)
	}
	out := make([]Exercise, 0, total)
	for _, group := range groups {
		out = append(out, group...)
	}
	return out
}

// DomainCounts returns how many exercises each domain holds, keyed by the
// canonical domain id. It never exposes an exercise or an answer.
func DomainCounts(all []Exercise) map[string]int {
	out := map[string]int{}
	for i := range all {
		out[all[i].Domain]++
	}
	return out
}

// Catalogue returns the validated exercise list. Every slice and map is copied
// so a caller cannot mutate the package's copy.
func Catalogue() ([]Exercise, error) {
	out := make([]Exercise, len(catalogue))
	for i := range catalogue {
		out[i] = cloneExercise(catalogue[i])
		if err := out[i].Validate(); err != nil {
			return nil, fmt.Errorf("reasoning catalogue: %w", err)
		}
	}
	return out, nil
}

// Lookup returns one validated exercise by id.
func Lookup(id string) (*Exercise, bool) {
	for i := range catalogue {
		if catalogue[i].ID == id {
			e := cloneExercise(catalogue[i])
			if err := e.Validate(); err != nil {
				return nil, false
			}
			return &e, true
		}
	}
	return nil, false
}

func cloneExercise(e Exercise) Exercise {
	out := e
	out.Options = append([]Option(nil), e.Options...)
	out.Steps = append([]Step(nil), e.Steps...)
	out.Dependencies = append([]Dependency(nil), e.Dependencies...)
	if e.AssumptionRoles != nil {
		out.AssumptionRoles = make(map[string]Role, len(e.AssumptionRoles))
		for id, role := range e.AssumptionRoles {
			out.AssumptionRoles[id] = role
		}
	}
	if e.CounterexampleVerdicts != nil {
		out.CounterexampleVerdicts = make(map[string]Verdict, len(e.CounterexampleVerdicts))
		for id, verdict := range e.CounterexampleVerdicts {
			out.CounterexampleVerdicts[id] = verdict
		}
	}
	return out
}
