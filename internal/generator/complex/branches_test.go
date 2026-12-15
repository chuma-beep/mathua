package complex

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func TestBranchesPracticeMatchesTheLessonConvention(t *testing.T) {
	g := &w4ComplexGen{kind: "branches"}
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 400; i++ {
			p := g.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if p.KPOrdinal != kp {
				t.Fatalf("branches kp%d: problem records ordinal %d", kp, p.KPOrdinal)
			}
			switch kp {
			case 1:
				re := w4TestInt(t, p, "re")
				im := w4TestInt(t, p, "im")
				want := int(math.Round(math.Atan2(float64(im), float64(re)) * 180 / math.Pi))
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("branches kp1: answer = %s, want %d\nquestion: %s", p.Answer, want, p.Question)
				}
				deg, err := strconv.Atoi(p.Answer)
				if err != nil {
					t.Fatalf("branches kp1: answer %q is not an integer", p.Answer)
				}
				if deg <= -180 || deg > 180 {
					t.Fatalf("branches kp1: principal argument %d is outside (-180, 180]", deg)
				}
				if !strings.Contains(p.Question, "degrees") {
					t.Fatalf("branches kp1: question does not name its angle unit: %s", p.Question)
				}
				if !strings.Contains(p.Explanation, "radians") || !strings.Contains(p.Explanation, "(-180, 180]") {
					t.Fatalf("branches kp1: explanation does not state the range and the radian conversion: %s", p.Explanation)
				}
			case 2:
				switch {
				case strings.Contains(p.Question, "how many points"):
					if p.Answer != "1" {
						t.Fatalf("branches kp2: circle meets the cut once, got %s", p.Answer)
					}
				case strings.Contains(p.Question, "on the branch cut"):
					onCut := w4TestInt(t, p, "on_cut")
					if p.Answer != strconv.Itoa(onCut) {
						t.Fatalf("branches kp2: answer = %s, want on_cut %d", p.Answer, onCut)
					}
				case strings.Contains(p.Question, "multiples of $\\pi i$"):
					if p.Answer != "2" {
						t.Fatalf("branches kp2: jump item must answer 2, got %s", p.Answer)
					}
				default:
					if p.Answer != "0" {
						t.Fatalf("branches kp2: continuity item must answer 0, got %s", p.Answer)
					}
				}
			default:
				switch {
				case strings.Contains(p.Question, "punctured plane"):
					if p.Answer != "0" {
						t.Fatalf("branches kp3: punctured plane has no branch, got %s", p.Answer)
					}
				case strings.Contains(p.Question, "negative real axis"):
					if p.Answer != "1" {
						t.Fatalf("branches kp3: slit plane has a branch, got %s", p.Answer)
					}
				case strings.Contains(p.Question, "\\operatorname{Log}(zw)"):
					if p.Answer != "0" {
						t.Fatalf("branches kp3: principal Log does not distribute, got %s", p.Answer)
					}
				default:
					k := w4TestInt(t, p, "k")
					if p.Answer != strconv.Itoa(k) {
						t.Fatalf("branches kp3: branch difference answer = %s, want %d", p.Answer, k)
					}
				}
			}
			if strings.TrimSpace(p.Explanation) == "" {
				t.Fatalf("branches kp%d: empty explanation", kp)
			}
		}
	}
}
