package coursemapper

import (
	"strings"
	"testing"
)

// mth281Pages mirrors the shape of a NOUN style course guide: a contents page
// with dotted leaders, a running header on every page, and one CONTENTS block
// per unit whose sections carry no page numbers. It is a fixture, not a copy of
// any real course book.
func mth281Pages() []PageText {
	const header = "MTH 281 MTH 281 COURSE GUIDECOURSE GUIDE"
	return []PageText{
		{Page: 1, Text: header + `
NATIONAL OPEN UNIVERSITY OF NIGERIA
MATHEMATICAL METHODS I
CONTENTS                                                              PAGE
Unit 1: Functions and Limits ............................................  5
Unit 2: Differentiation ................................................. 11
Unit 3: Sequences and Series ............................................ 18
Unit 4: Numerical Integration ........................................... 25
Unit 5: Partial Differentiation ......................................... 31
`},
		{Page: 2, Text: header + `
UNIT 1: FUNCTIONS AND LIMITS
CONTENTS
1.1 Real Numbers and Intervals
1.2 Functions and Their Graphs
1.3 Limits of Functions
1.4 Continuity
1.5 Properties of Continuous Functions
1.0 Introduction
A function assigns to every input exactly one output, and limits describe
what a function approaches without necessarily reaching.
`},
		{Page: 3, Text: header + `
UNIT 2: DIFFERENTIATION
CONTENTS
2.1 Definition of the Derivative
2.2 Rules of Differentiation
2.3 Function of a Function
2.4 Higher Derivatives and Leibnitz's Formula
2.5 Rates of Change
2.6 Limits Revisited
1.0 Introduction
The derivative measures the instantaneous rate of change of a function.
`},
		{Page: 4, Text: header + `
UNIT 3: SEQUENCES AND SERIES
CONTENTS
3.1 Definition of a Sequence
3.2 Convergence of Sequences
3.3 Infinite Series
3.4 Tests for Convergence
3.5 Power Series
3.6 Maclaurin and Taylor Series
1.0 Introduction
A series adds the terms of a sequence and may or may not settle on a total.
`},
		{Page: 5, Text: header + `
UNIT 4: NUMERICAL INTEGRATION
CONTENTS
4.1 Trapezium Rule
4.2 Simpson's Rule
4.3 Error Estimates
4.4 Applications
1.0 Introduction
Numerical integration approximates a definite integral from sampled values.
`},
		{Page: 6, Text: header + `
UNIT 5: PARTIAL DIFFERENTIATION
CONTENTS
5.1 Partial Derivatives
5.2 Total Differential
5.3 Chain Rule for Several Variables
5.4 Higher Order Partial Derivatives
5.5 Stationary Points
1.0 Introduction
A partial derivative differentiates a function of several variables with
respect to one variable while holding the others fixed.
`},
		{Page: 7, Text: header + `
TUTOR-MARKED ASSIGNMENT
Answer all the questions in this unit and submit them to your tutor.
REFERENCES AND FURTHER READING
Stroud, K. A. Engineering Mathematics.
`},
	}
}

func TestMTH281StructuralDigest(t *testing.T) {
	pages := mth281Pages()
	digest := BuildStructuralDigest(pages, DigestMaxChars)
	if len(digest) > DigestMaxChars {
		t.Fatalf("digest is %d characters, want at most %d", len(digest), DigestMaxChars)
	}
	if strings.Contains(digest, "COURSE GUIDECOURSE GUIDE") {
		t.Fatalf("digest kept the running header:\n%s", digest)
	}
	for _, want := range []string{"=== PAGE 1 ===", "UNIT 3: SEQUENCES AND SERIES", "Trapezium Rule"} {
		if !strings.Contains(digest, want) {
			t.Fatalf("digest is missing %q:\n%s", want, digest)
		}
	}
}

func TestMTH281OutlineParsing(t *testing.T) {
	topics := parseOutlinePages(mth281Pages())
	if len(topics) < 25 {
		t.Fatalf("parsed %d topics, want at least 25: %+v", len(topics), topics)
	}
	byName := map[string]ExtractedTopic{}
	for _, topic := range topics {
		byName[topic.Name] = topic
		if boilerplateRE.MatchString(strings.ToLower(topic.Name)) {
			t.Fatalf("parser kept boilerplate %q", topic.Name)
		}
	}
	for name, parent := range map[string]string{
		"Definition of a Sequence": "Unit 3: Sequences and Series",
		"Trapezium Rule":           "Unit 4: Numerical Integration",
		"Partial Derivatives":      "Unit 5: Partial Differentiation",
	} {
		topic, ok := byName[name]
		if !ok {
			t.Fatalf("parser dropped %q; got %v", name, sortedNames(topics))
		}
		if !strings.EqualFold(topic.Parent, parent) {
			t.Fatalf("%q has parent %q, want %q", name, topic.Parent, parent)
		}
	}
}

