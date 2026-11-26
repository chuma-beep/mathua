package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/topology"
	"github.com/chuma-beep/mathua/internal/proof"
	"github.com/chuma-beep/mathua/internal/storage"
)

// proofTestEnvelope is a small three-step order item. Steps s1..s3 must appear
// in that order and s4 is a distractor.
func proofTestEnvelope(t *testing.T) string {
	t.Helper()
	env := proof.Envelope{
		Version: proof.Version,
		Public: proof.PublicItem{
			Version: proof.Version,
			Kind:    proof.KindOrder,
			Prompt:  "Arrange the steps of the proof.",
			Steps: []proof.Step{
				{ID: "s1", Statement: "Assume the contrary."},
				{ID: "s2", Statement: "Construct the retraction."},
				{ID: "s3", Statement: "Reach the contradiction."},
				{ID: "s4", Statement: "The sphere is contractible."},
			},
		},
		Key: proof.AnswerKey{
			Version:       proof.Version,
			Kind:          proof.KindOrder,
			RequiredSteps: []string{"s1", "s2", "s3"},
			Dependencies: []proof.Dependency{
				{From: "s1", To: "s2"},
				{From: "s2", To: "s3"},
			},
			Distractors: []string{"s4"},
		},
	}
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	if err := proof.ValidateEnvelope(&env); err != nil {
		t.Fatalf("test envelope is invalid: %v", err)
	}
	return string(raw)
}

type proofTestGen struct{ answer string }

func (g *proofTestGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return generator.Problem{
		Question:    "Arrange the steps into a proof.",
		Answer:      g.answer,
		Explanation: "The canonical order follows the dependencies.",
		GradingType: "proof",
	}
}

func proofLabServer(t *testing.T) *Server {
	t.Helper()
	d, _ := concepts.Build([]concepts.Concept{
		{ID: "p", Label: "Proof concept", Domain: "d", GradingType: "proof", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "n", Label: "Numeric concept", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	store, _ := storage.NewSQLiteStore(":memory:")
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	reg.Register("p", &proofTestGen{answer: proofTestEnvelope(t)})
	return New(engine.New(store, d, reg, nil, nil), store, nil)
}

func proofSubmission(t *testing.T, order ...string) string {
	t.Helper()
	raw, err := json.Marshal(proof.Submission{Version: proof.Version, Kind: proof.KindOrder, Order: order})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The lab must serve a proof item as a public payload plus an opaque reference.
// The envelope is the answer, so the response body may not contain the key at
// all, not merely the answer field.
// The proof parser accepts JSON field names case-insensitively, so a
// hand-authored envelope can spell them Public and Key. Redaction has to
// recognise the parsed document rather than match lowercase text.
func TestAdminLabGrade_RedactsAnEnvelopeWithUppercaseFields(t *testing.T) {
	s := proofLabServer(t)
	upper := strings.Replace(proofTestEnvelope(t), `"public":`, `"Public":`, 1)
	upper = strings.Replace(upper, `"key":`, `"Key":`, 1)
	code, res := labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
		"concept_id": "p",
		"expected":   upper,
		"answer":     proofSubmission(t, "s1", "s2", "s3"),
	})
	if code != 200 {
		t.Fatalf("uppercase envelope: status %d (%v)", code, res)
	}
	if res["correct"] != true {
		t.Fatalf("uppercase envelope was not graded: %v", res)
	}
	if got := res["expected"]; got != "" {
		t.Fatalf("expected %q, want the envelope redacted", got)
	}
	raw, _ := json.Marshal(res)
	for _, forbidden := range []string{`"Key"`, `"key"`, `"required_steps"`, `"dependencies"`, `"distractors"`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("uppercase envelope response leaks %s: %s", forbidden, raw)
		}
	}
}

func TestAdminLabGenerate_ProofServesPublicStepsAndNoKey(t *testing.T) {
	s := proofLabServer(t)
	code, res := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
		"concept_id": "p", "count": 1, "difficulty": 0.5,
	})
	if code != 200 {
		t.Fatalf("generate: %d", code)
	}
	if got := res["grading_type"]; got != "proof" {
		t.Errorf("grading_type = %v, want proof", got)
	}
	qs, _ := res["questions"].([]interface{})
	if len(qs) != 1 {
		t.Fatalf("got %d questions, want 1", len(qs))
	}
	q, _ := qs[0].(map[string]interface{})
	if q["answer"] != nil && q["answer"] != "" {
		t.Errorf("proof question carries an answer: %v", q["answer"])
	}
	if q["proof"] == nil {
		t.Fatal("proof question has no public payload")
	}
	if ref, _ := q["proof_ref"].(string); ref == "" {
		t.Fatal("proof question has no server-side reference")
	}
	raw, _ := json.Marshal(res)
	for _, forbidden := range []string{`"required_steps"`, `"key":`, `"distractors":`, `"dependencies":`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("generate response leaks %q: %s", forbidden, raw)
		}
	}
	if !strings.Contains(string(raw), "Assume the contrary.") {
		t.Fatal("generate response does not carry the public steps")
	}
}

