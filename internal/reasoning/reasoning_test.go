package reasoning

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

func loadCatalogue(t *testing.T) []Exercise {
	t.Helper()
	all, err := Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// publicStepForText returns the exact public id the browser received for a
// statement. It uses Public() rather than PublicStepID so the test exercises the
// same signed-id path the client uses.
func publicStepForText(t *testing.T, e *Exercise, text string) string {
	t.Helper()
	for _, s := range e.Public().Steps {
		if s.Text == text {
			return s.ID
		}
	}
	t.Fatalf("%s: no public step for %q", e.ID, text)
	return ""
}

func publicOptionForText(t *testing.T, e *Exercise, text string) string {
	t.Helper()
	for _, o := range e.Public().Options {
		if o.Text == text {
			return o.ID
		}
	}
	t.Fatalf("%s: no public option for %q", e.ID, text)
	return ""
}

// publicOrder maps a private topological order to the ids served in one Public
// call, so a submission is rejected if the grader cannot resolve the ids it
// actually handed out.
func publicOrder(t *testing.T, e *Exercise, private []string) []string {
	t.Helper()
	text := make(map[string]string, len(e.Steps))
	for _, s := range e.Steps {
		text[s.ID] = s.Text
	}
	out := make([]string, len(private))
	for i, id := range private {
		out[i] = publicStepForText(t, e, text[id])
	}
	return out
}

func topologicalOrder(t *testing.T, e *Exercise) []string {
	t.Helper()
	indeg := map[string]int{}
	adj := map[string][]string{}
	for _, s := range e.Steps {
		indeg[s.ID] = 0
	}
	for _, d := range e.Dependencies {
		adj[d.From] = append(adj[d.From], d.To)
		indeg[d.To]++
	}
	ready := []string{}
	for _, s := range e.Steps {
		if indeg[s.ID] == 0 {
			ready = append(ready, s.ID)
		}
	}
	sort.Strings(ready)
	order := []string{}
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
	if len(order) != len(e.Steps) {
		t.Fatalf("%s has a cycle", e.ID)
	}
	return order
}

func TestCatalogueHasTheAdvertisedMix(t *testing.T) {
	all := loadCatalogue(t)
	if len(all) != 150 {
		t.Fatalf("catalogue has %d exercises, want 150", len(all))
	}
	counts := map[Kind]int{}
	domains := map[string]int{}
	seen := map[string]bool{}
	samplers := 0
	for _, e := range all {
		counts[e.Kind]++
		domains[e.Domain]++
		if seen[e.ID] {
			t.Fatalf("duplicate exercise id %q", e.ID)
		}
		seen[e.ID] = true
		if e.IsSampler {
			samplers++
		}
	}
	if counts[KindAssumption] != 48 || counts[KindCounterexample] != 48 || counts[KindProofOrder] != 54 {
		t.Fatalf("kind mix is %v, want 48/48/54", counts)
	}
	if len(domains) != 8 {
		t.Fatalf("catalogue covers %d domains, want 8: %v", len(domains), domains)
	}
	if samplers != 3 {
		t.Fatalf("catalogue has %d samplers, want 3", samplers)
	}
	samplerKinds := map[Kind]bool{}
	for _, e := range all {
		if e.IsSampler {
			samplerKinds[e.Kind] = true
		}
	}
	if len(samplerKinds) != 3 {
		t.Fatalf("samplers cover %d kinds, want 3", len(samplerKinds))
	}
}

func TestReasoningDocMatchesCatalogue(t *testing.T) {
	raw, err := os.ReadFile("../../docs/reasoning-lab.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.Join(strings.Fields(string(raw)), " ")
	for _, want := range []string{
		"The catalogue holds 150 exercises across the eight corpus domains",
		"| Calculus I | 18 |",
		"| Abstract algebra | 18 |",
		"48 assumption identification exercises",
		"54 proof-order exercises",
		"one of that concept's three knowledge points",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/reasoning-lab.md is missing %q", want)
		}
	}
}

func TestCatalogueConceptAndKPAlignment(t *testing.T) {
	type conceptRow struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	}
	known := map[string]map[string]string{}
	for _, e := range loadCatalogue(t) {
		if _, done := known[e.Domain]; done {
			continue
		}
		raw, err := os.ReadFile("../../data/concepts/" + e.Domain + ".json")
		if err != nil {
			t.Fatalf("%s: no concept file for domain %q: %v", e.ID, e.Domain, err)
		}
		var concepts []conceptRow
		if err := json.Unmarshal(raw, &concepts); err != nil {
			t.Fatalf("%s: concept file for %q is malformed: %v", e.ID, e.Domain, err)
		}
		labels := map[string]string{}
		for _, c := range concepts {
			labels[c.ID] = c.Label
		}
		known[e.Domain] = labels
	}
	for _, e := range loadCatalogue(t) {
		label, ok := known[e.Domain][e.ConceptID]
		if !ok {
			t.Errorf("%s maps to unknown concept %q in %s", e.ID, e.ConceptID, e.Domain)
			continue
		}
		if e.ConceptLabel != label {
			t.Errorf("%s concept label %q, corpus says %q", e.ID, e.ConceptLabel, label)
		}
		kpRaw, err := os.ReadFile("../../data/lessons/kp/" + e.ConceptID + ".json")
		if err != nil {
			t.Errorf("%s: no KP shard for %q: %v", e.ID, e.ConceptID, err)
			continue
		}
		var kps []struct {
			Label string `json:"label"`
		}
		if err := json.Unmarshal(kpRaw, &kps); err != nil {
			t.Errorf("%s: KP shard is malformed: %v", e.ID, err)
			continue
		}
		if len(kps) != 3 {
			t.Errorf("%s: %q has %d KPs, want 3", e.ID, e.ConceptID, len(kps))
			continue
		}
		if e.KPOrdinal < 1 || e.KPOrdinal > len(kps) {
			t.Errorf("%s: KP ordinal %d is outside the shard", e.ID, e.KPOrdinal)
			continue
		}
		if got, want := e.KPLabel, kps[e.KPOrdinal-1].Label; got != want {
			t.Errorf("%s: KP label %q, shard says %q", e.ID, got, want)
		}
	}
}

