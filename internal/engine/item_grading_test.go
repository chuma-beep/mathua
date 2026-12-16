package engine

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
	"github.com/chuma-beep/mathua/internal/storage"
)

func proofTestEnvelope(t *testing.T) string {
	t.Helper()
	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindOrder,
			Prompt:  "Order these steps into a proof.",
			Steps: []proof.Step{
				{ID: "s1", Statement: "Assume n is even."},
				{ID: "s2", Statement: "Write n = 2k."},
				{ID: "s3", Statement: "Every integer is prime."},
			},
		},
		Key: proof.AnswerKey{
			Version:       proof.Version,
			Kind:          proof.KindOrder,
			RequiredSteps: []string{"s1", "s2"},
			Dependencies:  []proof.Dependency{{From: "s1", To: "s2"}},
			Distractors:   []string{"s3"},
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func proofTestSubmission(t *testing.T, order ...string) string {
	t.Helper()
	data, err := json.Marshal(proof.Submission{Version: proof.Version, Kind: proof.KindOrder, Order: order})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A concept declared numeric can still serve one proof item, because the item's
// own grading type wins. Without this, a pilot proof item inside an existing
// concept would be graded by the numeric grader and always miss.
func TestGradeAnswerForItemResolvesTheItemTypeFirst(t *testing.T) {
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "n", Label: "N", Domain: "arithmetic", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	e := New(store, dag, generator.NewRegistry(), nil, nil)
	t.Cleanup(e.Close)

	key := proofTestEnvelope(t)
	full := e.GradeAnswerForItem("n", "proof", key, proofTestSubmission(t, "s1", "s2"))
	if !full.Correct || full.Score != 1 || full.Unavailable {
		t.Fatalf("proof item on a numeric concept: %+v", full)
	}
	partial := e.GradeAnswerForItem("n", "proof", key, proofTestSubmission(t, "s2", "s1"))
	if partial.Correct || partial.Score != 0.4 || partial.Unavailable {
		t.Fatalf("partial proof credit: %+v", partial)
	}
	invalid := e.GradeAnswerForItem("n", "proof", key, `{not json`)
	if invalid.Correct || invalid.Unavailable || invalid.Score != 0 {
		t.Fatalf("invalid submission must be a zero attempt: %+v", invalid)
	}
	brokenKey := e.GradeAnswerForItem("n", "proof", `{"v":1}`, proofTestSubmission(t, "s1"))
	if !brokenKey.Unavailable || brokenKey.Correct {
		t.Fatalf("broken key must be unavailable: %+v", brokenKey)
	}

	// The envelope identifies itself, so even a caller that forgets the item
	// type cannot have a correct proof graded as a numeric miss.
	selfIdentified := e.GradeAnswerForItem("n", "", key, proofTestSubmission(t, "s1", "s2"))
	if !selfIdentified.Correct || selfIdentified.Unavailable {
		t.Fatalf("envelope without an item type: %+v", selfIdentified)
	}

	// For an ordinary answer the item type is what decides: numeric accepts the
	// documented long-decimal leniency, exact refuses a rounded decimal. Same
	// concept, same answer, different declared kind.
	if got := e.GradeAnswerForItem("n", "", "1/3", "0.3333333333"); !got.Correct {
		t.Fatalf("numeric item type: %+v", got)
	}
	if got := e.GradeAnswerForItem("n", "exact", "1/3", "0.3333333333"); got.Correct || got.Unavailable {
		t.Fatalf("exact item type on a numeric concept: %+v", got)
	}
}

// A served problem can declare proof while its concept stays numeric. The
// question-aware entry point must keep the item type, otherwise a broken key
// on that item falls through the numeric router and becomes a learner miss.
func TestGradeAnswerForItemQuestionKeepsTheItemType(t *testing.T) {
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "n", Label: "N", Domain: "arithmetic", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	e := New(store, dag, generator.NewRegistry(), nil, nil)
	t.Cleanup(e.Close)

	key := proofTestEnvelope(t)
	answer := proofTestSubmission(t, "s1", "s2")
	full := e.GradeAnswerForItemQuestion("n", "proof", "Arrange the steps.", key, answer)
	if !full.Correct || full.Score != 1 || full.Unavailable {
		t.Fatalf("valid proof item on a numeric concept: %+v", full)
	}
	for _, broken := range []string{"", `{"v":1}`, `{not json`} {
		got := e.GradeAnswerForItemQuestion("n", "proof", "Arrange the steps.", broken, answer)
		if !got.Unavailable || got.Correct {
			t.Fatalf("broken proof key %q must be unavailable, got %+v", broken, got)
		}
	}
}

// With no item type the concept's type still applies, exactly as before Stage 3.
func TestGradeAnswerKeepsTheConceptFallback(t *testing.T) {
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "e", Label: "E", Domain: "arithmetic", GradingType: "exact", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	e := New(store, dag, generator.NewRegistry(), nil, nil)
	t.Cleanup(e.Close)

	if got := e.GradeAnswer("e", "2/3", "4/6"); !got.Correct {
		t.Fatalf("concept-level exact fallback: %+v", got)
	}
	if got := e.GradeAnswerForItem("e", "", "2/3", "0.666"); got.Correct || got.Unavailable {
		t.Fatalf("concept-level exact fallback accepted a rounded decimal: %+v", got)
	}
}

// proofItemGen serves one structured proof item and nothing else, the way a
// Stage 4 pilot concept would: the concept itself stays numeric, so the item's
// own grading type is the only thing that routes it to the proof grader.
type proofItemGen struct{ envelope string }

func (g *proofItemGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return generator.Problem{
		Question:    "Order these steps into a proof.",
		Answer:      g.envelope,
		Explanation: "Assume n is even, then write n = 2k.",
		GradingType: "proof",
	}
}

func proofEngine(t *testing.T) *Engine {
	t.Helper()
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "p", Label: "P", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	if err := reg.Register("p", &proofItemGen{envelope: proofTestEnvelope(t)}); err != nil {
		t.Fatal(err)
	}
	e := New(store, dag, reg, nil, nil)
	t.Cleanup(e.Close)
	return e
}

// The mixed-type session is the case the durable column exists for: a numeric
// concept can serve one proof item, and a process that restarts between serving
// and answering must grade the question the learner saw, not the concept's
// default grader. The item type is checked on the row and after rehydration,
// because a test that only submits a valid envelope cannot tell the explicit
// type from the envelope's self-identification backstop.
func TestItemGradingTypeSurvivesRehydrationOnAMixedSession(t *testing.T) {
	e := proofEngine(t)
	st, sessionID, attemptID := proofSession(t, e, "mixed-session")

	rec, err := e.repo.GetActiveSession(sessionID)
	if err != nil {
		t.Fatalf("read active session: %v", err)
	}
	if rec == nil || rec.ItemGradingType != "proof" {
		t.Fatalf("persisted item grading type = %+v, want proof", rec)
	}
	q, err := e.GetCurrentQuestion(sessionID, st.ID)
	if err != nil {
		t.Fatalf("current question: %v", err)
	}
	if q == nil || q.GradingType != "proof" {
		t.Fatalf("served question grading type = %+v, want proof", q)
	}

	// A second engine over the same store is a restarted process: it holds no
	// in-memory session and only the persisted row can tell it how to grade.
	restarted := New(e.repo.(*storage.SQLiteStore), e.dag, e.registry, nil, nil)
	t.Cleanup(restarted.Close)
	resumed, err := restarted.GetCurrentQuestion(sessionID, st.ID)
	if err != nil {
		t.Fatalf("rehydrated current question: %v", err)
	}
	if resumed == nil || resumed.GradingType != "proof" {
		t.Fatalf("rehydrated grading type = %+v, want proof", resumed)
	}
	if resumed.Proof == nil || len(resumed.Proof.Steps) != 3 {
		t.Fatalf("rehydrated question lost its public proof payload: %+v", resumed)
	}

	res, err := restarted.SubmitAnswer(sessionID, st.ID, attemptID, proofTestSubmission(t, "s1", "s2"), 5.0)
	if err != nil {
		t.Fatalf("grade rehydrated mixed session: %v", err)
	}
	if !res.Correct || res.Ungraded || res.Score != 1 {
		t.Fatalf("rehydrated mixed session did not grade as a proof: %+v", res)
	}
	if res.ExpectedAnswer != "" {
		t.Fatalf("rehydrated response leaked the envelope: %q", res.ExpectedAnswer)
	}
}

// An ordinary generator that declares no item type must behave exactly as it
// did before the column: the row stores the empty fallback and the served
// question still reports the concept's numeric type.
func TestOrdinaryNumericSessionKeepsTheConceptFallback(t *testing.T) {
	e := testEngine(t)
	st, err := e.CreateStudent("ordinary-numeric")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := e.repo.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	q, err := e.NextQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatalf("next question: %v", err)
	}
	if q == nil || q.GradingType != "numeric" || q.Proof != nil {
		t.Fatalf("ordinary numeric question = %+v", q)
	}
	rec, err := e.repo.GetActiveSession(sess.ID)
	if err != nil {
		t.Fatalf("read active session: %v", err)
	}
	if rec == nil || rec.ItemGradingType != "" {
		t.Fatalf("ordinary numeric session persisted an item type: %+v", rec)
	}

	restarted := New(e.repo.(*storage.SQLiteStore), e.dag, e.registry, nil, nil)
	t.Cleanup(restarted.Close)
	again, err := restarted.GetCurrentQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatalf("rehydrated current question: %v", err)
	}
	if again == nil || again.GradingType != "numeric" {
		t.Fatalf("rehydrated ordinary question = %+v, want numeric", again)
	}
	res, err := restarted.SubmitAnswer(sess.ID, st.ID, q.AttemptID, "42", 3.0)
	if err != nil {
		t.Fatalf("grade ordinary numeric answer: %v", err)
	}
	if !res.Correct || res.Ungraded {
		t.Fatalf("ordinary numeric answer did not grade: %+v", res)
	}
}

