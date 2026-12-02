# Graph Degeneracy

## The Degeneracy Number

A graph is k-degenerate if every subgraph has a vertex of degree at most k. The degeneracy is the smallest such k. Equivalently, repeatedly remove a vertex of minimum degree; the largest minimum degree seen is the degeneracy.

Degeneracy measures how sparse a graph is locally. Trees are 1-degenerate, cycles are 2-degenerate, and complete graphs have the largest possible degeneracy for their order.

## Small Families

The complete graph K_n has degeneracy n-1, because every vertex has degree n-1 and every subgraph is complete. A tree on at least two vertices has degeneracy 1, because it always has a leaf. A cycle has degeneracy 2, because removing one vertex leaves a path.

These values give quick sanity checks. If a proposed degeneracy is smaller than the minimum degree of the whole graph, the proposal is immediately wrong.

## Colouring by Degeneracy

A k-degenerate graph can be colored with k+1 colors by removing vertices in degeneracy order and coloring them back in reverse. This is a constructive proof, not merely an existence statement. It also explains why planar graphs, which are 5-degenerate, are 6-colorable by this method before the sharper four color theorem is applied.

Degeneracy therefore links sparsity, ordering and coloring. The same removal order appears in algorithms for list coloring and for bounded-treewidth computation.

## Theorem (degeneracy and greedy colouring)

The degeneracy $k$ is the largest minimum degree over all subgraphs. A $k$-degenerate graph is $(k+1)$-colourable by repeatedly removing a vertex of degree at most $k$ and colouring in reverse, and every subgraph has a vertex of degree at most $k$.

## Proof

The elimination ordering produced by repeatedly deleting a vertex of degree at most $k$ is a certificate of $k$-degeneracy. Colouring in reverse order, each vertex sees at most $k$ already-coloured neighbours at the moment it is coloured, so among $k+1$ colours one is free. The bound is tight for $K_{k+1}$, which is $k$-degenerate and needs $k+1$ colours.

## Worked example

**Step 1.** A planar graph is 5-degenerate, since $m\le3n-6$ gives average degree below 6.
**Step 2.** Hence it is 6-colourable by the greedy argument.
**Step 3.** The icosahedron is 5-regular, so its degeneracy is 5 and the method gives 6 colours.

**Answer.** Planar graphs are 6-colourable by degeneracy, though four suffice.

**Check.** At each deletion step of the icosahedron a vertex of degree at most 5 is removed; after deletion the minimum degree drops below 5.

### Common mistake

using the maximum degree instead of the degeneracy; a 5-regular planar graph would give 6 colours either way, but trees show the difference sharply.
