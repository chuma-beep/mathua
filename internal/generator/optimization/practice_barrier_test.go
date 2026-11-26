package optimization

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The third item repeated the central-path product already asked in the second.
// It now asks for the stopping bound m*mu, which is the part of the method the
// learner applies, and the explanation names strict feasibility.
func TestBarrierGapItemUsesTheBound(t *testing.T) {
	g := &barrierGen{}
	shape := regexp.MustCompile(`m = (\d+) and μ = (\d+)`)
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 3})
		m := shape.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("gap item not in the expected form: %q", p.Question)
		}
		count, _ := strconv.Atoi(m[1])
		mu, _ := strconv.Atoi(m[2])
		if count < 2 || mu < 1 {
			t.Fatalf("drawn values out of range: m=%d mu=%d", count, mu)
		}
		if p.Answer != strconv.Itoa(count*mu) {
			t.Fatalf("bound m*mu is %d, got answer %s", count*mu, p.Answer)
		}
	}
}
