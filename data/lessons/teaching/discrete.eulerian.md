# Eulerian Trails, Hamiltonian Cycles and Degree Tests

**Eulerian circuit:** A closed trail using every edge exactly once. A connected graph has one iff every vertex has even degree; it has an (open) Eulerian trail iff zero or two vertices have odd degree, and then the trail runs between the two odds. **Hamiltonian cycle** is a different demand: one cycle visiting every vertex exactly once, with no degree test.

## Worked: $K_3$ is Eulerian

Take the triangle with vertices $A,B,C$:
1. Each vertex has degree 2, all even, and the graph is connected.
2. Walk $A\to B\to C\to A$: it uses each of the 3 edges exactly once and returns to $A$.
3. That closed trail is the Eulerian circuit the even-degree test promises.

So a connected graph with all degrees even always closes up: entering a vertex on an unused edge leaves an unused edge to exit by until every edge is spent.

## Worked: a trail between two odds

Take the path $A-B-C$ with degrees 1, 2, 1:
1. Exactly two vertices, $A$ and $C$, have odd degree; $B$ is even.
2. Start at $A$: the only unused edge forces $A\to B$, then $B\to C$, using each edge once.
3. The trail ends at $C$, the other odd vertex, and cannot close since $A$ has no unused edge left.

So with exactly two odds the trail must start at one odd vertex and die at the other; with four or more odds no single trail covers every edge.

## Eulerian is not Hamiltonian

The Petersen graph is connected with all vertices of degree 3, yet it has no Hamiltonian cycle: no degree parity test can certify a vertex-covering cycle. Meanwhile $K_{3,3}$ is bipartite, so $\chi(K_{3,3})=2$, and every tree is bipartite too. In general, Eulerian questions are about edges and parity, while Hamiltonian and coloring questions are about vertices and need separate arguments.

## Theorem (Euler's circuit criterion)

A connected graph has a closed walk that uses every edge exactly once if and only if every vertex has even degree.

## Proof

If such a circuit exists, then every time it passes through a vertex it uses one edge to enter and one to leave, so the edges at each vertex pair up and the degree is even.

Conversely, suppose all degrees are even. Start at any vertex and walk without repeating edges until no unused edge remains at the current vertex; the walk cannot get stuck anywhere except the start, because each visit uses up edges in pairs, so it returns to the start and forms a closed trail $T$. If $T$ does not use every edge, connectivity gives a vertex $v$ on $T$ with an unused edge; start a second closed trail from $v$ by the same argument and splice it into $T$ at $v$, which is possible because both trails pass through $v$. Repeating this splicing consumes all edges and produces an Eulerian circuit.

## Worked example

Decide whether the Königsberg multigraph and $K_5$ are Eulerian.

**Step 1.** Königsberg has four land masses with degrees $3,3,3,5$, so four vertices have odd degree.

**Step 2.** By the theorem, no Eulerian circuit exists; the odd vertices are exactly the ones an open Eulerian trail would have to start and end at, and there are four of them.

**Step 3.** $K_5$ has $\Delta=4$, and every vertex has degree 4, even.

**Step 4.** $K_5$ is connected and all degrees are even, so an Eulerian circuit exists using all $\binom52=10$ edges.

**Answer.** Königsberg is not Eulerian; $K_5$ is.

**Check.** In $K_5$ the sum of degrees is $5\cdot4=20=2|E|$, consistent with 10 edges, and $K_5$ is connected.

### Common mistake

Confusing an Eulerian circuit with a Hamiltonian cycle: $K_5$ has both, but the Petersen graph has neither, and a graph with all even degrees may have no Hamiltonian cycle at all. A second mistake is forgetting connectivity: two disjoint cycles have all degrees even but no single circuit covering both.
