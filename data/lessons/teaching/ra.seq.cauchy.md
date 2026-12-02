# Cauchy Sequences

**Cauchy sequence:** a sequence whose terms eventually get and stay arbitrarily close to one another, so that any two terms beyond some position are within any prescribed positive distance.

## The definition

A sequence is Cauchy when for every positive epsilon there is a position N such that any two terms from N onward are within epsilon of each other. The definition compares the terms directly and never names a limit, which is what makes it useful when the limit is unknown. Every convergent sequence is Cauchy, because two terms both close to the limit are close to each other by the triangle inequality. The interest is in the converse, which needs completeness.

## Cauchy and convergent

In the real numbers a sequence converges exactly when it is Cauchy, a property called completeness of the reals. In a general ordered field the two can differ. Every Cauchy sequence is bounded, since beyond the threshold all terms lie in a fixed interval and only finitely many come before. A Cauchy sequence with a convergent subsequence converges, to the subsequence limit, because the Cauchy property pulls the whole tail to that limit.

## Worked: the rationals are incomplete

Take the rational numbers obtained by truncating the decimal expansion of the square root of two after more and more digits. Any two of these truncations are eventually within any prescribed epsilon of each other, so the sequence is Cauchy in the rationals. If it converged to a rational limit, that limit would have to square to two, and no rational does. So the sequence is Cauchy but has no limit among the rationals, which is exactly the failure of completeness that the reals repair.

## Theorem (Convergent implies Cauchy)

Every convergent sequence of real numbers is a Cauchy sequence.

## Proof

Let $x_n \to L$ and let $\varepsilon > 0$. Choose $N$ with $|x_n - L| < \varepsilon/2$ for all $n \ge N$. Then for $m, n \ge N$ the triangle inequality gives $|x_n - x_m| \le |x_n - L| + |L - x_m| < \varepsilon/2 + \varepsilon/2 = \varepsilon$. This is exactly the Cauchy condition.

## Worked example

Verify $x_n = (3n - 1)/(n + 2)$ is Cauchy directly.

**Step 1.** Simplify: $x_n = 3 - 7/(n+2)$.

**Step 2.** Then $|x_n - x_m| = 7\,\left|\frac{1}{n+2} - \frac{1}{m+2}\right| \le \frac{7}{n+2} + \frac{7}{m+2}$.

**Step 3.** For $m,n \ge N$ this is at most $14/(N+2)$, which is below $\varepsilon$ once $N > 14/\varepsilon$.

**Answer.** The sequence is Cauchy, with limit $3$.

**Check.** $|x_n - 3| = 7/(n+2) < \varepsilon$ for $n > 7/\varepsilon$, and the Cauchy bound $14/(N+2)$ is twice that, as expected.

### Counterexample

The converse fails without completeness, and even in $\mathbb{R}$ there are sequences that look tame and are not Cauchy. The partial sums $H_n = 1 + 1/2 + \cdots + 1/n$ are increasing and bounded by no constant: grouping terms in blocks of length $2^k$ gives $H_{2^k} \ge 1 + k/2$, so $H_{2n} - H_n \ge 1/2$ for every $n$ and the Cauchy condition fails with $\varepsilon = 1/2$.
