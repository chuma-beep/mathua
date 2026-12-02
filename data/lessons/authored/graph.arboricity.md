# Arboricity

## Forests

A forest is an acyclic graph. The arboricity of a graph is the smallest number of forests needed to cover all of its edges. Every graph has an arboricity.

A forest on n vertices has at most n - 1 edges. This edge bound is the key to estimating arboricity.

## The edge bound

For any subgraph with n vertices and m edges, the arboricity is at least the ceiling of m divided by n - 1. The maximum of this bound over all subgraphs is the exact arboricity by the Nash-Williams theorem.

Use the whole graph as one subgraph to get a quick lower bound. Dense subgraphs can raise the bound.

## Complete graphs

The complete graph K_n has arboricity equal to the ceiling of n/2. This follows from its edge count and the forest edge bound, and the bound is attainable.

A forest decomposition partitions the edges, not the vertices. The same vertex can appear in several forests.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (arboricity and the Nash-Williams formula)

The arboricity $a(G)$ is the least number of forests whose union is $G$, and Nash-Williams gives
$$a(G)=\max_{H\subseteq G,\ v(H)\ge2}\left\lceil\frac{e(H)}{v(H)-1}\right\rceil.$$

## Proof

Each forest on $v$ vertices has at most $v-1$ edges, so any decomposition into $k$ forests forces $e(H)\le k(v(H)-1)$ for every subgraph, giving the lower bound. For the upper, a matroid union argument shows that the family of forests forms a matroid and that the rank condition is sufficient; a greedy decomposition then realises $k$ forests whenever the inequality holds throughout.

## Worked example

**Step 1.** $K_5$ has $e=10$ and $v-1=4$, giving $\lceil10/4\rceil=3$.
**Step 2.** Three forests can hold $K_5$: a 5-cycle plus two disjoint edges.
**Step 3.** Two forests hold at most $2\cdot4=8$ edges, so 3 is the minimum.

**Answer.** $a(K_5)=3$.

**Check.** For $K_4$: $\lceil6/3\rceil=2$, and $K_4$ is the union of two paths, each a forest.

### Common mistake

using $e/v$ instead of $e/(v-1)$; a connected forest on $v$ vertices has exactly $v-1$ edges, not $v$.
