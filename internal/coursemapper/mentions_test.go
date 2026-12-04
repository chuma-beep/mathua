package coursemapper

import (
	"strings"
	"testing"
)

func TestMentionsScanTypedNotesFixtureA(t *testing.T) {
	dag := mustLoadDAG(t)
	mapper := NewMapper(dag)

	notes := `
## Real Analysis Notes

### Uniform Continuity
A function f is defined as uniformly continuous on a set S when for every epsilon there is one delta that works across all pairs.
Example: f(x) = 2x is uniformly continuous on the real line.

### Mean Value Theorem
By the mean value theorem, a continuous function on a closed interval that is differentiable on the open interval attains its average slope.
We apply the mean value theorem again to prove monotonicity.

### Taylor Series
Definition: the Taylor series of an infinitely differentiable function expands f around a center point.
Worked example: compute the Maclaurin series of e^x.

### Chain Rule
We apply the chain rule when differentiating composite functions.
Example: differentiate sin(x^2) with the chain rule.
`
	doc, ct, err := Extract([]byte(notes), 200)
	if err != nil {
		t.Fatalf("Extract markdown notes: %v", err)
	}
	if ct != "text/markdown" {
		t.Fatalf("content type = %q, want text/markdown", ct)
	}
	scan := mapper.ScanMentions(doc.Segments)
	found := map[string]MentionMatch{}
	for _, m := range scan.Accepted {
		found[m.ConceptID] = m
		if dag.Concept(m.ConceptID) == nil {
			t.Fatalf("invariant I1 violated: unknown concept id %q", m.ConceptID)
		}
	}
	for _, want := range []string{"calc.deriv.mvt", "calc.series.taylor", "calc.deriv.chain_rule"} {
		if _, ok := found[want]; !ok {
			t.Fatalf("expected concept %q in accepted mentions, got %v", want, found)
		}
	}
	// Verify document-order preservation (R4.13): mean value theorem appears before chain rule.
	mvtOrder := found["calc.deriv.mvt"].FirstOrder
	chainOrder := found["calc.deriv.chain_rule"].FirstOrder
	if mvtOrder >= chainOrder {
		t.Fatalf("order violated: mvt=%d should precede chain_rule=%d", mvtOrder, chainOrder)
	}
}

func TestMentionsScanStrongEvidenceSingleMentionFixtureB(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))

	seg := Segment{
		Page:    1,
		EndPage: 1,
		Text:    "Definition: the mean value theorem states that a smooth curve achieves its secant slope.",
	}
	res := mapper.ScanMentions([]Segment{seg})
	found := false
	for _, m := range res.Accepted {
		if m.ConceptID == "calc.deriv.mvt" {
			found = true
			if m.Mentions != 1 || m.StrongCount != 1 {
				t.Fatalf("expected 1 strong mention, got %+v", m)
			}
		}
	}
	if !found {
		t.Fatalf("expected single strong definition mention to be accepted, got %+v", res.Accepted)
	}
}

func TestMentionsScanProseWithoutConceptsFixtureC(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))

	prose := `
Mathematics has been studied for thousands of years across many cultures.
Students enjoy discussing clever arguments, drinking coffee in the library
and preparing thoughtfully for upcoming autumn seminars together.
`
	doc, _, err := Extract([]byte(prose), 200)
	if err != nil {
		t.Fatalf("Extract prose: %v", err)
	}
	topics := mapper.MapDocument(doc)
	if len(topics) != 0 {
		t.Fatalf("expected 0 topics for concept-free prose, got %+v", topics)
	}
	if doc.Origin != OriginEmpty || doc.EmptyReason != EmptyReasonNoConcepts {
		t.Fatalf("got origin=%q empty_reason=%q, want empty/no_concepts", doc.Origin, doc.EmptyReason)
	}
}

func TestMentionsScanNoSubstringFalseMatchesAndLongestMasking(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))

	// "lim" must not match "limit"; "serial" must not match "series" (R4.7).
	seg := Segment{
		Page:    1,
		EndPage: 1,
		Text:    "The serial lim parameter is set twice: serial lim and serial lim.",
	}
	res := mapper.ScanMentions([]Segment{seg})
	for _, m := range res.Accepted {
		if strings.Contains(m.ConceptID, "limit") || strings.Contains(m.ConceptID, "series") {
			t.Fatalf("substring false match accepted: %+v", m)
		}
	}

	// Longest match masking: "chain rule" consumes both tokens (R4.6).
	maskSeg := Segment{
		Page:    1,
		EndPage: 1,
		Text:    "Example: use the chain rule here. Example: use the chain rule again.",
	}
	maskRes := mapper.ScanMentions([]Segment{maskSeg})
	if len(maskRes.Accepted) == 0 || maskRes.Accepted[0].ConceptID != "calc.deriv.chain_rule" {
		t.Fatalf("expected calc.deriv.chain_rule, got %+v", maskRes.Accepted)
	}
}

