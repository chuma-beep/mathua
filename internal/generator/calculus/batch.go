package calculus

// The 2026-10-18 calculus batch: ten concepts that take the domain from 165 to
// the target of 175.
//
// The survey found the domain already dense: limits, every derivative and
// integral technique, sequences and series, multivariable and vector calculus.
// Several obvious additions were already taught and were not repeated: Taylor's
// theorem with remainder and the Weierstrass M-test in the series lessons,
// numerical-integration error bounds, the Hessian in the partial-derivatives
// lesson, hyperbolic integrals in the integration tables, and surface area of
// graphs and revolutions. The batch fills ten genuine gaps instead: hyperbolic
// derivatives, the second parametric derivative, finite differences, polar arc
// length, torsion, the Frenet frame, second-order multivariable Taylor,
// hydrostatic force, Pappus's centroid theorem, and moment of inertia.
//
// The wiring is deliberately scoped. Section 5.1 measured the sink-targeting
// policy and rejected it for calculus: the sink set is most of the domain, so
// calc1 and calc2 would stop being stages. The three courses therefore gain
// only the new concepts that belong to their stage, and the existing curated
// reach is left intact.
//
// Seven concepts are numeric, one is an expression, one is a symbolic multiple
// of pi, and one is a tuple. Every generator publishes the facts its answer
// follows from, so the tests recompute the answer from those facts.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerBatch(reg *generator.Registry) {
	reg.Register("calc.deriv.hyperbolic", &hyperbolicDerivGen{})
	reg.Register("calc.deriv.parametric_second", &parametricSecondGen{})
	reg.Register("calc.deriv.finite_difference", &finiteDifferenceGen{})
	reg.Register("calc.polar.arc_length", &polarArcLengthGen{})
	reg.Register("calc.vec.torsion", &torsionGen{})
	reg.Register("calc.vec.frenet", &frenetGen{})
	reg.Register("calc.multi.taylor2", &taylor2Gen{})
	reg.Register("calc.integral.hydrostatic", &hydrostaticGen{})
	reg.Register("calc.integral.pappus", &pappusGen{})
	reg.Register("calc.integral.moment_inertia", &momentInertiaGen{})
}

// ---------------------------------------------------------------------------
// 1. Derivatives of hyperbolic functions (expression)
// ---------------------------------------------------------------------------

type hyperbolicDerivGen struct{}

