# Color-critical graphs

A graph is \(k\)-critical when its chromatic number is \(k\) but every proper subgraph is \((k-1)\)-colorable. Critical graphs are the minimal obstructions to colouring.

## The minimum degree

A \(k\)-critical graph has minimum degree at least \(k-1\). A vertex of smaller degree could be removed, the rest coloured with \(k-1\) colours, and the vertex recoloured with a spare colour.

## The edge lower bound

Combining the minimum degree with the handshake lemma gives at least \(n(k-1)/2\) edges in a \(k\)-critical graph on \(n\) vertices. Odd cycles are the 3-critical case and meet the bound with exactly \(n\) edges.

## Critical examples

The complete graph \(K_k\) is \(k\)-critical with \(\binom{k}{2}\) edges. An odd cycle is 3-critical. Every \(k\)-critical graph is connected and has no cut vertex, because a separation would let the pieces be coloured independently.

To check your understanding, delete a low-degree vertex, apply the handshake lemma and count the edges of a complete graph.

Minimality with respect to colouring forces a minimum degree, and that degree forces an edge count.

## Theorem (k-critical graphs)

A graph is $k$-critical when $\chi(G)=k$ but $\chi(G-v)<k$ for every vertex $v$. Every $k$-critical graph has minimum degree at least $k-1$, and for $k\ge3$ it is 2-connected.

## Proof

If some vertex had degree at most $k-2$, colour $G-v$ with $k-1$ colours, which exists by criticality, and extend to $v$ because at most $k-2$ colours are forbidden there. That contradicts $\chi(G)=k$, so $\delta\ge k-1$. For 2-connectedness, a cut vertex $v$ splits $G$ into pieces; each piece plus $v$ is $(k-1)$-colourable, and the colourings can be permuted so that they agree on $v$, contradicting $\chi(G)=k$.

## Worked example

Check the two basic examples.

**Step 1.** $C_5$ has $\chi=3$, and deleting any vertex leaves $P_4$ with $\chi=2$, so $C_5$ is 3-critical; its minimum degree is 2, which equals $k-1$.

**Step 2.** $K_4$ has $\chi=4$, and deleting a vertex leaves $K_3$ with $\chi=3$, so $K_4$ is 4-critical; its minimum degree is 3.

**Step 3.** $C_6$ is not 3-critical, since deleting a vertex leaves a path with chromatic number 2 but $C_6$ itself has chromatic number 2.

**Answer.** $C_5$ is 3-critical and $K_4$ is 4-critical; $C_6$ is not critical at all because its chromatic number is 2.

**Check.** The degree bounds hold: $2\ge3-1$ for $C_5$ and $3\ge4-1$ for $K_4$.

### Common mistake

Calling every graph with $\chi=k$ critical; criticality requires every single-vertex deletion to drop the chromatic number.
