# The Moore Bound

**Moore bound:** A graph with maximum degree $d$ and diameter two has at most $d^2 + 1$ vertices.

## Degree and diameter

Fix a vertex $v$. It contributes one vertex at distance zero, at most $d$ neighbours at distance one, and at most $d(d-1)$ vertices at distance two, because each neighbour has at most $d-1$ further neighbours. A graph of diameter two contains every vertex within that reach, so the total is at most $1 + d + d(d-1) = d^2 + 1$. The argument extends to any diameter $k$ and gives the Moore bound for the degree-diameter problem.

## Worked: the Petersen graph

With $d = 3$ the bound is $3^2 + 1 = 10$, and the Petersen graph attains it: it is 3-regular, has diameter two, and has exactly ten vertices. The cycle $C_5$ attains the bound for $d = 2$, since $2^2 + 1 = 5$. When the bound is met every vertex has $d$ neighbours and no two neighbours of $v$ share another neighbour, so the graph is as efficient as a network can be.

## Moore graphs and the degree-diameter problem

A Moore graph meets the bound exactly. The known Moore graphs are the odd cycles for $d = 2$, the Petersen graph for $d = 3$, the Hoffman-Singleton graph for $d = 7$, and the complete graph for $d = 2$ in diameter one. The degree-diameter problem asks for the largest graph with given degree and diameter, and the Moore bound is the first upper bound against which every construction is measured.

## Theorem (the Moore bound for BFS trees)

A graph with maximum degree $\Delta$ and diameter $D$ has at most $1+\Delta\sum_{i=0}^{D-1}(\Delta-1)^i$ vertices; when equality holds the graph is a Moore graph, and Moore graphs exist only for $\Delta=2$ (cycles), $\Delta=3$ (Petersen), $\Delta=7$ (Hoffman-Singleton) and possibly $\Delta=57$.

## Proof

Breadth-first search from any vertex reaches at most $\Delta$ vertices at distance 1 and at most $\Delta(\Delta-1)^{i-1}$ at distance $i$, since each vertex at distance $i-1$ has at most $\Delta-1$ neighbours further out. Summing over distances up to $D$ bounds the total. Moore graphs meet the bound, which forces the girth and spectrum conditions that restrict $\Delta$ to the listed values.

## Worked example

**Step 1.** $\Delta=3$, $D=2$: bound $1+3+3\cdot2=10$.
**Step 2.** The Petersen graph has 10 vertices and diameter 2.
**Step 3.** Hence it is the Moore graph for these parameters.

**Answer.** The Petersen graph attains the Moore bound $1+3+6=10$.

**Check.** From any vertex the three neighbours are mutually non-adjacent in the Petersen graph, and each has two further neighbours, totalling 10.

### Common mistake

using $\Delta^i$ for the layer sizes; after the first layer each vertex has only $\Delta-1$ new neighbours.
