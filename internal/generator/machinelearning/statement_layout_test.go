package machinelearning

import (
	"strconv"
	"strings"
	"testing"
)

func TestCountMLVerdictsRendersOneStatementPerLine(t *testing.T) {
	pool := []mlVerdict{
		{label: "one", yes: true}, {label: "two", yes: true}, {label: "three", yes: false}, {label: "four", yes: false},
		{label: "five", yes: true}, {label: "six", yes: true}, {label: "seven", yes: false}, {label: "eight", yes: false},
	}
	p := countMLVerdicts("How many statements are true?", pool)
	if !strings.Contains(p.Question, "\n(a) ") || !strings.Contains(p.Question, "\n(h) ") || !strings.Contains(p.Question, "\n(enter a number)") {
		t.Fatalf("statements are not newline separated: %q", p.Question)
	}
	if _, err := strconv.Atoi(p.Answer); err != nil {
		t.Fatalf("answer %q is not an integer", p.Answer)
	}
}
