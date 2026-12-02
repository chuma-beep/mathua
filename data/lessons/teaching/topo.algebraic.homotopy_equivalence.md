# Homotopy equivalence

## Homotopy and Deformation

A homotopy between two maps is a continuous family of maps parametrised by an interval. Two spaces are homotopy equivalent when there are maps in both directions whose composites are homotopic to the identities. This is weaker than homeomorphism and captures the idea of deforming one space into another.

The interval is the basic example. The unit interval is homotopy equivalent to a point, because the inclusion of the point and the constant map are inverse up to homotopy. The same is true for every convex subset of Euclidean space.

Homotopy equivalence is an equivalence relation on spaces. It is compatible with composition, products and many constructions. The resulting category is coarser than the category of topological spaces and is the natural setting for algebraic topology.

## The Homotopy Category

Working up to homotopy turns topological problems into algebraic ones. Maps that are homotopic induce the same map on homology and on the fundamental group, so those invariants factor through the homotopy category.

The fundamental group is the first such invariant. A homotopy equivalence induces an isomorphism of fundamental groups, and the converse is false in general: two simply connected spaces need not be homotopy equivalent. Higher homology groups are needed to distinguish them.

The homotopy category also contains the classifying spaces of groups and the Eilenberg-MacLane spaces. Those objects turn algebraic data into topological data, which is the central idea of algebraic topology.

## Invariants That Survive

Homotopy equivalence preserves the fundamental group, homology, cohomology and the Euler characteristic. It preserves connectedness and path connectedness, because both are homotopy invariant properties.

It does not preserve compactness, dimension, metric completeness or cardinality. The real line is homotopy equivalent to a point but is not compact, and the interval is homotopy equivalent to a point but has different cardinality.

When two spaces have different values of a homotopy invariant, they cannot be homotopy equivalent. That is the usual way the invariant is used. When the invariants agree, more work is needed, and often a direct construction of the equivalence is the only proof.

## Theorem

**Theorem (Whitehead, for CW complexes).** Let \(f : X \to Y\) be a continuous map between connected CW complexes. Then \(f\) is a homotopy equivalence if and only if \(f_* : \pi_n(X) \to \pi_n(Y)\) is an isomorphism for every \(n \ge 1\).

The easy direction needs no CW hypothesis: a homotopy equivalence induces isomorphisms on every homotopy group, because \(\pi_n\) is a functor and a homotopy inverse gives two composites homotopic to identities, which act as the identity on \(\pi_n\).

## Proof

Suppose \(f\) is a homotopy equivalence with homotopy inverse \(g\). Then \(g_* f_* = (g \circ f)_* = (\mathrm{id}_X)_* = \mathrm{id}\) and \(f_* g_* = \mathrm{id}\), so \(f_*\) is a bijection with inverse \(g_*\), for each \(n\). That proves the direction used in practice: to disprove a homotopy equivalence it suffices to exhibit one homotopy group on which the induced map fails to be an isomorphism.

The converse is the hard theorem: one attaches cells to kill the kernel and cokernel of \(f\) step by step, using that a map of CW pairs inducing isomorphisms on all homotopy groups is homotopic to a homotopy equivalence relative to the subspaces.

## Worked example

Let \(X = S^1\), \(Y = \mathbb{R}^2 \setminus \{0\}\), and \(i : S^1 \hookrightarrow Y\) the inclusion. Define \(r : Y \to S^1\) by \(r(x) = x/\lvert x \rvert\).

**Step 1.** \(r \circ i = \mathrm{id}_{S^1}\), since a unit vector is unchanged by normalising.

**Step 2.** Define \(H : Y \times [0,1] \to Y\) by \(H(x,t) = (1-t)x + t\,x/\lvert x \rvert\). This is continuous and never zero, because it is a convex combination of two nonzero vectors pointing the same way.

**Step 3.** \(H(x,0) = x\) and \(H(x,1) = r(x)\), so \(i \circ r \simeq \mathrm{id}_Y\).

**Answer.** \(i\) is a homotopy equivalence, hence \(i_* : \pi_1(S^1) \to \pi_1(\mathbb{R}^2\setminus\{0\})\) is an isomorphism, both infinite cyclic.

**Check.** The retraction is radial, so it fixes the circle pointwise and moves every other point along a ray; the homotopy is the straight-line contraction of each ray onto its unit vector.

### Counterexample

A map can be a homology equivalence without being a homotopy equivalence, so the theorem genuinely needs homotopy groups rather than homology. The lens spaces \(L(7,1)\) and \(L(7,2)\) are homotopy equivalent but not homeomorphic, which shows that even homotopy equivalence is weaker than homeomorphism. Conversely, a degree-one map of surfaces that is not injective on \(\pi_1\) (for instance a pinch map from a genus-two surface onto a wedge followed by the fold to a circle) induces an isomorphism on \(H_1\) after abelianising while failing to be a homotopy equivalence: the kernel of \(\pi_1\) is invisible to homology.
