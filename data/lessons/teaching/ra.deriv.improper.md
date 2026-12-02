# Improper Integrals

**Improper integral:** an integral over an unbounded interval or of an unbounded integrand, defined as a limit of ordinary integrals and called convergent when that limit exists and is finite.

## Two kinds of improperness

An integral is improper when the interval is unbounded or when the integrand becomes unbounded somewhere on it. In either case the definition replaces the offending endpoint by a parameter and takes a limit: the integral from a finite point to infinity is the limit of the integrals up to a moving bound, and an integral up to a point where the integrand blows up is the limit of the integrals up to a point just short of it. The integral converges when the limit exists and is finite, and diverges otherwise, including when the limit is infinite.

## Power functions and the p-test

For the reciprocal powers the behaviour is decided entirely by the exponent. The integral from one to infinity of the exponent minus p converges exactly when p exceeds one, to the reciprocal of p minus one, and diverges for p at most one, where the antiderivative fails to tend to a finite limit. The same threshold appears for a singularity at zero, with the roles of the exponents reversed. This p-test is the reference against which other improper integrals are compared.

## Comparison and absolute convergence

An improper integral of a nonnegative integrand converges when it is bounded above by a convergent improper integral, by the monotone convergence of the partial integrals. Comparing term by term transfers convergence or divergence in either direction, exactly as for series. Absolute convergence of an improper integral implies convergence, and a bounded integrand with an unbounded interval can still converge by cancellation, as the integral of a sine over a ray shows, so the comparison tests must be applied to the absolute value when the sign is not controlled.

## Theorem (The $p$-test for improper integrals)

$\int_1^{\infty} x^{-p}\,dx$ converges if and only if $p > 1$.

## Proof

For $p \ne 1$, $\int_1^{R} x^{-p}dx = \frac{R^{1-p} - 1}{1-p}$. If $p > 1$ then $1 - p < 0$ and $R^{1-p} \to 0$, giving the finite limit $\frac{1}{p-1}$. If $p < 1$ then $R^{1-p} \to \infty$ and the integral diverges. For $p = 1$ the integral is $\ln R \to \infty$.

## Worked example

Decide $\int_1^{\infty}\frac{1}{x^{1.5}}\,dx$.

**Step 1.** Here $p = 1.5 > 1$.

**Step 2.** The value is $\frac{1}{p-1} = \frac{1}{0.5} = 2$.

**Step 3.** The tail beyond $R$ is $\int_R^\infty x^{-1.5}dx = 2/\sqrt{R}$.

**Answer.** The integral converges to $2$.

**Check.** The tail after $R = 100$ is $2/10 = 0.2$, and the integral from $1$ to $100$ is $2 - 0.2 = 1.8$, summing correctly.

### Counterexample

Convergence is not the same as absolute convergence. The integral $\int_1^\infty \frac{\sin x}{x}\,dx$ converges by Dirichlet's test applied to the integrated form, since $\int_1^R \sin x\,dx$ is bounded and $1/x$ decreases to $0$. Yet $\int_1^\infty \left|\frac{\sin x}{x}\right|dx$ diverges, because $|\sin x| \ge 1/2$ on intervals of fixed proportion, producing harmonic-type divergence. Improper integrals therefore need their own conditional convergence theory.
