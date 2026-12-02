package diagnostic

import (
	"fmt"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
)

type fakeGen struct{}

func (f *fakeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return generator.Problem{
		Question:    "test?",
		Answer:      "test",
		Explanation: "test",
	}
}

func testDAG(t *testing.T) *concepts.DAG {
	t.Helper()
	raw := make([]concepts.Concept, 10)
	for i := range raw {
		raw[i] = concepts.Concept{
			ID:               idFor(i),
			Label:            "Concept " + idFor(i),
			Domain:           "d",
			Subdomain:        "s-" + idFor(i),
			Prerequisites:    prereqsFor(i),
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10},
		}
	}
	d, err := concepts.Build(raw)
	if err != nil {
		t.Fatalf("build DAG: %v", err)
	}
	return d
}

func idFor(i int) string {
	letters := "abcdefghij"
	return string(letters[i])
}

// chainDAG builds an n-concept prerequisite chain.
func chainDAG(t *testing.T, n int) *concepts.DAG {
	t.Helper()
	raw := make([]concepts.Concept, n)
	for i := range raw {
		raw[i] = concepts.Concept{
			ID:               chainID(i),
			Label:            "Concept " + chainID(i),
			Domain:           "d",
			Subdomain:        "s",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10},
		}
		if i > 0 {
			raw[i].Prerequisites = []string{chainID(i - 1)}
		}
	}
	d, err := concepts.Build(raw)
	if err != nil {
		t.Fatalf("build DAG: %v", err)
	}
	return d
}

func chainID(i int) string {
	return fmt.Sprintf("c%02d", i)
}

func chainRegistry(t *testing.T, n int) *generator.Registry {
	t.Helper()
	r := generator.NewRegistry()
	for i := 0; i < n; i++ {
		if err := r.Register(chainID(i), &fakeGen{}); err != nil {
			t.Fatalf("register: %v", err)
		}
	}
	return r
}

func prereqsFor(i int) []string {
	if i == 0 {
		return nil
	}
	return []string{idFor(i - 1)}
}

func mustRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	r := generator.NewRegistry()
	for i := 0; i < 10; i++ {
		if err := r.Register(idFor(i), &fakeGen{}); err != nil {
			t.Fatalf("register: %v", err)
		}
	}
	return r
}

func TestEngine_Start(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	if s.State != StateProbing {
		t.Errorf("expected probing, got %q", s.State)
	}
}

func TestEngine_NextQuestion(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	p, cid, err := e.NextQuestion(s)
	if err != nil {
		t.Fatalf("next question: %v", err)
	}
	if p.Question == "" || cid == "" {
		t.Error("expected non-empty question and concept ID")
	}
	if s.LastConceptID != cid {
		t.Errorf("expected LastConceptID=%q, got %q", cid, s.LastConceptID)
	}
}

func TestEngine_CompressedCover(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	cover := e.compressedCover(s)
	if len(cover) == 0 {
		t.Fatal("expected non-empty covering set")
	}
	if cover[0].ID != "a" {
		t.Errorf("expected root a first in cover, got %s", cover[0].ID)
	}
}

func TestEngine_CompressedCover_CoversParallelTracks(t *testing.T) {
	var raw []concepts.Concept
	// 20 algebra concepts in a chain
	for i := 0; i < 20; i++ {
		c := concepts.Concept{
			ID:               fmt.Sprintf("alg.%d", i),
			Label:            fmt.Sprintf("Alg %d", i),
			Domain:           "algebra",
			Subdomain:        "alg_sub",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10},
		}
		if i > 0 {
			c.Prerequisites = []string{fmt.Sprintf("alg.%d", i-1)}
		}
		raw = append(raw, c)
	}
	// 20 geometry concepts in a chain (parallel track)
	for i := 0; i < 20; i++ {
		c := concepts.Concept{
			ID:               fmt.Sprintf("geo.%d", i),
			Label:            fmt.Sprintf("Geo %d", i),
			Domain:           "geometry",
			Subdomain:        "geo_sub",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10},
		}
		if i > 0 {
			c.Prerequisites = []string{fmt.Sprintf("geo.%d", i-1)}
		}
		raw = append(raw, c)
	}
	d, err := concepts.Build(raw)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	e := NewEngine(d, mustRegistry(t))
	s := e.Start()
	cover := e.compressedCover(s)

	algCount := 0
	geoCount := 0
	for _, c := range cover {
		if c.Domain == "algebra" {
			algCount++
		}
		if c.Domain == "geometry" {
			geoCount++
		}
	}
	if algCount < 5 {
		t.Errorf("expected at least 5 algebra concepts in cover, got %d", algCount)
	}
	if geoCount < 5 {
		t.Errorf("expected at least 5 geometry concepts in cover, got %d", geoCount)
	}
}

