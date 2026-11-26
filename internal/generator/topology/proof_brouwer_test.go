package topology

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

func brouwerProblem(t *testing.T, kp int) (generator.Problem, *proof.Envelope) {
	t.Helper()
	p := (&brouwerProofGen{}).Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
	env, err := proof.ParseEnvelope([]byte(p.Answer))
	if err != nil {
		t.Fatalf("kp%d: parse envelope: %v", kp, err)
	}
	if err := proof.ValidateEnvelope(env); err != nil {
		t.Fatalf("kp%d: validate envelope: %v", kp, err)
	}
	return p, env
}

// proofOrder returns one topological order of the required steps, or fails when
// the key is cyclic.
func proofOrder(t *testing.T, key *proof.AnswerKey) []string {
	t.Helper()
	indeg := make(map[string]int, len(key.RequiredSteps))
	adj := make(map[string][]string, len(key.RequiredSteps))
	for _, id := range key.RequiredSteps {
		indeg[id] = 0
	}
	for _, d := range key.Dependencies {
		adj[d.From] = append(adj[d.From], d.To)
		indeg[d.To]++
	}
	ready := make([]string, 0, len(key.RequiredSteps))
	for _, id := range key.RequiredSteps {
		if indeg[id] == 0 {
			ready = append(ready, id)
		}
	}
	order := make([]string, 0, len(key.RequiredSteps))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		for _, to := range adj[id] {
			indeg[to]--
			if indeg[to] == 0 {
				ready = append(ready, to)
			}
		}
	}
	if len(order) != len(key.RequiredSteps) {
		t.Fatal("key has a dependency cycle")
	}
	return order
}

func submitOrder(t *testing.T, env *proof.Envelope, order []string) proof.Result {
	t.Helper()
	sub := &proof.Submission{Version: proof.Version, Kind: proof.KindOrder, Order: order}
	return env.Grade(sub)
}

func TestBrouwerProofServesThreeAlignedVariants(t *testing.T) {
	seen := map[string]bool{}
	for kp := 1; kp <= 3; kp++ {
		p, env := brouwerProblem(t, kp)
		if p.GradingType != "proof" {
			t.Fatalf("kp%d: grading type %q", kp, p.GradingType)
		}
		if !strings.Contains(p.Question, env.Public.Prompt) {
			t.Fatalf("kp%d: question does not carry the prompt", kp)
		}
		if strings.Contains(p.Question, `"key"`) {
			t.Fatalf("kp%d: question carries a key field", kp)
		}
		wantKind := proof.KindOrder
		if kp == 1 {
			wantKind = proof.KindAssumption
		} else if kp == 2 {
			wantKind = proof.KindCounterexample
		}
		if env.Public.Kind != wantKind {
			t.Fatalf("kp%d kind = %q, want %q", kp, env.Public.Kind, wantKind)
		}
		seen[p.Question] = true
	}
	if len(seen) != 3 {
		t.Fatalf("kp1-3 produced %d distinct questions", len(seen))
	}
}

func TestBrouwerProofPublicPayloadHasNoKey(t *testing.T) {
	for kp := 1; kp <= 3; kp++ {
		_, env := brouwerProblem(t, kp)
		data, err := json.Marshal(env.Public)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), `"key"`) {
			t.Fatalf("kp%d: public payload names a key", kp)
		}
		if strings.Contains(string(data), `"required_steps"`) {
			t.Fatalf("kp%d: public payload names the required steps", kp)
		}
	}
}

func TestBrouwerProofFullOrderScoresOne(t *testing.T) {
	for _, kp := range []int{3} {
		_, env := brouwerProblem(t, kp)
		res := submitOrder(t, env, proofOrder(t, &env.Key))
		if !res.Correct || res.Score != 1 || res.Unavailable {
			t.Fatalf("kp%d: full order: %+v", kp, res)
		}
	}
}

