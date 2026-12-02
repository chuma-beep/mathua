# Minimum feedback arc sets

## Directed cycles

A directed cycle is a closed directed walk that returns to its start without repeating an arc. Removing a feedback arc set breaks every directed cycle. The minimum size is the feedback arc number.

A graph with no directed cycles is a directed acyclic graph. The feedback arc set is the smallest set of arcs whose removal leaves a DAG.

## Removing arcs

Check a proposed set by deleting its arcs and searching for a remaining directed cycle. A single remaining cycle means the set is not a feedback arc set.

The minimum size is not always one. Disjoint directed cycles each need at least one removed arc, so the minimum is at least the number of disjoint cycles.

## Acyclic remainder

After removing one arc from a directed cycle, the remaining arcs form a directed path. A path has no directed cycle. Several cycles require one removal each.

Count the remaining arcs to check the arithmetic. If the original graph has m arcs and k disjoint cycles, removing one arc per cycle leaves m - k arcs.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (minimum feedback arc sets)

A feedback arc set meets every directed cycle; its minimum size equals $m$ minus the maximum number of edges in an acyclic subgraph, so a digraph is acyclic exactly when the minimum feedback arc set is empty, and the problem is NP-hard in general.

## Proof

Deleting a feedback arc set leaves an acyclic digraph, whose edge count is at most $m$ minus the set$\\'$s size; conversely the complement of any acyclic subgraph meets every cycle, since a cycle entirely inside the subgraph would contradict acyclicity. This bijection makes the two optimisation problems equivalent, and the NP-hardness transfers from the acyclic subgraph problem.

## Worked example

**Step 1.** The tournament $1\to2\to3\to1$ has three edges and one cycle.
**Step 2.** Deleting any single edge breaks the cycle.
**Step 3.** The maximum acyclic subgraph has two edges, so the minimum feedback arc set has size 1.

**Answer.** Minimum feedback arc set size 1 in the directed triangle.

**Check.** Removing $3\to1$ leaves the path $1\to2\to3$, acyclic with two edges, which is the maximum.

### Common mistake

deleting vertices instead of edges; that is the feedback vertex set problem.
