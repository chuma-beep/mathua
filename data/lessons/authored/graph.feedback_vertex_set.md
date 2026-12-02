# Minimum feedback vertex sets

## Breaking every cycle

A feedback vertex set is a set of vertices whose removal leaves a forest. A minimum feedback vertex set has the smallest possible size. Every cycle must lose at least one vertex. In a disjoint union of cycles, one vertex from each cycle is necessary and sufficient. Three disjoint cycles therefore need three vertices.

## Testing a proposed set

Remove every vertex in the proposed set and inspect the remaining graph. A cycle that contains none of the removed vertices still remains. Count those cycles rather than guessing from the size of the set. A large set can still miss a cycle, while a small set can hit every cycle. The edge list is the reliable source for this test.

## Counting the remaining forest

A cycle of length L becomes a path with L - 2 edges after one vertex is removed. Summing L - 2 over all cycles gives the number of edges in the resulting forest. This count is a useful check that the removal really broke every cycle. A forest on n vertices has at most n - 1 edges, which is another check.

## Theorem (feedback vertex sets and the Erdős-Pósa property)

A feedback vertex set meets every cycle, and the minimum size $\nabla(G)$ satisfies $\nabla(G)\le n-1$ for a connected graph with equality for trees, while $\nabla(G)$ is at most the cyclomatic number $m-n+c$ plus the correction for vertex-disjoint cycles.

## Proof

Deleting one vertex from each cycle in a spanning tree$\\'$s complement works: after removing those vertices the graph is a tree, hence acyclic. Trees need no deletion, so the bound is not tight there; for a graph with cyclomatic number $r$ a greedy argument removes at most $r$ vertices by breaking each independent cycle.

## Worked example

**Step 1.** The bowtie, two triangles sharing a vertex.
**Step 2.** Removing the shared vertex leaves two isolated vertices, acyclic.
**Step 3.** No single other vertex hits both triangles, so the minimum is 1.

**Answer.** $\nabla(\text{bowtie})=1$.

**Check.** The cyclomatic number is $m-n+c=6-5+1=2$, and the shared vertex targets both cycles at once, beating the bound.

### Common mistake

counting cycles rather than hitting them; overlapping cycles can share one vertex.
