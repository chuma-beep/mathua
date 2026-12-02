# Topological Sort

**Topological order:** A topological order of a directed graph is a linear ordering of its vertices such that every edge points from an earlier vertex to a later one. Such an order exists exactly when the graph is a DAG.

## Ordering a DAG

A directed cycle has no first vertex, because every vertex on the cycle has a predecessor on the cycle, so a cyclic digraph cannot be ordered. Conversely, every acyclic digraph has a source, a vertex of in-degree zero, and removing it leaves an acyclic digraph, so a topological order exists by induction. Topological orders are the formal version of a dependency order, such as the order in which a build system must compile files.

## Worked: Kahn's algorithm

Kahn's algorithm makes the induction constructive. Start with the set of vertices of in-degree zero and output one of them, then delete it and its outgoing edges, updating the in-degrees of its neighbours. Any neighbour whose in-degree drops to zero joins the ready set, and the process repeats until the graph is empty. If vertices remain but none has in-degree zero, those vertices contain a directed cycle, which certifies that no topological order exists. The algorithm runs in time linear in the number of vertices and edges.

## Uniqueness and choice

A topological order is not unique in general, and any member of the ready set may be taken next, which is why different runs of Kahn's algorithm can produce different valid orders. The order is unique exactly when the DAG has a Hamiltonian directed path, so that at every step exactly one vertex has in-degree zero. In an application this freedom is useful: a scheduler can break ties by priority without ever violating the dependency edges.

## Theorem (topological order exists exactly for acyclic digraphs)

A digraph has a topological order, a linear order in which every edge points forward, if and only if it has no directed cycle; the order is produced by repeatedly removing a source, or by reversing the finish times of a depth-first search.

## Proof

If a cycle exists no linear order can point every edge forward, since going around the cycle would force a strict increase in position back to the start. If no cycle exists, every nonempty subgraph has a source: repeatedly removing sources never gets stuck, and the removal order is topological because each removed vertex has no incoming edges among the remaining ones.

## Worked example

**Step 1.** Edges $1\to2$, $1\to3$, $2\to4$, $3\to4$.
**Step 2.** Sources: vertex 1. Remove it, then 2 and 3 in either order, then 4.
**Step 3.** Both $1,2,3,4$ and $1,3,2,4$ are topological orders.

**Answer.** Two valid orders, since 2 and 3 are incomparable.

**Check.** In both orders every edge points forward: $1$ precedes everything, and $4$ follows both 2 and 3.

### Common mistake

assuming the order is unique; incomparable vertices admit several orders.