// The envelope holds the private key, so no response may echo it. The learner
// already has the public payload that was served with the question.
func TestProofAnswerIsNeverRevealedToTheClient(t *testing.T) {
	e := proofEngine(t)
	st, err := e.CreateStudent("proof-learner")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := e.repo.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	q, err := e.NextQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.SubmitAnswer(sess.ID, st.ID, q.AttemptID, proofTestSubmission(t, "s1", "s2"), 5.0)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Correct {
		t.Fatalf("full proof order missed: %+v", res)
	}
	if res.ExpectedAnswer != "" {
		t.Fatalf("answer response leaked the proof envelope: %q", res.ExpectedAnswer)
	}
}

// Partial proof credit is feedback, never mastery evidence: a 0.4 order is a
// miss, so it resets the streak exactly as a wrong numeric answer would.
func TestProofPartialCreditDoesNotCountAsMastery(t *testing.T) {
	e := proofEngine(t)
	st, err := e.CreateStudent("proof-partial")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := e.repo.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	q, err := e.NextQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.SubmitAnswer(sess.ID, st.ID, q.AttemptID, proofTestSubmission(t, "s2", "s1"), 5.0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Correct {
		t.Fatalf("a reversed order was credited as a proof: %+v", res)
	}
	if res.Streak != 0 {
		t.Fatalf("partial proof credit advanced mastery: streak %d", res.Streak)
	}
	if res.ExpectedAnswer != "" {
		t.Fatalf("answer response leaked the proof envelope: %q", res.ExpectedAnswer)
	}
}

func TestRedactExpectedAnswerLeavesOrdinaryAnswersAlone(t *testing.T) {
	envelope := proofTestEnvelope(t)
	upperEnvelope := strings.ReplaceAll(strings.ReplaceAll(envelope, `"public"`, `"Public"`), `"key"`, `"Key"`)
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"integer", "42", "42"},
		{"fraction", "2/3", "2/3"},
		{"decimal", "0.6", "0.6"},
		{"empty", "", ""},
		{"brace but not an envelope", `{"v":1}`, `{"v":1}`},
		{"malformed json", `{not json`, `{not json`},
		{"proof envelope", envelope, ""},
		{"proof envelope with whitespace", "  " + envelope + "\n", ""},
		{"field names in another case", upperEnvelope, ""},
		{"public payload without a key", `{"v":1,"public":{"v":1,"kind":"proof_order"}}`, ""},
		{"bare assumption key", `{"v":1,"kind":"assumption","assumption_roles":[{"id":"a1","role":"necessary"}]}`, ""},
	}
	for _, c := range cases {
		if got := RedactExpectedAnswer(c.in); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// The anchor-based study path never receives a Problem, so it has no item type
// to pass. The envelope identifies itself and the engine routes it to the proof
// grader anyway: grading a correct proof numerically would be a learner miss
// caused by an authoring omission.
func TestStudyAnswerPathGradesAProofEnvelopeAsProof(t *testing.T) {
	e := proofEngine(t)
	st, err := e.CreateStudent("proof-anchor")
	if err != nil {
		t.Fatal(err)
	}
	const question = "Order these steps into a proof."
	e.SetStudyAnchorBatch(st.ID, "p", map[string]Anchor{
		question: {Answer: proofTestEnvelope(t), Explanation: "Assume n is even, then write n = 2k."},
	})

	hit, err := e.SubmitStudyAnswerWithSubmission(st.ID, "p", proofTestSubmission(t, "s1", "s2"), 5.0, question, "proof-study-hit")
	if err != nil {
		t.Fatal(err)
	}
	if !hit.Correct {
		t.Fatalf("study path graded a correct proof as a miss: %+v", hit)
	}
	if hit.ExpectedAnswer != "" {
		t.Fatalf("study response leaked the proof envelope: %q", hit.ExpectedAnswer)
	}

	miss, err := e.SubmitStudyAnswerWithSubmission(st.ID, "p", proofTestSubmission(t, "s2", "s1"), 5.0, question, "proof-study-miss")
	if err != nil {
		t.Fatal(err)
	}
	if miss.Correct || miss.Streak != 0 {
		t.Fatalf("a partial proof became mastery evidence: %+v", miss)
	}
}

// A proof key that cannot be read leaves the answer ungraded, and the wire body
// must say so. LearnStepper already keeps the answer and offers a retry on
// `ungraded`; dropping the field turned a server fault into a learner miss.
func TestStudyResponseCarriesUngraded(t *testing.T) {
	body := studyAnswerResponseJSON(&AnswerResult{Ungraded: true, Feedback: "Grading service error"})
	if !strings.Contains(body, `"ungraded":true`) {
		t.Fatalf("ungraded missing from study response: %s", body)
	}
}

func TestCounterexampleSelectionGradesThroughTheItemType(t *testing.T) {
	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindCounterexample,
			Prompt:  "Choose a counterexample.",
			Candidates: []proof.Candidate{
				{ID: "c1", Statement: "A map with no fixed point that still satisfies the hypotheses."},
				{ID: "c2", Statement: "A map whose conclusion holds."},
			},
		},
		Key: proof.AnswerKey{
			Version: proof.Version,
			Kind:    proof.KindCounterexample,
			Verdicts: []proof.CandidateVerdict{
				{ID: "c1", HypothesesHold: true, ConclusionHolds: false},
				{ID: "c2", HypothesesHold: true, ConclusionHolds: true},
			},
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	e := proofEngine(t)
	valid := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1,"kind":"counterexample","candidate_id":"c1"}`)
	if !valid.Correct || valid.Score != 1 || valid.Unavailable {
		t.Fatalf("valid counterexample: %+v", valid)
	}
	invalid := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1,"kind":"counterexample","candidate_id":"c2"}`)
	if invalid.Correct || invalid.Score != 0 || invalid.Unavailable {
		t.Fatalf("invalid counterexample: %+v", invalid)
	}
	malformed := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1}`)
	if malformed.Correct || malformed.Score != 0 || malformed.Unavailable {
		t.Fatalf("malformed submission: %+v", malformed)
	}
}

func TestAssumptionRolesGradeLogicalRoleNotVocabulary(t *testing.T) {
	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindAssumption,
			Prompt:  "Select the necessary assumptions.",
			Assumptions: []proof.Assumption{
				{ID: "a1", Statement: "The map is continuous."},
				{ID: "a2", Statement: "The map is a contraction."},
				{ID: "a3", Statement: "The map is injective."},
			},
		},
		Key: proof.AnswerKey{
			Version: proof.Version,
			Kind:    proof.KindAssumption,
			AssumptionRoles: []proof.AssumptionVerdict{
				{ID: "a1", Role: proof.RoleNecessary},
				{ID: "a2", Role: proof.RoleSufficient},
				{ID: "a3", Role: proof.RoleIrrelevant},
			},
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	e := proofEngine(t)
	full := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1,"kind":"assumption","selected":["a1"]}`)
	if !full.Correct || full.Score != 1 || full.Unavailable {
		t.Fatalf("necessary assumption: %+v", full)
	}
	overstrong := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1,"kind":"assumption","selected":["a1","a2"]}`)
	if overstrong.Correct || overstrong.Score != 0.95 || !strings.Contains(overstrong.Feedback, "stronger than needed") {
		t.Fatalf("sufficient but unnecessary: %+v", overstrong)
	}
	irrelevant := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1,"kind":"assumption","selected":["a1","a3"]}`)
	if irrelevant.Correct || irrelevant.Score != 0.90 || !strings.Contains(irrelevant.Feedback, "Irrelevant") {
		t.Fatalf("irrelevant assumption: %+v", irrelevant)
	}
	malformed := e.GradeAnswerForItem("p", "proof", string(data), `{"v":1}`)
	if malformed.Correct || malformed.Score != 0 || malformed.Unavailable {
		t.Fatalf("malformed assumption submission: %+v", malformed)
	}
}