func TestEveryExerciseHasProvenance(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if strings.TrimSpace(e.Origin.SourceTitle) == "" || strings.TrimSpace(e.Origin.Note) == "" {
			t.Errorf("%s has no provenance", e.ID)
		}
	}
}

func TestPublicExercisesCarryNoKey(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		data, err := json.Marshal(e.Public())
		if err != nil {
			t.Fatal(err)
		}
		body := string(data)
		for _, forbidden := range []string{"assumption_roles", "counterexample_answer", "counterexample_verdicts", "dependencies", "sufficient_unnecessary", "irrelevant"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("%s public payload contains %q", e.ID, forbidden)
			}
		}
	}
}

// The served ids must be random per response and must not be the old
// sequential ids. A learner who sees only the payload cannot infer which option
// is correct from its identifier.
func TestPublicIDsAreRandomAndKeyed(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		first := e.Public()
		second := e.Public()
		if e.Kind == KindAssumption || e.Kind == KindCounterexample {
			if len(first.Options) == 0 || len(second.Options) == 0 {
				t.Errorf("%s serves no options", e.ID)
				continue
			}
			for i := range first.Options {
				id := first.Options[i].ID
				if id == "o1" || id == "c1" || strings.HasPrefix(id, "o1.") || strings.HasPrefix(id, "c1.") {
					t.Errorf("%s serves a predictable option id %q", e.ID, id)
				}
				if !strings.Contains(id, ".") {
					t.Errorf("%s option id %q is not a signed id", e.ID, id)
				}
				if id == second.Options[i].ID {
					t.Errorf("%s option id %q is stable across serves", e.ID, id)
				}
				for _, privateID := range []string{"o1", "o2", "o3", "o4", "c1", "c2", "c3", "c4"} {
					if id == privateID {
						t.Errorf("%s exposes private option id %q", e.ID, privateID)
					}
				}
			}
		}
		if e.Kind == KindProofOrder {
			if len(first.Steps) == 0 || len(second.Steps) == 0 {
				t.Errorf("%s serves no steps", e.ID)
				continue
			}
			for i := range first.Steps {
				id := first.Steps[i].ID
				if id == "s1" || strings.HasPrefix(id, "s1.") {
					t.Errorf("%s serves a predictable step id %q", e.ID, id)
				}
				if id == second.Steps[i].ID {
					t.Errorf("%s step id %q is stable across serves", e.ID, id)
				}
				for _, privateID := range []string{"s1", "s2", "s3", "s4", "s5", "s6"} {
					if id == privateID {
						t.Errorf("%s exposes private step id %q", e.ID, privateID)
					}
				}
			}
		}
	}
}

