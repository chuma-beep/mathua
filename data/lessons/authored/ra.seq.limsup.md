# The limit superior of a sequence

The limit superior is the largest value that a subsequence can approach. It exists for every real sequence in the extended real line.

## Subsequential limits

A subsequential limit is the limit of some convergent subsequence. The limit superior is the supremum of all such limits. It is not the same as the limit of the whole sequence, because the whole sequence may fail to converge. Equivalently, it is the limit of the tail suprema: \(\limsup a_n = \inf_{n\ge1}\sup_{k\ge n} a_k\). Each tail supremum can only decrease as \(n\) grows, and its limit is the largest value the sequence approaches infinitely often.

## The largest cluster point

For a sequence with two constant subsequences, the limit superior is the larger of the two constants. For a sequence that converges, every subsequence has the same limit, so the limit superior equals the ordinary limit. A shift adds the same constant to every subsequential limit.

## Convergent sequences and shifts

If a sequence converges to L, its limit superior is L. If a bounded pattern with even limit A and odd limit B is shifted by C, the new limit superior is C plus the maximum of A and B. The shift does not change which subsequence is larger.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Limsup as the largest cluster point)

For a bounded sequence $(x_n)$, let $s_n = \sup_{k \ge n} x_k$ and $L = \inf_n s_n$. Then $L$ is the largest cluster point of $(x_n)$, and $(s_n)$ is nonincreasing with $s_n \downarrow L$.

## Proof

The sequence $(s_n)$ is nonincreasing and bounded below (by any lower bound of the terms), so it converges to $L = \inf_n s_n$. Given $\varepsilon > 0$, for large $n$ we have $s_n < L + \varepsilon$, so only finitely many terms exceed $L + \varepsilon$; and infinitely many terms exceed $L - \varepsilon$, because $s_n \ge L$ and $s_n$ is a supremum of a tail. Hence $L$ is a cluster point by the neighbourhood criterion and no larger value is.

## Worked example

Compute $\limsup$ of $x_n = (-1)^n + 1/n$.

**Step 1.** The tail suprema are $s_n = 1 + 1/n$ for even $n$ and $1 + 1/(n+1)$ for odd $n$, both tending to $1$.

**Step 2.** Thus $\inf_n s_n = 1$.

**Step 3.** The even subsequence converges to $1$, confirming $1$ is attained as a cluster point.

**Answer.** $\limsup x_n = 1$.

**Check.** $\liminf x_n = -1$ from the odd terms, and since the two differ the sequence diverges, which the limsup calculation detects immediately.

### Counterexample

Boundedness is required. For $x_n = n$ the tail suprema are all $+\infty$, so $\limsup x_n = +\infty$ in the extended reals, and no cluster point exists. Taking a limit superior does not manufacture convergence: it records the highest accumulation level, and for an unbounded sequence that level is not a real number.
