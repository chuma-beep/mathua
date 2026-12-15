package abstract

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The field and structure generators below share one defect: every row of their
// pools answered "yes", and the computed branch returned a bare answer with no
// options even though the corpus grades these concepts multiple_choice. Both
// make the question unanswerable in the client. Each pool now carries genuine
// false propositions, and every computed shape is offered as multiple choice.

// ----- characteristic -----

type characteristicGen struct{}

// The test recomputes the expected characteristic from kind, prime and order,
// so those facts must stay published even though the answer is a single number.
func (g *characteristicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	primes := []int{2, 3, 5, 7, 11, 13, 17, 19}
	p := primes[rand.Intn(len(primes))]
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("What is the characteristic of the field $\\mathbb{F}_{%d}$ (equivalently $\\mathbb{Z}/%d\\mathbb{Z}$)? (enter a number)", p, p),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("Adding the identity 1 in F_%d returns 0 after %d additions and not before, so the characteristic is %d.", p, p, p),
			Facts: map[string]string{
				"kind": "F_p", "prime": strconv.Itoa(p), "order": strconv.Itoa(p), "answer": strconv.Itoa(p),
			},
		}
	case 1:
		n := 2 + rand.Intn(2)
		order := abstractPow(p, n)
		return generator.Problem{
			Question:    fmt.Sprintf("The field $\\mathbb{F}_{%d}$ has $%d = %d^{%d}$ elements. What is its characteristic? (enter a number)", order, order, p, n),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("F_%d contains a copy of F_%d, so adding 1 exactly %d times gives 0. The field order %d is not the characteristic.", order, p, p, order),
			Facts: map[string]string{
				"kind": "F_pn", "prime": strconv.Itoa(p), "order": strconv.Itoa(order), "answer": strconv.Itoa(p),
			},
		}
	default:
		fields := []struct{ name, reason string }{
			{"\\mathbb{Q}", "No positive multiple of 1 equals 0 in the rationals."},
			{"\\mathbb{R}", "No positive multiple of 1 equals 0 in the reals."},
			{"\\mathbb{C}", "The complex numbers contain Q and no positive multiple of 1 vanishes."},
			{"\\mathbb{Q}(\\sqrt{2})", "Q(√2) contains Q, whose characteristic is 0."},
			{"\\mathbb{Q}(\\sqrt{3})", "Q(√3) contains Q, whose characteristic is 0."},
			{"\\mathbb{Q}(\\sqrt{5})", "Q(√5) contains Q, whose characteristic is 0."},
			{"\\mathbb{Q}(\\sqrt{7})", "Q(√7) contains Q, whose characteristic is 0."},
			{"\\mathbb{Q}(\\sqrt{2}, \\sqrt{3})", "A composite of characteristic-0 extensions still contains Q."},
		}
		f := fields[rand.Intn(len(fields))]
		return generator.Problem{
			Question:    fmt.Sprintf("What is the characteristic of the field $%s$? (enter a number)", f.name),
			Answer:      "0",
			Explanation: f.reason,
			Facts: map[string]string{
				"kind": "char0", "prime": "0", "order": "0", "answer": "0",
			},
		}
	}
}

// ----- finite field order -----

type finiteFieldOrderGen struct{}

func (g *finiteFieldOrderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// The lesson now has three objectives: the order filter, the cyclic group of
	// units and the Frobenius automorphism. The old item only asked p^n and
	// ignored the KP ordinal, so every ordinal tested the same fact.
	primes := []int{2, 3, 5, 7, 11, 13}
	p := primes[rand.Intn(len(primes))]
	n := 2 + rand.Intn(4)
	order := abstractPow(p, n)
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1
	}
	facts := map[string]string{"p": strconv.Itoa(p), "n": strconv.Itoa(n)}
	switch kp {
	case 1:
		answer := strconv.Itoa(order)
		facts["answer"] = answer
		return generator.Problem{
			Question: fmt.Sprintf("A finite field has characteristic %d, and its additive group is a vector space of dimension n over the prime field. For n = %d, how many elements does the field have?", p, n),
			Answer:   answer,
			Explanation: fmt.Sprintf("The field is a vector space of dimension %d over \\(\\mathbb{F}_{%d}\\), so its order is \\(%d^{%d} = %d\\). No other order is possible: the characteristic is prime and the additive group is a vector space over the prime field.",
				n, p, p, n, order),
			Facts: facts,
		}
	case 2:
		answer := strconv.Itoa(order - 1)
		facts["answer"] = answer
		return generator.Problem{
			Question:    fmt.Sprintf("For the field with %d to the %d elements, how many nonzero elements does the multiplicative group contain?", p, n),
			Answer:      answer,
			Explanation: fmt.Sprintf("The field has \\(%d\\) elements, so \\(\\mathbb{F}_{%d}^{\\times}\\) has order \\(%d - 1 = %d\\). That group is cyclic, so it has a generator of exactly that order.", order, order, order, order-1),
			Facts:       facts,
		}
	default:
		answer := strconv.Itoa(n)
		facts["answer"] = answer
		return generator.Problem{
			Question: fmt.Sprintf("On the field with %d to the %d elements, the Frobenius map sends x to x to the %d. How many times must it be applied before it is the identity?", p, n, p),
			Answer:   answer,
			Explanation: fmt.Sprintf("The Frobenius map is an automorphism, and every element of \\(\\mathbb{F}_{%d^{%d}}\\) satisfies \\(x^{%d^{%d}} = x\\). Its order is therefore %d, and it generates the cyclic Galois group of that order.",
				p, n, p, n, n),
			Facts: facts,
		}
	}
}

// ----- field extension -----

type fieldExtensionGen struct{}

func (g *fieldExtensionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.KPOrdinal == 2 || (ctx.KPOrdinal == 0 && rand.Intn(2) == 0) {
		return fieldExtensionAssumption()
	}
	return fieldExtensionsProblem()
}

// ----- Galois theory -----

type galoisGen struct{}

func (g *galoisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return galoisTheoryProblem()
}

// ----- Galois group of a specific polynomial -----

type galoisGroupGen struct{}

func (g *galoisGroupGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return galoisGroupsProblem()
}

// ----- exact sequences -----

type exactSequenceGen struct{}

func (g *exactSequenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return exactSequencesProblem()
}

// ----- modules -----

type moduleGen struct{}

func (g *moduleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return moduleAxiomsProblem()
}

// ----- tensor products -----

type tensorGen struct{}

func (g *tensorGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return tensorProductsProblem()
}

// fieldGCD is the greatest common divisor used for the order of a tensor
// product of cyclic groups.
func fieldGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
