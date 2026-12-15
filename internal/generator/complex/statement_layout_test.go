package complex

import (
	"strconv"
	"strings"
	"testing"
)

func TestCountComplexVerdictsRendersOneStatementPerLine(t *testing.T) {
	pool := []complexVerdict{
		{label: "one", yes: true}, {label: "two", yes: true}, {label: "three", yes: false}, {label: "four", yes: false},
		{label: "five", yes: true}, {label: "six", yes: true}, {label: "seven", yes: false}, {label: "eight", yes: false},
	}
	p := countComplexVerdicts("How many statements are true?", pool)
	if !strings.Contains(p.Question, "\n(a) ") || !strings.Contains(p.Question, "\n(h) ") || !strings.Contains(p.Question, "\n(enter a number)") {
		t.Fatalf("statements are not newline separated: %q", p.Question)
	}
	if _, err := strconv.Atoi(p.Answer); err != nil {
		t.Fatalf("answer %q is not an integer", p.Answer)
	}
}

func TestRiemannDomainsNameComplexPlane(t *testing.T) {
	// Report 544: domain options referred to "the plane" without naming C.
	for _, v := range riemannDomainsPool {
		if strings.Contains(v.label, "the plane") || strings.Contains(v.label, "punctured plane") {
			t.Fatalf("ambiguous plane phrasing in riemannDomainsPool: %q", v.label)
		}
	}
}
