package dsa

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

// assumptionProblem builds a structured assumption-identification item. The
// concept stays numeric by default; the returned Problem declares its own
// grading type, so only this item routes to the proof grader.
func assumptionProblem(prompt string, statements []string, roles []proof.AssumptionRole, explanation string) generator.Problem {
	order := rand.Perm(len(statements))
	assumptions := make([]proof.Assumption, 0, len(statements))
	verdicts := make([]proof.AssumptionVerdict, 0, len(statements))
	lines := make([]string, 0, len(statements))
	for pos, canonical := range order {
		id := fmt.Sprintf("a%d", pos+1)
		assumptions = append(assumptions, proof.Assumption{ID: id, Statement: statements[canonical]})
		verdicts = append(verdicts, proof.AssumptionVerdict{ID: id, Role: roles[canonical]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, statements[canonical]))
	}
	env := proof.Envelope{
		Version: proof.Version,
		Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindAssumption, Prompt: prompt, Assumptions: assumptions},
		Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindAssumption, AssumptionRoles: verdicts},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return generator.Problem{Question: prompt, Explanation: explanation, GradingType: "proof"}
	}
	return generator.Problem{
		Question:    prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: explanation,
		GradingType: "proof",
	}
}

func counterexampleProblem(prompt string, candidates []string, verdicts []proof.CandidateVerdict, explanation string) generator.Problem {
	order := rand.Perm(len(candidates))
	publicCandidates := make([]proof.Candidate, 0, len(candidates))
	lines := make([]string, 0, len(candidates))
	canonicalToID := make(map[int]string, len(candidates))
	keyVerdicts := make([]proof.CandidateVerdict, 0, len(candidates))
	for pos, canonical := range order {
		id := fmt.Sprintf("c%d", pos+1)
		canonicalToID[canonical] = id
		publicCandidates = append(publicCandidates, proof.Candidate{ID: id, Statement: candidates[canonical]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, candidates[canonical]))
	}
	for canonical, verdict := range verdicts {
		keyVerdicts = append(keyVerdicts, proof.CandidateVerdict{
			ID:              canonicalToID[canonical],
			HypothesesHold:  verdict.HypothesesHold,
			ConclusionHolds: verdict.ConclusionHolds,
		})
	}
	env := proof.Envelope{
		Version: proof.Version,
		Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindCounterexample, Prompt: prompt, Candidates: publicCandidates},
		Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindCounterexample, Verdicts: keyVerdicts},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return generator.Problem{Question: prompt, Explanation: explanation, GradingType: "proof"}
	}
	return generator.Problem{
		Question:    prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: explanation,
		GradingType: "proof",
	}
}

func lowerBoundProofProblem() generator.Problem {
	if rand.Intn(2) == 0 {
		return assumptionProblem(
			"Select the assumptions needed for the Omega(n log n) worst-case lower bound on comparison sorting.",
			[]string{
				"The algorithm learns the key order only through pairwise comparisons.",
				"The n keys are distinct.",
				"The algorithm is deterministic.",
				"The algorithm sorts in place.",
				"The algorithm is stable.",
				"Every comparison takes constant time.",
			},
			[]proof.AssumptionRole{
				proof.RoleNecessary,
				proof.RoleNecessary,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleSufficient,
			},
			"The decision-tree argument needs the comparison model and distinct keys, so those two are necessary. Determinism, in-place operation and stability do not change the leaf count. Constant-time comparisons are stronger than the count needs, which makes them sufficient but unnecessary.")
	}
	return assumptionProblem(
		"Select the assumptions needed for the statement that a comparison decision tree with n! inputs has height at least ceil(log2(n!)).",
		[]string{
			"Each comparison has exactly two outcomes.",
			"Each input permutation must reach a distinct leaf.",
			"The decision tree is balanced.",
			"Every leaf has the same depth.",
			"The algorithm is stable.",
			"The keys are distinct integers.",
		},
		[]proof.AssumptionRole{
			proof.RoleNecessary,
			proof.RoleNecessary,
			proof.RoleIrrelevant,
			proof.RoleIrrelevant,
			proof.RoleIrrelevant,
			proof.RoleSufficient,
		},
		"A binary comparison has two outcomes and distinct permutations cannot share a leaf, so those two assumptions are necessary. Balance, equal leaf depth and stability are irrelevant to the counting argument. Distinct integers are stronger than distinct keys, so they are sufficient but unnecessary.")
}

func dijkstraProofProblem() generator.Problem {
	if rand.Intn(2) == 0 {
		return assumptionProblem(
			"Select the assumptions needed for Dijkstra's algorithm to return correct shortest distances from a single source.",
			[]string{
				"Every edge weight is nonnegative.",
				"Every vertex is reachable from the source.",
				"The graph is connected.",
				"All edge weights are positive integers.",
				"The graph is undirected.",
				"All edge weights are distinct.",
				"The source has at least one outgoing edge.",
			},
			[]proof.AssumptionRole{
				proof.RoleNecessary,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleSufficient,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
				proof.RoleIrrelevant,
			},
			"Nonnegative weights are the hypothesis that makes a settled distance final, so that assumption is necessary. Connectivity and reachability are not needed because unreachable vertices keep distance infinity. Positive integers are stronger than nonnegative weights, so they are sufficient but unnecessary. Undirectedness, distinct weights and an outgoing source edge are irrelevant.")
	}
	return counterexampleProblem(
		"A claim says that Dijkstra returns correct shortest distances on every directed graph with a single source, even when some edge weights are negative. Which candidate is a counterexample to that claim?",
		[]string{
			"Source s. Edges s->a weight 1, a->b weight -2, s->b weight 0.",
			"Source s. Edges s->a weight 2, a->b weight 3.",
			"Source s. Edges s->a weight 1 and b->c weight -2, with b and c unreachable from s.",
			"Source s. Edges s->a weight -1, a->b weight 2.",
		},
		[]proof.CandidateVerdict{
			{ID: "c1", HypothesesHold: true, ConclusionHolds: false},
			{ID: "c2", HypothesesHold: false, ConclusionHolds: true},
			{ID: "c3", HypothesesHold: true, ConclusionHolds: true},
			{ID: "c4", HypothesesHold: true, ConclusionHolds: true},
		},
		"The first graph is a counterexample. Dijkstra settles b with distance 0 before it settles a with distance 1, then the edge a->b would improve b to -1 after b is already settled, so the returned distance is wrong. The second graph has no negative edge. In the third graph the negative edge is unreachable, so reachable distances are correct. In the fourth graph the negative edge leaves the source and Dijkstra still relaxes it before a is settled.")
}
