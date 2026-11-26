package odes

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The systems generator used to ignore the KP ordinal and ask for a trace or a
// determinant, which are properties of the matrix rather than a step of solving
// the system. These checks recompute each item from its own published data.
func TestSystemsGenFollowsTheKPs(t *testing.T) {
	g := &systemsGen{}

	rowOne := regexp.MustCompile(`x' = (\d+) x \+ (\d+) y`)
	eigen := regexp.MustCompile(`eigenvalues (\d+) and (-?\d+)`)
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 1})
		m := rowOne.FindStringSubmatch(p.Question)
		e := eigen.FindStringSubmatch(p.Question)
		if m == nil || e == nil {
			t.Fatalf("kp1 question not in the expected form: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		larger, _ := strconv.Atoi(e[1])
		smaller, _ := strconv.Atoi(e[2])
		if larger != a+b || smaller != a-b {
			t.Fatalf("eigenvalues %d and %d do not come from the entries %d and %d", larger, smaller, a, b)
		}
		if p.Answer != strconv.Itoa(a+b) {
			t.Fatalf("kp1 answer %s should be the larger exponent %d", p.Answer, a+b)
		}
	}

	partner := regexp.MustCompile(`e\^\{\d+ t\}\(t v \+ w\)`)
	for i := 0; i < 50; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 2})
		if p.Answer != "1" {
			t.Fatalf("a repeated eigenvalue with one eigenvector should answer 1, got %s in %q", p.Answer, p.Question)
		}
		if !partner.MatchString(p.Explanation) {
			t.Fatalf("the repeated-eigenvalue explanation must give e^{lambda t}(t v + w), got %q", p.Explanation)
		}
	}

	forced := regexp.MustCompile(`x' = (\d+) x - (\d+)`)
	start := regexp.MustCompile(`x\(0\) = (\d+)`)
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 3})
		f := forced.FindStringSubmatch(p.Question)
		s := start.FindStringSubmatch(p.Question)
		if f == nil || s == nil {
			t.Fatalf("kp3 question not in the expected form: %q", p.Question)
		}
		a, _ := strconv.Atoi(f[1])
		c, _ := strconv.Atoi(f[2])
		x0, _ := strconv.Atoi(s[1])
		want, _ := strconv.Atoi(p.Answer)
		if a*want != c {
			t.Fatalf("answer %d is not an equilibrium of x' = %d x - %d", want, a, c)
		}
		if x0 == want {
			t.Fatalf("initial condition equals the equilibrium, so the defect term vanishes")
		}
	}
}
