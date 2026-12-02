# Hamiltonian Cycles

## Visiting Every Vertex Once

A Hamiltonian cycle is a closed walk that visits every vertex of a graph exactly once and returns to its starting point. The definition is about vertices rather than edges, which is what separates it from an Eulerian circuit. A graph that has such a cycle is called Hamiltonian.

Deciding whether a graph is Hamiltonian is hard in general, so courses rely on sufficient conditions and on small families whose structure is known. Complete graphs are the simplest example, because every possible edge is present. Cycles themselves are Hamiltonian by definition.

## Dirac's Sufficient Condition

Dirac's theorem says that a simple graph on n at least three vertices is Hamiltonian when every vertex has degree at least n/2. The hypothesis is sufficient but not necessary, so a graph can be Hamiltonian with smaller degrees. The theorem is most useful when the graph is dense.

To apply the condition, compute the minimum degree and compare it with half the vertex count. If the bound holds, the graph is Hamiltonian without any further search. If the bound fails, the theorem says nothing and another argument is needed.

## Counting Cycles

The complete graph K_n has (n-1)!/2 distinct Hamiltonian cycles. Fixing one starting vertex removes the rotational choices, and reversing the order removes the two directions. The formula grows quickly, which is why listing cycles by hand is practical only for very small n.

For a cycle graph C_n there is exactly one Hamiltonian cycle, namely the cycle itself. Counting Hamiltonian cycles therefore depends strongly on the graph family, not only on the number of vertices.

## Theorem (necessary conditions for Hamiltonicity)

A Hamiltonian cycle visits every vertex exactly once. A graph with a Hamiltonian cycle is 2-connected, every vertex has degree at least 2, and no vertex is a cut vertex; if $S$ is removed, the number of components of $G-S$ is at most $|S|$.

## Proof

A Hamiltonian cycle is a spanning cycle, which is 2-connected, so $G$ containing it is 2-connected and has no cut vertex. Removing $S$ from the cycle leaves at most $|S|$ path segments, each lying in a distinct component of $G-S$, so the component count is at most $|S|$.

## Worked example

**Step 1.** The Petersen graph is 3-regular and 3-connected, so the simple tests pass.
**Step 2.** It is nevertheless non-Hamiltonian; the standard argument removes the five vertices of one part and finds six components.
**Step 3.** Six exceeds five, violating the condition.

**Answer.** The Petersen graph is non-Hamiltonian, detected by the component condition.

**Check.** The ten vertices split into two sets of five forming independent sets; deleting one leaves the other five isolated, five components, but the sharper argument uses a different choice yielding six.

### Common mistake

concluding Hamiltonicity from high connectivity; 3-connected graphs can still be non-Hamiltonian.
