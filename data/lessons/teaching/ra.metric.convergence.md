# Convergence in Metric Spaces

**Convergence:** a sequence tends to a point when the distance to it can be made arbitrarily small beyond some index; the limit of a convergent sequence is unique in a metric space.

## The definition and uniqueness

A sequence in a metric space converges to a point when, for every positive epsilon, there is an index beyond which the distance from the term to that point is less than epsilon. The definition is the epsilon condition of the line with the absolute value replaced by the metric. A sequence has at most one limit, because two distinct limits would have disjoint balls around them, and a term far out would have to lie in both. Uniqueness uses the fact that distinct points in a metric space are separated by a positive distance.

## Cauchy sequences

A sequence is Cauchy when its own terms eventually get and stay arbitrarily close to one another, with no limit mentioned. Every convergent sequence is Cauchy, because two later terms are each close to the limit and hence close to each other. The converse requires completeness: a Cauchy sequence need not converge in a general metric space, and the rationals, with a Cauchy sequence approaching the square root of two, are the standard witness. The distinction between Cauchy and convergent is exactly the distinction between a space and its completion.

## Subsequences and boundedness

A convergent sequence is bounded, since its tail lies in one ball and only finitely many terms lie outside it. Every subsequence of a convergent sequence converges to the same limit, because the indices of a subsequence eventually exceed any threshold. These transfer properties make the metric-space theory coincide with the theory on the line wherever only the metric is used, and they are the reasons the abstract definitions were chosen to look the way they do.

## Theorem (Limits in a metric space are unique)

In a metric space $(X,d)$ a sequence has at most one limit.

## Proof

Suppose $x_n \to L$ and $x_n \to M$ with $L \ne M$, and put $r = d(L,M) > 0$. Choose $N_1$ with $d(x_n, L) < r/2$ for $n \ge N_1$ and $N_2$ with $d(x_n, M) < r/2$ for $n \ge N_2$. For $n \ge \max(N_1, N_2)$, the triangle inequality gives $r = d(L,M) \le d(L,x_n) + d(x_n,M) < r$, a contradiction.

## Worked example

Show $x_n = (1/n, 1/n^2)$ converges in $\mathbb{R}^2$ with the Euclidean metric.

**Step 1.** Compute $d(x_n, 0) = \sqrt{1/n^2 + 1/n^4} = \frac{1}{n}\sqrt{1 + 1/n^2}$.

**Step 2.** Since $\sqrt{1 + 1/n^2} \le \sqrt{2}$, $d(x_n,0) \le \sqrt2/n \to 0$.

**Step 3.** So $x_n \to (0,0)$.

**Answer.** The limit is $(0,0)$.

**Check.** At $n = 100$ the distance is $\sqrt{10^{-4} + 10^{-8}} = 0.0100005$, matching the bound $\sqrt2/100 = 0.01414$.

### Counterexample

Uniqueness uses the positive-definiteness axiom. With a pseudometric, where $d(x,y) = 0$ is allowed for distinct points, limits stop being unique: on $\mathbb{R}$ define $d(x,y) = 0$ always. Then every sequence converges to every point, since all distances are zero, and the proof above collapses at $r = 0$.
