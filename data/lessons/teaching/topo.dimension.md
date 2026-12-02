# Lebesgue Covering Dimension

**Covering dimension:** The smallest $n$ such that every open cover has a refinement with no point in more than $n+1$ sets. Then $\dim\mathbb{R}^n=n$, the Cantor set has dimension 0, and subspaces never exceed the ambient dimension.

## Worked: the line has dimension 1

Show $\dim\mathbb{R}=1$:

1. Cover $\mathbb{R}$ by small overlapping intervals; refine so no point lies in more than 2 of them.
2. Order 1 always suffices: chains of intervals overlap pairwise only.
3. Order 0 fails: a connected cover by disjoint opens is impossible.

So the line needs multiplicity 2, giving $n=1$: dimension counts overlap multiplicity minus one.

## Worked: the Cantor set has dimension 0

Refine any cover of the Cantor set $C$:

1. $C$ is totally disconnected: its points separate by clopen pieces at each finite stage.
2. Refine the given cover by stage-$k$ clopen pieces for large $k$; they are pairwise disjoint.
3. Multiplicity 1 suffices, so order 0 works.

So totally disconnected compacta drop to dimension 0: no overlaps needed at all.

## Worked: dimension is topological

Conclude invariance from the definition:

1. A homeomorphism carries open covers to open covers preserving refinement multiplicity.
2. Hence both spaces admit exactly the same minimal $n$.
3. Brouwer's invariance of domain is the deep case: $\mathbb{R}^n$ and $\mathbb{R}^m$ differ for $n$ differing from $m$.

So dimension is a topological invariant; for separable metric spaces all three dimensions (covering, small and large inductive) coincide, and Menger-Nobeling embeds $n$-dimensional compact metric spaces in $\mathbb{R}^{2n+1}$.

## Theorem

**Theorem (Lebesgue covering dimension of $\mathbb{R}^n$).** The covering dimension of $\mathbb{R}^n$ is $n$: every open cover of $\mathbb{R}^n$ has a refinement of order at most $n+1$, and no bound smaller than $n+1$ works for all covers. Consequently $\dim \mathbb{R}^n = n$.

## Proof

For the upper bound, take an open cover of $\mathbb{R}^n$. Because $\mathbb{R}^n$ is paracompact and locally finite-dimensional in the sense of having a basis of bounded open sets whose boundaries are well behaved, the cover admits a locally finite refinement by bounded open sets. Subdivide a cubical lattice fine enough that each cube of side $1/k$ lies in some member of the cover, and use the nerve theorem: the nerve of a cover by sets with all finite intersections contractible or empty has the homotopy type of the union. A cubical cover arranged so that at most $n+1$ cubes meet at a point gives a refinement of order at most $n+1$.

For the lower bound, the cover of the cube $[0,1]^n$ by the $2^n$ open pieces obtained by cutting near each coordinate hyperplane has the property that its nerve is the boundary complex of the $n$-cube, whose dimension is $n$. Any refinement must have a point lying in at least $n+1$ members, by the Lebesgue covering lemma applied to the Lebesgue number of the cover and the diameter of a small cube. Hence no refinement has order below $n+1$.

## Worked example

Take $n = 1$ and the cover of $[0,1]$ by $U_1 = [0, 0.6)$ and $U_2 = (0.4, 1]$.

**Step 1.** The two sets are open in $[0,1]$ and cover it.

**Step 2.** Their intersection $(0.4, 0.6)$ is non-empty, so the cover has order $2 = n + 1$.

**Step 3.** Refining to smaller intervals does not remove the overlap: a refinement of order $1$ would be a partition into disjoint open sets, which would disconnect $[0,1]$.

**Answer.** $\dim[0,1] = 1$, and the minimal order of a refinement is $2$.

**Check.** The nerve of $\{U_1, U_2\}$ is a single edge, of dimension $1$, matching $\dim[0,1]$.

### Counterexample

Dimension zero does not mean discrete or countable. The Cantor set $C \subseteq [0,1]$ has covering dimension $0$: for every $\varepsilon > 0$ it is covered by finitely many clopen pieces of diameter below $\varepsilon$, obtained from the stages of its construction, so every cover refines to one of order $1$. Yet $C$ is uncountable and has no isolated points, so it is neither discrete nor a countable set of points.