func TestAdminLabGrade_ProofUsesTheReferenceAndRedactsExpected(t *testing.T) {
	s := proofLabServer(t)
	_, gen := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
		"concept_id": "p", "count": 1,
	})
	qs, _ := gen["questions"].([]interface{})
	q, _ := qs[0].(map[string]interface{})
	ref, _ := q["proof_ref"].(string)

	grade := func(order ...string) (int, map[string]interface{}) {
		t.Helper()
		return labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
			"concept_id": "p", "proof_ref": ref, "answer": proofSubmission(t, order...),
		})
	}

	code, res := grade("s1", "s2", "s3")
	if code != 200 {
		t.Fatalf("grade: %d %v", code, res)
	}
	if res["correct"] != true || res["score"] != float64(1) {
		t.Fatalf("full order graded %v", res)
	}
	if res["expected"] != "" {
		t.Errorf("expected = %v, want redaction", res["expected"])
	}
	raw, _ := json.Marshal(res)
	for _, forbidden := range []string{`"required_steps"`, `"dependencies":`, "Assume the contrary."} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("grade response leaks %q: %s", forbidden, raw)
		}
	}

	code, res = grade("s1", "s3", "s2")
	if code != 200 {
		t.Fatalf("grade: %d", code)
	}
	if res["correct"] != false || res["score"] != 0.7 {
		t.Fatalf("one violated edge graded %v, want 0.7", res)
	}
	if fb, _ := res["feedback"].(string); !strings.Contains(fb, "dependencies respected") {
		t.Errorf("feedback does not name the dependency: %q", fb)
	}

	if code, _ := labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
		"concept_id": "p", "proof_ref": "not-a-reference", "answer": proofSubmission(t, "s1", "s2", "s3"),
	}); code != 400 {
		t.Errorf("unknown reference = %d, want 400", code)
	}

	code, res = grade("s1", "s1", "s2", "s3")
	if code != 200 {
		t.Fatalf("duplicate ids: %d", code)
	}
	if res["correct"] != false || res["score"] != float64(0) {
		t.Fatalf("duplicate ids graded %v, want zero", res)
	}
}

// A proof reference names one concept's envelope. Grading it under another
// concept would let the lab award proof credit against a numeric concept, so
// the owner is checked before the grader sees anything.
func TestAdminLabGrade_ProofReferenceIsBoundToItsConcept(t *testing.T) {
	s := proofLabServer(t)
	_, gen := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
		"concept_id": "p", "count": 1,
	})
	qs, _ := gen["questions"].([]interface{})
	q, _ := qs[0].(map[string]interface{})
	ref, _ := q["proof_ref"].(string)
	if ref == "" {
		t.Fatal("no reference")
	}

	code, res := labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
		"concept_id": "n", "proof_ref": ref, "answer": proofSubmission(t, "s1", "s2", "s3"),
	})
	if code != http.StatusForbidden {
		t.Fatalf("wrong concept = %d %v, want 403", code, res)
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), "required_steps") || strings.Contains(string(raw), "Assume the contrary.") {
		t.Fatalf("wrong-concept rejection leaks the item: %s", raw)
	}

	s.labProofs.mu.Lock()
	entry := s.labProofs.items[ref]
	entry.expires = time.Now().Add(-time.Second)
	s.labProofs.items[ref] = entry
	s.labProofs.mu.Unlock()

	code, res = labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
		"concept_id": "p", "proof_ref": ref, "answer": proofSubmission(t, "s1", "s2", "s3"),
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expired reference = %d %v, want 400", code, res)
	}
	if msg, _ := res["error"].(string); !strings.Contains(msg, "expired") {
		t.Fatalf("expired reference message = %q", msg)
	}
}