// reverseProofOrder returns a second topological order, choosing the last
// available step each time. Every variant has independent branches, so the
// result must differ from the forward order and must still be a valid proof.
func reverseProofOrder(t *testing.T, key *proof.AnswerKey) []string {
	t.Helper()
	indeg := make(map[string]int, len(key.RequiredSteps))
	adj := make(map[string][]string, len(key.RequiredSteps))
	for _, id := range key.RequiredSteps {
		indeg[id] = 0
	}
	for _, d := range key.Dependencies {
		adj[d.From] = append(adj[d.From], d.To)
		indeg[d.To]++
	}
	ready := make([]string, 0)
	for _, id := range key.RequiredSteps {
		if indeg[id] == 0 {
			ready = append(ready, id)
		}
	}
	order := make([]string, 0, len(key.RequiredSteps))
	for len(ready) > 0 {
		id := ready[len(ready)-1]
		ready = ready[:len(ready)-1]
		order = append(order, id)
		for _, to := range adj[id] {
			indeg[to]--
			if indeg[to] == 0 {
				ready = append(ready, to)
			}
		}
	}
	if len(order) != len(key.RequiredSteps) {
		t.Fatal("key has a dependency cycle")
	}
	return order
}

// Every dependency graph is a logical-necessity graph, not a narrative, so
// each variant has more than one valid order and all of them earn full credit.
func TestBrouwerProofAlternativeTopologicalOrderIsFullCredit(t *testing.T) {
	for _, kp := range []int{3} {
		_, env := brouwerProblem(t, kp)
		firstOrder := proofOrder(t, &env.Key)
		alternative := reverseProofOrder(t, &env.Key)
		if strings.Join(firstOrder, ",") == strings.Join(alternative, ",") {
			t.Fatalf("kp%d: the independent branches did not yield a second topological order", kp)
		}
		if res := submitOrder(t, env, firstOrder); !res.Correct || res.Score != 1 || res.Unavailable {
			t.Fatalf("kp%d first order: %+v", kp, res)
		}
		if res := submitOrder(t, env, alternative); !res.Correct || res.Score != 1 || res.Unavailable {
			t.Fatalf("kp%d alternative order: %+v", kp, res)
		}
	}
}

// canonicalID finds the display id of a step by canonical index. The generator
// shuffles the display order, so a test cannot assume the id is sN.
func canonicalID(t *testing.T, env *proof.Envelope, kp, index int) string {
	t.Helper()
	statement := brouwerVariants[kp-1].steps[index]
	for _, step := range env.Public.Steps {
		if step.Statement == statement {
			return step.ID
		}
	}
	t.Fatalf("kp%d: canonical step %d is missing from the payload", kp, index)
	return ""
}

func edgeSet(deps []proof.Dependency) map[string]bool {
	set := make(map[string]bool, len(deps))
	for _, d := range deps {
		set[d.From+"->"+d.To] = true
	}
	return set
}

// The exact edge set is a contract: the score fixtures below and the claim that
// every topological order is a valid proof both depend on it.
func TestBrouwerProofDependencyGraphsAreExact(t *testing.T) {
	want := map[int][][2]int{
		1: {
			{0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5},
			{0, 6}, {1, 6}, {2, 6}, {3, 6}, {4, 6}, {5, 6},
		},
		3: {
			{0, 1},
			{1, 2}, {1, 3},
			{2, 4}, {3, 4},
			{4, 5}, {4, 6}, {4, 7},
			{5, 8}, {6, 8}, {7, 8},
			{8, 9},
		},
	}
	for _, kp := range []int{3} {
		_, env := brouwerProblem(t, kp)
		if len(env.Key.RequiredSteps) != len(brouwerVariants[kp-1].steps) {
			t.Fatalf("kp%d: %d required steps, want %d", kp, len(env.Key.RequiredSteps), len(brouwerVariants[kp-1].steps))
		}
		if got := len(env.Key.Dependencies); got != len(want[kp]) {
			t.Fatalf("kp%d: %d dependencies, want %d", kp, got, len(want[kp]))
		}
		got := edgeSet(env.Key.Dependencies)
		for _, edge := range want[kp] {
			from := canonicalID(t, env, kp, edge[0])
			to := canonicalID(t, env, kp, edge[1])
			if !got[from+"->"+to] {
				t.Fatalf("kp%d: missing dependency %d -> %d", kp, edge[0], edge[1])
			}
		}
	}
}

