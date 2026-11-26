package engine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The Stage 4 pilot needs the session lifecycle, not only the generator:
// a proof must survive a reload of the process, accept any valid topological
// order, price a dependency violation the way the contract says and refuse a
// malformed submission. The item grading type is persisted with the active
// session; this test keeps the separate envelope backstop covered.

// proofForkEnvelope is a proof whose middle two steps commute. Two different
// sequences are valid proofs of it, which is what a real proof looks like and
// what a positional grader would wrongly mark as one right and one wrong.
func proofForkEnvelope(t *testing.T) string {
	t.Helper()
	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindOrder,
			Prompt:  "Order these steps into a proof.",
			Steps: []proof.Step{
				{ID: "s1", Statement: "Assume the contrary."},
				{ID: "s2", Statement: "Prove the first lemma."},
				{ID: "s3", Statement: "Prove the second lemma."},
				{ID: "s4", Statement: "Conclude the contradiction."},
				{ID: "s5", Statement: "Both lemmas are unnecessary."},
			},
		},
		Key: proof.AnswerKey{
			Version:       proof.Version,
			Kind:          proof.KindOrder,
			RequiredSteps: []string{"s1", "s2", "s3", "s4"},
			Dependencies: []proof.Dependency{
				{From: "s1", To: "s2"},
				{From: "s1", To: "s3"},
				{From: "s2", To: "s4"},
				{From: "s3", To: "s4"},
			},
			Distractors: []string{"s5"},
		},
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func proofOrderEngine(t *testing.T, envelope string) (*Engine, storage.Repository) {
	t.Helper()
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "p", Label: "P", Domain: "d", GradingType: "proof",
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
	if err := reg.Register("p", &proofItemGen{envelope: envelope}); err != nil {
		t.Fatal(err)
	}
	e := New(store, dag, reg, nil, nil)
	t.Cleanup(e.Close)
	return e, store
}

// proofSession serves one proof question and returns the ids a submission needs.
func proofSession(t *testing.T, e *Engine, name string) (*storage.Student, string, string) {
	t.Helper()
	st, err := e.CreateStudent(name)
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
	return st, sess.ID, q.AttemptID
}

// A restored process rehydrates the active session row, which now carries the
// item grading type. This concept declared proof as well, and the envelope
// identifies itself, so a correct order must still be graded as a proof after
// the reload through every one of those paths. If it were graded numerically
// the full order would score zero, which is what makes this test meaningful
// rather than a restatement of the happy path.
func TestProofGradesAfterSessionRehydration(t *testing.T) {
	envelope := proofTestEnvelope(t)
	e, store := proofOrderEngine(t, envelope)
	st, sessionID, attemptID := proofSession(t, e, "rehydrated")

	// A second engine over the same store is a reloaded process: no in-memory
	// sessions, no item grading type, only the persisted rows.
	restarted := New(store, e.dag, generator.NewRegistry(), nil, nil)
	t.Cleanup(restarted.Close)

	res, err := restarted.SubmitAnswer(sessionID, st.ID, attemptID, proofTestSubmission(t, "s1", "s2"), 5.0)
	if err != nil {
		t.Fatalf("grading after rehydration: %v", err)
	}
	if !res.Correct || res.Ungraded {
		t.Fatalf("rehydrated session did not grade a correct proof: %+v", res)
	}
	if res.ExpectedAnswer != "" {
		t.Fatalf("rehydrated response leaked the envelope: %q", res.ExpectedAnswer)
	}
}

// Selection and order are separate budgets: an order that keeps every required
// step and reverses no dependency earns the whole 100, whether or not it is the
// key's own sequence.
func TestProofAlternativeTopologicalOrderEarnsFullCredit(t *testing.T) {
	e, _ := proofOrderEngine(t, proofForkEnvelope(t))

	for i, order := range [][]string{
		{"s1", "s2", "s3", "s4"},
		{"s1", "s3", "s2", "s4"},
	} {
		st, sessionID, attemptID := proofSession(t, e, fmt.Sprintf("alternative-%d", i))
		res, err := e.SubmitAnswer(sessionID, st.ID, attemptID, proofTestSubmission(t, order...), 5.0)
		if err != nil {
			t.Fatalf("%v: %v", order, err)
		}
		if !res.Correct || res.Ungraded {
			t.Fatalf("%v: a valid proof order was not accepted: %+v", order, res)
		}
	}
}

