# Integrating to Infinity

**Improper integral:** an integral whose interval is infinite or whose integrand becomes unbounded, which must be handled by a change of variable or a special rule rather than a naive truncation.

## Infinite intervals

A finite quadrature rule cannot sample an infinite interval. One standard approach maps the infinite interval to a finite one by a change of variable, such as the tangent substitution, and then applies an ordinary rule on the finite range. Alternatively, a Gauss-type rule with Laguerre or Hermite weights absorbs the decay of the integrand into the weights.

## Worked: the danger of truncation

Truncating an infinite interval and ignoring the tail is tempting because it is easy, but a slowly decaying integrand can leave a large, silent error beyond the cut. Doubling the cut then barely improves the answer, and there is no easy way to know how much mass was missed. A substitution removes the guesswork and gives a rule with a real error bound.

## Unbounded integrands

An improper integral of the second kind has an integrand that blows up at a point inside or at the edge of the interval, which is a different difficulty from an infinite range. A substitution that removes the singularity turns it into a bounded integrand that an ordinary rule can handle. Failing that, a rule with nodes clustered toward the singular point can capture the behaviour directly.

## Theorem (improper integrals need a substitution or a truncation error bound)

For $\int_0^1x^{-\alpha}g(x)\,dx$ with $0<\alpha<1$, the substitution $x=t^{1/(1-\alpha)}$ removes the singularity, and for a semi-infinite range the tail beyond $R$ is bounded by an explicit estimate, e.g. $\int_R^\infty e^{-x}dx=e^{-R}$.

## Proof

The substitution maps $dx=\frac{1}{1-\alpha}t^{\alpha/(1-\alpha)}dt$ and $x^{-\alpha}=t^{-\alpha/(1-\alpha)}$, whose product is $\frac{1}{1-\alpha}dt$: bounded. The transformed integrand is continuous on a closed interval, so any composite rule applies and its error theory is valid. For the tail, monotonicity or an explicit antiderivative bounds the remainder by the value at $R$.

## Worked example

**Step 1.** Compute $\int_0^1x^{-1/2}dx=2$ by the substitution $x=t^2$, $dx=2t\,dt$.
**Step 2.** The transformed integral is $\int_0^1\frac{1}{t}\cdot2t\,dt=\int_0^12\,dt=2$.
**Step 3.** Simpson on the transformed integrand with 2 panels gives exactly 2, since the integrand is constant.

**Answer.** $2$, computed exactly after the substitution.

**Check.** Sampling the original integrand at 0 is impossible, which is why the substitution is required; the transformed integrand is constant and any rule is exact.

### Common mistake

evaluating the integrand at the singular endpoint and either crashing or silently dropping that node, which biases the answer.