// A theorem-last order is not a proof. The counterexamples are measured
// against the theorem statement, so that edge is part of the assessment rather
// than a narration preference.
func enumerateOrders(t *testing.T, key *proof.AnswerKey) [][]string {
	t.Helper()
	indeg := make(map[string]int, len(key.RequiredSteps))
	adj := make(map[string][]string, len(key.RequiredSteps))
	for _, id := range key.RequiredSteps {
		indeg[id] = 0
	}
	for _, d := range key.Dependencies {
		adj[d.From] = append(adj[d.From], d.To)
		indeg[d.To]++
	}
	var out [][]string
	order := make([]string, 0, len(key.RequiredSteps))
	var walk func()
	walk = func() {
		if len(order) == len(key.RequiredSteps) {
			cp := append([]string(nil), order...)
			out = append(out, cp)
			return
		}
		for _, id := range key.RequiredSteps {
			if indeg[id] != 0 {
				continue
			}
			indeg[id] = -1
			order = append(order, id)
			for _, to := range adj[id] {
				indeg[to]--
			}
			walk()
			for _, to := range adj[id] {
				indeg[to]++
			}
			order = order[:len(order)-1]
			indeg[id] = 0
		}
	}
	walk()
	return out
}

func TestBrouwerProofEveryTopologicalOrderScoresFullCredit(t *testing.T) {
	for _, kp := range []int{3} {
		_, env := brouwerProblem(t, kp)
		orders := enumerateOrders(t, &env.Key)
		if len(orders) == 0 {
			t.Fatalf("kp%d: no topological order", kp)
		}
		for i, order := range orders {
			res := submitOrder(t, env, order)
			if !res.Correct || res.Score != 1 || res.Unavailable {
				t.Fatalf("kp%d order %d: %+v", kp, i, res)
			}
		}
	}
}

// Exact score fixtures pin the arithmetic to concrete failures. A change to the
// scoring contract must change one of these numbers deliberately.
func TestBrouwerProofScoreFixtures(t *testing.T) {
	// Remove the concluding step from each variant. Selection and order lose
	// one item each, and every edge into the removed step disappears.
	for _, tc := range []struct {
		kp      int
		omit    int
		want    float64
		wantMsg string
	}{
		{kp: 3, omit: 9, want: 0.91, wantMsg: "Still missing:"},
	} {
		_, env := brouwerProblem(t, tc.kp)
		omitted := canonicalID(t, env, tc.kp, tc.omit)
		order := proofOrder(t, &env.Key)
		filtered := make([]string, 0, len(order)-1)
		for _, id := range order {
			if id != omitted {
				filtered = append(filtered, id)
			}
		}
		res := submitOrder(t, env, filtered)
		if res.Correct || res.Unavailable {
			t.Fatalf("kp%d: missing-step fixture: %+v", tc.kp, res)
		}
		if res.Score != tc.want {
			t.Fatalf("kp%d: missing-step score %v, want %v", tc.kp, res.Score, tc.want)
		}
		if !strings.Contains(res.Feedback, tc.wantMsg) {
			t.Fatalf("kp%d: feedback does not name what is missing: %q", tc.kp, res.Feedback)
		}
		if !strings.Contains(res.Feedback, "Partial credit does not count toward mastery") {
			t.Fatalf("kp%d: feedback does not explain partial credit: %q", tc.kp, res.Feedback)
		}
		if !strings.Contains(res.Feedback, "could not be checked because a step was missing") {
			t.Fatalf("kp%d: feedback does not say the order denominator shrank: %q", tc.kp, res.Feedback)
		}
	}
}

func TestBrouwerProofDependencyViolationScoresPartialCredit(t *testing.T) {
	_, env := brouwerProblem(t, 3)
	order := proofOrder(t, &env.Key)

	pos := map[string]int{}
	for i, id := range order {
		pos[id] = i
	}
	violated := make([]string, len(order))
	copy(violated, order)
	swapped := false
	for _, d := range env.Key.Dependencies {
		if pos[d.From]+1 == pos[d.To] {
			violated[pos[d.From]], violated[pos[d.To]] = violated[pos[d.To]], violated[pos[d.From]]
			swapped = true
			break
		}
	}
	if !swapped {
		t.Fatal("no adjacent dependency to violate")
	}

	respected := 0
	violatedPos := map[string]int{}
	for i, id := range violated {
		violatedPos[id] = i
	}
	for _, d := range env.Key.Dependencies {
		if violatedPos[d.From] < violatedPos[d.To] {
			respected++
		}
	}
	want := float64(40+60*respected/len(env.Key.Dependencies)) / 100.0
	res := submitOrder(t, env, violated)
	if res.Correct || res.Unavailable {
		t.Fatalf("dependency violation: %+v", res)
	}
	if res.Score != want {
		t.Fatalf("dependency violation score %v, want %v", res.Score, want)
	}
	if !strings.Contains(res.Feedback, "dependencies respected") {
		t.Fatalf("feedback does not name the dependencies: %q", res.Feedback)
	}
}

