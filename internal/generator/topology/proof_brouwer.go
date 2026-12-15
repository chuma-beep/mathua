package topology

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync/atomic"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

// brouwerDraws orders successive draws. The item is shuffled from its own
// source rather than the package-level one: every draw has to differ, and a
// generator that consumes the shared source shifts the sequence every other
// topology generator reads.
var brouwerDraws atomic.Int64

// brouwerProofGen serves the structured proof pilot for topo.brouwer. It is
// the only generator in the curriculum that answers with a proof envelope, and
// the concept is opted into the proof grading type, so the engine reaches the
// proof grader through the ordinary concept fallback.
//
// One variant is an assumption-identification item, one is a
// counterexample-selection item and one is an ordered proof. The private key
// holds the assumption roles, candidate verdicts or canonical order; the public
// statements are shuffled, and the ids are assigned after the shuffle so an id
// never reveals a statement's position.
type brouwerProofGen struct{}

// brouwerVariant is one knowledge-point variant of the pilot. Steps are listed
// in canonical proof order, deps index into that list, and the distractor is
// appended after the required steps.
//
// The dependency graph is built from justification, not narrative order: a
// step is joined to another when the later statement cannot be justified
// without the earlier one. A few definitional or framing edges remain, such as
// the theorem statement that frames KP1's conclusion; they keep the item
// readable as one argument and do not admit an invalid order. Every
// topological order of the graph is a valid proof and earns full credit.
type brouwerVariant struct {
	kind        proof.Kind
	prompt      string
	steps       []string
	deps        [][2]int
	distractor  string
	candidates  []string
	verdicts    [][2]bool
	assumptions []string
	roles       []proof.AssumptionRole
	explanation string
}

var brouwerVariants = []brouwerVariant{
	{
		kind:   proof.KindAssumption,
		prompt: "The claim is: every continuous self-map of the closed unit ball in finite-dimensional $\\mathbb{R}^n$ has a fixed point. Select the assumptions that are necessary for this claim.",
		assumptions: []string{
			"The ambient space is finite-dimensional real Euclidean space $\\mathbb{R}^n$.",
			"The domain is closed in $\\mathbb{R}^n$.",
			"The domain is bounded.",
			"The map is continuous.",
			"The map sends the closed unit ball into itself.",
			"The map is a contraction of the ball into itself.",
			"The map is an isometry of the ball onto itself.",
			"The ball is connected.",
			"The map is injective.",
			"The ambient metric is complete.",
		},
		roles: []proof.AssumptionRole{
			proof.RoleNecessary,
			proof.RoleNecessary,
			proof.RoleNecessary,
			proof.RoleNecessary,
			proof.RoleNecessary,
			proof.RoleSufficient,
			proof.RoleSufficient,
			proof.RoleIrrelevant,
			proof.RoleIrrelevant,
			proof.RoleIrrelevant,
		},
		explanation: "Finite dimension, closedness, boundedness, continuity and the self-map property are all necessary. The l2 shift map refutes finite dimension, the open disk with (x + (1,0))/2 refutes closedness, R with x+1 refutes boundedness, a discontinuous map at the origin refutes continuity, and x+1 from the ball into R refutes the self-map property. A contraction or an isometry is sufficient but stronger than needed. Connectedness, injectivity and completeness are irrelevant to the claim.",
	},
	{
		kind:   proof.KindCounterexample,
		prompt: "Which of these maps is a counterexample to the claim that every continuous self-map of the open unit disk has a fixed point?",
		candidates: []string{
			"f(x) = (x + (1,0))/2 on the open unit disk.",
			"f(x) = x on the open unit disk.",
			"f(x) = (x + 0.5(1,0))/2 on the open unit disk.",
			"f(x) = x + 1 from the interval (0,1) into R.",
			"f(x) = -x on the open unit disk.",
		},
		verdicts: [][2]bool{
			{true, false},
			{true, true},
			{true, true},
			{false, false},
			{true, true},
		},
		explanation: "The claim is false: (x + e_1)/2 is continuous and maps the open disk into itself, but a fixed point would have to be (1,0), which is on the boundary. The identity, the shifted half-map and -x all have fixed points; x+1 is not a self-map of the disk.",
	},
	{
		prompt: "Arrange these steps into the retraction proof of Brouwer's fixed point theorem, including the dimension-two and general no-retraction arguments.",
		steps: []string{
			"Assume $f$ is a continuous self-map of the closed ball $B^n$ with no fixed point.",
			"For each $x$, let $r(x)$ be the boundary point where the ray from $f(x)$ through $x$ meets the sphere $S^{n-1}$.",
			"Explicitly, r(x) = f(x) + t(x)(x - f(x)) where t(x) >= 0 is the larger root of ||f(x) + t(x)(x - f(x))|| = 1, the far intersection of the ray with the sphere; this is continuous because x - f(x) is never zero and that root depends continuously on x.",
			"Every boundary point x satisfies r(x) = x, because the ray from f(x) through x meets the sphere at x itself.",
			"Thus $r$ is a continuous map from $B^n$ onto $S^{n-1}$ that fixes $S^{n-1}$, which is a retraction.",
			"In dimension 2, $\\pi_1(S^1) = \\mathbb{Z}$ and $\\pi_1(D^2) = 0$, so a retraction would force the identity on $\\mathbb{Z}$ to factor through the zero group, which is impossible.",
			"In dimension 1, the continuous image of the connected interval $D^1$ is connected, so it cannot be the two-point sphere $S^0$; no retraction exists.",
			"In dimensions $n \\ge 3$, $H_{n-1}(S^{n-1}) = \\mathbb{Z}$ and $H_{n-1}(B^n) = 0$, so a retraction would force the identity on $\\mathbb{Z}$ to factor through the zero group, which is impossible.",
			"Every $n \\ge 1$ falls under dimension 1, dimension 2 or $n \\ge 3$, so no retraction from $B^n$ onto $S^{n-1}$ exists.",
			"The assumption was false, so f has a fixed point.",
		},
		// The formula and the boundary-fixing fact both depend only on the ray
		// construction and commute. The three no-retraction arguments depend
		// only on having a retraction and commute as well. Many topological
		// orders are therefore valid proofs and all of them earn full credit.
		deps: [][2]int{
			{0, 1},
			{1, 2}, {1, 3},
			{2, 4}, {3, 4},
			{4, 5}, {4, 6}, {4, 7},
			{5, 8}, {6, 8}, {7, 8},
			{8, 9},
		},
		distractor: "The sphere is contractible, so a retraction onto it exists.",
		explanation: "The retraction r is the contradiction: the sphere is not a retract of the ball. " +
			"Dimension 1 is ruled out by connectedness, dimension 2 by the fundamental group and every " +
			"higher dimension by the top homology of the sphere.",
	},
}