func TestMentionsRescueExcludesSiblingConcepts(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))

	section := "Definition: we apply the chain rule and the mean value theorem and Taylor series here."
	exclude := map[string]bool{"calc.deriv.chain_rule": true}
	candidates := mapper.Rescue(section, 2, exclude)
	if len(candidates) == 0 || len(candidates) > 3 {
		t.Fatalf("expected 1..3 rescue candidates, got %d (%+v)", len(candidates), candidates)
	}
	for _, c := range candidates {
		if c.ConceptID == "calc.deriv.chain_rule" {
			t.Fatalf("rescue failed to exclude sibling concept %q", c.ConceptID)
		}
	}
}

func TestEmptyTextAndUnsupportedFormats(t *testing.T) {
	doc, ct, err := Extract([]byte("   \n\n  "), 200)
	if err != nil {
		t.Fatalf("empty text should not error, got %v", err)
	}
	if ct != "text/plain" || doc.Origin != OriginEmpty || doc.EmptyReason != EmptyReasonNoText {
		t.Fatalf("got ct=%q origin=%q empty_reason=%q", ct, doc.Origin, doc.EmptyReason)
	}

	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	if _, _, err := Extract(jpeg, 200); err == nil || !strings.Contains(err.Error(), "JPEG") {
		t.Fatalf("expected JPEG-specific error, got %v", err)
	}
}

func TestMentionsSkipsExamRegulationsAndBibliography(t *testing.T) {
	mapper := NewMapper(mustLoadDAG(t))
	segs := []Segment{
		{
			Heading: "Examination Regulations",
			Level:   1,
			Page:    1,
			Text:    "To achieve honours you will need to achieve a weighted average of 59.5 across all papers. The weighted mean of your marks determines degree classification.",
		},
		{
			Heading: "Paper A2: Analysis",
			Level:   1,
			Page:    2,
			Text: "We define the mean value theorem and the chain rule for differentiable functions.\n" +
				"You will need to achieve a weighted average of 59.5 to pass Part A.\n" +
				"References\n" +
				"Pomerance, C. (2008). The Quadratic Sieve and Factoring Algorithms. Springer, pp. 12-40.\n" +
				"Crandall, R. & Pomerance, C. (2005). Prime Numbers: Quadratic Sieve. Springer, 2nd edition, ISBN 0-387-25282-7.",
		},
	}
	res := mapper.ScanMentions(segs)
	for _, m := range res.Accepted {
		low := strings.ToLower(m.ConceptLabel)
		if strings.Contains(low, "weighted") || strings.Contains(low, "quadratic sieve") {
			t.Fatalf("false positive leaked from regulations or bibliography: %+v", m)
		}
	}
	foundMVT := false
	for _, m := range res.Accepted {
		if strings.Contains(strings.ToLower(m.ConceptLabel), "mean value theorem") {
			foundMVT = true
		}
	}
	if !foundMVT {
		t.Fatalf("expected real math concept Mean Value Theorem to survive filtering, got %+v", res.Accepted)
	}
}

func TestParseBBoxLinesSplitsMultiColumnHeaders(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0"?>
<doc>
  <page width="612" height="792">
    <word xMin="40" yMin="60" xMax="95" yMax="76">Analysis</word>
    <word xMin="99" yMin="60" xMax="104" yMax="76">I</word>
    <word xMin="210" yMin="60" xMax="280" yMax="76">Probability</word>
    <word xMin="360" yMin="60" xMax="402" yMax="76">Vector</word>
    <word xMin="406" yMin="60" xMax="460" yMax="76">Calculus</word>
    <word xMin="510" yMin="60" xMax="570" yMax="76">Dynamics</word>
  </page>
</doc>`)
	lines := parseBBoxLines(xmlData)
	if len(lines) != 4 {
		t.Fatalf("expected 4 separated column headings, got %d: %+v", len(lines), lines)
	}
	want := []string{"Analysis I", "Probability", "Vector Calculus", "Dynamics"}
	for i, w := range want {
		if lines[i].Text != w {
			t.Fatalf("column %d = %q, want %q", i, lines[i].Text, w)
		}
	}

	cols := splitLayoutColumns("Analysis I          Probability          Vector Calculus          Dynamics")
	if len(cols) != 4 {
		t.Fatalf("splitLayoutColumns = %#v, want 4 columns", cols)
	}
	toc := splitLayoutColumns("1.1 Vector Spaces                    12")
	if len(toc) != 1 || toc[0] != "1.1 Vector Spaces 12" {
		t.Fatalf("splitLayoutColumns should preserve TOC page number, got %#v", toc)
	}
}