func TestMTH281MappingResolvesTheCourse(t *testing.T) {
	topics := parseOutlinePages(mth281Pages())
	mapper := NewMapper(mustLoadDAG(t))
	mapped := mapper.MapDocument(&ExtractedDocument{Topics: topics})

	byName := map[string]Topic{}
	domains := map[string]bool{}
	for _, topic := range mapped {
		byName[topic.OriginalName] = topic
		if topic.ConceptID == "" {
			continue
		}
		if concept := mapper.dag.Concept(topic.ConceptID); concept != nil {
			domains[concept.Domain] = true
		}
	}
	for name, want := range map[string]string{
		"Trapezium Rule": "calc.integral.trapezoid",
		"Simpson's Rule": "calc.integral.simpson",
		"Higher Derivatives and Leibnitz's Formula": "calc.deriv.leibniz_rule",
		"Function of a Function":                    "calc.deriv.chain_rule",
		"Maclaurin and Taylor Series":               "calc.series.taylor",
	} {
		topic, ok := byName[name]
		if !ok {
			t.Fatalf("mapping lost %q", name)
		}
		if topic.ConceptID != want {
			t.Fatalf("%q mapped to %q, want %q (rationale %q)", name, topic.ConceptID, want, topic.Rationale)
		}
	}
	for _, want := range []string{"calc1", "calc2", "calc3", "numerical_analysis"} {
		if !domains[want] {
			t.Fatalf("mapping never reached the %s domain: %v", want, domains)
		}
	}
}

func sortedNames(topics []ExtractedTopic) []string {
	names := make([]string, len(topics))
	for i, topic := range topics {
		names[i] = topic.Name
	}
	return names
}

// mth281RealPages mirrors the layout of the real NOUN MTH 281 guide: front
// matter with a prose introduction and course aims, a contents page that names
// the units, then a MODULE 1 block whose unit headings wrap and whose sections
// restart at 3.1.
func mth281RealPages() []PageText {
	const header = "MTH 281 MTH 281 COURSE GUIDECOURSE GUIDE"
	return []PageText{
		{Page: 1, Text: header + `
NATIONAL OPEN UNIVERSITY OF NIGERIA
MATHEMATICAL METHODS I
`},
		{Page: 3, Text: header + `
CONTENTS                                                              PAGE
Introduction ............................................................  iv
Course Aims .............................................................  iv
Study Units .............................................................. v
`},
		{Page: 4, Text: header + `
INTRODUCTION
Mathematical Methods I introduces the tools that a science student needs in
order to describe change. The course begins with limits and continuity, then
moves to differentiation of one and several variables, then to series and
finally to numerical integration of functions that have no elementary
antiderivative.
COURSE AIMS
The course aims to help you compute limits, differentiate functions of several
variables and approximate definite integrals.
`},
		{Page: 6, Text: header + `
MAIN COURSE
CONTENT                                                               PAGES
Unit 1  Limit, Continuity and Differentiability .........................  1
Unit 2  Partial Differentiation ......................................... 21
Unit 3  Convergence of Infinite Series .................................. 45
Unit 4  Taylor and Maclaurin Series ..................................... 66
Unit 5  Numerical Integrations .......................................... 91
`},
		{Page: 7, Text: header + `
MODULE 1
Unit 1
Unit 2
Unit 3
Unit 4
Unit 5
UNIT 1   LIMITS, CONTINUITY AND
DIFFERENTIABILITY
CONTENTS
1.0 Introduction
2.0 Objectives
3.0 Main Content
3.1 Limits
3.2 Continuous and Discontinuous Functions
3.3 Differentiability
3.4 Continuity and Differentiability
3.5 Rolle's Theorem and the Mean-Value Theorem
3.6 Higher Derivatives and Leibnitz's Formula
3.7 Maxima and Minima
4.0 Conclusion
6.0 Tutor-Marked Assignment
7.0 References/Further Reading
1.0 INTRODUCTION
Limits describe what a function approaches, and continuity says the approach
reaches the value.
3.1 Limits
1.1 Find the limit of sin(x)/x as x tends to zero.
`},
		{Page: 8, Text: header + `
UNIT 2   PARTIAL DIFFERENTIATION
CONTENTS
1.0 Introduction
3.1 Functions of Several Independent Variables
3.2 First Partial Derivatives
3.3 Function of a Function
3.4 Higher Partial Derivatives
3.5 Total Derivatives
3.6 Implicit Differentiation
3.8 Euler's Theorem
3.9 Change of Variables
1.0 INTRODUCTION
A multivariable chain rule composes a function of several variables with a
curve, and the total derivative records the rate along that curve.
`},
		{Page: 9, Text: header + `
UNIT 3   CONVERGENCE OF INFINITE SERIES
CONTENTS
1.0 Introduction
3.1 Definition
3.3 Series of Positive Terms
3.4 Alternating Series
3.5 Absolute Convergence and Conditional Convergence
3.9 Power Series
1.0 INTRODUCTION
A series converges when its partial sums approach a limit.
`},
		{Page: 10, Text: header + `
UNIT 4   TAYLOR AND MACLAURIN SERIES
CONTENTS
1.0 Introduction
3.1 Taylor's Theorem
3.2 Standard Expansions
3.3 Evaluation of Limits
1.0 INTRODUCTION
Taylor's theorem writes a function as a polynomial plus a remainder.
`},
		{Page: 11, Text: header + `
UNIT 5   NUMERICAL INTEGRATIONS
CONTENTS
1.0 Introduction
3.1 Trapezium Rule
3.2 Simpson's Rule
3.4 Series Expansion Method
1.0 INTRODUCTION
Numerical integration approximates a definite integral from sampled values.
`},
	}
}

