# Planar graphs and Euler's formula

A graph is **planar** when it can be drawn in the plane with no edges crossing. For a connected planar graph, the number of vertices, edges and faces satisfies **Euler's formula** \(V - E + F = 2\), where the outer region counts as one face.

## Euler's formula

The formula is proved by building the graph one edge at a time. A tree has \(F = 1\), and \(V - E = 1\) for a tree, so the formula holds; adding an edge that closes a cycle adds exactly one face and changes \(V - E\) by minus one, and the two changes cancel.

Reading it as a formula for faces is the usual use: \(F = E - V + 2\). A connected planar graph with eight vertices and twelve edges has \(12 - 8 + 2 = 6\) faces, counting the outer one.

## The edge bound

A simple planar graph with \(V \ge 3\) has at most \(3V - 6\) edges. The reason is counting: every face is bounded by at least three edges, and every edge borders two faces, so \(2E \ge 3F\); substituting Euler's formula gives the bound.

The bound is sharp: the tetrahedron has \(V = 4\) and \(6 = 3 \cdot 4 - 6\) edges. Being over the bound rules planarity out immediately, which is the quickest disproof for a dense graph.

## When planarity fails

\(K_5\) has five vertices and ten edges, but \(3 \cdot 5 - 6 = 9\), so it is not planar. \(K_{3,3}\) has six vertices and nine edges, which is under the bound, so the edge count does not settle it, it fails instead because every face would need at least four edges, giving \(2E \ge 4F\) and hence \(E \le 2V - 4 = 8 < 9\).

**Kuratowski's theorem** completes the picture: a graph is planar exactly when it contains no subdivision of \(K_5\) or \(K_{3,3}\). The two forbidden graphs are the whole obstruction, and the edge bounds are the cheap tests that catch most cases first.

## Theorem (Euler's formula and the edge bounds)

For a connected planar graph drawn without crossings, $V-E+F=2$, where $F$ counts the outer face. Consequently $E\le 3V-6$ when $V\ge3$, and $E\le 2V-4$ when the graph is also bipartite.

## Proof

Induct on $E$. With $E=0$ the graph is a single vertex and $F=1$, giving $1-0+1=2$. Otherwise pick an edge $e$ on a cycle if one exists, remove it: the graph stays connected and the two faces on either side merge, so $V-(E-1)+(F-1)=V-E+F$. If no cycle exists the graph is a tree, with $E=V-1$ and $F=1$, and the formula holds directly.

For the bounds, every face is bounded by at least 3 edges, and each edge borders exactly two faces, so $3F\le 2E$; substituting $F=2-V+E$ gives $3(2-V+E)\le2E$, that is $E\le3V-6$. In a bipartite graph every cycle has even length, so every face has at least 4 edges and $4F\le2E$ gives $E\le2V-4$.

## Worked example

Check the cube graph and then $K_{3,3}$.

**Step 1.** The cube has $V=8$, $E=12$; if planar, $F=2-8+12=6$, which matches the six square faces.

**Step 2.** The bound $E\le3V-6=18$ holds, and the cube is indeed planar.

**Step 3.** $K_{3,3}$ has $V=6$, $E=9$; it is bipartite, so the bipartite bound gives $E\le2V-4=8$.

**Step 4.** Since $9>8$, no crossing-free drawing exists.

**Answer.** The cube is planar with 6 faces; $K_{3,3}$ is not planar.

**Check.** For $K_5$, $V=5$, $E=10$ and $3V-6=9<10$, so $K_5$ is non-planar too, and these two are exactly the obstructions in Kuratowski's theorem.

### Common mistake

Applying the bound with the wrong face count, or to a disconnected graph, breaks the argument: Euler's formula needs a connected drawing, and for $c$ components it reads $V-E+F=1+c$. A second mistake is concluding planarity from $E\le3V-6$, which is necessary but not sufficient.
