package calculus

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The items used to be five fixed sentences picked at random, so the KP ordinal
// selected nothing and the square-root explanation justified uniform continuity
// on [0, inf) by compactness, which does not apply there. Each ordinal now has
// its own item and the reasons are checked here.
func TestUniformContinuityFollowsTheKPs(t *testing.T) {
	g := &uniformContinuityGen{}

	linear := regexp.MustCompile(`f\(x\) = (\d+) x uniformly continuous`)
	for i := 0; i < 100; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 1})
		m := linear.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp1 question not in the expected form: %q", p.Question)
		}
		if p.Answer != "yes" {
			t.Fatalf("a linear map is uniformly continuous, got %q", p.Answer)
		}
		k, _ := strconv.Atoi(m[1])
		if k < 2 {
			t.Fatalf("slope %d is outside the drawn range", k)
		}
	}

	quadratic := regexp.MustCompile(`f\(x\) = (\d+) x² uniformly continuous`)
	for i := 0; i < 100; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 2})
		if quadratic.FindStringSubmatch(p.Question) == nil {
			t.Fatalf("kp2 question not in the expected form: %q", p.Question)
		}
		if p.Answer != "no" {
			t.Fatalf("a quadratic is not uniformly continuous on R, got %q", p.Answer)
		}
		if !strings.Contains(p.Explanation, "√x") {
			t.Fatalf("kp2 should also state the correct square-root reason: %q", p.Explanation)
		}
	}

	interval := regexp.MustCompile(`\[(\d+), (\d+)\]`)
	for i := 0; i < 100; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 3})
		m := interval.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp3 question not in the expected form: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if b <= a {
			t.Fatalf("interval [%d, %d] is empty", a, b)
		}
		if p.Answer != "Heine-Cantor theorem" {
			t.Fatalf("kp3 answer should name the theorem, got %q", p.Answer)
		}
	}
}