func TestEngine_InfoGain_UncertaintyFirst(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// Settle concept "f" with a high belief (2 correct probes).
	s.beliefs["f"] = 0.9
	s.probeCounts["f"] = 2
	s.confidence["f"] = 1.0
	s.doneSet["f"] = true
	cid := e.pickByInfoGain(s)
	if cid == "" {
		t.Fatal("expected a candidate after settling f")
	}
	if cid == "f" {
		t.Error("settled concept f should not be re-picked")
	}
	if s.beliefs[cid] == 0.9 {
		t.Errorf("expected an unsettled (0.5-belief) concept to win info gain, got %s", cid)
	}
}

func TestEngine_EvidencePropagation_CorrectBoostsPrereqs(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// "e" depends on "d" (prereq chain a<-b<-c<-d<-e). Correct on e should
	// raise belief on its prerequisite d.
	e.RecordAnswer(s, "e", true, false)
	if s.beliefs["e"] < 0.6 {
		t.Errorf("expected e belief up after correct, got %f", s.beliefs["e"])
	}
	if s.beliefs["d"] <= 0.5 {
		t.Errorf("expected prereq d belief boosted above 0.5, got %f", s.beliefs["d"])
	}
}

func TestEngine_EvidencePropagation_WrongLowersDependents(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// Wrong on "d" should lower belief on dependent "e".
	e.RecordAnswer(s, "d", false, false)
	if s.beliefs["d"] >= 0.5 {
		t.Errorf("expected d belief below 0.5 after wrong, got %f", s.beliefs["d"])
	}
	if s.beliefs["e"] >= 0.5 {
		t.Errorf("expected dependent e belief lowered, got %f", s.beliefs["e"])
	}
}

// answer answers the session's current question via the real Next→Record flow.
func answer(t *testing.T, e *Engine, s *Session, correct, fast bool) string {
	t.Helper()
	_, cid, err := e.NextQuestion(s)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if cid == "" {
		return ""
	}
	e.RecordAnswer(s, cid, correct, fast)
	return cid
}

func TestEngine_Frontier_StrongStudent(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// Strong student: everything correct+fast through the real flow.
	for i := 0; i < 60 && !e.IsComplete(s); i++ {
		if answer(t, e, s, true, true) == "" {
			break
		}
	}
	rep := e.Report(s)
	if rep.FrontierIdx < 8 {
		t.Errorf("expected strong student frontier near top (>=8), got %d", rep.FrontierIdx)
	}
}

func TestEngine_Frontier_WeakStudent(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	for i := 0; i < 60 && !e.IsComplete(s); i++ {
		if answer(t, e, s, false, false) == "" {
			break
		}
	}
	rep := e.Report(s)
	if rep.FrontierIdx > 3 {
		t.Errorf("expected weak student frontier low (<=3), got %d", rep.FrontierIdx)
	}
	if len(rep.GapsByDomain["d"]) == 0 {
		t.Error("expected gaps recorded for weak student")
	}
}

func TestEngine_Report_Fields(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	answer(t, e, s, true, true)
	answer(t, e, s, true, true)
	rep := e.Report(s)
	if rep.TotalQuestions != 2 {
		t.Errorf("expected total_questions 2, got %d", rep.TotalQuestions)
	}
	if rep.MasteryLevels[s.LastConceptID] < 0.6 {
		t.Errorf("expected mastery of answered concept high, got %f", rep.MasteryLevels[s.LastConceptID])
	}
	if rep.Confidence[s.LastConceptID] < 0.5 {
		t.Errorf("expected confidence >= 0.5 after probing, got %f", rep.Confidence[s.LastConceptID])
	}
	// The CAT cannot estimate completion: it has no destination, so there is no
	// honest denominator. The handler fills these in from the planner when the
	// learner has saved a plan. What matters here is that nothing is asserted
	// rather than computed.
	if len(rep.CompletionEstimates) != 0 {
		t.Errorf("expected no estimates without a destination, got %v", rep.CompletionEstimates)
	}
}

