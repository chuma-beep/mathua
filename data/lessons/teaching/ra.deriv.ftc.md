# The Fundamental Theorem of Calculus

**Fundamental theorem of calculus:** differentiation and integration are inverse processes, so an integral with a variable upper limit differentiates back to the integrand, and a definite integral is the change in an antiderivative.

## Two halves

The theorem has two halves that face each other. The first says that if a function is continuous then the integral from a fixed base to a variable upper limit, as a function of the limit, has derivative equal to the integrand at that limit. The second says that a definite integral equals the difference of any antiderivative evaluated at the endpoints. Together they invert differentiation and integration, converting the hard limit of sums into the easy search for an antiderivative.

## Why it holds

The variable-limit integral changes by roughly the integrand at the upper limit times the small increment of the limit, because on a tiny interval the function is nearly constant. Dividing by the increment and letting it shrink makes the difference quotient tend to the integrand, which is the first half. The second half follows by writing the variable-limit integral as an antiderivative and using the mean value theorem to show that every antiderivative differs from it by a constant, so the change over an interval is the same for all of them.

## Worked: a definite integral

For a linear integrand the antiderivative is a quadratic plus a linear term, and evaluating it at the upper endpoint and subtracting its value at the lower endpoint gives the integral. Evaluating at the lower endpoint removes the constant of integration, so only the change in the antiderivative survives. This is the routine practice of the second half: find one antiderivative, evaluate it at both endpoints, and subtract. The value is exact, because the antiderivative already encodes the limit of the sums.

## Theorem (Fundamental theorem of calculus, first part)

Let $f$ be continuous on $[a,b]$ and $F(x) = \int_a^x f(t)\,dt$. Then $F$ is differentiable on $(a,b)$ with $F' = f$.

## Proof

For $h \ne 0$, $\frac{F(x+h) - F(x)}{h} = \frac{1}{h}\int_x^{x+h} f(t)\,dt$. By continuity at $x$, given $\varepsilon > 0$ there is $\delta$ with $|f(t) - f(x)| < \varepsilon$ for $|t - x| < \delta$. For $0 < |h| < \delta$ the mean value theorem for integrals gives $\frac{1}{h}\int_x^{x+h}f = f(\xi_h)$ for some $\xi_h$ between $x$ and $x+h$, and $|f(\xi_h) - f(x)| < \varepsilon$. Hence the difference quotient tends to $f(x)$.

## Worked example

Differentiate $F(x) = \int_0^{x^2} \sin t\,dt$.

**Step 1.** Let $G(u) = \int_0^u \sin t\,dt$, so $G' = \sin u$.

**Step 2.** $F(x) = G(x^2)$, so by the chain rule $F'(x) = 2x\sin(x^2)$.

**Step 3.** Directly, $F(x) = 1 - \cos(x^2)$, whose derivative is $2x\sin(x^2)$.

**Answer.** $F'(x) = 2x\sin(x^2)$.

**Check.** At $x = \sqrt{\pi/2}$ we get $F' = 2\sqrt{\pi/2}$, and the derivative of $1 - \cos(x^2)$ at that point is $2x\sin(\pi/2) = 2x$, matching.

### Counterexample

The second part, that $F(b) - F(a) = \int_a^b F'$, fails without absolute continuity, even when $F$ is continuous and differentiable almost everywhere. The Cantor function rises from $0$ to $1$ on $[0,1]$, is continuous and nondecreasing, and has derivative $0$ at almost every point, so $\int_0^1 F' = 0$ while $F(1) - F(0) = 1$. Measure theory needs the extra hypothesis, and this function is the standard witness that differentiability almost everywhere is not enough.