// Submitting every bare option id must never earn credit. This is the direct
// regression for the o1/c1 inference defect.
func TestBarePrivateOptionIDsScoreZero(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		switch e.Kind {
		case KindAssumption:
			for _, id := range []string{"o1", "o2", "o3", "o4"} {
				res := Grade(&e, Submission{Kind: KindAssumption, Selected: []string{id}})
				if res.Correct || res.Score != 0 {
					t.Errorf("%s bare %s scored %+v", e.ID, id, res)
				}
			}
		case KindCounterexample:
			for _, id := range []string{"c1", "c2", "c3", "c4"} {
				res := Grade(&e, Submission{Kind: KindCounterexample, CandidateID: id})
				if res.Correct || res.Score != 0 {
					t.Errorf("%s bare %s scored %+v", e.ID, id, res)
				}
			}
		}
	}
}

func TestTamperedSignedIDsAreRejected(t *testing.T) {
	e, _ := Lookup("reason.proof.binary_search")
	order := topologicalOrder(t, e)
	pub := publicOrder(t, e, order)
	// Change the first character of the MAC. The HMAC check must fail. The last
	// base64 character is a bad choice: its low bits can be padding, so a
	// same-value rewrite can decode to the same bytes.
	tampered := append([]string{}, pub...)
	parts := strings.Split(tampered[0], ".")
	if len(parts) != 3 || parts[2] == "" {
		t.Fatalf("signed id %q has no MAC", tampered[0])
	}
	mac := []byte(parts[2])
	if mac[0] == 'A' {
		mac[0] = 'B'
	} else {
		mac[0] = 'A'
	}
	tampered[0] = parts[0] + "." + parts[1] + "." + string(mac)
	res := Grade(e, Submission{Kind: KindProofOrder, Order: tampered})
	if res.Correct || res.Score != 0 {
		t.Fatalf("tampered id was accepted: %+v", res)
	}
}

func TestFullProofOrderScoresOneHundred(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if e.Kind != KindProofOrder {
			continue
		}
		res := Grade(&e, Submission{Kind: KindProofOrder, Order: publicOrder(t, &e, topologicalOrder(t, &e))})
		if !res.Correct || res.Score != 100 {
			t.Errorf("%s full order: %+v", e.ID, res)
		}
	}
}

func TestAlternativeTopologicalOrderIsFullCredit(t *testing.T) {
	e, ok := Lookup("reason.proof.merge_sort")
	if !ok {
		t.Fatal("missing merge-sort exercise")
	}
	base := topologicalOrder(t, e)
	// s2 and s3 are independent: the induction hypothesis and the split can be
	// stated in either order.
	alt := append([]string{}, base...)
	for i := 0; i+1 < len(alt); i++ {
		if (alt[i] == "s2" && alt[i+1] == "s3") || (alt[i] == "s3" && alt[i+1] == "s2") {
			alt[i], alt[i+1] = alt[i+1], alt[i]
			break
		}
	}
	if strings.Join(base, ",") == strings.Join(alt, ",") {
		t.Fatal("the merge-sort exercise has no independent pair to swap")
	}
	if res := Grade(e, Submission{Kind: KindProofOrder, Order: publicOrder(t, e, alt)}); !res.Correct || res.Score != 100 {
		t.Fatalf("alternative order: %+v", res)
	}
}

