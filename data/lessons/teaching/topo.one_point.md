# One-Point Compactification

**One-point (Alexandroff) compactification:** For locally compact Hausdorff $X$, form $X^*=X$ union $\{\infty\}$ where neighbourhoods of $\infty$ are complements of compact sets. Then $X^*$ is compact Hausdorff containing $X$ densely.

## Worked: the line closes into a circle

Compactify $\mathbb{R}$ by one point:

1. Compact sets in $\mathbb{R}$ are exactly the closed bounded sets.
2. A neighbourhood of $\infty$ is therefore $(-\infty, a)$ union $(b, \infty)$ plus $\infty$: both tails at once.
3. Sending $x$ to its stereographic image and $\infty$ to the north pole matches these with circle arcs.

So $\mathbb{R}$ union $\{\infty\}$ is homeomorphic to $S^1$: the two ends join at infinity.

## Worked: the plane closes into a sphere

Repeat for $\mathbb{R}^2$:

1. Complements of large closed discs, plus $\infty$, form the neighbourhoods of infinity.
2. Stereographic projection sends each such neighbourhood to a cap around the north pole.
3. The bijection extends continuously both ways.

So $\mathbb{R}^2$ union $\{\infty\}$ is homeomorphic to $S^2$; one point compactifies the plane into a sphere.

## When compactification fails

Try the procedure on $\mathbb{Q}$:

1. $\mathbb{Q}$ is not locally compact: no point has a compact neighbourhood inside $\mathbb{Q}$.
2. The complement-of-compact neighbourhoods of $\infty$ then fail to separate $\infty$ from points of $\mathbb{Q}$.
3. The result is not Hausdorff compact, so Alexandroff needs local compactness.

So the construction is sharp: locally compact Hausdorff in, compact Hausdorff out; already-compact spaces gain nothing.

## Theorem

**Theorem.** Let \(X\) be a locally compact Hausdorff space which is not compact. Then \(X^* = X \cup \{\infty\}\) with the topology consisting of the open sets of \(X\) together with sets of the form \(\{\infty\} \cup (X \setminus K)\) for compact \(K \subseteq X\) is a compact Hausdorff space in which \(X\) is open and dense.

## Proof

*Compactness.* Let \(\mathcal{U}\) be an open cover of \(X^*\). Some member contains \(\infty\), hence has the form \(\{\infty\} \cup (X \setminus K)\) with \(K\) compact. The remaining members cover \(K\), and finitely many of them cover \(K\) by compactness. Together with the one set containing \(\infty\), finitely many members cover \(X^*\).

*Hausdorff.* Points of \(X\) are separated as in \(X\). For \(x \in X\) and \(\infty\): local compactness gives a compact neighbourhood \(C\) of \(x\); then \(C\) is a neighbourhood of \(x\) and \(X^* \setminus C\) is an open neighbourhood of \(\infty\), disjoint from the interior of \(C\).

*Open and dense.* \(X\) is open in \(X^*\) because \(\{\infty\}\) is closed, and it is dense because it is not compact, so no open set of the form \(\{\infty\} \cup (X\setminus K)\) can be contained in \(\{\infty\}\).

## Worked example

Compactify \(\mathbb{R}\). Here compact sets are the closed bounded ones. A typical neighbourhood of \(\infty\) is \(\{\infty\} \cup (\mathbb{R} \setminus [-n,n]) = \{\infty\} \cup ((n,\infty) \cup (-\infty,-n))\), which is exactly a "neighbourhood of infinity" in the usual sense.

**Step 1.** Map \(\mathbb{R} \to S^1 \setminus \{N\}\) by \(t \mapsto (\frac{2t}{1+t^2}, \frac{t^2-1}{t^2+1})\), stereographic projection from the north pole.

**Step 2.** As \(t \to \pm\infty\) the image tends to \(N = (0,1)\), so extending by \(\infty \mapsto N\) is continuous at \(\infty\).

**Answer.** \(\mathbb{R}^* \cong S^1\), so the one-point compactification of the line is the circle.

**Check.** The extension is a continuous bijection from a compact space to a Hausdorff space, hence a homeomorphism; and removing \(N\) from \(S^1\) leaves an open dense copy of \(\mathbb{R}\), as the theorem requires.

### Counterexample

The one-point compactification of \(\mathbb{Q}\) is compact but not Hausdorff: the neighbourhoods of \(\infty\) are complements of compact subsets of \(\mathbb{Q}\), and compact subsets of \(\mathbb{Q}\) have empty interior (their complements therefore are dense), so no open set can separate \(\infty\) from a rational point. Local compactness of \(X\) is essential, not decorative; without it the added point cannot be separated from the old ones.
