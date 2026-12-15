package realanalysis

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func repairRAFact(t *testing.T, p generator.Problem, key string) int {
	t.Helper()
	v, ok := p.Facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v\nquestion: %s", key, p.Facts, p.Question)
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		t.Fatalf("fact %q = %q is not an integer", key, v)
	}
	return n
}

func TestBoundedVariationAnswersRecompute(t *testing.T) {
	g := &raBridgeGen{kind: "bounded_variation"}
	jumpSizes := regexp.MustCompile(`sizes ([0-9, ]+) at successive`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p := g.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if p.KPOrdinal != kp {
				t.Fatalf("bounded variation kp%d: problem records ordinal %d", kp, p.KPOrdinal)
			}
			want := 0
			switch p.Facts["mode"] {
			case "linear":
				k := repairRAFact(t, p, "k")
				a := repairRAFact(t, p, "a")
				b := repairRAFact(t, p, "b")
				want = k * (b - a)
			case "quadratic":
				a := repairRAFact(t, p, "a")
				b := repairRAFact(t, p, "b")
				want = b*b - a*a
			case "absolute":
				want = 2 * repairRAFact(t, p, "a")
			case "step":
				m := jumpSizes.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("bounded variation kp1: step question has no jump list: %s", p.Question)
				}
				for _, field := range strings.Split(m[1], ",") {
					v, err := strconv.Atoi(strings.TrimSpace(field))
					if err != nil {
						t.Fatalf("bounded variation kp1: bad jump %q", field)
					}
					want += v
				}
			case "sum":
				want = repairRAFact(t, p, "p") + repairRAFact(t, p, "n")
			case "difference":
				want = repairRAFact(t, p, "p") - repairRAFact(t, p, "n")
			case "triangle":
				want = repairRAFact(t, p, "vf") + repairRAFact(t, p, "vg")
			case "product":
				want = repairRAFact(t, p, "supf")*repairRAFact(t, p, "vg") +
					repairRAFact(t, p, "supg")*repairRAFact(t, p, "vf")
			case "count":
				n, err := strconv.Atoi(p.Answer)
				if err != nil {
					t.Fatalf("bounded variation kp3: count answer %q is not an integer", p.Answer)
				}
				if n < 0 || n > 8 {
					t.Fatalf("bounded variation kp3: count %d is outside 0..8", n)
				}
				want = n
			default:
				t.Fatalf("bounded variation kp%d: unknown mode %q", kp, p.Facts["mode"])
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("bounded variation kp%d mode %s: answer = %s, want %d\nquestion: %s", kp, p.Facts["mode"], p.Answer, want, p.Question)
			}
			if p.Facts["answer"] != p.Answer {
				t.Fatalf("bounded variation kp%d: facts answer %q does not match %q", kp, p.Facts["answer"], p.Answer)
			}
		}
	}
}

func TestBoundedVariationPoolVerdicts(t *testing.T) {
	pool := boundedVariationPool()
	verdicts := map[string]bool{}
	for _, item := range pool {
		if strings.TrimSpace(item.note) == "" {
			t.Fatalf("pool item %q has no note", item.label)
		}
		if _, seen := verdicts[item.label]; seen {
			t.Fatalf("duplicate pool item %q", item.label)
		}
		verdicts[item.label] = item.yes
	}
	cases := []struct {
		label string
		want  bool
	}{
		{"$x$ on $[0, 1]$", true},
		{"$\\tan x$ on $(0, 1]$", true},
		{"$\\tan x$ on $(0, 1.6]$", false},
		{"$x \\sin(1/x)$ on $(0, 1]$", false},
		{"$\\sin(1/x)$ on $(0, 1]$", false},
		{"a step function with finitely many jumps on $[0, 1]$", true},
	}
	for _, c := range cases {
		got, ok := verdicts[c.label]
		if !ok {
			t.Fatalf("pool is missing %q", c.label)
		}
		if got != c.want {
			t.Fatalf("pool verdict for %q is %v, want %v", c.label, got, c.want)
		}
	}
}