func TestProofOrderDependencyViolationEarnsPartialCredit(t *testing.T) {
	e, _ := Lookup("reason.proof.binary_search")
	order := topologicalOrder(t, e)
	pos := map[string]int{}
	for i, id := range order {
		pos[id] = i
	}
	violated := append([]string{}, order...)
	for _, d := range e.Dependencies {
		if pos[d.From]+1 == pos[d.To] {
			violated[pos[d.From]], violated[pos[d.To]] = violated[pos[d.To]], violated[pos[d.From]]
			break
		}
	}
	res := Grade(e, Submission{Kind: KindProofOrder, Order: publicOrder(t, e, violated)})
	if res.Correct || res.Score <= 0 || res.Score >= 100 {
		t.Fatalf("dependency violation: %+v", res)
	}
	if !strings.Contains(res.Feedback, "reversed") {
		t.Fatalf("feedback does not name the reversal: %q", res.Feedback)
	}
}

// The old dependency set admitted s1, s2, s4, s3, s5, which states that the
// discarded half cannot contain the target before comparing and discarding.
func TestBinarySearchRejectsTheIllogicalOrder(t *testing.T) {
	e, _ := Lookup("reason.proof.binary_search")
	res := Grade(e, Submission{Kind: KindProofOrder, Order: publicOrder(t, e, []string{"s1", "s2", "s4", "s3", "s5"})})
	if res.Correct || res.Score >= 100 {
		t.Fatalf("illogical order was accepted: %+v", res)
	}
	valid := Grade(e, Submission{Kind: KindProofOrder, Order: publicOrder(t, e, []string{"s1", "s2", "s3", "s4", "s5"})})
	if !valid.Correct || valid.Score != 100 {
		t.Fatalf("logical order was rejected: %+v", valid)
	}
}

func TestProofOrderUnknownAndDuplicateStepsScoreZero(t *testing.T) {
	e, _ := Lookup("reason.proof.binary_search")
	order := topologicalOrder(t, e)
	pub := publicOrder(t, e, order)
	unknown := Grade(e, Submission{Kind: KindProofOrder, Order: append(append([]string{}, pub...), "s99")})
	if unknown.Score != 0 || !strings.Contains(unknown.Feedback, "Not part of this proof") {
		t.Fatalf("unknown step: %+v", unknown)
	}
	duplicate := Grade(e, Submission{Kind: KindProofOrder, Order: append(append([]string{}, pub...), pub[0])})
	if duplicate.Score != 0 || !strings.Contains(duplicate.Feedback, "Repeated") {
		t.Fatalf("duplicate step: %+v", duplicate)
	}
	missing := Grade(e, Submission{Kind: KindProofOrder, Order: pub[1:]})
	if missing.Score != 0 || !strings.Contains(missing.Feedback, "Still missing") {
		t.Fatalf("missing step: %+v", missing)
	}
}

func TestIDKeyIsStableAcrossReplicas(t *testing.T) {
	t.Setenv("JWT_SECRET", "shared-production-secret")
	first := newIDKey()
	second := newIDKey()
	if len(first) != 32 || string(first) != string(second) {
		t.Fatal("the same JWT_SECRET must produce the same id key")
	}
	t.Setenv("JWT_SECRET", "a-different-secret")
	if string(first) == string(newIDKey()) {
		t.Fatal("a different JWT_SECRET must produce a different id key")
	}
}

func TestTranslateStoresReplayablePrivateIDs(t *testing.T) {
	e, _ := Lookup("reason.proof.binary_search")
	translated := Translate(e, Submission{
		Kind:  KindProofOrder,
		Order: publicOrder(t, e, []string{"s1", "s2", "s3", "s4", "s5"}),
	})
	if strings.Join(translated.Order, ",") != "s1,s2,s3,s4,s5" {
		t.Fatalf("translated order = %v", translated.Order)
	}
	if res := Replay(e, translated); !res.Correct || res.Score != 100 {
		t.Fatalf("stored private submission did not replay: %+v", res)
	}
}

func TestPrivateProofIDsAreRejected(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if e.Kind != KindProofOrder {
			continue
		}
		res := Grade(&e, Submission{Kind: KindProofOrder, Order: topologicalOrder(t, &e)})
		if res.Score != 0 {
			t.Fatalf("%s accepted private ids: %+v", e.ID, res)
		}
	}
}

