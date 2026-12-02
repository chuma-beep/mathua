# Crossing number

## Drawings and crossings

The crossing number is the smallest number of crossings in any drawing of a graph in the plane. Edges are allowed to meet only at vertices in a planar drawing.

A graph has crossing number zero exactly when it is planar. A positive crossing number means every drawing has at least that many crossings.

## Small complete graphs

The complete graph K_5 has crossing number one. K_6 has crossing number three and K_7 has crossing number nine. These values are established by explicit drawings and lower bounds.

The complete bipartite graph K_3,3 also has crossing number one. It is the other basic obstruction to planarity.

## Claimed drawings

A claimed drawing with more crossings than the crossing number is valid but not optimal. Subtract the crossing number to find how many crossings are unnecessary.

A claimed drawing with fewer crossings than the known crossing number cannot be correct. Check the drawing for an accidental edge crossing or a missing vertex.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (the crossing number and its counting lower bound)

The crossing number $\\mathrm{cr}(G)$ is the least number of crossings in any drawing in the plane, where crossings are counted over all pairs of edges. Then $\\mathrm{cr}(G)\\ge m-3n+6$ for $n\\ge3$, $\\mathrm{cr}(K_5)=\\mathrm{cr}(K_{3,3})=1$, and $\\mathrm{cr}(K_6)=3$.

## Proof

Delete one edge from each crossing pair; the remaining drawing is planar with at least $m-\\mathrm{cr}(G)$ edges, so $m-\\mathrm{cr}(G)\\le3n-6$ and the bound follows. The upper bounds are exhibited by drawings, and the lower bound is sharp for $K_5$ because $10-15+6=1$.

## Worked example

**Step 1.** For $K_5$ the bound reads $\\mathrm{cr}\\ge10-15+6=1$.
**Step 2.** Draw $K_5$ as a pentagon with all diagonals; the inner star has exactly one crossing.
**Step 3.** For $K_6$, $m-3n+6=15-18+6=3$, and a drawing with three crossings exists.

**Answer.** $\\mathrm{cr}(K_5)=1$, $\\mathrm{cr}(K_{3,3})=1$ and $\\mathrm{cr}(K_6)=3$.

**Check.** The pentagon drawing of $K_5$ has one crossing and none of its edges can be removed without losing an edge, so the bound is attained.

### Common mistake

Confusing the crossing number with the number of crossings in a particular drawing, which is only an upper bound.
