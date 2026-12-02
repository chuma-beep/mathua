# Cluster points and subsequential limits

A cluster point of a sequence is a value that a subsequence approaches. The set of cluster points records every possible limit of a convergent subsequence.

## Cluster points

A real number L is a cluster point when some subsequence converges to L. The sequence need not converge to L, and L need not appear as a term. A constant sequence has one cluster point, while a sequence that cycles through k distinct values has exactly k.

## Two subsequences

If the even terms approach A and the odd terms approach B, both A and B are cluster points. A sequence with more than one cluster point cannot converge. The largest and smallest cluster points are the limit superior and limit inferior.

## Alternating sequences

The sequence C plus (-1)^n D alternates between C plus D and C minus D. Both values are cluster points. The smaller one is C minus D when D is positive. The oscillation has size 2D and never disappears.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Cluster points via neighbourhoods)

A real $L$ is a cluster point of $(x_n)$, meaning some subsequence converges to $L$, if and only if for every $\varepsilon > 0$ the set $\{n : |x_n - L| < \varepsilon\}$ is infinite.

## Proof

If $x_{n_k} \to L$ then for each $\varepsilon$ all but finitely many $k$ satisfy $|x_{n_k} - L| < \varepsilon$, and the indices $n_k$ are distinct, so the set is infinite. Conversely, if the set is infinite for every $\varepsilon$, choose $n_1$ with $|x_{n_1} - L| < 1$, then $n_2 > n_1$ with $|x_{n_2} - L| < 1/2$, and in general $n_k > n_{k-1}$ with $|x_{n_k} - L| < 1/k$; this subsequence converges to $L$.

## Worked example

Find the cluster points of $x_n = \cos(2\pi n/3)$.

**Step 1.** The values cycle: $1, -1/2, -1/2, 1, -1/2, -1/2, \ldots$

**Step 2.** The set $\{n : |x_n - 1| < 1/2\}$ consists of the multiples of $3$, an infinite set, so $1$ is a cluster point.

**Step 3.** Similarly $-1/2$ is a cluster point, and no other value is, since $|x_n - L| < 1/2$ for a third value $L$ would need $L$ within $1/2$ of both $1$ and $-1/2$, impossible.

**Answer.** The cluster points are $1$ and $-1/2$.

**Check.** The subsequence $x_{3k} = \cos(2\pi k) = 1$ confirms the first, and $x_{3k+1} = -1/2$ confirms the second.

### Counterexample

An infinite index set is not enough if it is not realised by a subsequence in order. Take $x_n = 1/n$: for $\varepsilon > 0$ the set $\{n : |x_n| < \varepsilon\}$ is infinite, so $0$ is a cluster point by the theorem, correctly, and the corresponding subsequence is $x_n$ itself. But for $L = 2$ the set $\{n : |1/n - 2| < 1/2\}$ is empty, showing that the criterion really does discriminate rather than declaring every point a cluster point.
