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

// brouwerProofGen serves the single proof_order pilot for topo.brouwer. It is
// the only generator in the curriculum that answers with a proof envelope, and
// the concept is opted into the proof grading type, so the engine reaches the
// proof grader through the ordinary concept fallback.
//
// The item is structured, not free-form: the learner orders statements the item
// supplies. The canonical proof order lives in the private key, the displayed
// order is shuffled from the global source the registry seeds, and the ids are
// assigned after the shuffle so an id never reveals a statement's position in
// the proof.
type brouwerProofGen struct{}

// brouwerVariant is one knowledge-point variant of the pilot. Steps are listed
// in canonical proof order, deps index into that list, and the distractor is
// appended after the required steps.
//
// The dependency graph is built from justification, not narrative order: a
// step is joined to another when the later statement cannot be justified
// without the earlier one. A few definitional or framing edges remain, such as
// the theorem statement that frames KP1's conclusion or the definition that
// introduces the open disk; they keep the item readable as one argument and do
// not admit an invalid order. Every topological order of the graph is a valid
// proof and earns full credit.
type brouwerVariant struct {
	prompt      string
	steps       []string
	deps        [][2]int
	distractor  string
	explanation string
}

var brouwerVariants = []brouwerVariant{
	{
		prompt: "Arrange these steps into an argument that each hypothesis of Brouwer's fixed-point theorem is necessary.",
		steps: []string{
			"Brouwer's theorem: for n >= 1, every continuous map f from the closed unit ball D^n into itself has a fixed point.",
			"Finite dimension: in the closed unit ball of the Hilbert space l^2, the continuous self-map T(x) = (sqrt(1 - ||x||^2), x_1, x_2, ...) has no fixed point, so the theorem fails without finite dimension.",
			"Closedness: on D = (0, 1), which is not closed, the continuous self-map f(x) = x/2 has no fixed point.",
			"Boundedness: on D = R, which is closed but unbounded, the continuous self-map f(x) = x + 1 has no fixed point.",
			"Self-map: f(x) = x + 1 is continuous from [0, 1] into R but not into [0, 1], and it has no fixed point in [0, 1].",
			"Continuity: on the closed unit disk, f(x) = -x for x != 0 and f(0) = e_1 is a self-map with no fixed point, and it is discontinuous at 0.",
			"So dropping finite dimension, either half of closed-and-bounded, self-mapping or continuity each admits one of these counterexamples, and none of the four hypotheses is redundant.",
		},
		// The counterexamples do not depend on each other, but each one names
		// the theorem it violates, so all five depend on step 0. They jointly
		// support the necessity conclusion at step 6.
		deps:       [][2]int{{0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}, {1, 6}, {2, 6}, {3, 6}, {4, 6}, {5, 6}, {0, 6}},
		distractor: "All four hypotheses are automatic for any continuous map between metric spaces.",
		explanation: "The counterexamples are the content: each one drops one hypothesis and exhibits a map " +
			"with no fixed point. Together they show none of the hypotheses is redundant, and the theorem " +
			"is the statement that they are jointly sufficient.",
	},
	{
		prompt: "Arrange these steps into an argument about the open disk, compactness and retractions.",
		steps: []string{
			"Let D be the open unit disk and define f(x) = (x + e_1)/2 for x in D.",
			"For |x| < 1, |f(x)| <= (|x| + 1)/2 < 1, so f maps D into itself.",
			"The map f is continuous.",
			"A fixed point would satisfy x = (x + e_1)/2, hence x = e_1.",
			"The point e_1 has norm 1 and is not in D, so f has no fixed point in D.",
			"The open disk D is not compact, while the closed unit ball is compact.",
			"So the hypothesis that fails here is compactness, not continuity or self-mapping.",
			"A retraction is a continuous map r from a space X onto a subspace A with r(a) = a for every a in A.",
			"For the ball onto its boundary, a retraction must fix every boundary point.",
			"Ruling out such a retraction is equivalent to Brouwer's theorem for the closed ball.",
		},
		// Continuity is independent of the image bound, and the fixed-point
		// algebra uses only the definition of f, so those two narrative edges
		// are deliberately absent. Steps 7 to 9 are a separate chain and may be
		// interleaved anywhere with steps 0 to 6.
		deps: [][2]int{
			{0, 1}, {0, 2}, {0, 3}, {0, 5},
			{1, 4}, {3, 4},
			{1, 6}, {2, 6}, {4, 6}, {5, 6},
			{7, 8}, {8, 9},
		},
		distractor: "The open disk is compact, so Brouwer's theorem forces a fixed point.",
		explanation: "The open disk is not compact. This map is the standard witness: it is continuous and " +
			"maps the disk into itself, but its only fixed-point candidate sits on the boundary. Ruling out " +
			"a retraction onto that boundary is the compact-domain form of the theorem.",
	},
	{
		prompt: "Arrange these steps into the retraction proof of Brouwer's fixed point theorem, including the dimension-two and general no-retraction arguments.",
		steps: []string{
			"Assume f is a continuous self-map of the closed ball B^n with no fixed point.",
			"For each x, let r(x) be the boundary point where the ray from f(x) through x meets the sphere S^{n-1}.",
			"Explicitly, r(x) = f(x) + t(x)(x - f(x)) where t(x) >= 0 is the larger root of ||f(x) + t(x)(x - f(x))|| = 1, the far intersection of the ray with the sphere; this is continuous because x - f(x) is never zero and that root depends continuously on x.",
			"Every boundary point x satisfies r(x) = x, because the ray from f(x) through x meets the sphere at x itself.",
			"Thus r is a continuous map from B^n onto S^{n-1} that fixes S^{n-1}, which is a retraction.",
			"In dimension 2, pi_1(S^1) = Z and pi_1(D^2) = 0, so a retraction would force the identity on Z to factor through the zero group, which is impossible.",
			"In dimension 1, the continuous image of the connected interval D^1 is connected, so it cannot be the two-point sphere S^0; no retraction exists.",
			"In dimensions n >= 3, H_{n-1}(S^{n-1}) = Z and H_{n-1}(B^n) = 0, so a retraction would force the identity on Z to factor through the zero group, which is impossible.",
			"Every n >= 1 falls under dimension 1, dimension 2 or n >= 3, so no retraction from B^n onto S^{n-1} exists.",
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