// An id issued by one serve remains valid after a later serve issues new ids.
// The nonce travels with the id, so this is a replay of a legitimate answer, not
// a bypass: the learner still has to have received the id from the server.
func TestOldServeIDsStillGrade(t *testing.T) {
	e, _ := Lookup("reason.proof.binary_search")
	first := e.Public()
	_ = e.Public()
	order := make([]string, 0, len(e.Steps))
	textByPrivate := map[string]string{}
	for _, s := range e.Steps {
		textByPrivate[s.ID] = s.Text
	}
	for _, privateID := range []string{"s1", "s2", "s3", "s4", "s5"} {
		for _, served := range first.Steps {
			if served.Text == textByPrivate[privateID] {
				order = append(order, served.ID)
				break
			}
		}
	}
	if len(order) != 5 {
		t.Fatalf("built %d ids, want 5", len(order))
	}
	if res := Grade(e, Submission{Kind: KindProofOrder, Order: order}); !res.Correct || res.Score != 100 {
		t.Fatalf("old serve ids no longer grade: %+v", res)
	}
}

func TestIDsAreBoundToTheirExercise(t *testing.T) {
	all := loadCatalogue(t)
	for i := range all {
		a := &all[i]
		pub := a.Public()
		var foreignID string
		switch a.Kind {
		case KindAssumption, KindCounterexample:
			foreignID = pub.Options[0].ID
		case KindProofOrder:
			foreignID = pub.Steps[0].ID
		}
		for j := range all {
			b := &all[j]
			if a.ID == b.ID || a.Kind != b.Kind {
				continue
			}
			var res Result
			switch b.Kind {
			case KindAssumption:
				res = Grade(b, Submission{Kind: KindAssumption, Selected: []string{foreignID}})
			case KindCounterexample:
				res = Grade(b, Submission{Kind: KindCounterexample, CandidateID: foreignID})
			case KindProofOrder:
				res = Grade(b, Submission{Kind: KindProofOrder, Order: []string{foreignID}})
			}
			if res.Correct || res.Score != 0 {
				t.Errorf("%s accepted an id issued for %s: %+v", b.ID, a.ID, res)
			}
		}
	}
}

func TestAssumptionGradingUsesSignedIDs(t *testing.T) {
	e, _ := Lookup("reason.assumption.binary_search")
	selected := make([]string, 0, len(e.Options))
	for _, o := range e.Options {
		if e.AssumptionRoles[o.ID] == RoleNecessary {
			selected = append(selected, publicOptionForText(t, e, o.Text))
		}
	}
	full := Grade(e, Submission{Kind: KindAssumption, Selected: selected})
	if !full.Correct || full.Score != 100 {
		t.Fatalf("necessary assumptions only: %+v", full)
	}
	irrelevant := ""
	for _, o := range e.Options {
		if e.AssumptionRoles[o.ID] == RoleIrrelevant {
			irrelevant = publicOptionForText(t, e, o.Text)
			break
		}
	}
	irr := Grade(e, Submission{Kind: KindAssumption, Selected: append(append([]string{}, selected...), irrelevant)})
	if irr.Correct || irr.Score != 90 {
		t.Fatalf("irrelevant assumption: %+v", irr)
	}
	empty := Grade(e, Submission{Kind: KindAssumption})
	if empty.Score != 0 {
		t.Fatalf("empty selection: %+v", empty)
	}

	m, _ := Lookup("reason.assumption.merge_recurrence")
	mNecessary := make([]string, 0, len(m.Options))
	overstrong := ""
	for _, o := range m.Options {
		switch m.AssumptionRoles[o.ID] {
		case RoleNecessary:
			mNecessary = append(mNecessary, publicOptionForText(t, m, o.Text))
		case RoleSufficient:
			overstrong = publicOptionForText(t, m, o.Text)
		}
	}
	over := Grade(m, Submission{Kind: KindAssumption, Selected: append(append([]string{}, mNecessary...), overstrong)})
	if over.Correct || over.Score != 95 {
		t.Fatalf("sufficient but unnecessary: %+v", over)
	}
}

