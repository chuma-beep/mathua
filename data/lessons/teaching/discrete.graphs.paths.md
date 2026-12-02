# Paths, Cycles, and Connectivity

A graph is more than a pile of edges: what matters is how vertices link
together. This lesson defines walks, paths, and cycles, then uses them to
say when a graph hangs together and how far apart two vertices are.

## Walks, Trails, and Paths

A **walk** is a sequence of vertices \(v_0, v_1, \dots, v_k\) where each
consecutive pair is joined by an edge. Vertices and edges may repeat. The
**length** of a walk is its number of edges, \(k\).

- A **trail** is a walk with no repeated edge.
- A **path** is a walk with no repeated vertex (except that a closed walk
  returning to its start is a **circuit**, and a circuit with no other
  repetition is a **cycle**).

For example, in the graph with edges \(\{A-B, B-C, C-D\}\), the sequence
\(A-B-C-D\) is a path of length 3. The sequence \(A-B-A\) is a walk but
not a path, because \(A\) repeats.

## Connected Graphs and Components

A graph is **connected** if there is a path between every pair of vertices,
and **disconnected** otherwise. A **connected component** (or just
component) is a maximal connected piece: a vertex with no edges at all is
its own component, an **isolated vertex**.

For example, the graph with edges \(\{A-B, B-C, C-D\}\) is connected: every
vertex reaches every other along the chain. The graph with edges
\(\{A-B, C-D\}\) is disconnected, with two components \(\{A, B\}\) and
\(\{C, D\}\). There is no path from \(A\) to \(D\) in it.

## Distance and Shortest Paths

The **distance** \(d(u, v)\) between two vertices is the length of the
shortest path joining them. If no path exists, the distance is undefined:
we write **none**.

For example, with edges \(\{A-B, B-C, C-D\}\), the distance from \(A\) to
\(D\) is 3, via the unique shortest path \(A-B-C-D\). With edges
\(\{A-B, C-D\}\), there is no path from \(A\) to \(D\), so the answer is
none.

## Theorem (breadth-first search computes distances)

In an unweighted graph, breadth-first search from a source $s$ labels each vertex with its graph distance from $s$.

## Proof

BFS discovers vertices in non-decreasing order of the layer in which they are placed. Let $\ell(v)$ be the layer of $v$, that is the number of edges on the BFS tree path from $s$ to $v$. The claim is $\ell(v)=\mathrm{dist}(s,v)$. Certainly $\ell(v)\ge\mathrm{dist}(s,v)$, because the tree path is a walk of length $\ell(v)$. For the reverse, induct on the distance: vertices at distance 0 and 1 are handled by the initialisation. If $\mathrm{dist}(s,v)=d$ and $u$ is the predecessor on a shortest path, then $\mathrm{dist}(s,u)=d-1$ and by induction $\ell(u)=d-1$; when $u$ is expanded, $v$ is either already discovered at layer at most $d$ or discovered now at layer $d$. In both cases $\ell(v)\le d$.

## Worked example

Take vertices $s,a,b,c,d,e$ with edges $s-a,s-b,a-c,b-c,c-d,d-e$.

**Step 1.** Layer 0: $\{s\}$.

**Step 2.** Layer 1: neighbours of $s$, namely $\{a,b\}$.

**Step 3.** Layer 2: from $a$ reach $c$ (new); from $b$, $c$ is already found. Layer 2: $\{c\}$.

**Step 4.** Layer 3: $\{d\}$; layer 4: $\{e\}$.

**Answer.** Distances are $0,1,1,2,3,4$ for $s,a,b,c,d,e$; the diameter of this graph is 4, realised by $s$ to $e$.

**Check.** An independent check by inspection: $s$ to $e$ needs $s-a-c-d-e$, four edges, and no shorter route exists because $e$ has only neighbour $d$.

### Common mistake

Depth-first search also reaches every vertex, but the first time it reaches one it may have taken a long detour, so depth-first discovery order is not distance order. A second mistake is reading the BFS tree depth from the queue order rather than from the recorded layer numbers.
