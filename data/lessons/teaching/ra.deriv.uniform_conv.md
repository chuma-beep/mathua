# Uniform Convergence

**Uniform convergence:** a mode of convergence of functions in which one index controls the whole domain at once, so the approximation error is bounded simultaneously everywhere.

## One index for the whole domain

A sequence of functions converges uniformly on a set when, for every positive epsilon, there is an index beyond which every function in the sequence is within epsilon of the limit at every point of the set at once. The one index serves the whole domain, which is what the word uniform names. Pointwise convergence allows the index to depend on the point as well as on epsilon, and the two notions can differ: the sequence of powers of the input converges to zero at every point strictly inside the unit interval, yet not uniformly there, because the index needed near one grows without bound.

## The sup norm criterion

Uniform convergence is equivalent to the supremum of the distance between the n-th function and the limit tending to zero as n grows. Reading the definition through the supremum turns a statement about every point into a statement about a single number, and it makes the difference from pointwise convergence visible: pointwise convergence only bounds the error at each point separately. The criterion is the practical test, because the supremum of the error can often be computed directly.

## What uniformity buys

Uniform convergence is strong enough to preserve continuity, boundedness and the value of an integral. The uniform limit of continuous functions is continuous, and the limit of the integrals is the integral of the limit on a bounded interval. Pointwise convergence preserves none of these, which is why the twentieth century recast large parts of analysis in terms of uniform and stronger modes of convergence. Uniform convergence of a series is the hypothesis under which a series of functions can be integrated term by term.

## Theorem (Uniform convergence permits term-by-term integration)

If $f_n \to f$ uniformly on $[a,b]$ and each $f_n$ is Riemann integrable, then $f$ is integrable and $\int_a^b f_n \to \int_a^b f$.

## Proof

Given $\varepsilon > 0$ choose $N$ with $|f_n(x) - f(x)| < \varepsilon/(2(b-a))$ for all $x$ and $n \ge N$. Then for $m, n \ge N$, $|f_n - f_m| < \varepsilon/(b-a)$ pointwise, so the upper and lower sums of $f_n$ differ by less than $\varepsilon$ for fine partitions and $f$ inherits integrability. Also $\left|\int f_n - \int f\right| \le \int|f_n - f| \le \varepsilon/2 < \varepsilon$.

## Worked example

Integrate the uniform limit $\sum_{n\ge1}\frac{\sin(nx)}{n^2}$ term by term over $[0,\pi]$.

**Step 1.** The series converges uniformly by the M-test with $\sum 1/n^2 < \infty$.

**Step 2.** Each term is continuous and integrable, so term-by-term integration is allowed.

**Step 3.** $\int_0^\pi \frac{\sin(nx)}{n^2}dx = \frac{1 - (-1)^n}{n^3}$.

**Answer.** $\int_0^\pi f = \sum_{n\ \mathrm{odd}}\frac{2}{n^3} = \frac{7}{4}\zeta(3) \approx 2.1036$.

**Check.** The first term alone contributes $2$, and the next odd term $2/27 \approx 0.074$, so the partial sums approach $2.10$ as computed.

### Counterexample

Pointwise convergence does not permit the interchange. On $[0,1]$ let $f_n$ be the triangle of height $n$ and base $2/n$ centred at $1/n$. Then $f_n \to 0$ pointwise but $\int f_n = 1$ for every $n$, so the limit of the integrals is $1$ while the integral of the limit is $0$. The convergence is not uniform because the peaks grow without bound.