func TestBrouwerProofUnknownAndDuplicateIDsScoreZero(t *testing.T) {
	_, env := brouwerProblem(t, 3)
	order := proofOrder(t, &env.Key)

	unknown := append(append([]string{}, order...), "nope")
	if res := submitOrder(t, env, unknown); res.Correct || res.Score != 0 || res.Unavailable {
		t.Fatalf("unknown id: %+v", res)
	}
	duplicate := append(append([]string{}, order...), order[0])
	if res := submitOrder(t, env, duplicate); res.Correct || res.Score != 0 || res.Unavailable {
		t.Fatalf("duplicate id: %+v", res)
	}
}

func TestBrouwerProofDistractorCostsTheMisplacedPenalty(t *testing.T) {
	_, env := brouwerProblem(t, 3)
	order := append(proofOrder(t, &env.Key), env.Key.Distractors[0])
	res := submitOrder(t, env, order)
	if res.Correct || res.Unavailable {
		t.Fatalf("distractor submission: %+v", res)
	}
	if res.Score != 0.9 {
		t.Fatalf("distractor score %v, want 0.9", res.Score)
	}
	if !strings.Contains(res.Feedback, "not needed") {
		t.Fatalf("feedback does not name the distractor: %q", res.Feedback)
	}
}

// The variety floor ratchet records 29 distinct questions for topo.brouwer, and
// the practice bank samples with no KPOrdinal, so the fallback must spread over
// the three variants and their shuffles.
func TestBrouwerProofMeetsTheVarietyFloor(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		p := (&brouwerProofGen{}).Generate(generator.GeneratorContext{Difficulty: 0.5})
		seen[p.Question] = true
	}
	if len(seen) < 29 {
		t.Fatalf("only %d distinct questions in 60 draws, want at least 29", len(seen))
	}
}

func submitCandidate(t *testing.T, env *proof.Envelope, id string) proof.Result {
	t.Helper()
	return env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindCounterexample, CandidateID: id})
}

func TestBrouwerCounterexampleSelectionGradesTheViolatingExample(t *testing.T) {
	_, env := brouwerProblem(t, 2)
	if env.Public.Kind != proof.KindCounterexample || len(env.Public.Candidates) < 4 {
		t.Fatalf("kp2 is not a counterexample item: %+v", env.Public)
	}
	valid := 0
	for _, v := range env.Key.Verdicts {
		res := submitCandidate(t, env, v.ID)
		if v.HypothesesHold && !v.ConclusionHolds {
			valid++
			if !res.Correct || res.Score != 1 || res.Unavailable {
				t.Fatalf("valid counterexample %s scored %+v", v.ID, res)
			}
		} else if res.Correct || res.Score != 0 || res.Unavailable {
			t.Fatalf("invalid candidate %s scored %+v", v.ID, res)
		}
	}
	if valid != 1 {
		t.Fatalf("got %d valid counterexamples, want exactly the standard open-disk map", valid)
	}
}

func TestBrouwerCounterexampleRejectsUnknownAndEmptySubmissions(t *testing.T) {
	_, env := brouwerProblem(t, 2)
	if res := submitCandidate(t, env, "nope"); res.Correct || res.Score != 0 || res.Unavailable {
		t.Fatalf("unknown candidate: %+v", res)
	}
	if res := submitCandidate(t, env, ""); res.Correct || res.Score != 0 || res.Unavailable {
		t.Fatalf("empty candidate: %+v", res)
	}
}

