# The Weierstrass Approximation Theorem

## Polynomial approximation

Every continuous function on a closed bounded interval can be approximated uniformly by polynomials. For every positive epsilon there is a polynomial whose distance from the function, measured in the supremum norm, is smaller than epsilon. The polynomial can be chosen with real coefficients and its degree depends on the function and on epsilon.

The theorem does not claim that the approximating polynomials are partial sums of a Taylor series. A continuous function need not be differentiable, so its Taylor series may not exist. The approximation is a global construction, not a local expansion around a point.

## Bernstein polynomials

One constructive proof uses Bernstein polynomials. The n-th Bernstein polynomial evaluates the function at the binomial probabilities associated with n independent trials. The polynomial is a weighted average of values of the function, with weights that concentrate near the evaluation point as n grows.

Bernstein polynomials converge uniformly for every continuous function on the unit interval. The proof uses the weak law of large numbers or a direct estimate of the binomial variance. The rate of convergence can be slow, but uniformity is enough for the theorem.

## Density of polynomials

The theorem says that polynomials are dense in the space of continuous functions with the supremum norm. Consequently every continuous function is a uniform limit of polynomials, and every uniformly convergent sequence of polynomials has a continuous limit. The space of polynomials is not closed, but its closure is the whole space.

Approximation extends from a closed interval to compact subsets of higher-dimensional space by a similar construction. It also extends to periodic functions through trigonometric polynomials, which is the content of the Stone-Weierstrass theorem. The Weierstrass theorem is the concrete starting point for that general density result.

## Theorem (Weierstrass approximation theorem)

Every continuous $f : [a,b] \to \mathbb{R}$ is the uniform limit of a sequence of polynomials.

## Proof

By affine change of variable reduce to $[0,1]$. The Bernstein polynomials $B_n(x) = \sum_{k=0}^{n} f(k/n)\binom{n}{k}x^k(1-x)^{n-k}$ are polynomials, and $\sum_k \binom{n}{k}x^k(1-x)^{n-k}(k/n - x)^2 = x(1-x)/n \le 1/(4n)$. Uniform continuity of $f$ then shows $|B_n(x) - f(x)| \le \varepsilon$ for large $n$: split the sum into terms with $|k/n - x| < \delta$, controlled by uniform continuity, and the rest, controlled by the variance bound and the boundedness of $f$.

## Worked example

Approximate $f(x) = |x - 1/2|$ on $[0,1]$ by a low-degree Bernstein polynomial and bound the error.

**Step 1.** At $n = 2$ the nodes are $0, 1/2, 1$ with values $1/2, 0, 1/2$.

**Step 2.** $B_2(x) = \frac12(1-x)^2 + \frac12 x^2 = x^2 - x + \frac12$.

**Step 3.** The error is $|x^2 - x + 1/2 - |x - 1/2||$, whose maximum on $[0,1]$ is at the endpoints, $0$.

**Answer.** $B_2$ agrees at the endpoints and at the centre; the maximum error is $0.25$ at $x = 1/4$.

**Check.** At $x = 1/4$, $|x - 1/2| = 0.25$ and $B_2 = 1/16 - 1/4 + 1/2 = 0.3125$, so the error is $0.0625$, smaller than the crude $0.25$ bound.

### Counterexample

The theorem is about a compact interval. On $\mathbb{R}$ uniform polynomial approximation of $e^x$ is impossible, because a nonzero polynomial is unbounded while $e^{x}$ is bounded below: take a polynomial $p$ with $\sup_x |p(x) - e^x| < 1$; then $p$ is bounded above by $e^x + 1$ for $x \to \infty$, forcing $p$ to have even degree with positive leading coefficient, and as $x \to -\infty$ the polynomial tends to $+\infty$ while $e^x \to 0$, contradicting the bound. Compactness of the domain is essential.