func TestAssumptionPromptsAskForNecessaryConditions(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if e.Kind != KindAssumption {
			continue
		}
		if !strings.HasPrefix(e.Prompt, "Select every") {
			t.Errorf("%s prompt is not a multi-select question: %q", e.ID, e.Prompt)
		}
		if strings.Contains(e.Prompt, "Classify") {
			t.Errorf("%s asks the learner to classify but the control is multi-select", e.ID)
		}
	}
}

func TestCounterexampleGradingUsesSignedIDs(t *testing.T) {
	e, _ := Lookup("reason.counterexample.stable_sort")
	right := Grade(e, Submission{Kind: KindCounterexample, CandidateID: publicOptionForText(t, e, "Heapsort.")})
	if !right.Correct || right.Score != 100 {
		t.Fatalf("correct counterexample: %+v", right)
	}
	wrong := Grade(e, Submission{Kind: KindCounterexample, CandidateID: publicOptionForText(t, e, "Merge sort.")})
	if wrong.Correct || wrong.Score != 0 {
		t.Fatalf("wrong counterexample: %+v", wrong)
	}
	unknown := Grade(e, Submission{Kind: KindCounterexample, CandidateID: "c99"})
	if unknown.Score != 0 {
		t.Fatalf("unknown counterexample: %+v", unknown)
	}
}

func TestShortKindNamesAreAccepted(t *testing.T) {
	e, _ := Lookup("reason.assumption.binary_search")
	selected := make([]string, 0, len(e.Options))
	for _, o := range e.Options {
		if e.AssumptionRoles[o.ID] == RoleNecessary {
			selected = append(selected, publicOptionForText(t, e, o.Text))
		}
	}
	if res := Grade(e, Submission{Kind: "assumption", Selected: selected}); !res.Correct {
		t.Fatalf("short kind name: %+v", res)
	}
}

func TestValidateRejectsDuplicateDependencies(t *testing.T) {
	e, ok := Lookup("reason.proof.binary_search")
	if !ok {
		t.Fatal("missing binary-search exercise")
	}
	e.Dependencies = append(e.Dependencies, e.Dependencies[0])
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "duplicate dependency") {
		t.Fatalf("duplicate dependency error = %v", err)
	}
}

func TestCatalogueCopiesNestedState(t *testing.T) {
	all := loadCatalogue(t)
	var assumption *Exercise
	for i := range all {
		if all[i].Kind == KindAssumption {
			assumption = &all[i]
			break
		}
	}
	if assumption == nil {
		t.Fatal("no assumption exercise")
	}
	assumption.Options[0].Text = "mutated"
	for id := range assumption.AssumptionRoles {
		assumption.AssumptionRoles[id] = RoleIrrelevant
	}
	again, ok := Lookup(assumption.ID)
	if !ok {
		t.Fatal("lookup failed")
	}
	if again.Options[0].Text == "mutated" {
		t.Fatal("Lookup returned a shared option slice")
	}
	for id, role := range again.AssumptionRoles {
		if role == RoleIrrelevant && id == "o1" {
			t.Fatal("Lookup returned a shared role map")
		}
	}
}

func TestEveryAssumptionRoleIsPinned(t *testing.T) {
	want := map[string]map[string]Role{
		"reason.assumption.binary_search": {
			"o1": RoleNecessary, "o2": RoleIrrelevant, "o3": RoleNecessary, "o4": RoleIrrelevant, "o5": RoleNecessary,
		},
		"reason.assumption.merge_recurrence": {
			"o1": RoleSufficient, "o2": RoleNecessary, "o3": RoleIrrelevant, "o4": RoleNecessary,
		},
		"reason.assumption.union_find": {
			"o1": RoleNecessary, "o2": RoleNecessary, "o3": RoleNecessary, "o4": RoleIrrelevant,
		},
		"reason.assumption.dijkstra": {
			"o1": RoleNecessary, "o2": RoleSufficient, "o3": RoleIrrelevant, "o4": RoleIrrelevant,
		},
		"reason.assumption.avl_height": {
			"o1": RoleNecessary, "o2": RoleSufficient, "o3": RoleIrrelevant, "o4": RoleIrrelevant,
		},
		"reason.assumption.kruskal": {
			"o1": RoleNecessary, "o2": RoleIrrelevant, "o3": RoleNecessary, "o4": RoleSufficient,
		},
	}
	for id, roles := range want {
		e, ok := Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if len(e.AssumptionRoles) != len(roles) {
			t.Fatalf("%s has %d roles, want %d", id, len(e.AssumptionRoles), len(roles))
		}
		for option, role := range roles {
			if got := e.AssumptionRoles[option]; got != role {
				t.Errorf("%s %s = %q, want %q", id, option, got, role)
			}
		}
	}
}

