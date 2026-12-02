# Total Boundedness

## Balls of radius epsilon

A metric space is totally bounded when, for every positive epsilon, finitely many balls of radius epsilon cover the space. The number of balls may depend on epsilon, and the centres must lie in the space. Total boundedness is a uniform finiteness condition, stronger than ordinary boundedness in general metric spaces.

In Euclidean space a bounded set is totally bounded, because it fits inside a large box that can be divided into finitely many small boxes. In an infinite-dimensional space the unit ball is bounded but not totally bounded: no finite collection of small balls can cover it. This is one of the central differences between finite and infinite dimensions.

## Total boundedness and compactness

For metric spaces, compactness is equivalent to completeness together with total boundedness. Completeness prevents sequences from escaping through missing limits, while total boundedness prevents them from spreading out so far that no subsequence can cluster. Together the two conditions give the Bolzano-Weierstrass property.

The proof of the forward direction uses the open cover by balls of radius epsilon. Compactness extracts a finite subcover. The reverse direction builds a sequence with no convergent subsequence from a failure of total boundedness, or uses a finite epsilon-net to construct a Cauchy subsequence.

## Finite nets

An epsilon-net is a finite set whose epsilon-balls cover the space. Total boundedness says that an epsilon-net exists for every positive epsilon. Nets are useful computationally because they reduce an infinite space to finitely many centres while controlling the error by epsilon.

The covering number is the smallest size of an epsilon-net. It measures the complexity of the space at scale epsilon. For an interval of length L the covering number grows like L divided by epsilon, while for a high-dimensional cube it grows like the ratio raised to the dimension. That growth is the source of the curse of dimensionality.

## Theorem (Compact implies totally bounded and complete)

Every compact metric space is complete and totally bounded.

## Proof

Total boundedness: for $\varepsilon > 0$ the balls $B(x,\varepsilon)$ over all $x \in X$ form an open cover, so finitely many of them cover $X$, which is exactly an $\varepsilon$-net. Completeness: let $(x_n)$ be Cauchy and suppose it has no convergent subsequence. By total boundedness it has a Cauchy subsequence inside balls of radius $1/k$ for every $k$; more directly, finite total boundedness plus the absence of a cluster point contradicts the fact that some ball of radius $1/2$ contains infinitely many terms, then iterating gives a Cauchy subsequence whose limit would be a cluster point. A compact space is sequentially compact, so that subsequence converges, and a Cauchy sequence with a convergent subsequence converges.

## Worked example

Show the unit interval is totally bounded.

**Step 1.** Given $\varepsilon > 0$, choose $n$ with $1/n < \varepsilon$.

**Step 2.** The points $0, 1/n, 2/n, \ldots, 1$ form a finite set.

**Step 3.** Every $x \in [0,1]$ lies within $1/(2n) < \varepsilon$ of one of them, so they form an $\varepsilon$-net.

**Answer.** $[0,1]$ is totally bounded, with nets of $n+1$ points for each $n$.

**Check.** For $\varepsilon = 0.01$ the points $0, 0.01, \ldots, 1$ are $101$ points and every point of the interval is within $0.005$ of one of them.

### Counterexample

Total boundedness fails for the unit ball of an infinite-dimensional Hilbert space. The orthonormal vectors $e_1, e_2, \ldots$ satisfy $\|e_m - e_n\| = \sqrt{2}$, so no ball of radius below $\sqrt2/2$ can contain two of them, and no finite set can be a $\sqrt2/2$-net. The ball is closed and bounded, showing that in infinite dimensions closed and bounded is far weaker than compact.
