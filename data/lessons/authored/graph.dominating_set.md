# Domination number

A dominating set is a set of vertices whose closed neighbourhoods cover the whole graph. The domination number is the smallest such set.

## Closed neighbourhoods

The closed neighbourhood of a vertex contains the vertex and all of its neighbours. A set dominates when the union of its closed neighbourhoods is the whole vertex set. Isolated vertices must therefore be included in the set.

## The domination number

The domination number is the minimum size of a dominating set. It is at least 1 and at most the number of vertices. For a small graph it is found by checking every subset.

## Constrained domination

Sometimes a dominating set must contain a specified vertex. The minimum size can increase when that constraint is added. The answer is the smallest dominating set that contains the required vertex.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (dominating sets and the domination number)

A dominating set $D$ satisfies $N[D]=V$; the domination number $\gamma(G)$ satisfies $\gamma(G)\le n/2$ for graphs with no isolated vertex, and $\gamma(G)\ge n/(\Delta+1)$.

## Proof

For the lower bound, a vertex of $D$ dominates at most $\Delta+1$ vertices including itself, so $|D|(\Delta+1)\ge n$. For the upper bound, take a minimal dominating set; each vertex of it has a private neighbour that no other member dominates, and the map assigning a private neighbour is injective, so $|D|\le n-|D|$, that is $\gamma\le n/2$.

## Worked example

**Step 1.** $C_5$: any single vertex dominates itself and two neighbours, leaving two uncovered.
**Step 2.** Two vertices at distance 2 dominate all five.
**Step 3.** So $\gamma(C_5)=2$, and $n/(\Delta+1)=5/3=1.67$ is consistent.

**Answer.** $\gamma(C_5)=2$.

**Check.** Choosing vertices 1 and 3: they dominate $\{1,2,5\}$ and $\{2,3,4\}$, whose union is all five vertices.

### Common mistake

requiring the dominating vertices to be adjacent or independent; a dominating set has no adjacency restriction.