func (g *hyperbolicDerivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := calcKP(ctx)
	var question, answer, rule, reason string
	facts := map[string]string{}
	switch kp {
	case 1:
		// Basic hyperbolic rules with a frequency multiplier. The multiplier is
		// silent when it is one, so the original sinh(x) questions remain.
		a := randRange(ctx.Difficulty, 1, 12)
		switch rand.Intn(3) {
		case 0:
			rule = "sinh"
			question = fmt.Sprintf("Differentiate $f(x) = \\sinh(%s)$ with respect to $x$. (enter an expression)", hypArg(a))
			answer = hypScaled(a, "cosh")
			if a == 1 {
				reason = "The derivative of sinh is cosh: $\\frac{d}{dx}\\sinh(x) = \\cosh(x)$."
			} else {
				reason = fmt.Sprintf("The derivative of sinh is cosh, and the chain rule multiplies by the inner derivative %d when the argument is $%dx$.", a, a)
			}
		case 1:
			rule = "cosh"
			question = fmt.Sprintf("Differentiate $f(x) = \\cosh(%s)$ with respect to $x$. (enter an expression)", hypArg(a))
			answer = hypScaled(a, "sinh")
			if a == 1 {
				reason = "The derivative of cosh is sinh, with no sign change: $\\frac{d}{dx}\\cosh(x) = \\sinh(x)$."
			} else {
				reason = fmt.Sprintf("The derivative of cosh is sinh, with no sign change, and the chain rule multiplies by %d when the argument is $%dx$.", a, a)
			}
		default:
			rule = "tanh"
			question = fmt.Sprintf("Differentiate $f(x) = \\tanh(%s)$ with respect to $x$. (enter an expression)", hypArg(a))
			answer = hypTanh(a)
			reason = fmt.Sprintf("$\\frac{d}{dx}\\tanh(u) = \\operatorname{sech}^{2}(u)\\,u'$, so $\\tanh(%s)$ differentiates to $%s$.", hypArg(a), hypTeX(answer))
		}
		facts["a"] = strconv.Itoa(a)
	case 2:
		// Chain rule with a power inner function.
		n := randRange(ctx.Difficulty, 2, 8)
		if rand.Intn(2) == 0 {
			rule = "sinh_chain"
			question = fmt.Sprintf("Differentiate $f(x) = \\sinh(x^{%d})$ with respect to $x$. (enter an expression)", n)
			answer = hypChain(n, "cosh")
			reason = fmt.Sprintf("The chain rule gives $\\cosh(x^{%d})$ times the derivative $%dx^{%d}$ of the inner function.", n, n, n-1)
		} else {
			rule = "cosh_chain"
			question = fmt.Sprintf("Differentiate $f(x) = \\cosh(x^{%d})$ with respect to $x$. (enter an expression)", n)
			answer = hypChain(n, "sinh")
			reason = fmt.Sprintf("The chain rule gives $\\sinh(x^{%d})$ times the derivative $%dx^{%d}$ of the inner function.", n, n, n-1)
		}
		facts["n"] = strconv.Itoa(n)
	default:
		// The reciprocal argument keeps the answer a genuine fraction.
		a := randRange(ctx.Difficulty, 2, 16)
		rule = "tanh_chain"
		question = fmt.Sprintf("Differentiate $f(x) = \\tanh(x/%d)$ with respect to $x$. (enter an expression)", a)
		answer = fmt.Sprintf("(1/%d)/cosh(x/%d)^2", a, a)
		reason = fmt.Sprintf("The derivative is $\\operatorname{sech}^{2}(x/%d)$ times the inner derivative $1/%d$, giving $(1/%d)/\\cosh(x/%d)^2$.", a, a, a, a)
		facts["a"] = strconv.Itoa(a)
	}
	facts["rule"] = rule
	facts["answer"] = answer
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: reason,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

// hypTeX renders a hyperbolic answer string for display inside math, leaving
// the answer itself in the ASCII form the learner types.
func hypTeX(answer string) string {
	r := strings.NewReplacer("*", "\\cdot ", "cosh", "\\cosh", "sinh", "\\sinh")
	return r.Replace(answer)
}

// hypArg renders the argument of a hyperbolic function: a multiplier of one is
// silent, so sinh(1x) never appears.
func hypArg(a int) string {
	if a == 1 {
		return "x"
	}
	return fmt.Sprintf("%dx", a)
}

// hypScaled renders the derivative of fn(a x), which is a times the companion
// hyperbolic function evaluated at a x.
func hypScaled(a int, fn string) string {
	if a == 1 {
		return fmt.Sprintf("%s(x)", fn)
	}
	return fmt.Sprintf("%d*%s(%d*x)", a, fn, a)
}

// hypTanh renders the derivative of tanh(a x).
func hypTanh(a int) string {
	if a == 1 {
		return "1/cosh(x)^2"
	}
	return fmt.Sprintf("%d/cosh(%d*x)^2", a, a)
}

// hypChain renders the derivative of fn(x^n), where fn is the companion
// hyperbolic function: n x^(n-1) fn(x^n).
func hypChain(n int, fn string) string {
	power := "x"
	if n-1 > 1 {
		power = fmt.Sprintf("x^%d", n-1)
	}
	return fmt.Sprintf("%d*%s*%s(x^%d)", n, power, fn, n)
}

// ---------------------------------------------------------------------------
// 2. The second derivative of a parametric curve (numeric)
// ---------------------------------------------------------------------------

type parametricSecondGen struct{}

func (g *parametricSecondGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		xp, yp   int
		xpp, ypp int
		reason   string
	}
	claims := []claim{
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 2$, $x'' = 0$ and $y'' = 2$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "2", xp: 1, yp: 2, xpp: 0, ypp: 2,
			reason: "The numerator is $1 \\cdot 2 - 2 \\cdot 0 = 2$, and the denominator is 1, so the second derivative is 2.",
		},
		{
			question: "At a point on a parametric curve, $x' = 2$, $y' = 3$, $x'' = 2$ and $y'' = 6$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a decimal)",
			answer:   "0.75", xp: 2, yp: 3, xpp: 2, ypp: 6,
			reason: "The numerator is $2 \\cdot 6 - 3 \\cdot 2 = 6$, and the denominator is 8, so the second derivative is 0.75.",
		},
		{
			question: "At a point on a parametric curve, $x' = -1$, $y' = 0$, $x'' = 0$ and $y'' = -1$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "-1", xp: -1, yp: 0, xpp: 0, ypp: -1,
			reason: "The numerator is $(-1)(-1) - 0 = 1$, and the denominator is $-1$, so the second derivative is $-1$.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 12$, $x'' = 0$ and $y'' = 12$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "12", xp: 1, yp: 12, xpp: 0, ypp: 12,
			reason: "The numerator is 12 and the denominator is 1, so the second derivative is 12.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 2$, $x'' = 1$ and $y'' = 4$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "2", xp: 1, yp: 2, xpp: 1, ypp: 4,
			reason: "The numerator is $1 \\cdot 4 - 2 \\cdot 1 = 2$, and the denominator is 1, so the second derivative is 2.",
		},
		{
			question: "At a point on a parametric curve, $x' = 4$, $y' = 1$, $x'' = 2$ and $y'' = 0$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a decimal)",
			answer:   "-0.03125", xp: 4, yp: 1, xpp: 2, ypp: 0,
			reason: "The numerator is $0 - 2 = -2$, and the denominator is 64, so the second derivative is $-0.03125$.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 1$, $x'' = 0$ and $y'' = 3$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "3", xp: 1, yp: 1, xpp: 0, ypp: 3,
			reason: "The numerator is $1 \\cdot 3 - 1 \\cdot 0 = 3$, and the denominator is 1, so the second derivative is 3.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 2$, $x'' = 0$ and $y'' = 5$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "5", xp: 1, yp: 2, xpp: 0, ypp: 5,
			reason: "The numerator is $1 \\cdot 5 - 2 \\cdot 0 = 5$, and the denominator is 1, so the second derivative is 5.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 1$, $x'' = 0$ and $y'' = 7$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "7", xp: 1, yp: 1, xpp: 0, ypp: 7,
			reason: "The numerator is $1 \\cdot 7 - 1 \\cdot 0 = 7$, and the denominator is 1, so the second derivative is 7.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 3$, $x'' = 0$ and $y'' = 1$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "1", xp: 1, yp: 3, xpp: 0, ypp: 1,
			reason: "The numerator is $1 \\cdot 1 - 3 \\cdot 0 = 1$, and the denominator is 1, so the second derivative is 1.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 3$, $x'' = 1$ and $y'' = 9$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "6", xp: 1, yp: 3, xpp: 1, ypp: 9,
			reason: "The numerator is $1 \\cdot 9 - 3 \\cdot 1 = 6$, and the denominator is 1, so the second derivative is 6.",
		},
		{
			question: "At a point on a parametric curve, $x' = 1$, $y' = 2$, $x'' = 2$ and $y'' = 8$. What is d^2y/dx^2 = (x'y'' - y'x'')/(x')^3? (enter a number)",
			answer:   "4", xp: 1, yp: 2, xpp: 2, ypp: 8,
			reason: "The numerator is $1 \\cdot 8 - 2 \\cdot 2 = 4$, and the denominator is 1, so the second derivative is 4.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	question := strings.ReplaceAll(c.question, "d^2y/dx^2 = (x'y'' - y'x'')/(x')^3", "\\(\\frac{d^2y}{dx^2} = \\frac{x'y'' - y'x''}{(x')^3}\\)")
	return generator.Problem{
		Question:    question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"xp": strconv.Itoa(c.xp), "yp": strconv.Itoa(c.yp),
			"xpp": strconv.Itoa(c.xpp), "ypp": strconv.Itoa(c.ypp), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 3. Finite differences (numeric)
// ---------------------------------------------------------------------------

type finiteDifferenceGen struct{}

// formatBatchValue keeps computed answers readable: floating point arithmetic
// can leave 6.100000000000001 where the learner should see 6.1.
func formatBatchValue(v float64) string {
	return strconv.FormatFloat(math.Round(v*1e9)/1e9, 'g', -1, 64)
}

func (g *finiteDifferenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	methods := []string{"forward", "backward", "central"}
	method := methods[rand.Intn(len(methods))]
	function := "square"
	functionLabel := "x^2"
	if rand.Intn(2) == 1 {
		function = "cube"
		functionLabel = "x^3"
	}
	x := float64(1 + rand.Intn(5))
	steps := []float64{0.1, 0.2, 0.25, 0.5}
	h := steps[rand.Intn(len(steps))]
	f := func(v float64) float64 {
		if function == "cube" {
			return v * v * v
		}
		return v * v
	}
	var value float64
	var formula string
	var reason string
	switch method {
	case "forward":
		formula = "(f(x+h) - f(x))/h"
		value = (f(x+h) - f(x)) / h
		reason = fmt.Sprintf("$f(%s) = %s$ and $f(%s) = %s$, so $(%s - %s)/%s = %s$.",
			formatBatchValue(x+h), formatBatchValue(f(x+h)), formatBatchValue(x), formatBatchValue(f(x)),
			formatBatchValue(f(x+h)), formatBatchValue(f(x)), formatBatchValue(h), formatBatchValue(value))
	case "backward":
		formula = "(f(x) - f(x-h))/h"
		value = (f(x) - f(x-h)) / h
		reason = fmt.Sprintf("$f(%s) = %s$ and $f(%s) = %s$, so $(%s - %s)/%s = %s$.",
			formatBatchValue(x), formatBatchValue(f(x)), formatBatchValue(x-h), formatBatchValue(f(x-h)),
			formatBatchValue(f(x)), formatBatchValue(f(x-h)), formatBatchValue(h), formatBatchValue(value))
	default:
		method = "central"
		formula = "(f(x+h) - f(x-h))/(2h)"
		value = (f(x+h) - f(x-h)) / (2 * h)
		reason = fmt.Sprintf("$f(%s) = %s$ and $f(%s) = %s$, so $(%s - %s)/%s = %s$.",
			formatBatchValue(x+h), formatBatchValue(f(x+h)), formatBatchValue(x-h), formatBatchValue(f(x-h)),
			formatBatchValue(f(x+h)), formatBatchValue(f(x-h)), formatBatchValue(2*h), formatBatchValue(value))
	}
	answer := formatBatchValue(value)
	return generator.Problem{
		Question: fmt.Sprintf("Use the %s difference $%s$ for $f(x) = %s$ at $x = %s$ with $h = %s$. What is the estimate? (enter a decimal)",
			method, formula, functionLabel, formatBatchValue(x), formatBatchValue(h)),
		Answer:      answer,
		Explanation: reason,
		Facts: map[string]string{
			"method": method, "function": function,
			"x": formatBatchValue(x), "h": formatBatchValue(h), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 4. Arc length in polar coordinates (numeric)
// ---------------------------------------------------------------------------

type polarArcLengthGen struct{}

func (g *polarArcLengthGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// One draw in four is a cardioid, whose length does not depend on its size
	// once the curve is written r = 1 + cos(theta). The rest vary the radius of
	// the secant spiral, which keeps the length equal to its coefficient.
	if rand.Intn(4) == 0 {
		b0 := "pi"
		b0TeX := "\\pi"
		answer := "4"
		reason := "The integrand simplifies to $2\\cos(\\theta/2)$, whose integral from 0 to $\\pi$ is 4."
		if rand.Intn(2) == 1 {
			b0 = "2*pi"
			b0TeX = "2\\pi"
			answer = "8"
			reason = "The full cardioid has arc length 8: twice the half-cardioid length 4."
		}
		return generator.Problem{
			Question:    fmt.Sprintf("The cardioid $r = 1 + \\cos\\theta$ is traced from $\\theta = 0$ to $\\theta = %s$. What is its arc length $L = \\int \\sqrt{r^2 + (dr/d\\theta)^2}\\,d\\theta$? (enter a number)", b0TeX),
			Answer:      answer,
			Explanation: reason,
			Facts: map[string]string{
				"kind": "cardioid", "a": "1", "b0": b0, "answer": answer,
			},
		}
	}
	a := 1 + rand.Intn(12)
	answer := strconv.Itoa(a)
	return generator.Problem{
		Question:    fmt.Sprintf("The polar curve $r = %d\\sec\\theta$ is traced from $\\theta = 0$ to $\\theta = \\pi/4$. What is its arc length $L = \\int \\sqrt{r^2 + (dr/d\\theta)^2}\\,d\\theta$? (enter a number)", a),
		Answer:      answer,
		Explanation: fmt.Sprintf("The integrand is $%d\\sec^{2}\\theta$, so $L = %d\\tan\\theta\\big|_0^{\\pi/4} = %d$.", a, a, a),
		Facts: map[string]string{
			"kind": "sec", "a": strconv.Itoa(a), "b0": "pi/4", "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 5. Torsion of a space curve (numeric)
// ---------------------------------------------------------------------------

type torsionGen struct{}

func (g *torsionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// r' and r'' span the osculating plane and r''' is normal to it, so the
	// triple product is easy to state and the torsion is the integer multiplier
	// on r''' divided by a*b.
	a := 1 + rand.Intn(4)
	b := 1 + rand.Intn(4)
	m := rand.Intn(4)
	rp := [3]int{a, 0, 0}
	rpp := [3]int{0, b, 0}
	rppp := [3]int{0, 0, m * a * b}
	answer := strconv.Itoa(m)
	return generator.Problem{
		Question: fmt.Sprintf("A regular space curve has r' = %s, r'' = %s and r''' = %s at a point. What is its torsion tau = ((r' x r'') . r''')/|r' x r''|^2? (enter a number)",
			frenetString(rp), frenetString(rpp), frenetString(rppp)),
		Answer: answer,
		Explanation: fmt.Sprintf("r' x r'' = (0, 0, %d), its squared length is %d, and the dot product with r''' is %d, so tau = %d/%d = %s.",
			a*b, a*a*b*b, m*a*a*b*b, m*a*a*b*b, a*a*b*b, answer),
		Facts: map[string]string{
			"rp":     frenetFactsString(rp),
			"rpp":    frenetFactsString(rpp),
			"rppp":   frenetFactsString(rppp),
			"answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 6. The Frenet frame (tuple)
// ---------------------------------------------------------------------------

type frenetGen struct{}

func frenetCrossInt(a, b [3]int) [3]int {
	return [3]int{
		a[1]*b[2] - a[2]*b[1],
		a[2]*b[0] - a[0]*b[2],
		a[0]*b[1] - a[1]*b[0],
	}
}

func frenetNormInt(a [3]int) int {
	return int(math.Sqrt(float64(a[0]*a[0] + a[1]*a[1] + a[2]*a[2])))
}

func frenetString(v [3]int) string {
	return fmt.Sprintf("(%d, %d, %d)", v[0], v[1], v[2])
}

// frenetGen asks for the whole frame, not just the binormal: the concept is
// named for the frame, and a question that returns one of its three vectors
// tests a third of the concept.
func frenetFactsString(v [3]int) string {
	return strconv.Itoa(v[0]) + "," + strconv.Itoa(v[1]) + "," + strconv.Itoa(v[2])
}

func (g *frenetGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	axes := [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	rp := axes[rand.Intn(len(axes))]
	perp := make([][3]int, 0, 4)
	for _, axis := range axes {
		if axis[0]*rp[0]+axis[1]*rp[1]+axis[2]*rp[2] == 0 {
			perp = append(perp, axis)
		}
	}
	scale := 1 + rand.Intn(3)
	base := perp[rand.Intn(len(perp))]
	rpp := [3]int{base[0] * scale, base[1] * scale, base[2] * scale}
	tangent := rp
	cross := frenetCrossInt(rp, rpp)
	norm := frenetNormInt(cross)
	binormal := [3]int{cross[0] / norm, cross[1] / norm, cross[2] / norm}
	normal := frenetCrossInt(binormal, tangent)
	answer := fmt.Sprintf("(%d,%d,%d,%d,%d,%d,%d,%d,%d)",
		tangent[0], tangent[1], tangent[2],
		normal[0], normal[1], normal[2],
		binormal[0], binormal[1], binormal[2])
	return generator.Problem{
		Question: fmt.Sprintf("For a regular space curve with r' = %s and r'' = %s at a point, the Frenet frame is (T, N, B) with T = r'/|r'|, B = (r' x r'')/|r' x r''| and N = B x T. Enter the nine components in the order (Tx, Ty, Tz, Nx, Ny, Nz, Bx, By, Bz).",
			frenetString(rp), frenetString(rpp)),
		Answer: answer,
		Explanation: fmt.Sprintf("r' is already a unit vector, so T = %s. r' x r'' = %s has length %d, so B = %s. Then N = B x T = %s, which points the same way as the component of r'' perpendicular to T.",
			frenetString(tangent), frenetString(cross), norm, frenetString(binormal), frenetString(normal)),
		Facts: map[string]string{
			"rp":     frenetFactsString(rp),
			"rpp":    frenetFactsString(rpp),
			"answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 7. Second-order Taylor approximation (numeric)
// ---------------------------------------------------------------------------

type taylor2Gen struct{}

func (g *taylor2Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	f0 := float64(rand.Intn(6))
	fx := float64(rand.Intn(8) - 3)
	fy := float64(rand.Intn(8) - 3)
	fxx := float64(2 * (rand.Intn(3) - 1))
	fxy := float64(2 * (rand.Intn(3) - 1))
	fyy := float64(2 * (rand.Intn(3) - 1))
	steps := []float64{-0.2, -0.1, 0.1, 0.2}
	dx := steps[rand.Intn(len(steps))]
	dy := steps[rand.Intn(len(steps))]
	value := f0 + fx*dx + fy*dy + 0.5*(fxx*dx*dx+2*fxy*dx*dy+fyy*dy*dy)
	answer := formatBatchValue(value)
	linearX := fx * dx
	linearY := fy * dy
	hessianXX := fxx * dx * dx
	hessianXY := 2 * fxy * dx * dy
	hessianYY := fyy * dy * dy
	hessian := 0.5 * (hessianXX + hessianXY + hessianYY)
	return generator.Problem{
		Question: fmt.Sprintf("At the expansion point, $f = %s$, $f_x = %s$, $f_y = %s$, $f_{xx} = %s$, $f_{xy} = %s$ and $f_{yy} = %s$. For $dx = %s$ and $dy = %s$, what is the second-order Taylor approximation $f + f_x\\,dx + f_y\\,dy + \\tfrac{1}{2}(f_{xx}\\,dx^2 + 2f_{xy}\\,dx\\,dy + f_{yy}\\,dy^2)$? (enter a decimal)",
			formatBatchValue(f0), formatBatchValue(fx), formatBatchValue(fy),
			formatBatchValue(fxx), formatBatchValue(fxy), formatBatchValue(fyy),
			formatBatchValue(dx), formatBatchValue(dy)),
		Answer: answer,
		Explanation: fmt.Sprintf("The linear part is $%s + %s = %s$ and the Hessian part is $0.5(%s + %s + %s) = %s$, so the value is %s.",
			formatBatchValue(linearX), formatBatchValue(linearY), formatBatchValue(linearX+linearY),
			formatBatchValue(hessianXX), formatBatchValue(hessianXY), formatBatchValue(hessianYY),
			formatBatchValue(hessian), answer),
		Facts: map[string]string{
			"f0": formatBatchValue(f0), "fx": formatBatchValue(fx), "fy": formatBatchValue(fy),
			"fxx": formatBatchValue(fxx), "fxy": formatBatchValue(fxy), "fyy": formatBatchValue(fyy),
			"dx": formatBatchValue(dx), "dy": formatBatchValue(dy), "answer": answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 8. Hydrostatic force (numeric)
// ---------------------------------------------------------------------------

type hydrostaticGen struct{}

func (g *hydrostaticGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		w, a, b  int
		reason   string
	}
	claims := []claim{
		{
			question: "A vertical rectangular plate is 2 metres wide, with its top edge at depth 0 and its bottom edge at depth 3. Taking $\\rho g = 10$, what is the hydrostatic force $F = \\rho g \\int_a^b w y \\, dy$? (enter a number)",
			answer:   "90", w: 2, a: 0, b: 3,
			reason: "The integral is $2 \\cdot (3^2 - 0^2)/2 = 9$, so $F = 10 \\cdot 9 = 90$.",
		},
		{
			question: "A vertical rectangular plate is 3 metres wide, with its top edge at depth 1 and its bottom edge at depth 3. Taking $\\rho g = 10$, what is the hydrostatic force $F = \\rho g \\int_a^b w y \\, dy$? (enter a number)",
			answer:   "120", w: 3, a: 1, b: 3,
			reason: "The integral is $3 \\cdot (9 - 1)/2 = 12$, so $F = 10 \\cdot 12 = 120$.",
		},
		{
			question: "A vertical rectangular plate is 4 metres wide, with its top edge at depth 2 and its bottom edge at depth 4. Taking $\\rho g = 10$, what is the hydrostatic force $F = \\rho g \\int_a^b w y \\, dy$? (enter a number)",
			answer:   "240", w: 4, a: 2, b: 4,
			reason: "The integral is $4 \\cdot (16 - 4)/2 = 24$, so $F = 10 \\cdot 24 = 240$.",
		},
		{
			question: "A vertical rectangular plate is 1 metre wide, with its top edge at depth 0 and its bottom edge at depth 4. Taking $\\rho g = 10$, what is the hydrostatic force $F = \\rho g \\int_a^b w y \\, dy$? (enter a number)",
			answer:   "80", w: 1, a: 0, b: 4,
			reason: "The integral is $1 \\cdot (16 - 0)/2 = 8$, so $F = 10 \\cdot 8 = 80$.",
		},
		{
			question: "A vertical rectangular plate is 5 metres wide, with its top edge at depth 0 and its bottom edge at depth 2. Taking $\\rho g = 10$, what is the hydrostatic force $F = \\rho g \\int_a^b w y \\, dy$? (enter a number)",
			answer:   "100", w: 5, a: 0, b: 2,
			reason: "The integral is $5 \\cdot (4 - 0)/2 = 10$, so $F = 10 \\cdot 10 = 100$.",
		},
		{
			question: "A vertical rectangular plate is 2 metres wide, with its top edge at depth 3 and its bottom edge at depth 5. Taking $\\rho g = 10$, what is the hydrostatic force $F = \\rho g \\int_a^b w y \\, dy$? (enter a number)",
			answer:   "160", w: 2, a: 3, b: 5,
			reason: "The integral is $2 \\cdot (25 - 9)/2 = 16$, so $F = 10 \\cdot 16 = 160$.",
		},
	}
	// Draw the plate instead of reciting four of them. The depth gap is even so
	// the integral w*(b^2-a^2)/2 stays an integer.
	w := 1 + rand.Intn(5)
	a := rand.Intn(3)
	b := a + 2 + 2*rand.Intn(2)
	integral := w * (b*b - a*a) / 2
	claims = append(claims,
		claim{
			question: fmt.Sprintf("A vertical rectangular plate is %d metres wide, with its top edge at depth %d and its bottom edge at depth %d. Taking $\\rho g = 10$, what is the hydrostatic force? (enter a number)", w, a, b),
			answer:   strconv.Itoa(10 * integral),
			w:        w, a: a, b: b,
			reason: fmt.Sprintf("The integral is $%d \\cdot (%d^2 - %d^2)/2 = %d$, so $F = 10 \\cdot %d = %d$.", w, b, a, integral, integral, 10*integral),
		},
	)
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"w": strconv.Itoa(c.w), "a": strconv.Itoa(c.a), "b": strconv.Itoa(c.b), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 9. Pappus's centroid theorem (symbolic)
// ---------------------------------------------------------------------------

type pappusGen struct{}

func (g *pappusGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question string
		answer   string
		area, d  int
		reason   string
	}
	claims := []claim{
		{
			question: "A plane region of area 6 has its centroid 5 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 60*pi)",
			answer:   "60*pi", area: 6, d: 5,
			reason: "$V = 2\\pi \\cdot 5 \\cdot 6 = 60\\pi$.",
		},
		{
			question: "A plane region of area 4 has its centroid 3 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 24*pi)",
			answer:   "24*pi", area: 4, d: 3,
			reason: "$V = 2\\pi \\cdot 3 \\cdot 4 = 24\\pi$.",
		},
		{
			question: "A plane region of area 6 has its centroid 2 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 24*pi)",
			answer:   "24*pi", area: 6, d: 2,
			reason: "$V = 2\\pi \\cdot 2 \\cdot 6 = 24\\pi$.",
		},
		{
			question: "A plane region of area 9 has its centroid 4 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 72*pi)",
			answer:   "72*pi", area: 9, d: 4,
			reason: "$V = 2\\pi \\cdot 4 \\cdot 9 = 72\\pi$.",
		},
		{
			question: "A plane region of area 10 has its centroid 1 unit from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 20*pi)",
			answer:   "20*pi", area: 10, d: 1,
			reason: "$V = 2\\pi \\cdot 1 \\cdot 10 = 20\\pi$.",
		},
		{
			question: "A plane region of area 8 has its centroid 3 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 48*pi)",
			answer:   "48*pi", area: 8, d: 3,
			reason: "$V = 2\\pi \\cdot 3 \\cdot 8 = 48\\pi$.",
		},
		{
			question: "A plane region of area 3 has its centroid 1 unit from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 6*pi)",
			answer:   "6*pi", area: 3, d: 1,
			reason: "$V = 2\\pi \\cdot 1 \\cdot 3 = 6\\pi$.",
		},
		{
			question: "A plane region of area 4 has its centroid 2 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 16*pi)",
			answer:   "16*pi", area: 4, d: 2,
			reason: "$V = 2\\pi \\cdot 2 \\cdot 4 = 16\\pi$.",
		},
		{
			question: "A plane region of area 5 has its centroid 3 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 30*pi)",
			answer:   "30*pi", area: 5, d: 3,
			reason: "$V = 2\\pi \\cdot 3 \\cdot 5 = 30\\pi$.",
		},
		{
			question: "A plane region of area 1 has its centroid 6 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 12*pi)",
			answer:   "12*pi", area: 1, d: 6,
			reason: "$V = 2\\pi \\cdot 6 \\cdot 1 = 12\\pi$.",
		},
		{
			question: "A plane region of area 7 has its centroid 3 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 42*pi)",
			answer:   "42*pi", area: 7, d: 3,
			reason: "$V = 2\\pi \\cdot 3 \\cdot 7 = 42\\pi$.",
		},
		{
			question: "A plane region of area 9 has its centroid 2 units from an external axis that does not cut the region. Pappus's centroid theorem gives the volume swept as $V = 2\\pi d A$. What is $V$? (enter an exact multiple of pi, such as 36*pi)",
			answer:   "36*pi", area: 9, d: 2,
			reason: "$V = 2\\pi \\cdot 2 \\cdot 9 = 36\\pi$.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts: map[string]string{
			"area": strconv.Itoa(c.area), "d": strconv.Itoa(c.d), "answer": c.answer,
		},
	}
}

// ---------------------------------------------------------------------------
// 10. Moment of inertia (numeric)
// ---------------------------------------------------------------------------

type momentInertiaGen struct{}

func (g *momentInertiaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	type claim struct {
		question  string
		answer    string
		kind      string
		m, l      int
		r         int
		masses    []int
		distances []int
		reason    string
	}
	claims := []claim{
		{
			question: "A uniform rod of mass 12 and length 2 rotates about an axis through its centre, perpendicular to the rod. What is its moment of inertia $ML^2/12$? (enter a number)",
			answer:   "4", kind: "rod_center", m: 12, l: 2,
			reason: "$ML^2/12 = 12 \\cdot 4/12 = 4$.",
		},
		{
			question: "A uniform rod of mass 12 and length 1 rotates about an axis through one end, perpendicular to the rod. What is its moment of inertia $ML^2/3$? (enter a number)",
			answer:   "4", kind: "rod_end", m: 12, l: 1,
			reason: "$ML^2/3 = 12 \\cdot 1/3 = 4$.",
		},
		{
			question: "A uniform rod of mass 3 and length 2 rotates about an axis through its centre, perpendicular to the rod. What is its moment of inertia $ML^2/12$? (enter a number)",
			answer:   "1", kind: "rod_center", m: 3, l: 2,
			reason: "$ML^2/12 = 3 \\cdot 4/12 = 1$.",
		},
		{
			question: "A uniform rod of mass 6 and length 2 rotates about an axis through one end, perpendicular to the rod. What is its moment of inertia $ML^2/3$? (enter a number)",
			answer:   "8", kind: "rod_end", m: 6, l: 2,
			reason: "$ML^2/3 = 6 \\cdot 4/3 = 8$.",
		},
		{
			question: "Point masses 2 and 3 sit at distances 1 and 2 from an axis. What is the moment of inertia $\\sum mr^2$? (enter a number)",
			answer:   "14", kind: "points", masses: []int{2, 3}, distances: []int{1, 2},
			reason: "$2 \\cdot 1^2 + 3 \\cdot 2^2 = 2 + 12 = 14$.",
		},
		{
			question: "A uniform disk of mass 4 and radius 2 rotates about its central axis. What is its moment of inertia $(1/2)MR^2$? (enter a number)",
			answer:   "8", kind: "disk", m: 4, r: 2,
			reason: "$(1/2)MR^2 = 0.5 \\cdot 4 \\cdot 4 = 8$.",
		},
		{
			question: "A uniform rod of mass 6 and length 2 rotates about an axis through its centre, perpendicular to the rod. What is its moment of inertia $ML^2/12$? (enter a number)",
			answer:   "2", kind: "rod_center", m: 6, l: 2,
			reason: "$ML^2/12 = 6 \\cdot 4/12 = 2$.",
		},
		{
			question: "A uniform rod of mass 9 and length 1 rotates about an axis through one end, perpendicular to the rod. What is its moment of inertia $ML^2/3$? (enter a number)",
			answer:   "3", kind: "rod_end", m: 9, l: 1,
			reason: "$ML^2/3 = 9 \\cdot 1/3 = 3$.",
		},
		{
			question: "A uniform rod of mass 12 and length 4 rotates about an axis through its centre, perpendicular to the rod. What is its moment of inertia $ML^2/12$? (enter a number)",
			answer:   "16", kind: "rod_center", m: 12, l: 4,
			reason: "$ML^2/12 = 12 \\cdot 16/12 = 16$.",
		},
		{
			question: "A uniform rod of mass 15 and length 2 rotates about an axis through one end, perpendicular to the rod. What is its moment of inertia $ML^2/3$? (enter a number)",
			answer:   "20", kind: "rod_end", m: 15, l: 2,
			reason: "$ML^2/3 = 15 \\cdot 4/3 = 20$.",
		},
		{
			question: "A uniform disk of mass 4 and radius 3 rotates about its central axis. What is its moment of inertia $(1/2)MR^2$? (enter a number)",
			answer:   "18", kind: "disk", m: 4, r: 3,
			reason: "$(1/2)MR^2 = 0.5 \\cdot 4 \\cdot 9 = 18$.",
		},
		{
			question: "A uniform disk of mass 6 and radius 2 rotates about its central axis. What is its moment of inertia $(1/2)MR^2$? (enter a number)",
			answer:   "12", kind: "disk", m: 6, r: 2,
			reason: "$(1/2)MR^2 = 0.5 \\cdot 6 \\cdot 4 = 12$.",
		},
		{
			question: "Point masses 1 and 2 sit at distances 2 and 3 from an axis. What is the moment of inertia $\\sum mr^2$? (enter a number)",
			answer:   "22", kind: "points", masses: []int{1, 2}, distances: []int{2, 3},
			reason: "$1 \\cdot 2^2 + 2 \\cdot 3^2 = 4 + 18 = 22$.",
		},
		{
			question: "Point masses 3 and 4 sit at distances 1 and 2 from an axis. What is the moment of inertia $\\sum mr^2$? (enter a number)",
			answer:   "19", kind: "points", masses: []int{3, 4}, distances: []int{1, 2},
			reason: "$3 \\cdot 1^2 + 4 \\cdot 2^2 = 3 + 16 = 19$.",
		},
	}
	c := claims[rand.Intn(len(claims))]
	facts := map[string]string{"kind": c.kind, "answer": c.answer}
	switch c.kind {
	case "rod_center", "rod_end":
		facts["m"] = strconv.Itoa(c.m)
		facts["l"] = strconv.Itoa(c.l)
	case "disk":
		facts["m"] = strconv.Itoa(c.m)
		facts["r"] = strconv.Itoa(c.r)
	case "points":
		masses := make([]string, len(c.masses))
		distances := make([]string, len(c.distances))
		for i := range c.masses {
			masses[i] = strconv.Itoa(c.masses[i])
			distances[i] = strconv.Itoa(c.distances[i])
		}
		facts["masses"] = strings.Join(masses, ",")
		facts["distances"] = strings.Join(distances, ",")
	}
	return generator.Problem{
		Question:    c.question,
		Answer:      c.answer,
		Explanation: c.reason,
		Facts:       facts,
	}
}
