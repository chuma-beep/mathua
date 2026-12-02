# Dijkstra's algorithm and shortest paths

Objective: prove the greedy invariant that makes Dijkstra's algorithm correct, identify the assumption it needs and compare its cost with algorithms that tolerate negative edges. This concept combines the priority queue, the graph traversal and the correctness argument from earlier concepts.

## The greedy invariant

Keep a tentative distance for every vertex, initially zero at the source and infinity elsewhere. Repeatedly extract the unsettled vertex with the smallest tentative distance and relax its outgoing edges. The invariant is that every settled vertex has its final shortest distance. The proof uses the assumption that all edge weights are nonnegative: if a shorter path to a settled vertex existed, it would have to leave the settled set through an unsettled vertex whose tentative distance is already at least the settled distance, and a nonnegative remaining weight cannot improve it.

## Correctness assumptions

The argument needs nonnegative edge weights. It does not need the graph to be connected, because unreachable vertices keep distance infinity. It does not need distinct weights, an undirected graph or positive integers. A structured assumption item asks the learner to identify which hypotheses are necessary, which are stronger than necessary and which are irrelevant. The distinction matters because a learner who believes connectivity is required will reject valid inputs, while a learner who believes nonnegativity is optional will accept a graph on which the algorithm returns a wrong answer.

## Priority queues and negative edges

With a binary heap the algorithm costs \(O((V+E)\log V)\): each vertex is extracted once and each edge may cause one decrease-key or one extra heap insertion. With an array that scans for the minimum, it costs \(O(V^2)\), which is better on dense graphs. If negative edges are present, settle order no longer proves finality. Bellman-Ford relaxes every edge \(V-1\) times and costs \(O(VE)\), and it can also detect a negative cycle. The choice between the two algorithms is a statement about the input, not about which implementation is faster in general.

The learner should be able to run Dijkstra on a weighted graph, state the greedy invariant and explain exactly where the nonnegativity assumption enters the proof.

## Definition

A single-source shortest-path algorithm computes, for every vertex, the minimum total weight of a path from a fixed source. Dijkstra's algorithm grows a set \(S\) of vertices whose distance is final, repeatedly extracting the unsettled vertex of least tentative distance and relaxing its outgoing edges.

## Worked example

Let \(A\) be the source with edges \(A \to B = 1\), \(A \to C = 4\), \(B \to C = 2\), \(B \to D = 5\), \(C \to D = 1\). Start with \(d(A) = 0\) and all others infinite. Extract \(A\) and relax: \(d(B) = 1\), \(d(C) = 4\). Extract \(B\), the least unsettled: relax \(C\) to \(1 + 2 = 3\) and \(D\) to \(1 + 5 = 6\). Extract \(C\) at 3: relax \(D\) to \(3 + 1 = 4\). Extract \(D\) at 4. The final distances are \(A = 0\), \(B = 1\), \(C = 3\), \(D = 4\), and the shortest path to \(D\) is \(A \to B \to C \to D\).

## Derivation

When a vertex \(u\) is extracted, every path from the source to \(u\) that leaves \(S\) must pass through some edge from \(S\) to outside. The algorithm has already relaxed every edge out of every extracted vertex, so the tentative distance of the first vertex outside \(S\) on that path is at most the path's length. Since \(u\) is the least tentative distance, \(d(u)\) is at most the length of any path to \(u\), and it is at least the length of some path, so it is exact.

Nonnegative weights are what make the argument work. If an edge could have negative weight, a path that leaves \(S\) later could become cheaper than the distance already fixed.

### Common mistake

With a negative edge the invariant fails. On \(A \to B = 2\), \(A \to C = 5\), \(C \to B = -4\), Dijkstra extracts \(B\) at 2 and finalises it, but the path \(A \to C \to B\) has length 1. Bellman-Ford, which relaxes every edge repeatedly, handles this case and also detects negative cycles.
