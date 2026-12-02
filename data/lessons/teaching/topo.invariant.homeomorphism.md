# Homeomorphisms

**Homeomorphism:** A homeomorphism is a bijection $f: X \to Y$ that is continuous and whose inverse is continuous. When one exists, $X$ and $Y$ are topologically the same: they have the same open sets up to renaming the points.

## Same shape, different metric

Distance is not part of the topology. Stretching or bending a space without tearing or gluing gives a homeomorphism, even though distances change. A square and a circle are homeomorphic, and so are the open interval $(0,1)$ and the whole real line.

## Worked: the open interval is the line

1. Define $f(x) = \tan(\pi(x - 1/2))$ on $(0, 1)$.
2. As $x$ runs from 0 to 1, the angle runs from $-\pi/2$ to $\pi/2$, and the tangent runs over all of $\mathbb{R}$.
3. The inverse is $\arctan$, which is continuous, so $f$ is a homeomorphism.

## Topological invariants

A property preserved by every homeomorphism is a topological invariant. Connectedness, compactness, Hausdorffness and the number of connected components are invariants; boundedness, diameter and the particular metric are not. Invariants are how one proves two spaces are not homeomorphic: find a property one has and the other lacks.

## Theorem

**Theorem.** If $f : X \to Y$ is a homeomorphism, then $f$ induces isomorphisms $f_* : \pi_n(X) \to \pi_n(Y)$ and $f_* : H_n(X) \to H_n(Y)$ for all $n$. Hence homotopy and homology groups are topological invariants.

## Proof

A homeomorphism has a continuous inverse $g$, and functoriality of $\pi_n$ and $H_n$ gives $g_* f_* = (g \circ f)_* = \mathrm{id}_* = \mathrm{id}$ and $f_* g_* = \mathrm{id}$. A map with a two-sided inverse is an isomorphism, so $f_*$ is one in each degree.

For $\pi_n$, the same argument runs at the level of homotopy classes of maps of pairs $(D^n, \partial D^n) \to (X, x_0)$, which are sets for $n = 1$ and groups for $n \ge 1$ after fixing base points, and $f$ carries base points to base points. For $H_n$, functoriality is the statement that $H_n$ is a functor from spaces to graded abelian groups, so it preserves composition and identities.

## Worked example

Show that $[0,1)$ is not homeomorphic to $(0,1)$.

**Step 1.** $[0,1)$ has a point, namely $0$, whose removal leaves a connected space: $[0,1) \setminus \{0\} = (0,1)$ is connected.

**Step 2.** In $(0,1)$, the removal of any point disconnects the space into two components.

**Step 3.** A homeomorphism carries a point with a connected complement to a point with a connected complement, so no such map exists.

**Answer.** $[0,1)$ and $(0,1)$ are not homeomorphic, although they have the same cardinality and the same homology.

**Check.** Their homology groups are identical: both are contractible, so both have $H_0 = \mathbb{Z}$ and $H_n = 0$ for $n \ge 1$. This confirms that homology alone does not settle the question, and a finer invariant, here the number of ends, is needed.

### Counterexample

Homeomorphism is not implied by equal homology. The spaces $S^2 \vee S^1 \vee S^1$ and $S^2 \vee S^1$ have different $\pi_1$ but also different homology, so that pair is too easy; the standard sharp example is that $S^2 \times S^2$ and $\mathbb{CP}^2 \# \overline{\mathbb{CP}^2}$ have the same integral homology and the same Betti numbers, yet they are not homeomorphic, because the cup product structures on cohomology differ. Homology is an invariant, not a complete one.
