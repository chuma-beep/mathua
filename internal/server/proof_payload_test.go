package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Proof items reach learners through more than the lesson feed. Review and the
// routine quiz carry engine.Question, and the timed quiz stores its own copy.
// Each payload has to include the public statements so the host can render an
// arrangement, and none may include the envelope.

func decodePayload(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v: %s", err, rec.Body.String())
	}
	return body
}

func assertPublicProofOnly(t *testing.T, rec *httptest.ResponseRecorder, body map[string]interface{}) {
	t.Helper()
	proofBody, ok := body["proof"].(map[string]interface{})
	if !ok {
		t.Fatalf("payload has no proof object: %s", rec.Body.String())
	}
	if proofBody["kind"] != "proof_order" {
		t.Fatalf("proof kind = %v, want proof_order", proofBody["kind"])
	}
	if steps, _ := proofBody["steps"].([]interface{}); len(steps) == 0 {
		t.Fatalf("proof payload carries no steps: %s", rec.Body.String())
	}
	raw := rec.Body.String()
	for _, forbidden := range []string{`"key"`, `"required_steps"`, `"distractors"`, `"dependencies"`} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("proof payload leaks %s: %s", forbidden, raw)
		}
	}
}

func TestQuizSessionStartCarriesProofAndNoKey(t *testing.T) {
	s := proofLabServer(t)
	envelope := proofTestEnvelope(t)
	sess := &quiz.Session{
		ID:            "q1",
		StudentID:     "u1",
		LastConceptID: "p",
		LastProblem:   &generator.Problem{Question: "Order the steps.", Answer: envelope, Explanation: "Because."},
	}
	rec := httptest.NewRecorder()
	s.writeQuizSessionStart(rec, sess, "u1")
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	body := decodePayload(t, rec)
	assertPublicProofOnly(t, rec, body)
}

func TestTimedQuizQuestionCarriesProofAndNoKey(t *testing.T) {
	s := proofLabServer(t)
	item := storage.TimedQuizItem{
		ID:             "i1",
		ConceptID:      "p",
		Question:       "Order the steps.",
		ExpectedAnswer: proofTestEnvelope(t),
		Explanation:    "Because.",
		GradingType:    "proof",
		ServedAt:       time.Now(),
		Status:         "served",
	}
	payload := s.timedQuizQuestion(item)
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	rec.Write(raw)
	assertPublicProofOnly(t, rec, decodePayload(t, rec))
}

// The assessment allowlist is the single gate every routine-quiz and goal
// diagnostic verdict passes through. A proof payload that the handler sets but
// the gate drops leaves the learner with a text field, which is the failure
// this test pins.
// A malformed key can be empty or cut before any key-side field. The concept
// and item grading type are known before grading, so they must decide the item
// is a proof; otherwise a server fault is recorded as a learner miss.
func TestProofGradedUsesConceptAndItemTypeNotOnlyShape(t *testing.T) {
	s := proofLabServer(t)
	if !s.proofGraded("p", "", "") {
		t.Fatal("proof concept with an empty key was not treated as a proof")
	}
	if !s.proofGraded("n", "proof", "") {
		t.Fatal("item-level proof on a numeric concept was not treated as a proof")
	}
	if s.proofGraded("n", "", "42") {
		t.Fatal("ordinary numeric answer was treated as a proof")
	}
}

