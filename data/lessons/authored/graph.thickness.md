# Graph thickness

## Planar layers

The thickness of a graph is the smallest number of planar subgraphs whose union is the whole graph. Each layer must be planar, and every edge belongs to one layer.

Thickness measures how far a graph is from being planar. A planar graph has thickness one.

## The edge bound

A planar graph with n at least 3 has at most 3n - 6 edges. Dividing the edge count of the graph by this bound and rounding up gives a lower bound on thickness.

The bound is not always exact, but it is a reliable first estimate. Complete graphs often meet it or come close.

## Complete graphs

The thickness of K_n grows slowly. Small complete graphs have thickness two, and larger ones need three or more planar layers.

Check a proposed layer decomposition by verifying that each layer is planar and that the layers together contain every edge exactly once.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (thickness is the number of planar layers)

The thickness $\\theta(G)$ is the least number of planar subgraphs whose edge sets partition $E(G)$. Then $\\theta(G)\\ge\\lceil m/(3n-6)\\rceil$ for $n\\ge3$, $\\theta(K_5)=2$, and $\\theta(K_n)=\\lfloor(n+7)/6\\rfloor$ for $n\\ne9,10$.

## Proof

Each layer is planar so holds at most $3n-6$ edges, and the layers partition the $m$ edges, giving the bound. For $K_n$ the counting bound is $\\lceil\\binom n2/(3n-6)\\rceil=\\lceil n(n-1)/(6(n-2))\\rceil$, which evaluates to $\\lfloor(n+7)/6\\rfloor$ for the stated range, and Beineke and Harary exhibited decompositions attaining it.

## Worked example

**Step 1.** $K_5$ has $m=10$ and $3n-6=9$, so $\\theta\\ge\\lceil10/9\\rceil=2$.
**Step 2.** $K_5$ minus one edge is planar, so two layers suffice: that planar graph plus the missing edge.
**Step 3.** For $K_8$, $\\lceil28/18\\rceil=2$, and indeed $\\theta(K_8)=2$.

**Answer.** $\\theta(K_5)=2$ and $\\theta(K_8)=2$.

**Check.** The decomposition of $K_5$ uses the planar graph $K_5-e$ with nine edges plus the single edge $e$, totalling ten.

### Common mistake

Summing edge bounds across layers while forgetting that vertices are shared, which overestimates the number of layers needed.