func TestEngine_Report_DistinguishesUnassessedAndInsufficientEvidence(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	unassessed := s.order[0]
	uncertain := s.order[1]
	gap := s.order[2]

	s.beliefs[uncertain.ID] = beliefThreshold - 0.2
	s.confidence[uncertain.ID] = 0.5
	s.beliefs[gap.ID] = beliefThreshold - 0.4
	s.confidence[gap.ID] = 1.0

	rep := e.Report(s)
	if !domainHas(rep.UnassessedByDomain, unassessed.Domain, unassessed.Label) {
		t.Errorf("unprobed concept was not reported as unassessed: %v", rep.UnassessedByDomain)
	}
	if !domainHas(rep.InsufficientEvidenceByDomain, uncertain.Domain, uncertain.Label) {
		t.Errorf("single-probe concept was not reported as insufficient evidence: %v", rep.InsufficientEvidenceByDomain)
	}
	if domainHas(rep.GapsByDomain, uncertain.Domain, uncertain.Label) {
		t.Errorf("single-probe concept was reported as a demonstrated gap: %v", rep.GapsByDomain)
	}
	if !domainHas(rep.GapsByDomain, gap.Domain, gap.Label) {
		t.Errorf("two-probe low-belief concept was not reported as a gap: %v", rep.GapsByDomain)
	}
	if domainHas(rep.UnassessedByDomain, gap.Domain, gap.Label) {
		t.Errorf("probed concept was still reported as unassessed: %v", rep.UnassessedByDomain)
	}
	if _, ok := rep.MasteryLevels[unassessed.ID]; ok {
		t.Error("unprobed concept leaked into mastery levels")
	}
}

func domainHas(m map[string][]string, domain, label string) bool {
	for _, got := range m[domain] {
		if got == label {
			return true
		}
	}
	return false
}

func TestEngine_Supplemental_LowConfidenceExtends(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// Answer only 1 probe per concept -> confidence 0.5 (< 0.7) -> not done
	// until min questions met and all settled.
	for i := 0; i < 10; i++ {
		e.RecordAnswer(s, idFor(i), true, true)
	}
	if e.IsComplete(s) {
		t.Error("expected not complete with only 1 probe per concept (low confidence)")
	}
	// Second probe per concept settles them; 25-question floor needs 5 more.
	for i := 0; i < 10; i++ {
		e.RecordAnswer(s, idFor(i), true, true)
	}
	if e.IsComplete(s) {
		t.Error("expected not complete before the 25-question floor")
	}
	for i := 0; i < 5; i++ {
		e.RecordAnswer(s, idFor(i), true, true)
	}
	if !e.IsComplete(s) {
		t.Error("expected complete after 2 probes per concept + floor met")
	}
}

func TestEngine_AllProbedCompletes(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	for i := 0; i < len(s.order) && !e.IsComplete(s); i++ {
		cid := idFor(i)
		if s.totalCount[cid] < 2 {
			e.RecordAnswer(s, cid, true, true)
			e.RecordAnswer(s, cid, true, true)
		}
	}
	// 10 concepts × 2 probes = 20 < 25-question floor: top up round-robin.
	for i := 0; !e.IsComplete(s) && i < 60; i++ {
		e.RecordAnswer(s, idFor(i%len(s.order)), true, true)
	}
	if !e.IsComplete(s) {
		t.Errorf("expected complete after all probed, state=%s asked=%d", s.State, s.totalAsked)
	}
}