// The learner path is the same serve handler /learn uses. It must carry the
// public payload and never the envelope, because the anchor already holds the
// key server-side.
func TestLessonPractice_ProofCarriesPublicPayloadOnly(t *testing.T) {
	s := proofLabServer(t)
	mux := http.NewServeMux()
	s.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/lessons/p/practice?count=1", nil))
	if rec.Code != 200 {
		t.Fatalf("practice: %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"proof"`) || !strings.Contains(body, "Assume the contrary.") {
		t.Fatalf("practice response does not carry the public payload: %s", body)
	}
	for _, forbidden := range []string{`"required_steps"`, `"key":`, `"distractors":`, `"dependencies":`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("practice response leaks %q: %s", forbidden, body)
		}
	}
}

// brouwerLabServer is the pilot as shipped: the real topo.brouwer generator and
// the real concept record, not a hand-built envelope. The bench has to serve it
// as steps and grade it through the reference the same way.
func brouwerLabServer(t *testing.T) *Server {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{{
		ID: "topo.brouwer", Label: "The Brouwer fixed point theorem", Domain: "topology",
		Subdomain: "topology.algebraic", GradingType: "proof",
		MasteryThreshold: concepts.MasteryThreshold{Streak: 10, AvgTimeSeconds: 26},
	}})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	topology.Register(reg)
	return New(engine.New(store, d, reg, nil, nil), store, nil)
}

// topologicalOrder returns one valid order of the key's required steps so the
// test can submit a correct arrangement without reading a canonical order the
// key does not name.
func topologicalOrder(t *testing.T, key proof.AnswerKey) []string {
	t.Helper()
	indeg := make(map[string]int, len(key.RequiredSteps))
	adj := make(map[string][]string, len(key.RequiredSteps))
	for _, id := range key.RequiredSteps {
		indeg[id] = 0
	}
	for _, dep := range key.Dependencies {
		adj[dep.From] = append(adj[dep.From], dep.To)
		indeg[dep.To]++
	}
	order := make([]string, 0, len(key.RequiredSteps))
	for _, id := range key.RequiredSteps {
		if indeg[id] == 0 {
			order = append(order, id)
		}
	}
	for i := 0; i < len(order); i++ {
		for _, to := range adj[order[i]] {
			indeg[to]--
			if indeg[to] == 0 {
				order = append(order, to)
			}
		}
	}
	if len(order) != len(key.RequiredSteps) {
		t.Fatal("pilot key is cyclic")
	}
	return order
}

func TestAdminLabGenerate_BrouwerPilotServesStepsAndGradesThroughTheReference(t *testing.T) {
	s := brouwerLabServer(t)
	code, res := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
		"concept_id": "topo.brouwer", "count": 3, "difficulty": 0.5,
	})
	if code != 200 {
		t.Fatalf("generate: %d %v", code, res)
	}
	if got := res["grading_type"]; got != "proof" {
		t.Fatalf("grading_type = %v, want proof", got)
	}
	raw, _ := json.Marshal(res)
	for _, forbidden := range []string{`"required_steps"`, `"key":`, `"distractors":`, `"dependencies":`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("pilot generate response leaks %q", forbidden)
		}
	}

	qs, _ := res["questions"].([]interface{})
	if len(qs) == 0 {
		t.Fatal("pilot generated no questions")
	}
	q, _ := qs[0].(map[string]interface{})
	if q["answer"] != nil && q["answer"] != "" {
		t.Fatalf("pilot question carries an answer: %v", q["answer"])
	}
	payload, _ := q["proof"].(map[string]interface{})
	if payload == nil {
		t.Fatal("pilot question has no public payload")
	}
	if payload["kind"] != "proof_order" {
		t.Errorf("kind = %v, want proof_order", payload["kind"])
	}
	steps, _ := payload["steps"].([]interface{})
	if len(steps) < 4 {
		t.Fatalf("pilot served %d steps, want the proof statements", len(steps))
	}
	ref, _ := q["proof_ref"].(string)
	if ref == "" {
		t.Fatal("pilot question has no server-side reference")
	}

	stored, owner, ok := s.labProofs.get(ref)
	if !ok {
		t.Fatal("the reference does not resolve")
	}
	if owner != "topo.brouwer" {
		t.Fatalf("reference owner = %q, want topo.brouwer", owner)
	}
	env, err := proof.ParseEnvelope([]byte(stored))
	if err != nil {
		t.Fatalf("stored envelope: %v", err)
	}
	order := topologicalOrder(t, env.Key)

	code, gres := labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
		"concept_id": "topo.brouwer", "proof_ref": ref, "answer": proofSubmission(t, order...),
	})
	if code != 200 {
		t.Fatalf("grade: %d %v", code, gres)
	}
	if gres["correct"] != true || gres["score"] != float64(1) {
		t.Fatalf("pilot full order graded %v", gres)
	}
	if gres["expected"] != "" {
		t.Errorf("expected = %v, want redaction", gres["expected"])
	}
	gradedRaw, _ := json.Marshal(gres)
	if strings.Contains(string(gradedRaw), `"required_steps"`) {
		t.Fatalf("pilot grade response leaks the key: %s", gradedRaw)
	}
}