func TestEveryCounterexampleVerdictIsPinned(t *testing.T) {
	type wantVerdict struct {
		hypotheses bool
		conclusion bool
	}
	want := map[string]map[string]wantVerdict{
		"reason.counterexample.stable_sort": {
			"c1": {true, false}, "c2": {true, true}, "c3": {false, true}, "c4": {false, true},
		},
		"reason.counterexample.bfs_vs_dfs": {
			"c1": {true, true}, "c2": {true, true}, "c3": {true, false}, "c4": {true, true},
		},
		"reason.counterexample.asymptotic_constants": {
			"c1": {true, false}, "c2": {true, true}, "c3": {false, true}, "c4": {false, true},
		},
		"reason.counterexample.bst_height": {
			"c1": {true, false}, "c2": {true, true}, "c3": {true, true}, "c4": {true, true},
		},
		"reason.counterexample.hash_worst_case": {
			"c1": {true, false}, "c2": {true, true}, "c3": {true, true}, "c4": {true, true},
		},
		"reason.counterexample.bfs_weighted": {
			"c1": {true, false}, "c2": {true, true}, "c3": {true, true}, "c4": {true, true},
		},
	}
	for id, verdicts := range want {
		e, ok := Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if len(e.CounterexampleVerdicts) != len(verdicts) {
			t.Fatalf("%s has %d verdicts, want %d", id, len(e.CounterexampleVerdicts), len(verdicts))
		}
		for option, expected := range verdicts {
			got := e.CounterexampleVerdicts[option]
			if got.HypothesesHold != expected.hypotheses || got.ConclusionHold != expected.conclusion {
				t.Errorf("%s %s = %+v, want %+v", id, option, got, expected)
			}
		}
	}
}

func TestAssumptionRolesMatchTheAudit(t *testing.T) {
	e, _ := Lookup("reason.assumption.merge_recurrence")
	if got := e.AssumptionRoles["o1"]; got != RoleSufficient {
		t.Fatalf("merge o1 role = %q, want sufficient: a 1/3-2/3 split still gives O(n log n)", got)
	}
	if got := e.AssumptionRoles["o4"]; got != RoleNecessary {
		t.Fatalf("merge o4 role = %q, want necessary", got)
	}
	u, _ := Lookup("reason.assumption.union_find")
	if got := u.AssumptionRoles["o3"]; got != RoleNecessary {
		t.Fatalf("union-find o3 role = %q, want necessary", got)
	}
}

func TestUnionFindRankStepIsCorrect(t *testing.T) {
	e, _ := Lookup("reason.proof.union_find_rank")
	for _, s := range e.Steps {
		if s.ID != "s4" {
			continue
		}
		if strings.Contains(s.Text, "doubles") {
			t.Fatalf("rank step still claims doubling: %q", s.Text)
		}
		if !strings.Contains(s.Text, "rank") || !strings.Contains(s.Text, "2^r") {
			t.Fatalf("rank step does not state the rank-size bound: %q", s.Text)
		}
		return
	}
	t.Fatal("missing s4")
}

func TestInductionProofsStateABaseCase(t *testing.T) {
	for _, id := range []string{"reason.proof.merge_sort", "reason.proof.quick_sort"} {
		e, ok := Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		found := false
		for _, s := range e.Steps {
			if strings.Contains(s.Text, "length zero or one") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s has no base case", id)
		}
	}
}

