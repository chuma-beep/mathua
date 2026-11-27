package abstract

import (
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func repairFact(t *testing.T, p generator.Problem, key string) int {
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

func repairPhi(n int) int {
	out := n
	m := n
	for p := 2; p*p <= m; p++ {
		if m%p == 0 {
			for m%p == 0 {
				m /= p
			}
			out -= out / p
		}
	}
	if m > 1 {
		out -= out / m
	}
	return out
}

func repairDivisors(n int) []int {
	var out []int
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			out = append(out, d)
		}
	}
	return out
}

// repairCyclotomic builds Phi_n by exact polynomial division, independently of
// the generator's closed-form value at 1. Coefficients are small for n <= 40.
func repairCyclotomic(t *testing.T, n int) []int {
	// Start with x^n - 1.
	poly := make([]int, n+1)
	poly[0] = -1
	poly[n] = 1
	for _, d := range repairDivisors(n) {
		if d == n {
			continue
		}
		div := repairCyclotomic(t, d)
		poly = repairPolyDiv(t, poly, div)
	}
	return poly
}

func repairPolyDiv(t *testing.T, num, den []int) []int {
	t.Helper()
	for len(num) > 1 && num[len(num)-1] == 0 {
		num = num[:len(num)-1]
	}
	for len(den) > 1 && den[len(den)-1] == 0 {
		den = den[:len(den)-1]
	}
	if len(num) < len(den) {
		t.Fatalf("cannot divide degree %d by degree %d", len(num)-1, len(den)-1)
	}
	quot := make([]int, len(num)-len(den)+1)
	rem := append([]int(nil), num...)
	for len(rem) >= len(den) {
		shift := len(rem) - len(den)
		coef := rem[len(rem)-1]
		quot[shift] = coef
		for i := 0; i < len(den); i++ {
			rem[shift+i] -= coef * den[i]
		}
		rem = rem[:len(rem)-1]
	}
	for _, c := range rem {
		if c != 0 {
			t.Fatalf("nonzero remainder %v", rem)
		}
	}
	return quot
}

func TestArtinDegreeRecomputesFromFacts(t *testing.T) {
	g := &w23Gen{kind: "artin"}
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p := g.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if p.KPOrdinal != kp {
				t.Fatalf("artin kp%d: problem records ordinal %d", kp, p.KPOrdinal)
			}
			n := repairFact(t, p, "n")
			want := 0
			switch p.Facts["mode"] {
			case "fixed_field", "theorem", "converse":
				want = n
			case "nonfaithful_galois", "nonfaithful_kernel":
				k := repairFact(t, p, "k")
				if k <= 1 || k >= n || n%k != 0 {
					t.Fatalf("artin kp%d: invalid quotient %d/%d\nquestion: %s", kp, n, k, p.Question)
				}
				want = n / k
			case "infinite":
				want = 0
			default:
				t.Fatalf("artin kp%d: unknown mode %q", kp, p.Facts["mode"])
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("artin kp%d: answer = %s, want %d\nquestion: %s", kp, p.Answer, want, p.Question)
			}
			if p.Facts["answer"] != p.Answer {
				t.Fatalf("artin kp%d: facts answer %q does not match %q", kp, p.Facts["answer"], p.Answer)
			}
			if strings.TrimSpace(p.Explanation) == "" {
				t.Fatalf("artin kp%d: empty explanation", kp)
			}
		}
	}
}

func TestCyclotomicRecomputesFromPolynomials(t *testing.T) {
	g := &abstractBridgeGen{kind: "cyclotomic"}
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p := g.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			n := repairFact(t, p, "n")
			if n < 1 || n > 60 {
				t.Fatalf("cyclotomic kp%d: n = %d out of range 1..60", kp, n)
			}
			want := 0
			mode := p.Facts["mode"]
			switch mode {
			case "degree", "extension_degree", "primitive_root_count", "galois_order":
				want = len(repairCyclotomic(t, n)) - 1
				if want != repairPhi(n) {
					t.Fatalf("cyclotomic kp%d: polynomial degree %d disagrees with phi(%d) = %d", kp, want, n, repairPhi(n))
				}
			case "value_at_one", "prime_power":
				poly := repairCyclotomic(t, n)
				for _, c := range poly {
					want += c
				}
			case "factor_count", "irreducible_count":
				want = len(repairDivisors(n))
			case "phi_plus_tau":
				want = repairPhi(n) + len(repairDivisors(n))
			default:
				t.Fatalf("cyclotomic kp%d: unknown mode %q", kp, mode)
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("cyclotomic kp%d mode %s: answer = %s, want %d\nquestion: %s", kp, mode, p.Answer, want, p.Question)
			}
			if p.Facts["answer"] != p.Answer {
				t.Fatalf("cyclotomic kp%d: facts answer %q does not match %q", kp, p.Facts["answer"], p.Answer)
			}
		}
	}
}

func TestCyclotomicValueAtOneMatchesTheProductIdentity(t *testing.T) {
	for n := 2; n <= 40; n++ {
		product := 1
		for _, d := range repairDivisors(n) {
			if d == 1 {
				continue
			}
			poly := repairCyclotomic(t, d)
			value := 0
			for _, c := range poly {
				value += c
			}
			product *= value
		}
		if product != n {
			t.Fatalf("product of Phi_d(1) over divisors d > 1 of %d is %d, want %d", n, product, n)
		}
	}
}
