# Travelling salesman relaxations

The travelling salesman problem asks for the shortest tour that visits every city once. Its standard relaxation assigns two edges to every city, which permits a set of disjoint subtours rather than a single tour.

## The degree relaxation

The assignment relaxation is easy and its bound is usually weak. The gap comes from solutions made of several disjoint cycles, each satisfying the degree constraints locally.

## Subtour elimination

A cut forbids a subset of cities from forming a closed cycle. There are exponentially many subsets, so the cuts are separated on demand by a min-cut computation.

## The strength ladder

Adding subtour cuts, then comb inequalities, then general blossom inequalities tightens the bound step by step. Each level costs a harder separation routine and buys a smaller gap.

To check your understanding, assign two edges per city, separate a city subset and add subtour cuts.

The salesman relaxation is a degree problem plus cycle elimination, and the value of a cut family is measured by how much of the gap it closes.

## Worked example

Four cities at the corners of a unit square, edges of length \(1\) along the sides and \(\sqrt2\) on the diagonals.

**Step 1.** The optimal tour uses the four sides and costs \(4\).

**Step 2.** The degree-constrained LP relaxation allows every edge weight \(x_{ij} \in [0,1]\) with each vertex degree \(2\). Setting \(x = 0.5\) on all four sides and \(0\) on the diagonals gives degree \(1\)? Each corner touches two sides, so \(0.5 + 0.5 = 1\), which is below \(2\).

**Step 3.** Instead set \(x = 1\) on all four sides: degree \(2\) at every vertex, cost \(4\), which is integral and optimal, so this instance has no gap.

**Step 4.** Now remove one side, leaving a path. The LP sets the removed side to \(0\), and the two endpoints need another unit each, supplied fractionally by the two diagonals at \(x = 0.5\) each: cost \(1 + 1 + 0.5\sqrt2 + 0.5\sqrt2 = 2 + \sqrt2 \approx 3.414\), below the true tour cost of \(4\).

**Answer.** The LP relaxation is fractional on the path instance and its value is \(3.414\).

**Step 5.** The subtour elimination constraint for the two endpoints says the total weight leaving that pair is at least \(2\), which the fractional solution violates, since it leaves through two half-diagonals totalling \(1.414\).

**Check.** Adding that cut raises the LP value to \(4\), matching the tour.

## Derivation

The TSP polytope is the convex hull of incidence vectors of Hamiltonian cycles. The degree constraints give a relaxation whose extreme points can be disjoint cycles or fractional combinations, so subtour elimination constraints — for every proper subset \(S\), the cut \(\sum_{i \in S, j \notin S} x_{ij} \ge 2\) — are needed. There are exponentially many, so they are generated lazily as violated cuts. This is the basis of branch and cut for the TSP, which solves instances with tens of thousands of cities to proven optimality.

### Common mistake

Treating the degree constraints as sufficient. A solution of the degree LP can be a collection of disjoint cycles, which is not a tour; the subtour cuts are what rule that out.
