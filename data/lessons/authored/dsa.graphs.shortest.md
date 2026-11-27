# Dijkstra's algorithm and shortest paths

Objective: prove the greedy invariant that makes Dijkstra's algorithm correct, identify the assumption it needs and compare its cost with algorithms that tolerate negative edges. This concept combines the priority queue, the graph traversal and the correctness argument from earlier concepts.

## The greedy invariant

Keep a tentative distance for every vertex, initially zero at the source and infinity elsewhere. Repeatedly extract the unsettled vertex with the smallest tentative distance and relax its outgoing edges. The invariant is that every settled vertex has its final shortest distance. The proof uses the assumption that all edge weights are nonnegative: if a shorter path to a settled vertex existed, it would have to leave the settled set through an unsettled vertex whose tentative distance is already at least the settled distance, and a nonnegative remaining weight cannot improve it.

## Correctness assumptions

The argument needs nonnegative edge weights. It does not need the graph to be connected, because unreachable vertices keep distance infinity. It does not need distinct weights, an undirected graph or positive integers. A structured assumption item asks the learner to identify which hypotheses are necessary, which are stronger than necessary and which are irrelevant. The distinction matters because a learner who believes connectivity is required will reject valid inputs, while a learner who believes nonnegativity is optional will accept a graph on which the algorithm returns a wrong answer.

## Priority queues and negative edges

With a binary heap the algorithm costs \(O((V+E)\log V)\): each vertex is extracted once and each edge may cause one decrease-key or one extra heap insertion. With an array that scans for the minimum, it costs \(O(V^2)\), which is better on dense graphs. If negative edges are present, settle order no longer proves finality. Bellman-Ford relaxes every edge \(V-1\) times and costs \(O(VE)\), and it can also detect a negative cycle. The choice between the two algorithms is a statement about the input, not about which implementation is faster in general.

The learner should be able to run Dijkstra on a weighted graph, state the greedy invariant and explain exactly where the nonnegativity assumption enters the proof.
