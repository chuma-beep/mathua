# Absolute and Conditional Convergence

**Absolute convergence:** a series converges absolutely when the series of the absolute values of its terms converges; it converges conditionally when it converges but not absolutely.

## Absolute convergence

A series converges absolutely when the series formed from the absolute values of its terms converges. Absolute convergence implies ordinary convergence, and the proof uses the Cauchy criterion: the absolute values control the size of any block of terms, so the partial sums form a Cauchy sequence and hence converge. The comparison test and the ratio and root tests all establish absolute convergence, since they bound the absolute values. When a test gives absolute convergence there is nothing conditional about it.

## Conditional convergence

When the absolute values diverge but the signed series itself converges, the convergence is conditional. The alternating harmonic series is the standard example: the absolute values form the harmonic series, which diverges, yet the alternating signs make the partial sums converge. The alternating series test explains why. If the terms alternate in sign, decrease in size and tend to zero, their partial sums form two decreasing and increasing sequences that trap the sum between consecutive partial sums.

## Reading the tests correctly

The order of the definitions matters. A convergence test that proves absolute convergence has settled the series completely. A test such as the alternating series test proves convergence but says nothing about the absolute values, so it establishes at most conditional convergence and the absolute question must be answered separately. For example, the alternating reciprocal squares converge absolutely, while the alternating harmonic series converge only conditionally, and the two look alike until the absolute values are examined.

## Theorem (Absolute convergence implies convergence)

If $\sum |a_n|$ converges then $\sum a_n$ converges.

## Proof

Let $\varepsilon > 0$. Since $\sum |a_n|$ converges, it is Cauchy, so there is $N$ with $\sum_{k=m+1}^{n} |a_k| < \varepsilon$ for $n > m \ge N$. The triangle inequality gives $\left|\sum_{k=m+1}^{n} a_k\right| \le \sum_{k=m+1}^{n} |a_k| < \varepsilon$, so the partial sums of $\sum a_n$ are Cauchy and therefore converge.

## Worked example

Show $\sum_{n=1}^{\infty} \frac{(-1)^n}{n^2}$ converges absolutely.

**Step 1.** $\left|\frac{(-1)^n}{n^2}\right| = \frac{1}{n^2}$.

**Step 2.** The comparison $\frac{1}{n^2} \le \frac{1}{n(n-1)}$ for $n \ge 2$ gives a telescoping bound $\sum_{n\ge2}\left(\frac{1}{n-1} - \frac{1}{n}\right) = 1$.

**Step 3.** So $\sum |a_n| \le 1 + \pi^2/6$ type bound exists and the series converges absolutely, hence converges.

**Answer.** The series converges, with $|S| \le \sum 1/n^2 = \pi^2/6 \approx 1.6449$.

**Check.** The partial sum at $n = 10$ is $-1 + 0.25 - 0.111 + 0.0625 - \cdots \approx -0.818$, well inside the bound $1.6449$.

### Counterexample

Convergence does not imply absolute convergence. The alternating harmonic series $\sum (-1)^{n+1}/n$ converges to $\ln 2$ by the alternating series test, while $\sum 1/n$ diverges. Such a series is called conditionally convergent, and its terms can be rearranged to produce any sum at all, which is why absolute convergence is the hypothesis that stability under rearrangement needs.