// A per-item proof on a numeric concept is a supported grading override. The
// lab must detect the item, not only the concept declaration, or it takes the
// branch that echoes the expected answer and sends the envelope to the browser.
func TestAdminLabGenerate_ItemLevelProofOnNumericConceptDoesNotLeak(t *testing.T) {
	s := proofLabServer(t)
	reg := s.eng.GetGeneratorRegistry()
	if err := reg.Register("n", &proofTestGen{answer: proofTestEnvelope(t)}); err != nil {
		t.Fatalf("register item generator: %v", err)
	}
	code, res := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
		"concept_id": "n", "count": 1, "difficulty": 0.5,
	})
	if code != 200 {
		t.Fatalf("generate: %d", code)
	}
	qs, _ := res["questions"].([]interface{})
	if len(qs) != 1 {
		t.Fatalf("got %d questions, want 1", len(qs))
	}
	q, _ := qs[0].(map[string]interface{})
	if answer, present := q["answer"]; present && answer != "" {
		t.Fatalf("item-level proof leaked an answer field: %v", answer)
	}
	if _, ok := q["proof"].(map[string]interface{}); !ok {
		t.Fatalf("item-level proof has no public payload: %v", q)
	}
	ref, _ := q["proof_ref"].(string)
	if ref == "" {
		t.Fatal("item-level proof has no reference")
	}
	raw, _ := json.Marshal(res)
	for _, forbidden := range []string{`"key"`, `"required_steps"`, `"distractors"`, `"dependencies"`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("item-level proof response leaks %s: %s", forbidden, raw)
		}
	}
}

