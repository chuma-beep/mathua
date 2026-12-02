# Graph Coloring and Chromatic Number

**Chromatic number:** For a graph $G$, $\chi(G)$ is the fewest colors needed so adjacent vertices get different colors. Complete graphs need the most: $\chi(K_n)=n$, since every pair is adjacent. Bipartite graphs need only 2, and odd cycles need 3.

## Coloring complete graphs

Take $K_3$, the triangle: each vertex touches the other two, so no two share a color and $\chi(K_3)=3$. In $K_n$ every vertex is adjacent to all $n-1$ others, forcing $n$ distinct colors. At the other extreme, a bipartite graph splits into two independent sides, so 2 colors always suffice and $\chi=2$ for any bipartite graph with at least one edge.

## Worked: C_5 needs 3 colors

Try 2-coloring the 5-cycle $C_5$ with vertices $v_1,\dots,v_5$ in order:
1. Alternate colors: $v_1,v_3$ red and $v_2,v_4$ blue satisfies every edge among the first four.
2. $v_5$ is adjacent to both $v_4$ (blue) and $v_1$ (red), so neither color fits $v_5$.
3. A third color for $v_5$ completes a valid coloring, so $\chi(C_5)=3$.

So an even cycle needs only 2 colors but an odd cycle $C_{2k+1}$ always needs 3: the alternation fails exactly at the closing edge.

## Worked: the greedy bound

Order the vertices arbitrarily and color each with the first available color:
1. When a vertex $v$ is colored, at most $\Delta$ of its neighbors are already colored, where $\Delta$ is the maximum degree.
2. Those neighbors block at most $\Delta$ colors, so among colors $1,\dots,\Delta+1$ at least one is free.
3. Giving $v$ the first free color keeps the coloring valid at every step.

So greedy coloring never needs more than $\Delta+1$ colors, and $\chi(G)\le\Delta+1$ for every graph $G$.

## Theorem (greedy colouring uses at most Δ+1 colours)

Every graph with maximum degree $\Delta$ can be properly coloured with at most $\Delta+1$ colours.

## Proof

Order the vertices arbitrarily and colour them one at a time, giving each vertex any colour not already used by its neighbours. When a vertex is coloured, at most $\Delta$ of its neighbours are already coloured, because its total degree is at most $\Delta$. With $\Delta+1$ colours available, at least one colour is therefore always free, so the procedure never gets stuck and produces a proper colouring.

## Worked example

Colour the 5-cycle $1-2-3-4-5-1$ and the wheel obtained by adding a centre joined to all five.

**Step 1.** The 5-cycle has $\Delta=2$, so three colours suffice by the theorem. Colour 1 with A, 2 with B, 3 with A, 4 with B, and 5 must differ from 4 and 1, both B, so A works.

**Step 2.** Parts $\{1,3,5\}$ and $\{2,4\}$ use only two colours, so $\chi(C_5)=2$? Test: edge $5-1$ joins two A vertices, so that colouring is invalid; retry with 5 getting C.

**Step 3.** With colours A, B, A, B, C the cycle is properly coloured, so $\chi(C_5)\le3$; since an odd cycle is not bipartite, $\chi(C_5)=3$.

**Step 4.** The wheel $W_5$ has $\Delta=5$, so the bound gives at most 6 colours; in fact the centre needs a fourth colour and the rim needs three, so $\chi(W_5)=4$.

**Answer.** $\chi(C_5)=3$ and $\chi(W_5)=4$, both within $\Delta+1$.

**Check.** For $W_5$, the rim is odd so it needs 3 colours, and the centre sees all of them, forcing a fourth; 4 is both a lower and an upper bound.

### Common mistake

$\Delta+1$ is a bound, not the answer: $K_{3,3}$ has $\Delta=3$ and $\chi=2$. A second mistake is assuming the bound is tight only for odd cycles and complete graphs; it is tight there, but the theorem only promises "at most".
