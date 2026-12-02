# Comparison and Ratio Tests

**Comparison and ratio tests:** criteria that decide convergence of a series by bounding its terms by those of a known series, or by the limiting ratio of successive terms.

## The comparison test

If the terms of a series are nonnegative and no larger than the terms of a series already known to converge, then the partial sums of the first are bounded by those of the second, so the first converges as well. Reversing the inequality the other way, if the terms dominate those of a known divergent series, the larger series diverges too. The test works because a series of nonnegative terms is controlled entirely by the boundedness of its partial sums, so a termwise bound transfers that boundedness in the right direction.

## The ratio test

The ratio test looks at the limit of the absolute ratio of successive terms. If that limit is less than one, the terms eventually shrink at least geometrically, so the series converges absolutely. If the limit is greater than one, the terms eventually grow and cannot tend to zero, so the series diverges. The value one is the inconclusive boundary: the harmonic series and the convergent series of reciprocal squares both have ratio limit one while behaving oppositely, so the test can say nothing there.

## The root test and the boundary

The root test takes the limit of the n-th root of the absolute term and applies the same thresholds: below one converges, above one diverges, exactly one is inconclusive. It is most useful when the terms contain n-th powers, where the root removes the exponent. Both tests share the boundary at one, and the p-series supplies the answer there: the reciprocal n-th powers converge exactly when the exponent exceeds one, so the boundary case must be settled separately by comparison.

## Theorem (Comparison test)

Let $0 \le a_n \le b_n$ for all large $n$. If $\sum b_n$ converges then $\sum a_n$ converges; if $\sum a_n$ diverges then so does $\sum b_n$.

## Proof

The partial sums $A_n = \sum_{k\le n} a_k$ are nondecreasing and bounded above by $\sum b_k$, which is finite, so they converge by monotone convergence. The second statement is the contrapositive of the first.

## Worked example

Decide $\sum_{n=1}^{\infty} \frac{1}{n^2 + 1}$.

**Step 1.** For every $n \ge 1$, $n^2 + 1 \ge n^2$, so $\frac{1}{n^2+1} \le \frac{1}{n^2}$.

**Step 2.** The series $\sum 1/n^2$ converges, since $\sum_{n\ge2} 1/n^2 \le \sum_{n\ge2} 1/(n(n-1)) = 1$.

**Step 3.** By comparison the given series converges, with sum at most $\pi^2/6 \approx 1.6449$.

**Answer.** The series converges.

**Check.** The first four terms sum to $0.5 + 0.2 + 0.1 + 0.0588 = 0.8588$, consistent with a total near $1.07$.

### Counterexample

The inequality must point the right way. We have $\frac{1}{n} \ge \frac{1}{n^2}$ and $\sum 1/n^2$ converges, yet $\sum 1/n$ diverges. A series dominated by a convergent one converges; a series that dominates a convergent one is unconstrained, and this pair shows comparison cannot be used in that direction.