func TestAssessmentVerdictKeepsProofScoreAndFeedbackTogether(t *testing.T) {
	envelopeJSON := proofTestEnvelope(t)
	env, err := proof.ParseEnvelope([]byte(envelopeJSON))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	writeAssessmentVerdict(rec, map[string]interface{}{
		assessmentKeyCorrect:         false,
		assessmentKeyProof:           &env.Public,
		assessmentKeyGradedProof:     true,
		assessmentKeyScore:           0.86,
		assessmentKeyGradingFeedback: "You placed 2 of 3 required steps.",
	})
	body := decodePayload(t, rec)
	assertPublicProofOnly(t, rec, body)
	if body[assessmentKeyScore] != 0.86 {
		t.Fatalf("score dropped by the allowlist: %v", body[assessmentKeyScore])
	}
	if body[assessmentKeyGradingFeedback] != "You placed 2 of 3 required steps." {
		t.Fatalf("grading feedback dropped by the allowlist: %v", body[assessmentKeyGradingFeedback])
	}

	// A completion verdict has no next question, so it carries no `proof`.
	// graded_proof is what keeps the answered item's feedback and score alive.
	rec = httptest.NewRecorder()
	writeAssessmentVerdict(rec, map[string]interface{}{
		assessmentKeyDone:            true,
		assessmentKeyGradedProof:     true,
		assessmentKeyScore:           0.43,
		assessmentKeyGradingFeedback: "You placed 7 of 8 required steps.",
	})
	body = decodePayload(t, rec)
	if body[assessmentKeyScore] != 0.43 {
		t.Fatalf("completion score dropped by the allowlist: %v", body[assessmentKeyScore])
	}
	if body[assessmentKeyGradingFeedback] != "You placed 7 of 8 required steps." {
		t.Fatalf("completion feedback dropped by the allowlist: %v", body[assessmentKeyGradingFeedback])
	}

	// Without graded_proof the derived text has no business crossing, even
	// though it names only statements the learner already saw.
	rec = httptest.NewRecorder()
	writeAssessmentVerdict(rec, map[string]interface{}{
		assessmentKeyGradingFeedback: "You placed 2 of 3 required steps.",
	})
	if _, ok := decodePayload(t, rec)[assessmentKeyGradingFeedback]; ok {
		t.Fatal("grading feedback crossed without a graded proof")
	}
}

func TestQuizDontKnowBypassesUnavailableProofGrader(t *testing.T) {
	s := proofLabServer(t)
	sess := &quiz.Session{
		ID:            "q-proof-dk",
		Order:         []*concepts.Concept{s.eng.GetDAG().Concept("p")},
		Index:         0,
		LastConceptID: "p",
		LastProblem: &generator.Problem{
			Question:    "Order the steps.",
			Answer:      `{"v":1,"public":{"v":1,"kind":"proof_order"}}`,
			Explanation: "Because.",
			GradingType: "proof",
		},
		QuestionStarted: time.Now().Add(-5 * time.Second),
	}
	s.mu.Lock()
	s.quizSessions[sess.ID] = sess
	s.quizCreated[sess.ID] = time.Now()
	s.mu.Unlock()

	// Normal submission against an unreadable proof key fails closed with 503.
	reqBad := httptest.NewRequest(http.MethodPost, "/api/quiz/answer", bytes.NewBufferString(`{"session_id":"q-proof-dk","concept_id":"p","answer":"x","elapsed":5,"dont_know":false}`))
	reqBad.Header.Set("Content-Type", "application/json")
	recBad := httptest.NewRecorder()
	s.handleQuizAnswer(recBad, reqBad)
	if recBad.Code != http.StatusServiceUnavailable {
		t.Fatalf("graded answer on broken proof status = %d, want 503: %s", recBad.Code, recBad.Body.String())
	}

	// Admitted unknown bypasses the grader and records the miss cleanly.
	reqDK := httptest.NewRequest(http.MethodPost, "/api/quiz/answer", bytes.NewBufferString(`{"session_id":"q-proof-dk","concept_id":"p","answer":"","elapsed":0.5,"dont_know":true}`))
	reqDK.Header.Set("Content-Type", "application/json")
	recDK := httptest.NewRecorder()
	s.handleQuizAnswer(recDK, reqDK)
	if recDK.Code != http.StatusOK {
		t.Fatalf("dont_know on broken proof status = %d, want 200: %s", recDK.Code, recDK.Body.String())
	}
	body := decodePayload(t, recDK)
	if body["done"] != true || body["correct"] != false {
		t.Fatalf("dont_know verdict = %v, want done=true correct=false", body)
	}
}