func TestMTH281RealFrontMatterDoesNotBecomeTopics(t *testing.T) {
	topics := parseOutlinePages(mth281RealPages())
	if len(topics) < 25 {
		t.Fatalf("parsed %d topics, want at least 25: %v", len(topics), sortedNames(topics))
	}
	for _, topic := range topics {
		switch strings.ToLower(topic.Name) {
		case "introduction", "course aims", "study units", "contents":
			t.Fatalf("front matter became a topic: %q", topic.Name)
		}
	}
	byName := map[string]ExtractedTopic{}
	for _, topic := range topics {
		byName[topic.Name] = topic
	}
	for name, parent := range map[string]string{
		"First Partial Derivatives": "Unit 2: Partial Differentiation",
		"Trapezium Rule":            "Unit 5: Numerical Integrations",
		"Power Series":              "Unit 3: Convergence of Infinite Series",
	} {
		topic, ok := byName[name]
		if !ok {
			t.Fatalf("parser dropped %q; got %v", name, sortedNames(topics))
		}
		if !strings.EqualFold(topic.Parent, parent) {
			t.Fatalf("%q has parent %q, want %q", name, topic.Parent, parent)
		}
	}
}

func TestMTH281RealMappingResolvesTheCourse(t *testing.T) {
	topics := parseOutlinePages(mth281RealPages())
	mapper := NewMapper(mustLoadDAG(t))
	mapped := mapper.MapDocument(&ExtractedDocument{Topics: topics})
	byName := map[string]Topic{}
	for _, topic := range mapped {
		byName[topic.OriginalName] = topic
	}
	cases := []struct {
		name string
		want []string
	}{
		{"Continuous and Discontinuous Functions", []string{"calc.limit.continuity"}},
		{"Continuity and Differentiability", []string{"calc.deriv.diff_continuity"}},
		{"Function of a Function", []string{"calc.deriv.chain_multi"}},
		{"First Partial Derivatives", []string{"calc.deriv.partial"}},
		{"Higher Partial Derivatives", []string{"calc.deriv.partial_higher"}},
		{"Total Derivatives", []string{"calc.deriv.total_diff"}},
		{"Euler's Theorem", []string{"calc.multi.euler_homogeneous"}},
		{"Series of Positive Terms", []string{"calc.series.positive_terms"}},
		{"Alternating Series", []string{"calc.series.alternating"}},
		{"Absolute Convergence and Conditional Convergence", []string{"calc.series.absolute"}},
		{"Power Series", []string{"calc.series.power"}},
		{"Standard Expansions", []string{"calc.series.taylor", "calc.series.maclaurin"}},
		{"Trapezium Rule", []string{"numa.integration.trapezoid", "calc.integral.trapezoid"}},
		{"Simpson's Rule", []string{"numa.integration.simpson", "calc.integral.simpson"}},
	}
	for _, tc := range cases {
		topic, ok := byName[tc.name]
		if !ok {
			t.Fatalf("mapping lost %q", tc.name)
		}
		found := false
		for _, want := range tc.want {
			if topic.ConceptID == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("%q mapped to %q, want one of %v (rationale %q)", tc.name, topic.ConceptID, tc.want, topic.Rationale)
		}
	}
}