func TestEveryExerciseExplainsItsAnswer(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if strings.TrimSpace(e.Explanation) == "" {
			t.Errorf("%s has no explanation", e.ID)
		}
		if len(e.Explanation) > 600 {
			t.Errorf("%s explanation is %d characters, longer than a concise reason", e.ID, len(e.Explanation))
		}
	}
}

func TestEveryCounterexampleHasBothKindsOfDistractor(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if e.Kind != KindCounterexample || e.Domain == "data_structures_algorithms" {
			continue
		}
		var hypothesisFails, conclusionHolds bool
		for _, v := range e.CounterexampleVerdicts {
			if !v.HypothesesHold {
				hypothesisFails = true
			}
			if v.HypothesesHold && v.ConclusionHold {
				conclusionHolds = true
			}
		}
		if !hypothesisFails {
			t.Errorf("%s has no candidate that fails the hypotheses", e.ID)
		}
		if !conclusionHolds {
			t.Errorf("%s has no candidate where the conclusion still holds", e.ID)
		}
	}
}

func TestGradeRevealsTheExplanationOnlyOnACorrectAnswer(t *testing.T) {
	e, ok := Lookup("reason.counterexample.stable_sort")
	if !ok {
		t.Fatal("missing counterexample")
	}
	wrong := Grade(e, Submission{Kind: KindCounterexample, CandidateID: publicOptionForText(t, e, "Merge sort.")})
	if wrong.Explanation != "" {
		t.Fatalf("a first miss revealed the explanation: %+v", wrong)
	}
	right := Grade(e, Submission{Kind: KindCounterexample, CandidateID: publicOptionForText(t, e, "Heapsort.")})
	if !right.Correct || right.Explanation != e.Explanation {
		t.Fatalf("a correct answer did not carry the explanation: %+v", right)
	}
}

func TestSamplersCoverThreeDomainsAndKinds(t *testing.T) {
	domains := map[string]bool{}
	kinds := map[Kind]bool{}
	for _, e := range loadCatalogue(t) {
		if !e.IsSampler {
			continue
		}
		domains[e.Domain] = true
		kinds[e.Kind] = true
	}
	if len(domains) != 3 {
		t.Fatalf("samplers cover %d domains, want 3", len(domains))
	}
	if len(kinds) != 3 {
		t.Fatalf("samplers cover %d kinds, want 3", len(kinds))
	}
}

// normalizeOptionText collapses the whitespace and case that would let two
// options say the same thing twice.
func normalizeOptionText(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func TestCatalogueOptionsAreDistinct(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		seen := map[string]string{}
		for _, o := range e.Options {
			key := normalizeOptionText(o.Text)
			if key == "" {
				t.Errorf("%s option %s is empty", e.ID, o.ID)
				continue
			}
			if prev, ok := seen[key]; ok {
				t.Errorf("%s options %s and %s say the same thing: %q", e.ID, prev, o.ID, o.Text)
			}
			seen[key] = o.ID
		}
	}
}

func TestCatalogueLaTeXIsBalanced(t *testing.T) {
	fields := func(e Exercise) map[string]string {
		out := map[string]string{"prompt": e.Prompt, "explanation": e.Explanation}
		for _, o := range e.Options {
			out["option "+o.ID] = o.Text
		}
		for _, s := range e.Steps {
			out["step "+s.ID] = s.Text
		}
		return out
	}
	for _, e := range loadCatalogue(t) {
		for name, text := range fields(e) {
			if strings.Count(text, "$")%2 != 0 {
				t.Errorf("%s %s has an odd number of dollar signs: %q", e.ID, name, text)
			}
			if strings.Contains(text, "$ $") || strings.Contains(text, "$$") {
				t.Errorf("%s %s has an empty delimiter: %q", e.ID, name, text)
			}
		}
	}
}

func TestEveryCounterexampleHasExactlyOneBreak(t *testing.T) {
	for _, e := range loadCatalogue(t) {
		if e.Kind != KindCounterexample {
			continue
		}
		breaks := 0
		for _, v := range e.CounterexampleVerdicts {
			if v.HypothesesHold && !v.ConclusionHold {
				breaks++
			}
		}
		if breaks != 1 {
			t.Errorf("%s has %d candidates that break the claim, want exactly 1", e.ID, breaks)
		}
	}
}