func (g *brouwerProofGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	rng := rand.New(rand.NewSource(ctx.Seed + brouwerDraws.Add(1)*2654435761))
	kp := ctx.KPOrdinal
	if kp < 1 || kp > len(brouwerVariants) {
		kp = 1 + rng.Intn(len(brouwerVariants))
	}
	v := brouwerVariants[kp-1]

	if v.kind == proof.KindAssumption {
		order := make([]int, len(v.assumptions))
		for i := range order {
			order[i] = i
		}
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		assumptions := make([]proof.Assumption, 0, len(order))
		roles := make([]proof.AssumptionVerdict, 0, len(order))
		lines := make([]string, 0, len(order))
		for pos, canonical := range order {
			id := fmt.Sprintf("a%d", pos+1)
			assumptions = append(assumptions, proof.Assumption{ID: id, Statement: v.assumptions[canonical]})
			roles = append(roles, proof.AssumptionVerdict{ID: id, Role: v.roles[canonical]})
			lines = append(lines, fmt.Sprintf("%d. %s", pos+1, v.assumptions[canonical]))
		}
		env := proof.Envelope{
			Version: proof.Version,
			Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindAssumption, Prompt: v.prompt, Assumptions: assumptions},
			Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindAssumption, AssumptionRoles: roles},
		}
		data, err := json.Marshal(env)
		if err != nil {
			return generator.Problem{Question: v.prompt, Explanation: v.explanation, GradingType: "proof"}
		}
		return generator.Problem{Question: v.prompt + "\n\n" + strings.Join(lines, "\n"), Answer: string(data), Explanation: v.explanation, GradingType: "proof"}
	}

	if v.kind == proof.KindCounterexample {
		order := make([]int, len(v.candidates))
		for i := range order {
			order[i] = i
		}
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		candidates := make([]proof.Candidate, 0, len(order))
		verd := make([]proof.CandidateVerdict, 0, len(order))
		lines := make([]string, 0, len(order))
		for pos, canonical := range order {
			id := fmt.Sprintf("c%d", pos+1)
			candidates = append(candidates, proof.Candidate{ID: id, Statement: v.candidates[canonical]})
			verd = append(verd, proof.CandidateVerdict{ID: id, HypothesesHold: v.verdicts[canonical][0], ConclusionHolds: v.verdicts[canonical][1]})
			lines = append(lines, fmt.Sprintf("%d. %s", pos+1, v.candidates[canonical]))
		}
		env := proof.Envelope{
			Version: proof.Version,
			Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindCounterexample, Prompt: v.prompt, Candidates: candidates},
			Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindCounterexample, Verdicts: verd},
		}
		data, err := json.Marshal(env)
		if err != nil {
			return generator.Problem{Question: v.prompt, Explanation: v.explanation, GradingType: "proof"}
		}
		return generator.Problem{Question: v.prompt + "\n\n" + strings.Join(lines, "\n"), Answer: string(data), Explanation: v.explanation, GradingType: "proof"}
	}

	texts := make([]string, 0, len(v.steps)+1)
	texts = append(texts, v.steps...)
	texts = append(texts, v.distractor)

	order := make([]int, len(texts))
	for i := range order {
		order[i] = i
	}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	displayID := make([]string, len(texts))
	steps := make([]proof.Step, 0, len(order))
	lines := make([]string, 0, len(order))
	for pos, canonical := range order {
		displayID[canonical] = fmt.Sprintf("s%d", pos+1)
		steps = append(steps, proof.Step{ID: displayID[canonical], Statement: texts[canonical]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, texts[canonical]))
	}

	required := make([]string, 0, len(v.steps))
	for _, canonical := range order {
		if canonical < len(v.steps) {
			required = append(required, displayID[canonical])
		}
	}
	deps := make([]proof.Dependency, 0, len(v.deps))
	for _, d := range v.deps {
		deps = append(deps, proof.Dependency{From: displayID[d[0]], To: displayID[d[1]]})
	}

	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindOrder,
			Prompt:  v.prompt,
			Steps:   steps,
		},
		Key: proof.AnswerKey{
			Version:       proof.Version,
			Kind:          proof.KindOrder,
			RequiredSteps: required,
			Dependencies:  deps,
			Distractors:   []string{displayID[len(texts)-1]},
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		// The envelope holds only strings and integers, so this cannot happen.
		// An empty answer is refused as an unreadable key, which is the correct
		// outcome for an authoring fault and never a learner miss.
		return generator.Problem{
			Question:    v.prompt,
			Explanation: v.explanation,
			GradingType: "proof",
		}
	}

	return generator.Problem{
		Question:    v.prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: v.explanation,
		GradingType: "proof",
	}
}