// A malformed envelope is still a private document: a numeric concept whose
// generator returns one must not have it echoed in the answer field.
func TestAdminLabGenerate_MalformedProofEnvelopeDoesNotLeak(t *testing.T) {
	for name, malformed := range map[string]string{
		"truncated envelope":      `{"v":1,"public":{"v":1,"kind":"proof_order","prompt":"x"},"key":`,
		"truncated before key":    `{"v":1,"public":{"v":1,"kind":"proof_order","prompt":"x"}`,
		"public payload only":     `{"v":1,"public":{"v":1,"kind":"proof_order","prompt":"x"}}`,
		"key names missing step":  `{"v":1,"public":{"v":1,"kind":"proof_order","prompt":"x","steps":[{"id":"s1","statement":"a"}]},"key":{"v":1,"kind":"proof_order","required_steps":["s9"]}}`,
		"bare answer key":         `{"v":1,"kind":"proof_order","required_steps":["s1"],"dependencies":[],"distractors":["s2"]}`,
		"bare counterexample key": `{"v":1,"kind":"counterexample","candidates":[{"id":"s1","hypotheses_hold":true,"conclusion_holds":false}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := proofLabServer(t)
			reg := s.eng.GetGeneratorRegistry()
			if err := reg.Register("n", &numericEnvelopeGen{answer: malformed}); err != nil {
				t.Fatalf("register malformed generator: %v", err)
			}
			code, res := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
				"concept_id": "n", "count": 1, "difficulty": 0.5,
			})
			if code != 500 {
				t.Fatalf("malformed envelope: status %d, want 500 (%v)", code, res)
			}
			raw, _ := json.Marshal(res)
			for _, forbidden := range []string{`"key"`, `"required_steps"`, `"dependencies"`, `"distractors"`} {
				if strings.Contains(string(raw), forbidden) {
					t.Fatalf("malformed envelope response leaks %s: %s", forbidden, raw)
				}
			}
		})
	}
}

type numericEnvelopeGen struct{ answer string }

func (g *numericEnvelopeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return generator.Problem{
		Question:    "What is 2 + 2?",
		Answer:      g.answer,
		Explanation: "2 + 2 = 4.",
	}
}

// Supplying both expected and proof_ref used to ignore the reference, which
// let a caller grade arbitrary content under any concept and defeated the
// reference's concept binding.
func TestAdminLabGrade_RejectsExpectedAndProofReferenceTogether(t *testing.T) {
	s := proofLabServer(t)
	_, generated := labPost(t, s.handleAdminLabGenerate, "/api/admin/lab/generate", map[string]interface{}{
		"concept_id": "p", "count": 1, "difficulty": 0.5,
	})
	qs, _ := generated["questions"].([]interface{})
	q, _ := qs[0].(map[string]interface{})
	ref, _ := q["proof_ref"].(string)
	code, res := labPost(t, s.handleAdminLabGrade, "/api/admin/lab/grade", map[string]interface{}{
		"concept_id": "p",
		"expected":   proofTestEnvelope(t),
		"proof_ref":  ref,
		"answer":     proofSubmission(t, "s1", "s2", "s3"),
	})
	if code != 400 {
		t.Fatalf("both inputs: status %d, want 400 (%v)", code, res)
	}
	if res["correct"] == true || res["score"] == float64(1) {
		t.Fatalf("both inputs were graded: %v", res)
	}
}

// A proof report cannot carry the expected answer from the browser. Replay has
// to recover the envelope from the stored attempt instead of refusing every
// proof report as unreplayable.
func TestAdminReportGrade_ReplaysAProofFromTheStoredAttempt(t *testing.T) {
	s := proofLabServer(t)
	st, err := s.repo.CreateStudent("proof-reporter")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.repo.EnsureSession("proof-report-session", st.ID); err != nil {
		t.Fatal(err)
	}
	submission := proofSubmission(t, "s1", "s2", "s3")
	if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
		SessionID: "proof-report-session",
		StudentID: st.ID,
		ConceptID: "p",
		Answer:    submission,
		Expected:  proofTestEnvelope(t),
		Correct:   true,
		Timestamp: time.Now(),
		Question:  "Arrange the steps into a proof.",
		Source:    "practice",
	}); err != nil {
		t.Fatal(err)
	}
	id, err := s.repo.CreateReport(storage.QuestionReport{
		ReporterID:  st.ID,
		ConceptID:   "p",
		Kind:        "question",
		Question:    "Arrange the steps into a proof.",
		AnswerGiven: submission,
		GradingType: "proof",
		SessionID:   "proof-report-session",
		Reason:      "other",
		Status:      "open",
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]string{"answer": submission})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/admin/reports/"+strconv.FormatInt(id, 10)+"/grade", bytes.NewReader(body))
	s.handleAdminReport(rec, req)
	if rec.Code != 200 {
		t.Fatalf("proof replay: %d %s", rec.Code, rec.Body.String())
	}
	var res map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res["correct"] != true {
		t.Fatalf("proof replay did not grade the stored attempt: %v", res)
	}
	if res["expected"] != "" {
		t.Fatalf("proof replay leaked expected: %v", res["expected"])
	}
}

// The Learn card reports without a session id and a quiz report carries the
// quiz session, while the attempt row lives under the study session. Neither
// matches, so the replay falls back to the reporter's recent attempts for the
// concept and accepts only an attempt that stored a proof envelope.
func TestAdminReportGrade_ReplaysAProofWithoutASession(t *testing.T) {
	s := proofLabServer(t)
	st, err := s.repo.CreateStudent("proof-reporter-no-session")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.repo.EnsureSession("study-session", st.ID); err != nil {
		t.Fatal(err)
	}
	submission := proofSubmission(t, "s1", "s2", "s3")
	if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
		SessionID: "study-session",
		StudentID: st.ID,
		ConceptID: "p",
		Answer:    submission,
		Expected:  proofTestEnvelope(t),
		Correct:   true,
		Timestamp: time.Now(),
		Question:  "Arrange the steps into a proof.",
		Source:    "practice",
	}); err != nil {
		t.Fatal(err)
	}
	id, err := s.repo.CreateReport(storage.QuestionReport{
		ReporterID:  st.ID,
		ConceptID:   "p",
		Kind:        "question",
		Question:    "Arrange the steps into a proof.",
		AnswerGiven: submission,
		GradingType: "proof",
		Reason:      "other",
		Status:      "open",
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]string{"answer": submission})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/admin/reports/"+strconv.FormatInt(id, 10)+"/grade", bytes.NewReader(body))
	s.handleAdminReport(rec, req)
	if rec.Code != 200 {
		t.Fatalf("sessionless proof replay: %d %s", rec.Code, rec.Body.String())
	}
	var res map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res["correct"] != true {
		t.Fatalf("sessionless proof replay did not grade the stored attempt: %v", res)
	}
	if res["expected"] != "" {
		t.Fatalf("sessionless proof replay leaked expected: %v", res["expected"])
	}
}
