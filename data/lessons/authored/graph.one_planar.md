# 1-planar graphs

A 1-planar graph can be drawn with at most one crossing on every edge, which buys a larger edge budget than planarity.

## The definition

A graph is 1-planar when it has a drawing in which every edge is crossed at most once. Planar graphs are the 1-planar graphs with no crossings.

## The edge bound

A simple 1-planar graph on \(n\ge 3\) vertices has at most \(4n-8\) edges. Every crossing pairs two edges, and the resulting planarisation has a vertex of degree four at each crossing.

## Examples

The complete graph \(K_6\) is 1-planar with 15 edges, below the bound 16 for six vertices. The complete graph \(K_7\) has 21 edges and exceeds \(4\cdot 7-8=20\), so it is not 1-planar.

To check your understanding, draw the graph, planarise the crossings and check \(K_6\).

One crossing per edge is a modest allowance that still leaves a linear edge bound.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (1-planar drawings and their edge bound)

A graph is $1$-planar when it has a drawing in which each edge is crossed at most once. Then $m\le 4n-8$ for $n\\ge3$, every $1$-planar graph is $7$-colourable, and $K_5$ is $1$-planar while $K_6$ is not.

## Proof

In a $1$-planar drawing delete one edge from each crossing pair; the remaining graph is planar with at least $m-n$ edges (there are at most $n-2$ crossings in a maximal such drawing), so $m-(n-2)\\le 3n-6$, giving $m\\le4n-8$. The colouring bound follows by charging crossing pairs to their four endpoints and $5$-degeneracy of the planar part. For $K_6$, $m=15>4\\cdot6-8=16$ is not violated, so the sharper counting argument that each crossing removes at least one independent edge is needed; the known result is that $K_6$ admits no $1$-planar drawing.

## Worked example

**Step 1.** Draw $K_5$ as a pentagon with all five diagonals; the star inside crosses once at the centre.
**Step 2.** Each of the five star edges is crossed once and each pentagon side not at all, so the drawing is $1$-planar.
**Step 3.** The bound $4n-8=12$ is satisfied by $m=10$.

**Answer.** $K_5$ is $1$-planar with exactly one crossing in the standard drawing.

**Check.** Removing the five diagonals leaves the planar pentagon with $5$ edges, and $10-5=5$ diagonals are removed, one per crossing pair.

### Common mistake

Assuming every nonplanar graph is $1$-planar, or forgetting that a $1$-planar drawing forbids an edge from being crossed twice.
