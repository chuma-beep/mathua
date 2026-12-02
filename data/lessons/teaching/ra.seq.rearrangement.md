# Rearrangement of Series

**Rearrangement:** a series formed by reordering the terms according to a bijection of the indices; absolutely convergent series keep their sum, while conditionally convergent series can be made to sum to anything.

## Rearranging the terms

A rearrangement of a series is a new series whose terms are the old terms in a different order, described by a bijection of the indices. Because addition of finitely many numbers does not depend on the order, every partial sum of the rearrangement is a sum of a finite set of the original terms, but the partial sums grow through different finite sets. For finitely many terms the order is irrelevant; the question is whether that irrelevance survives the passage to a limit, and it does not always.

## Absolutely convergent series are order-blind

If a series converges absolutely, every rearrangement converges to the same sum. The reason is that the total absolute mass can be bounded by a finite partial sum of the absolute series, so the difference between a partial sum of the rearrangement and a partial sum of the original can be pushed below any epsilon by taking enough terms. Absolute convergence lets the terms be added in any order because the tail of absolute values is itself small, so the reordering moves only a small amount of mass.

## Riemann's rearrangement theorem

If a series converges only conditionally, its terms can be reordered to produce any prescribed sum, or to diverge to plus infinity, minus infinity, or neither. The proof watches the positive and negative parts: each diverges, so the running sum can be pushed above the target by taking positive terms, then back below it by taking negative terms, closing in on any target. This is why conditional convergence is fragile and why the sum of a conditionally convergent series is inseparable from its order.

## Theorem (Absolute convergence is rearrangement invariant)

If $\sum a_n$ converges absolutely then every rearrangement $\sum a_{\sigma(n)}$ converges to the same sum.

## Proof

Let $\varepsilon > 0$ and choose $N$ with $\sum_{n > N} |a_n| < \varepsilon/2$ and $\left|\sum_{n\le N} a_n - S\right| < \varepsilon/2$. Choose $M$ so that $\sigma$ maps $\{1, \ldots, M\}$ onto a set containing $\{1, \ldots, N\}$. For $m \ge M$ the difference $\sum_{n \le m} a_{\sigma(n)} - S$ splits into the terms with index $\le N$, whose sum is close to $S$, and the rest, whose total absolute value is at most $\sum_{n > N}|a_n| < \varepsilon/2$. Hence the rearranged partial sums converge to $S$.

## Worked example

Sum $\sum_{n=1}^{\infty} \frac{(-1)^{n+1}}{n^2}$ in a scrambled order and check the value is unchanged.

**Step 1.** The series is absolutely convergent with $\sum 1/n^2 = \pi^2/6$.

**Step 2.** Take the order $2, 1, 4, 3, 6, 5, \ldots$, that is, swap each consecutive pair.

**Step 3.** The partial sums of the scrambled series differ from the original partial sums by at most the last two terms, which tend to $0$.

**Answer.** The rearranged sum equals the original, $\sum_{n\ge1}(-1)^{n+1}/n^2 = \pi^2/12 \approx 0.8225$.

**Check.** Pairing gives $1 - 1/4 + 1/9 - 1/16 + \cdots$, and the first four terms sum to $0.7986$, consistent with $0.8225$.

### Counterexample

Conditional convergence does not survive rearrangement. For the alternating harmonic series, Riemann's theorem says that given any real $L$ there is a rearrangement converging to $L$: take positive terms until the sum exceeds $L$, then negative terms until it falls below, and repeat. The two subseries of positive and negative terms each diverge while their terms tend to zero, so the sum can be steered anywhere.