func TestEngine_Timed_SlowCorrectDiminished(t *testing.T) {
	fastEng := NewEngine(testDAG(t), mustRegistry(t))
	slowEng := NewEngine(testDAG(t), mustRegistry(t))
	fastS := fastEng.Start()
	slowS := slowEng.Start()
	// Same correct answers; fast is well under thresh, slow is >2x thresh.
	for i := 0; i < 6; i++ {
		_, cid, err := fastEng.NextQuestion(fastS)
		if err != nil || cid == "" {
			break
		}
		fastEng.RecordAnswerTimed(fastS, cid, true, 2.0, 10.0)
		_, scid, err := slowEng.NextQuestion(slowS)
		if err != nil || scid == "" {
			break
		}
		slowEng.RecordAnswerTimed(slowS, scid, true, 30.0, 10.0)
	}
	fastRep := fastEng.Report(fastS)
	slowRep := slowEng.Report(slowS)
	if slowRep.FrontierIdx >= fastRep.FrontierIdx && fastRep.FrontierIdx >= 0 {
		t.Errorf("expected slow-correct frontier below fast-correct: slow=%d fast=%d",
			slowRep.FrontierIdx, fastRep.FrontierIdx)
	}
	// Legacy fast-bool path still works (no elapsed).
	legacy := NewEngine(testDAG(t), mustRegistry(t))
	ls := legacy.Start()
	legacy.RecordAnswer(ls, "a", true, true)
	if ls.beliefs["a"] <= 0.5 {
		t.Errorf("expected legacy fast-correct belief boost, got %f", ls.beliefs["a"])
	}
}

// The report must not carry dates that nothing computed. This test previously
// asserted the hardcoded {50, 100, 300} literal, which is how a fabricated
// number survived a report rewrite. The replacement asserts the opposite: the CAT
// layer stays empty and the server decides what can honestly be said.
func TestEngine_Report_CompletionEstimatesAreNotFabricated(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	answer(t, e, s, true, true)
	rep := e.Report(s)
	if rep.CompletionEstimates != nil {
		t.Errorf("report invented completion estimates: %v", rep.CompletionEstimates)
	}
}

func TestEngine_Progress_BoundsAndMonotonic(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	prevAnswered := -1
	for i := 0; i < 60 && !e.IsComplete(s); i++ {
		p := e.Progress(s)
		if p.EstimatedTotal < 25 || p.EstimatedTotal > 45 {
			t.Fatalf("estimated_total out of [25,45]: %+v", p)
		}
		if p.Answered != s.totalAsked {
			t.Fatalf("answered mismatch: progress=%d asked=%d", p.Answered, s.totalAsked)
		}
		if p.ProbeBudget <= 0 {
			t.Fatalf("expected a positive probe budget: %+v", p)
		}
		if p.Answered < prevAnswered {
			t.Fatalf("answered decreased (bar would regress): prev=%d cur=%+v", prevAnswered, p)
		}
		prevAnswered = p.Answered
		if answer(t, e, s, true, true) == "" {
			break
		}
	}
	final := e.Progress(s)
	if !final.Done {
		t.Error("expected done progress after completion")
	}
	if final.Answered != final.ProbeBudget {
		t.Errorf("expected full bar at done: %+v", final)
	}
}

// The bar a learner sees is Progress's answered over budget fraction. This chain
// compresses to a cover of 30, which needs 60 probes, and the real Arithmetic
// scope compresses to 31. The 45-question cap ends either run before the cover
// settles. The old bar counted settled concepts, and 45 answers settle at most 22
// concepts, so it could not fill.
func TestEngine_Progress_BarMovesOnEveryAnswerAndEndsFull(t *testing.T) {
	e := NewEngine(chainDAG(t, 60), chainRegistry(t, 60))
	s := e.Start()

	start := e.Progress(s)
	if start.Answered != 0 {
		t.Fatalf("expected nothing asked before the first question: %+v", start)
	}
	// 30 cover concepts need 60 probes, so the cap decides this run's budget.
	if start.ProbeBudget != maxTotalQuestions {
		t.Fatalf("expected the bar's total to be this run's probe budget %d: %+v", maxTotalQuestions, start)
	}

	if answer(t, e, s, true, true) == "" {
		t.Fatal("expected a first question")
	}
	if after := e.Progress(s); after.Answered != 1 {
		t.Fatalf("expected the first answer to move the bar: %+v", after)
	}

	for i := 0; i < maxTotalQuestions+5 && !e.IsComplete(s); i++ {
		if answer(t, e, s, true, true) == "" {
			break
		}
	}
	final := e.Progress(s)
	if !final.Done {
		t.Fatalf("expected the run to end at the cap: %+v", final)
	}
	if final.Answered != final.ProbeBudget {
		t.Fatalf("bar ends at %d/%d instead of full: %+v", final.Answered, final.ProbeBudget, final)
	}
}

