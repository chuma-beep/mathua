# The Riemann-Stieltjes Integral

## Riemann-Stieltjes sums

The Riemann-Stieltjes integral replaces the length increment of a subinterval by the increment of an integrator function g. A sum uses values of f at sample points multiplied by the corresponding changes in g. When g is the identity, the construction reduces to the ordinary Riemann integral.

The integrator need not be differentiable. It may be a step function, in which case the integral picks out weighted jumps, or a monotone function, in which case the increments are nonnegative. This flexibility lets one express sums, weighted averages and distribution functions in a single framework.

## Integration by parts

Integration by parts has a symmetric form for Riemann-Stieltjes integrals: the integral of f with respect to g plus the integral of g with respect to f equals the boundary term. The formula holds when the integrals exist and the boundary values are interpreted correctly, and it is often the easiest way to evaluate one of the two integrals.

The formula is especially useful when one integrator is smooth and the other is a step function. It transfers the jump from one factor to the other and can turn a sum into an ordinary integral. The boundary term must not be forgotten, since it carries the contribution of the endpoints.

## When the integral exists

If f is continuous and g has bounded variation, the Riemann-Stieltjes integral exists. Continuity of f controls the sampling error, while bounded variation of g controls the total increment. Either hypothesis alone is not enough in every formulation, so the pair is the standard sufficient condition.

If g is continuously differentiable, the Stieltjes integral equals the ordinary integral of f times the derivative of g. If g is a step function, the integral becomes a finite sum of values of f times the jumps. These two reductions cover most computations and explain why the Stieltjes notation is a unifying device rather than a new difficulty.

## Theorem (Existence of the Riemann–Stieltjes integral)

If $f$ is continuous on $[a,b]$ and $\alpha$ is of bounded variation there, then $\int_a^b f\,d\alpha$ exists. If $\alpha$ is continuously differentiable, the integral equals $\int_a^b f(x)\alpha'(x)\,dx$.

## Proof

A function of bounded variation is a difference of two nondecreasing functions, so it suffices to treat $\alpha$ nondecreasing. For nondecreasing $\alpha$ and continuous $f$, uniform continuity of $f$ controls the oscillation over fine partitions, and the upper and lower Stieltjes sums differ by at most $\omega(\delta)\left(\alpha(b) - \alpha(a)\right)$, which tends to zero. The differentiable case follows by the mean value theorem applied to increments of $\alpha$.

## Worked example

Compute $\int_0^1 x\,d\alpha$ for $\alpha(x) = x^2$.

**Step 1.** $\alpha$ is continuously differentiable with $\alpha' = 2x$.

**Step 2.** The integral reduces to $\int_0^1 x\cdot 2x\,dx = 2\int_0^1 x^2 dx$.

**Step 3.** That value is $2/3$.

**Answer.** $\int_0^1 x\,d(x^2) = 2/3$.

**Check.** Summing $x_k(\alpha(x_{k+1}) - \alpha(x_k))$ over a uniform partition of $n$ parts gives $\sum \frac{k}{n}\cdot\frac{2k+1}{n^2} \to 2/3$, matching.

### Counterexample

Continuity of $f$ and bounded variation of $\alpha$ are both needed. Take $f = \mathbf{1}_{[1/2,1]}$ and $\alpha = \mathbf{1}_{[1/2,1]}$ on $[0,1]$, both discontinuous at $1/2$. The upper and lower Stieltjes sums across a partition splitting at $1/2$ differ by the jump product $1\cdot 1 = 1$, so the integral does not exist even though each function is individually of bounded variation.