func TestDontKnowBypassesUnavailableProofGrader(t *testing.T) {
	e := proofEngine(t)
	st, err := e.CreateStudent("proof-dont-know")
	if err != nil {
		t.Fatal(err)
	}
	const brokenEnvelope = `{"v":1,"public":{"v":1,"kind":"proof_order"}}`
	diff := 0.5

	quizRes, err := e.SubmitQuizDontKnow(st.ID, "p", brokenEnvelope, 0.5, "Order these steps.", &diff)
	if err != nil {
		t.Fatalf("SubmitQuizDontKnow: %v", err)
	}
	if quizRes.Ungraded || quizRes.Correct || quizRes.XP != 0 {
		t.Fatalf("SubmitQuizDontKnow = %+v, want graded miss with 0 XP", quizRes)
	}

	timedRes, err := e.SubmitTimedQuizDontKnow(st.ID, "p", brokenEnvelope, 0.5, "Order these steps.", &diff, "sub-proof-dk")
	if err != nil {
		t.Fatalf("SubmitTimedQuizDontKnow: %v", err)
	}
	if timedRes.Ungraded || timedRes.Correct || timedRes.XP != 0 {
		t.Fatalf("SubmitTimedQuizDontKnow = %+v, want graded miss with 0 XP", timedRes)
	}
}