// The fork has four dependency edges. Moving s2 behind s4 breaks exactly one of
// them, so selection is full and order is three quarters: 40 + 45 = 85.
func TestProofDependencyViolationGetsTheSpecifiedPartialCredit(t *testing.T) {
	e, _ := proofOrderEngine(t, proofForkEnvelope(t))
	st, sessionID, attemptID := proofSession(t, e, "violated")

	res, err := e.SubmitAnswer(sessionID, st.ID, attemptID, proofTestSubmission(t, "s1", "s3", "s4", "s2"), 5.0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Correct || res.Ungraded {
		t.Fatalf("a violated dependency was credited: %+v", res)
	}
	if res.XP != 0 {
		t.Fatalf("partial proof credit paid XP: %d", res.XP)
	}
	if res.Streak != 0 {
		t.Fatalf("partial proof credit advanced mastery: streak %d", res.Streak)
	}
	if res.ExpectedAnswer != "" {
		t.Fatalf("partial response leaked the envelope: %q", res.ExpectedAnswer)
	}
	if res.Feedback == "" {
		t.Fatal("a partial proof gave no feedback")
	}

	// The item score is what the grader produced; the session records a miss
	// and never a mastery advance. Check the score directly against the same
	// envelope the session served.
	key := proofForkEnvelope(t)
	graded := e.GradeAnswer("p", key, proofTestSubmission(t, "s1", "s3", "s4", "s2"))
	if graded.Correct || graded.Unavailable {
		t.Fatalf("direct grading of the violated order: %+v", graded)
	}
	if graded.Score != 0.85 {
		t.Fatalf("violated order scored %v, want 0.85", graded.Score)
	}
}

// An id that names no served step, and an id sent twice, both make the
// submission unreadable rather than merely imperfect: the attempt scores zero
// and is never unavailable, because the learner supplied it.
func TestProofUnknownAndDuplicateIDsScoreZero(t *testing.T) {
	e, _ := proofOrderEngine(t, proofForkEnvelope(t))

	cases := map[string][]string{
		"unknown":   {"s1", "s2", "s3", "s4", "zzz"},
		"duplicate": {"s1", "s1", "s2", "s3", "s4"},
	}
	for name, order := range cases {
		st, sessionID, attemptID := proofSession(t, e, name)
		res, err := e.SubmitAnswer(sessionID, st.ID, attemptID, proofTestSubmission(t, order...), 5.0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if res.Correct || res.Ungraded || res.XP != 0 || res.Streak != 0 {
			t.Fatalf("%s: malformed order was accepted: %+v", name, res)
		}
	}
}

// Every host asks the engine for a question, so the public payload has to
// travel on Question itself. A review or a rehydrated learner otherwise gets
// the statements only inside the stem and a text field that cannot answer.
func TestProofPayloadTravelsOnEveryServedQuestion(t *testing.T) {
	envelope := proofForkEnvelope(t)
	e, _ := proofOrderEngine(t, envelope)
	st, err := e.CreateStudent("hosts")
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := e.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "p", Status: "MASTERED",
		NextReviewDue: &past, LastAttempted: &past, LastReviewed: &past,
	}); err != nil {
		t.Fatal(err)
	}
	sess, err := e.repo.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}

	review, err := e.NextReviewQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if review == nil || review.Proof == nil {
		t.Fatalf("review question carries no proof payload: %+v", review)
	}
	if review.Proof.Prompt != "Order these steps into a proof." || len(review.Proof.Steps) != 5 {
		t.Fatalf("review proof payload is incomplete: %+v", review.Proof)
	}
	encoded, err := json.Marshal(review)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), `"key"`) || strings.Contains(string(encoded), "required_steps") {
		t.Fatalf("served question leaks the answer key: %s", encoded)
	}

	// The same question after a restart is what a rehydrated learner sees.
	restarted := New(e.repo.(*storage.SQLiteStore), e.dag, generator.NewRegistry(), nil, nil)
	t.Cleanup(restarted.Close)
	current, err := restarted.GetCurrentQuestion(sess.ID, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current == nil || current.Proof == nil {
		t.Fatalf("rehydrated question carries no proof payload: %+v", current)
	}
	if len(current.Proof.Steps) != 5 {
		t.Fatalf("rehydrated proof payload is incomplete: %+v", current.Proof)
	}
}

// A broken proof key is a grader fault, not a learner miss. The pending
// question must stay active so the client's retry with the same attempt id is
// accepted, exactly as the study and review hosts expect.
func TestProofUnavailableAnswerCanBeRetriedWithTheSameAttempt(t *testing.T) {
	dag, err := concepts.Build([]concepts.Concept{
		{ID: "p", Label: "P", Domain: "d", GradingType: "numeric",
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
	if err := reg.Register("p", &proofItemGen{envelope: `{"v":1}`}); err != nil {
		t.Fatal(err)
	}
	e := New(store, dag, reg, nil, nil)
	t.Cleanup(e.Close)
	st, sessionID, attemptID := proofSession(t, e, "retry")

	first, err := e.SubmitAnswer(sessionID, st.ID, attemptID, proofOrderSubmissionForTest("s1", "s2", "s3", "s4"), 2.0)
	if err != nil {
		t.Fatalf("first submit: %v", err)
	}
	if !first.Ungraded {
		t.Fatalf("first submit should be ungraded, got %+v", first)
	}
	second, err := e.SubmitAnswer(sessionID, st.ID, attemptID, proofOrderSubmissionForTest("s1", "s2", "s3", "s4"), 3.0)
	if err != nil {
		t.Fatalf("retry with the same attempt must be accepted: %v", err)
	}
	if !second.Ungraded {
		t.Fatalf("retry should still be ungraded while the key is broken, got %+v", second)
	}
}

func proofOrderSubmissionForTest(ids ...string) string {
	data, _ := json.Marshal(proof.Submission{Version: proof.Version, Kind: proof.KindOrder, Order: ids})
	return string(data)
}