func TestEngine_Report_ConditionallyCompleted(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// Real flow: one correct (not fast) probe → belief ~0.675 lands in the
	// conditional band [0.6, 0.75) with confidence > 0.
	_, cid, err := e.NextQuestion(s)
	if err != nil || cid == "" {
		t.Fatalf("next: %v %q", err, cid)
	}
	e.RecordAnswer(s, cid, true, false)
	rep := e.Report(s)
	if len(rep.ConditionallyCompleted) == 0 {
		t.Fatal("expected barely-passed concept flagged conditionally completed")
	}
	// Fall-back: missing its dependent strips the conditional credit.
	deps := e.dag.DependentsOf(cid)
	if len(deps) == 0 {
		t.Fatalf("expected dependent of %q in chain DAG", cid)
	}
	before := s.beliefs[cid]
	e.RecordAnswer(s, deps[0].ID, false, false)
	if s.beliefs[cid] >= before {
		t.Errorf("expected fall-back decay on conditional prereq: before=%f after=%f", before, s.beliefs[cid])
	}
}

func TestEngine_Report_ConditionallyCompleted_BeliefThresholdBand(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()

	// Direct check on belief band [beliefThreshold, beliefThreshold+0.15).
	cid := s.order[0].ID
	s.confidence[cid] = 0.5
	s.beliefs[cid] = beliefThreshold + 0.05

	rep := e.Report(s)
	found := false
	for _, name := range rep.ConditionallyCompleted {
		if name == s.order[0].Label || name == cid {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected %q in conditionally completed list", cid)
	}
}

// Batch 2: supplementalDiagnostic re-probes settled low-confidence concepts
// once each (legacy path: answers recorded without question probes leave
// confidence at 0), then reports complete.

func TestEngine_SupplementalDiagnostic_NamedPath(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	// Settle every concept with 2 probes each, no question probes asked.
	for i := 0; i < 10; i++ {
		e.RecordAnswer(s, idFor(i), true, true)
		e.RecordAnswer(s, idFor(i), true, true)
	}
	for _, c := range s.order {
		if !s.doneSet[c.ID] {
			t.Fatalf("expected %s settled, doneSet=%v", c.ID, s.doneSet)
		}
	}
	s.Lock()
	first := e.supplementalDiagnostic(s)
	s.Unlock()
	if first == "" {
		t.Fatal("expected supplemental target at confidence 0")
	}
	if s.supplementalCount[first] != 1 {
		t.Errorf("expected supplemental count 1, got %d", s.supplementalCount[first])
	}
	if s.doneSet[first] {
		t.Errorf("expected %s unsettled for re-probe", first)
	}
	// Cap: second call for the same concept moves on, never loops forever.
	answered := map[string]bool{first: true}
	for i := 0; i < 60; i++ {
		s.Lock()
		next := e.supplementalDiagnostic(s)
		s.Unlock()
		if next == "" {
			break
		}
		if answered[next] {
			t.Fatalf("concept %s re-probed twice, cap broken", next)
		}
		answered[next] = true
	}
	s.Lock()
	if tail := e.supplementalDiagnostic(s); tail != "" {
		t.Errorf("expected supplemental exhaustion, got %q", tail)
	}
	s.Unlock()
}

func TestSession_EncodeDecodeRoundtrip(t *testing.T) {
	d := testDAG(t)
	r := mustRegistry(t)
	e := NewEngine(d, r)
	s := e.Start()
	s.ID = "session-test-1"
	s.StudentID = "student-123"

	// Ask and answer first two questions
	p, cid, err := e.NextQuestion(s)
	if err != nil || p == nil || cid == "" {
		t.Fatalf("NextQuestion: p=%v cid=%s err=%v", p, cid, err)
	}
	e.RecordAnswer(s, cid, true, false)

	p2, cid2, err := e.NextQuestion(s)
	if err != nil || p2 == nil || cid2 == "" {
		t.Fatalf("NextQuestion 2: p=%v cid=%s err=%v", p2, cid2, err)
	}
	e.RecordAnswer(s, cid2, false, false)

	// Encode to JSON
	data, err := s.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// Decode back to session
	restored, err := e.Decode(data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	if restored.ID != s.ID {
		t.Errorf("ID = %q, want %q", restored.ID, s.ID)
	}
	if restored.StudentID != s.StudentID {
		t.Errorf("StudentID = %q, want %q", restored.StudentID, s.StudentID)
	}
	if restored.State != s.State {
		t.Errorf("State = %q, want %q", restored.State, s.State)
	}
	if len(restored.Attempts) != len(s.Attempts) {
		t.Errorf("len(Attempts) = %d, want %d", len(restored.Attempts), len(s.Attempts))
	}
	if len(restored.order) != len(s.order) {
		t.Errorf("len(order) = %d, want %d", len(restored.order), len(s.order))
	}
	if restored.beliefs[cid] != s.beliefs[cid] {
		t.Errorf("belief[%s] = %f, want %f", cid, restored.beliefs[cid], s.beliefs[cid])
	}
	if restored.confidence[cid] != s.confidence[cid] {
		t.Errorf("confidence[%s] = %f, want %f", cid, restored.confidence[cid], s.confidence[cid])
	}
}

func TestSession_DecodeValidationAndHelpers(t *testing.T) {
	d := testDAG(t)
	r := mustRegistry(t)
	e := NewEngine(d, r)

	// Invalid JSON
	if _, err := e.Decode([]byte("not-json")); err == nil {
		t.Error("expected error for invalid JSON")
	}

	// Missing ID
	if _, err := e.Decode([]byte(`{"order":["c0"]}`)); err == nil {
		t.Error("expected error for missing ID")
	}

	// Concepts not known to DAG
	if _, err := e.Decode([]byte(`{"id":"s1","order":["unknown-concept-xyz"]}`)); err == nil {
		t.Error("expected error when no concepts survive")
	}

	// Empty state defaults to StateProbing
	validBytes := []byte(`{"id":"s2","order":["` + d.Order()[0].ID + `"]}`)
	sess, err := e.Decode(validBytes)
	if err != nil {
		t.Fatalf("Decode valid minimal: %v", err)
	}
	if sess.State != StateProbing {
		t.Errorf("default state = %q, want %q", sess.State, StateProbing)
	}

	// orZero, orZeroInt, orFalse helpers with nil inputs
	if m := orZero(nil); m == nil || len(m) != 0 {
		t.Errorf("orZero(nil) = %v, want empty map", m)
	}
	if m := orZeroInt(nil); m == nil || len(m) != 0 {
		t.Errorf("orZeroInt(nil) = %v, want empty map", m)
	}
	if m := orFalse(nil); m == nil || len(m) != 0 {
		t.Errorf("orFalse(nil) = %v, want empty map", m)
	}
}

func TestEngine_SettleCurrent(t *testing.T) {
	d := testDAG(t)
	r := mustRegistry(t)
	e := NewEngine(d, r)
	s := e.Start()

	// When no question pending, returns ""
	if settled := e.SettleCurrent(s); settled != "" {
		t.Errorf("expected empty string when no question pending, got %q", settled)
	}

	// Ask a question
	p, cid, err := e.NextQuestion(s)
	if err != nil || p == nil || cid == "" {
		t.Fatalf("NextQuestion: p=%v cid=%s err=%v", p, cid, err)
	}

	// Settle it
	settled := e.SettleCurrent(s)
	if settled != cid {
		t.Errorf("SettleCurrent = %q, want %q", settled, cid)
	}
	if !s.doneSet[cid] {
		t.Errorf("expected doneSet[%s] to be true", cid)
	}
}

func TestEngine_RecordDontKnow(t *testing.T) {
	d := testDAG(t)
	r := mustRegistry(t)
	e := NewEngine(d, r)
	s := e.Start()

	_, cid, err := e.NextQuestion(s)
	if err != nil || cid == "" {
		t.Fatalf("NextQuestion: err=%v", err)
	}

	initialBelief := s.beliefs[cid]
	e.RecordDontKnow(s, cid, 5.0, 10.0)

	if s.beliefs[cid] >= initialBelief {
		t.Errorf("expected belief to drop after dont-know, got %f >= %f", s.beliefs[cid], initialBelief)
	}
	if len(s.Attempts) != 1 || s.Attempts[0].Correct {
		t.Errorf("expected 1 incorrect attempt recorded, got %+v", s.Attempts)
	}
	if !s.doneSet[cid] {
		t.Errorf("an admission must settle %q so the run can step down", cid)
	}
}

func TestEngine_FrontierEstimate_And_KnowledgeConfidence(t *testing.T) {
	d := testDAG(t)
	r := mustRegistry(t)
	e := NewEngine(d, r)
	s := e.Start()

	// Initial frontier estimate should be -1 (all beliefs 0.5 < threshold 0.75)
	if idx := e.FrontierEstimate(s); idx != -1 {
		t.Errorf("initial FrontierEstimate = %d, want -1", idx)
	}

	// Elevate belief of third concept above threshold
	s.beliefs[s.order[2].ID] = 0.85
	if idx := e.FrontierEstimate(s); idx != 2 {
		t.Errorf("FrontierEstimate = %d, want 2", idx)
	}

	// KnowledgeConfidence returns copy
	conf := e.KnowledgeConfidence(s)
	if len(conf) != len(s.confidence) {
		t.Errorf("len(KnowledgeConfidence) = %d, want %d", len(conf), len(s.confidence))
	}
}

// A run can end before the probe budget is spent: the budget is what the cover
// would need, and the run stops when the cover settles. The bar must read full
// on that last question, so the denominator is the answers actually given.
func TestProgress_BarIsFullWheneverDone(t *testing.T) {
	e := NewEngine(chainDAG(t, 60), chainRegistry(t, 60))
	s := e.Start()
	if answer(t, e, s, true, true) == "" {
		t.Fatal("expected a first question")
	}

	s.Lock()
	s.State = StateDone
	s.Unlock()

	p := e.Progress(s)
	if !p.Done {
		t.Fatalf("expected done progress: %+v", p)
	}
	if p.Answered != p.ProbeBudget {
		t.Fatalf("bar ends at %d/%d instead of full: %+v", p.Answered, p.ProbeBudget, p)
	}
}

// An admission is a first-probe answer that already says "I do not know". It
// must count as a settled gap, not as an unmeasured concept that gets asked
// again and filed under insufficient evidence.
func TestEngine_AdmissionSettlesAsGap(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	c := s.order[0]

	e.RecordDontKnow(s, c.ID, 5, 60)

	if !s.doneSet[c.ID] {
		t.Error("admission did not settle the concept")
	}
	if s.confidence[c.ID] != 1.0 {
		t.Errorf("admission confidence = %v, want 1.0", s.confidence[c.ID])
	}
	rep := e.Report(s)
	if !domainHas(rep.GapsByDomain, c.Domain, c.Label) {
		t.Errorf("admission was not reported as a gap: %v", rep.GapsByDomain)
	}
	if domainHas(rep.InsufficientEvidenceByDomain, c.Domain, c.Label) {
		t.Errorf("admission was reported as insufficient evidence: %v", rep.InsufficientEvidenceByDomain)
	}
}

// The supplemental probe exists to fill gaps in a short run. It must never
// spend one of its extra questions re-asking a concept the learner disclaimed.
func TestEngine_SupplementalDiagnosticSkipsAdmissions(t *testing.T) {
	e := NewEngine(testDAG(t), mustRegistry(t))
	s := e.Start()
	for _, c := range s.order {
		e.RecordDontKnow(s, c.ID, 5, 60)
	}
	s.Lock()
	next := e.supplementalDiagnostic(s)
	s.Unlock()
	if next != "" {
		t.Errorf("supplemental probe re-asked admitted concept %q", next)
	}
}
