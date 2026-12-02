# The Sequential Criterion

**Sequential criterion:** a function has limit L at a point exactly when, for every sequence approaching that point but never equal to it, the corresponding sequence of function values approaches L.

## Reduction to sequences

The sequential criterion converts a statement about a limit at a point into a statement about limits of sequences. It says the limit of the function is L exactly when every sequence of inputs approaching the point, with no term equal to the point, produces a sequence of outputs approaching L. This lets every theorem about limits of sequences be transferred to limits of functions, and it is the standard way to prove that a candidate is not the limit.

## Proving a limit fails

The contrapositive is the workhorse for showing a limit does not exist. Exhibit one sequence approaching the point whose outputs do not approach the candidate, or two sequences approaching the point whose output sequences have different limits. For instance, a function that equals minus one on one side of a point and one on the other has sequences approaching from the two sides with different output limits, so the two-sided limit does not exist even though each one-sided limit does.

## Continuity at a point

The same criterion describes continuity: a function is continuous at a point when the limit there equals the value of the function at the point, and by the sequential criterion this happens exactly when every sequence approaching the point is mapped to a sequence approaching the value. So continuity is the statement that the function commutes with the passage to the limit along sequences. This sequential view of continuity is often easier to apply than the epsilon-delta definition and is used to prove the algebra of continuity.

## Theorem (Sequential compactness equals compactness in metric spaces)

A metric space $X$ is compact if and only if every sequence in $X$ has a convergent subsequence.

## Proof

Compact implies sequentially compact: if $(x_n)$ has no convergent subsequence then no point is a cluster point, so every $x$ has a ball containing $x_n$ for only finitely many $n$; these balls cover $X$, and a finite subcover would contain only finitely many of the terms, a contradiction. Conversely, suppose every sequence has a convergent subsequence and let $\{U_i\}$ be an open cover with no finite subcover. Build $x_n$ with the ball $B(x_n, 1/n)$ not contained in any single $U_i$: possible because otherwise finitely many $1/n$-balls would cover $X$ and each would sit inside some $U_i$. A convergent subsequence has a limit $x \in U_j$, and for large $k$ the ball $B(x_{n_k}, 1/n_k)$ lies inside $U_j$, contradicting the choice. So every open cover has a finite subcover.

## Worked example

Show $[0,1]$ is sequentially compact directly.

**Step 1.** Let $x_n \in [0,1]$. Bisect the interval and keep a half containing infinitely many terms.

**Step 2.** Iterating gives nested closed intervals with lengths $2^{-k}$ and indices $n_1 < n_2 < \cdots$ with $x_{n_k}$ in the $k$-th interval.

**Step 3.** The nested interval property gives a common point $x$, and $|x_{n_k} - x| \le 2^{-k} \to 0$.

**Answer.** The subsequence converges in $[0,1]$.

**Check.** The construction is the bisection proof of Bolzano–Weierstrass localised to the interval, which is what compactness adds.

### Counterexample

The equivalence is false outside metric spaces. In $\{0,1\}^{[0,1]}$ with the product topology, the space is compact by Tychonoff, but the sequence of coordinate functions $x \mapsto x(n)$ has no convergent subsequence, because any two distinct coordinates differ somewhere. Compactness and sequential compactness separate in the absence of a metric.
