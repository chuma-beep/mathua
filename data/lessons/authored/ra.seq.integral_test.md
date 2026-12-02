# The integral test

The integral test compares a series with an improper integral. It applies to positive terms that decrease steadily, and it gives an error bound along with the verdict.

## Decreasing terms

Take \(f\) positive, continuous and decreasing on \([1,\infty)\), with \(a_n = f(n)\). The sum \(\sum a_n\) and the integral \(\int_1^\infty f\) converge or diverge together. For \(f(x) = 1/x^2\) the integral is 1, so \(\sum 1/n^2\) converges.

## The integral comparison

The rectangle over \([n, n+1]\) of height \(f(n)\) covers the graph, and the rectangle of height \(f(n+1)\) sits under it. Summing the inequalities gives \(\int_1^{N+1} f \le \sum_{n=1}^N f(n) \le f(1) + \int_1^N f\). For \(f(x) = 1/x\) the integral is \(\log N\), which grows without bound, so the harmonic series diverges.

## Remainder estimates

The tail satisfies \(\int_{N+1}^\infty f \le \sum_{n=N+1}^\infty f(n) \le \int_N^\infty f\). For \(\sum 1/n^2\) with \(N = 10\) the tail lies between \(1/11\) and \(1/10\), roughly. The estimate is tight enough for numerical work and it needs no extra hypothesis.

The test converts a discrete sum into an area, and the same area measures the error of stopping early.

## Theorem (Integral test)

Let $f : [1, \infty) \to [0, \infty)$ be continuous, nonnegative and nonincreasing. Then $\sum_{n=1}^{\infty} f(n)$ converges if and only if $\int_1^{\infty} f(x)\,dx$ converges.

## Proof

For $n \ge 1$, monotonicity gives $f(n+1) \le \int_n^{n+1} f(x)\,dx \le f(n)$. Summing from $n = 1$ to $N-1$, $\sum_{n=2}^{N} f(n) \le \int_1^{N} f(x)\,dx \le \sum_{n=1}^{N-1} f(n)$. Hence the partial sums are bounded exactly when the integrals are, and both are monotone, so both converge or both diverge.

## Worked example

Show $\sum_{n=1}^{\infty} 1/n^2$ converges.

**Step 1.** $f(x) = x^{-2}$ is continuous, positive and decreasing on $[1,\infty)$.

**Step 2.** $\int_1^{N} x^{-2}\,dx = 1 - 1/N \to 1$.

**Step 3.** The integral converges, so the series converges; the inequality gives $\sum_{n\ge2} 1/n^2 \le 1$, hence a total below $2$.

**Answer.** The series converges to $\pi^2/6 \approx 1.6449$.

**Check.** The sum of the first ten terms is $1.5498$, and the tail is below $\int_{10}^{\infty} x^{-2}dx = 0.1$, so the total lies in $(1.5498, 1.6498)$.

### Counterexample

Monotonicity is essential. Take $f$ with tall narrow spikes at integers: $f(n) = 1$ but $f$ zero except on $[n - 2^{-n}, n]$. Then $\int f$ is finite while $\sum f(n) = \infty$. Without monotonicity the integral knows nothing about the values at the sample points.
