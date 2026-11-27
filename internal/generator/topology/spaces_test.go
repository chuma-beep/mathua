package topology

import (
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func repairTopoFact(t *testing.T, p generator.Problem, key string) int {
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

func repairTopoPow2(n int) int {
	out := 1
	for i := 0; i < n; i++ {
		out *= 2
	}
	return out
}

func TestTopoSpacesCountsRecompute(t *testing.T) {
	g := &topoBridgeGen{kind: "spaces"}
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p := g.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if p.KPOrdinal != kp {
				t.Fatalf("spaces kp%d: problem records ordinal %d", kp, p.KPOrdinal)
			}
			switch kp {
			case 1:
				n := repairTopoFact(t, p, "n")
				want := repairTopoPow2(n)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("spaces kp1: answer = %s, want 2^%d = %d\nquestion: %s", p.Answer, n, want, p.Question)
				}
			case 2:
				n := repairTopoFact(t, p, "n")
				want := repairTopoPow2(n-1) + 1
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("spaces kp2 mode %s: answer = %s, want %d", p.Facts["mode"], p.Answer, want)
				}
				if p.Facts["mode"] != "particular" && p.Facts["mode"] != "excluded" {
					t.Fatalf("spaces kp2: unknown mode %q", p.Facts["mode"])
				}
			default:
				n, err := strconv.Atoi(p.Answer)
				if err != nil {
					t.Fatalf("spaces kp3: count answer %q is not an integer", p.Answer)
				}
				if n < 0 || n > 5 {
					t.Fatalf("spaces kp3: count %d is outside 0..5", n)
				}
			}
			if p.Facts["answer"] != p.Answer {
				t.Fatalf("spaces kp%d: facts answer %q does not match %q", kp, p.Facts["answer"], p.Answer)
			}
			if strings.TrimSpace(p.Explanation) == "" {
				t.Fatalf("spaces kp%d: empty explanation", kp)
			}
		}
	}
}

func TestTopoSpacesPoolVerdicts(t *testing.T) {
	verdicts := map[string]bool{}
	for _, item := range topoSpacesTopologyPool() {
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
		{"the discrete collection", true},
		{"the indiscrete collection", true},
		{"the particular point collection", true},
		{"the excluded point collection", true},
		{"the collection of all subsets of size at most one, with the whole set", false},
		{"a collection missing the whole set", false},
		{"a collection not closed under union", false},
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
