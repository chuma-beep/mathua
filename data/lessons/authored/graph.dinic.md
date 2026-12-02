# Dinic's algorithm

Dinic's algorithm augments along shortest paths in a layered network and finishes in a bounded number of phases.

## The level graph

Breadth-first search labels each vertex with its distance from the source. The level graph keeps only edges that advance one level, and a blocking flow saturates every source-sink path in it.

## The phase count

The distance from source to sink strictly increases after each blocking flow, so there are at most \(n-1\) phases. On a unit-capacity network the bound improves to \(O(\sqrt{E})\) phases.

## The running time

Each phase costs \(O(VE)\) with a simple blocking-flow routine, giving \(O(V^2E)\) overall. The unit-capacity case runs in \(O(E\sqrt{E})\), which is why Dinic is the default choice for matching as flow.

To check your understanding, run breadth-first search, see the distance grow and multiply phase cost by phases.

Layering turns a flow problem into a sequence of acyclic blocking-flow problems, and each phase raises the shortest path length.

## Theorem (Dinic blocking flows)

Dinic builds the level graph by breadth-first search from $s$, saturates it with a blocking flow, and repeats; the number of phases is at most $n-1$ because the distance from $s$ to $t$ strictly increases, giving $O(n^2m)$ time, and $O(m\sqrt m)$ on unit-capacity networks.

## Proof

After a blocking flow, no $s$-$t$ path remains in the current level graph, so the distance to $t$ in the residual network increases by at least one; distances are bounded by $n-1$, giving the phase bound. Each phase costs $O(nm)$ with the current-arc optimisation, since each edge is saturated at most once per phase. For unit capacities the shortest augmenting path length is at most $\sqrt m$ for the first $\sqrt m$ phases and the remaining phases each saturate at least $\sqrt m$ edges.

## Worked example

**Step 1.** The example network $s\to a,b$ and $a,b\to t$ with unit capacities has level graph of depth 2.
**Step 2.** One blocking flow sends 2 units along the two length-2 paths.
**Step 3.** A second BFS finds no path, so the algorithm stops after two phases.

**Answer.** Maximum flow 2 in two phases.

**Check.** After phase one the residual network has $a\to s$ and $b\to s$ only, so $t$ is unreachable and the distance increases from 2 to infinity.

### Common mistake

augmenting one path per BFS instead of a whole blocking flow, which loses the phase bound.
