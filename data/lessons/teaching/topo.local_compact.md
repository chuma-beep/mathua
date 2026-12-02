# Local Compactness

**Locally compact:** $X$ is locally compact if every $x$ has a compact neighbourhood, meaning a compact set containing a neighbourhood of $x$. Every compact space is locally compact; $\mathbb{R}^n$ is locally compact via closed balls.

## Worked: the line is locally compact

Find a compact neighbourhood of $x$ in $\mathbb{R}$:

1. Take the closed interval $[x-e, x+e]$ for any small positive $e$.
2. It contains the open interval $(x-e, x+e)$, a neighbourhood of $x$.
3. It is closed and bounded, hence compact by Heine-Borel.

So every real point sits inside a compact neighbourhood, and the same closed-ball argument works in $\mathbb{R}^n$.

## Worked: the rationals are not

Try to find a compact neighbourhood of 0 in $\mathbb{Q}$:

1. Any neighbourhood in $\mathbb{Q}$ looks like $(-e, e)$ intersected with $\mathbb{Q}$.
2. Its closure in $\mathbb{R}$ is $[-e, e]$, which adds irrationals outside $\mathbb{Q}$.
3. So no $\mathbb{Q}$-neighbourhood has compact closure inside $\mathbb{Q}$: local compactness fails at every point.

So $\mathbb{Q}$ is nowhere locally compact; completeness of the ambient space matters.

## Worked: one-point compactification

Compactify a locally compact Hausdorff $X$:

1. Add one point at infinity, with neighbourhoods of infinity being complements of compact sets.
2. The result $X$ union $\{\infty\}$ is compact Hausdorff containing $X$ densely.
3. For instance $\mathbb{R}$ union $\{\infty\}$ is homeomorphic to $S^1$.

So local compactness is exactly what lets a space grow by one point into a compact Hausdorff space.

## Theorem

**Theorem.** Let \(X\) be locally compact and Hausdorff. Then every point has a neighbourhood base of compact neighbourhoods. Moreover, every open subspace of a locally compact Hausdorff space is locally compact, and every closed subspace is locally compact.

## Proof

Fix \(x \in X\). By local compactness there is a compact set \(K\) and an open set \(U\) with \(x \in U \subseteq K\). Since \(X\) is Hausdorff, \(K\) is closed. Let \(V\) be any neighbourhood of \(x\); we produce a compact neighbourhood inside \(V\). The set \(K \setminus V\) is closed in the compact set \(K\), hence compact, and does not contain \(x\). Because \(X\) is locally compact Hausdorff, compact sets and points can be separated by disjoint open sets, so there is open \(W\) with \(x \in W\) and \(W \cap (K \setminus V) = \varnothing\). Then \(\overline{W} \cap K\) is a closed subset of \(K\), hence compact, and lies in \(V\); it is a compact neighbourhood of \(x\) inside \(V\). For open \(O \subseteq X\) and \(x \in O\), the same construction inside \(O\) yields a compact neighbourhood in the subspace topology; for closed \(F\), a compact neighbourhood in \(X\) intersected with \(F\) is compact because \(F\) is closed.

## Worked example

Take \(X = \mathbb{R}\) and \(x = 0\). The set \([-1,1]\) is compact and contains the open neighbourhood \((-1,1)\).

**Step 1.** Given the smaller neighbourhood \((-1/2, 1/2)\), separate \(0\) from \([-1,1] \setminus (-1/2,1/2) = [-1,-1/2] \cup [1/2,1]\), which is compact and misses \(0\).

**Step 2.** The open set \(W = (-1/2, 1/2)\) misses that compact set, and its closure \([-1/2,1/2]\) is compact and inside \((-1/2,1/2)\)'s superset \((-1,1)\).

**Answer.** The intervals \([-1/n, 1/n]\) form a neighbourhood base of compact sets at \(0\).

**Check.** Each \([-1/n,1/n]\) is closed and bounded in \(\mathbb{R}\), so compact by Heine-Borel, and their intersection is \(\{0\}\), which is what a neighbourhood base requires.

### Counterexample

\(\mathbb{Q}\) with the subspace topology is not locally compact, even though it is a countable dense subspace of a locally compact space. Suppose \(0\) had a compact neighbourhood \(K \subseteq \mathbb{Q}\). Then \(K\) contains some \((-\varepsilon, \varepsilon) \cap \mathbb{Q}\), which is closed in \(\mathbb{Q}\) and contained in \(K\), hence compact. But choose rationals \(q_n \in (-\varepsilon,\varepsilon)\) with \(q_n \to \sqrt{2}\,\varepsilon/2 \notin \mathbb{Q}\); the sequence has no subsequence converging in \(\mathbb{Q}\), contradicting compactness. So a subspace of a locally compact space need not be locally compact, and "locally compact" is not inherited by arbitrary subsets.