func submitAssumption(t *testing.T, env *proof.Envelope, ids []string) proof.Result {
	t.Helper()
	return env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindAssumption, Selected: ids})
}

func TestBrouwerAssumptionRolesGradeLogicalNecessity(t *testing.T) {
	_, env := brouwerProblem(t, 1)
	if env.Public.Kind != proof.KindAssumption {
		t.Fatalf("kp1 is not an assumption item: %+v", env.Public)
	}
	var necessary, sufficient, irrelevant []string
	for _, r := range env.Key.AssumptionRoles {
		switch r.Role {
		case proof.RoleNecessary:
			necessary = append(necessary, r.ID)
		case proof.RoleSufficient:
			sufficient = append(sufficient, r.ID)
		case proof.RoleIrrelevant:
			irrelevant = append(irrelevant, r.ID)
		}
	}
	if len(necessary) != 5 || len(sufficient) != 2 || len(irrelevant) != 3 {
		t.Fatalf("unexpected role counts: necessary=%d sufficient=%d irrelevant=%d", len(necessary), len(sufficient), len(irrelevant))
	}

	full := submitAssumption(t, env, append(append([]string{}, necessary...), sufficient...))
	if full.Correct || full.Score != 0.90 || full.Unavailable {
		t.Fatalf("sufficient but unnecessary selections should be near miss, got %+v", full)
	}
	if !strings.Contains(full.Feedback, "stronger than needed") {
		t.Fatalf("feedback does not name the sufficient assumptions: %q", full.Feedback)
	}

	withIrrelevant := submitAssumption(t, env, append(append([]string{}, necessary...), irrelevant[0]))
	if withIrrelevant.Score != 0.90 || !strings.Contains(withIrrelevant.Feedback, "Irrelevant") {
		t.Fatalf("irrelevant selection should cost ten points and be named: %+v", withIrrelevant)
	}

	missing := submitAssumption(t, env, necessary[:4])
	if missing.Score != 0.50 || !strings.Contains(missing.Feedback, "Missing necessary") {
		t.Fatalf("missing necessary assumption should cap at 50 and be named: %+v", missing)
	}
}

func TestBrouwerAssumptionFeedbackNeverShowsNegativeCredit(t *testing.T) {
	_, env := brouwerProblem(t, 1)
	var sufficient string
	for _, r := range env.Key.AssumptionRoles {
		if r.Role == proof.RoleSufficient {
			sufficient = r.ID
			break
		}
	}
	if sufficient == "" {
		t.Fatal("assumption item has no sufficient role to probe")
	}
	res := submitAssumption(t, env, []string{sufficient})
	if res.Score != 0 || res.Correct {
		t.Fatalf("sufficient-only submission: %+v", res)
	}
	if strings.Contains(res.Feedback, "You earned -") || !strings.Contains(res.Feedback, "You earned 0 of 100") {
		t.Fatalf("feedback reports negative credit: %q", res.Feedback)
	}
}

// A proof concept can carry all three assessment kinds. The ordinal selects one
// kind deterministically, and the unqualified practice feed must not collapse
// onto a single kind across repeated sessions.
func TestBrouwerProofFeedsEveryAssessmentKind(t *testing.T) {
	want := map[int]proof.Kind{
		1: proof.KindAssumption,
		2: proof.KindCounterexample,
		3: proof.KindOrder,
	}
	for kp, kind := range want {
		_, env := brouwerProblem(t, kp)
		if env.Public.Kind != kind {
			t.Fatalf("kp%d kind = %q, want %q", kp, env.Public.Kind, kind)
		}
	}

	counts := map[proof.Kind]int{}
	for i := 0; i < 300; i++ {
		p := (&brouwerProofGen{}).Generate(generator.GeneratorContext{Difficulty: 0.5})
		env, err := proof.ParseEnvelope([]byte(p.Answer))
		if err != nil {
			t.Fatalf("draw %d: %v", i, err)
		}
		counts[env.Public.Kind]++
	}
	for _, kind := range []proof.Kind{proof.KindAssumption, proof.KindCounterexample, proof.KindOrder} {
		if counts[kind] < 50 {
			t.Fatalf("kind %q appeared %d times in 300 draws; distribution collapsed: %v", kind, counts[kind], counts)
		}
	}
}
