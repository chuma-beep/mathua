# Brooks' Theorem

**Brooks' theorem:** If a connected graph $G$ has maximum degree $\Delta$, then its chromatic number is at most $\Delta$, unless $G$ is a complete graph or an odd cycle, where it is $\Delta + 1$.

## One color below greedy

The greedy algorithm colors a graph with at most $\Delta + 1$ colors: order the vertices and give each the smallest color not used by its earlier neighbours. Brooks says the extra color is almost never needed. The two exceptional families are exactly the graphs in which every vertex has $\Delta$ neighbours that already use all $\Delta$ colors.

## Worked: the exceptions

1. The complete graph $K_4$ has $\Delta = 3$ but needs 4 colors, so it is an exception.
2. The odd cycle $C_5$ has $\Delta = 2$ but needs 3 colors, so it is an exception.
3. A connected graph with $\Delta = 3$ that is not $K_4$ is 3-colorable.

Even cycles are not exceptions: $C_4$ has $\Delta = 2$ and is 2-colorable.

## Why complete graphs and odd cycles

In a complete graph every vertex sees all the others, so no color can be shared. In an odd cycle the alternation of two colors closes with a conflict. Brooks' proof removes a vertex, colors the rest greedily, and uses a Kempe-chain argument to free a color for the removed vertex unless the graph has one of those two structures.

## Theorem (Brooks theorem)

If a connected graph $G$ has maximum degree $\Delta$, then $\chi(G)\le\Delta$ unless $G$ is complete or an odd cycle, in which case $\chi(G)=\Delta+1$.

## Proof

Take a vertex $v$ of degree at most $\Delta-1$ and order the vertices so that $v$ is coloured last and each of its neighbours comes before it; if $G$ is not complete and not an odd cycle, such an ordering exists with every other vertex having a later neighbour, because $G$ is 2-connected when $\chi\ge3$. Greedy colouring in this order gives every vertex a free colour among $\Delta$ choices, and $v$ has at most $\Delta-1$ coloured neighbours, so it also finds a free colour. The exceptions fail this ordering: in $K_n$ every vertex has $\Delta=n-1$ neighbours and in an odd cycle the last vertex sees two different colours.

## Worked example

Compare three graphs.

**Step 1.** $K_4$ has $\Delta=3$ and $\chi=4$, the complete-graph exception.

**Step 2.** $C_5$ has $\Delta=2$ and $\chi=3$, the odd-cycle exception.

**Step 3.** The Petersen graph has $\Delta=3$ and $\chi=3\le3$, so Brooks applies.

**Answer.** $\chi=\Delta+1$ exactly for complete graphs and odd cycles; every other connected graph has $\chi\le\Delta$.

**Check.** The Petersen graph is non-bipartite and 3-chromatic, matching $\chi\le\Delta=3$ with equality, so the bound is attained without being an exception.

### Common mistake

Concluding that a graph with $\Delta=3$ needs 4 colours; only $K_4$ does among connected cubic graphs.
