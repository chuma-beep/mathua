# Strong Connectivity

**Strongly connected:** A directed graph is strongly connected when every vertex can reach every other vertex by a directed path.

## Reachability both ways

Strong connectivity requires reachability in both directions for every ordered pair of vertices. It is stronger than connectivity of the underlying undirected graph: a directed path whose edges all point one way is connected but not strongly connected. A strongly connected component is a maximal set of vertices that are mutually reachable, and the components partition the vertices of the digraph.

## Worked: the condensation

Contract each strongly connected component to a single vertex and keep the edges that run between components. The result is the condensation of the digraph, and it is always acyclic: a directed cycle among components would make them mutually reachable and merge them. For example, two directed cycles joined by a single one-way edge give a condensation that is a two-vertex path. The condensation is therefore a DAG whose vertices summarise the reachability structure.

## Testing strong connectivity

Linear-time algorithms find the components: Tarjan's algorithm uses one depth-first search and a stack, and Kosaraju's algorithm runs a depth-first search, then another on the reversed graph. Reversing every edge preserves strong connectivity, so a single search from any vertex, plus a search from that vertex in the reversed graph, decides strong connectivity in two passes. The condensation also gives a necessary condition for a directed graph to have a topological order over its components.

## Theorem (strong components by two searches)

A digraph is strongly connected when every ordered pair of vertices is joined by a directed path; the strongly connected components are computed by two depth-first searches, the second on the reversed graph in decreasing finish-time order (Kosaraju), or in one pass by Tarjan's lowlink algorithm.

## Proof

The first search orders vertices by finish time. The vertex with the largest finish time lies in a source component of the condensation, so a search on the reversed graph from it reaches exactly that component; removing it and repeating identifies components one at a time. Tarjan maintains the invariant that a component is completed when the lowlink of a vertex equals its discovery time and it is the root of the current stack segment.

## Worked example

**Step 1.** Digraph with a cycle $1\to2\to3\to1$ and an edge $3\to4$.
**Step 2.** Vertices 1,2,3 form one component; 4 alone.
**Step 3.** The condensation has two vertices and one edge.

**Answer.** Three vertices in one strong component plus the singleton 4.

**Check.** From 4 there is no path back to 1, so 4 is not in the cycle's component, while 1,2,3 reach each other.

### Common mistake

using one depth-first search from an arbitrary vertex; reachability in one direction does not give strong connectivity.
