package probability

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

// bayesConjugateCounterexample serves the posterior-mean knowledge point as a
// counterexample item on a concept whose default grading type remains numeric.
// The item declares its own proof type, so the durable per-item override is
// exercised rather than the concept fallback.
func bayesConjugateCounterexample() generator.Problem {
	candidates := []string{
		"Beta(2,3), 1 success and 1 failure (n = 2)",
		"Beta(2,3), 6 successes and 4 failures (n = 10)",
		"Beta(1,1), 0 successes and 1 failure (n = 1)",
		"Beta(5,5), 1 success and 0 failures (n = 1)",
		"Beta(2,3), 0 successes and 0 failures (n = 0)",
	}
	// The claim is: for a Beta(a,b) prior, a nonempty sample, and a sample
	// proportion different from the prior mean, the posterior mean is closer
	// to the sample proportion than the prior mean is exactly when n > a+b.
	// The first, third and fourth rows have n <= a+b and are closer, so each
	// is a counterexample. The second has n > a+b and is closer, so it
	// satisfies the claim. The fifth has an empty sample, so the hypothesis
	// fails. The equal-means case is excluded because all three means coincide
	// and "closer" is not strict.
	verdicts := [][2]bool{
		{true, false},
		{true, true},
		{true, false},
		{true, false},
		{false, false},
	}
	order := make([]int, len(candidates))
	for i := range order {
		order[i] = i
	}
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	public := make([]proof.Candidate, 0, len(order))
	key := make([]proof.CandidateVerdict, 0, len(order))
	lines := make([]string, 0, len(order))
	for pos, canonical := range order {
		id := fmt.Sprintf("c%d", pos+1)
		public = append(public, proof.Candidate{ID: id, Statement: candidates[canonical]})
		key = append(key, proof.CandidateVerdict{ID: id, HypothesesHold: verdicts[canonical][0], ConclusionHolds: verdicts[canonical][1]})
		lines = append(lines, fmt.Sprintf("%d. %s", pos+1, candidates[canonical]))
	}

	prompt := "Claim: for a Beta(a,b) prior, a nonempty sample of size n, and a sample proportion different from the prior mean, the posterior mean is closer to the sample proportion than the prior mean is if and only if n > a+b. Which configuration is a counterexample?"
	env := proof.Envelope{
		Version: proof.Version,
		Public:  proof.PublicItem{Version: proof.Version, Kind: proof.KindCounterexample, Prompt: prompt, Candidates: public},
		Key:     proof.AnswerKey{Version: proof.Version, Kind: proof.KindCounterexample, Verdicts: key},
	}
	data, err := json.Marshal(env)
	if err != nil {
		return generator.Problem{Question: prompt, Explanation: "The posterior mean is a weighted average of the prior mean and the sample proportion.", GradingType: "proof"}
	}
	return generator.Problem{
		Question:    prompt + "\n\n" + strings.Join(lines, "\n"),
		Answer:      string(data),
		Explanation: "The posterior mean places weight n/(a+b+n) on the sample proportion and (a+b)/(a+b+n) on the prior mean. For every nonempty sample that weight on the sample is positive; when the sample proportion differs from the prior mean, the posterior mean lies strictly between them and is therefore closer, regardless of whether n exceeds a+b. The second configuration satisfies the claim; the first, third and fourth violate it with n <= a+b; the fifth has an empty sample.",
		GradingType: "proof",
	}
}
