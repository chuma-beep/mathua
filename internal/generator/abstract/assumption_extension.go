package abstract

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

// fieldExtensionAssumption serves the tower-law knowledge point as an
// assumption-identification item. The concept stays numeric by default; this
// item declares its own grading type, so the durable per-item override is what
// routes it to the proof grader.
func fieldExtensionAssumption() generator.Problem {
	statements := []string{
		"We have fields F subset K subset L.",
		"The extension K/F is finite.",
		"The extension L/K is finite.",
		"The extension L/F is finite.",
		"All three fields are subfields of the complex numbers.",
		"The extension L/K is normal.",
		"The extension K/F is separable.",
		"The degree [L:F] equals 6.",
	}
	roles := []proof.AssumptionRole{
		proof.RoleNecessary,
		proof.RoleNecessary,
		proof.RoleNecessary,
		proof.RoleSufficient,
		proof.RoleIrrelevant,
		proof.RoleIrrelevant,
		proof.RoleIrrelevant,
		proof.RoleSufficient,
	}
	order := make([]int, len(statements))
	for i := range order {
		order[i] = i
	}
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	assumptions := make([]proof.Assumption, 0, len(order))
	verdicts := make([]proof.AssumptionVerdict, 0, len(order))
	lines := make([]string, 0, len(order))
	for pos, canonical := range order {
		id := fmt.Sprintf("a%d", pos+1)
		assumptions = append(assumptions, proof.Assumption{ID: id, Statement: statements[canonical]})
		verdicts = append(verdicts, proof.AssumptionVerdict{ID: id, Role: roles[canonical]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, statements[canonical]))
	}

	prompt := "Select the assumptions needed for the tower law [L:F] = [L:K][K:F]."
	env := proof.Envelope{
		Version: proof.Version,
		Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindAssumption, Prompt: prompt, Assumptions: assumptions},
		Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindAssumption, AssumptionRoles: verdicts},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return generator.Problem{Question: prompt, Explanation: "The tower law needs an intermediate field and finite degrees at each step.", GradingType: "proof"}
	}
	return generator.Problem{
		Question:    prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: "The tower law needs F subset K subset L and finite degrees K/F and L/K. Finiteness of L/F is a consequence, not a hypothesis; the same applies to a numerical value of [L:F], which entails finiteness. Being subfields of C, normality and separability are irrelevant.",
		GradingType: "proof",
	}
}
