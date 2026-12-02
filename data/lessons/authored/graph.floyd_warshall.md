# All-pairs shortest paths

Floyd-Warshall computes the shortest distance between every pair of vertices. It adds one intermediate vertex at a time.

## The distance matrix

Initialize the diagonal to 0 and every direct edge to its weight. For each intermediate vertex k, update every pair i and j through k. After all k, the matrix holds all-pairs shortest distances.

## Diameter

The diameter is the largest finite shortest-path distance between distinct vertices. It is read from the distance matrix after the algorithm finishes. An unreachable pair is ignored because its distance is infinite.

## Finite pairs

A pair is reachable when its entry in the distance matrix is finite. Counting the finite off-diagonal entries gives the number of ordered reachable pairs. The diagonal is excluded because it is always zero.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Floyd-Warshall computes all-pairs distances)

With $d^{(0)}_{ij}$ the weight of the edge $i\to j$ (infinite if absent, zero on the diagonal), the recurrence $d^{(k)}_{ij}=\min(d^{(k-1)}_{ij},d^{(k-1)}_{ik}+d^{(k-1)}_{kj})$ gives the shortest path using intermediate vertices from $\{1,\dots,k\}$ after step $k$, so after $n$ steps it gives all-pairs distances in $O(n^3)$.

## Proof

A shortest path using intermediates in $\{1,\dots,k\}$ either avoids $k$, giving the first term, or passes through $k$ exactly once, splitting into two subpaths using intermediates in $\{1,\dots,k-1\}$, giving the second. Induction on $k$ establishes the recurrence.

## Worked example

**Step 1.** Weights: $1\to2=3$, $2\to3=1$, $1\to3=8$.
**Step 2.** With $k=2$: $d_{13}=\min(8,3+1)=4$.
**Step 3.** No further improvement with $k=3$.

**Answer.** $d_{13}=4$ via vertex 2.

**Check.** The path $1\to2\to3$ costs $3+1=4$, beating the direct edge 8.

### Common mistake

initialising the diagonal to infinity; it must be zero so that paths may use a vertex as their own intermediate.
