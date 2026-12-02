# Breadth-first and depth-first traversal

Objective: traverse a graph without missing or repeating vertices, use the traversal order as evidence about connectivity and state the cost on each graph representation. Traversal is the base operation for shortest paths and spanning trees.

## Breadth-first search

BFS starts at a source, marks it discovered and uses a queue. It visits every neighbour of the current vertex before any vertex at the next level. The invariant is that when a vertex is dequeued, its distance from the source is the shortest distance in an unweighted graph. BFS therefore computes distances and a shortest-path tree, not just a visit order. The order depends on the order in which neighbours are listed, so a question that asks for an order must state that order.

## Depth-first search

DFS follows one neighbour as far as possible before backtracking. It records a discovery time when a vertex is first reached and a finish time when its last edge is explored. The interval between those times contains the intervals of all descendants in the DFS forest. Tree edges discover new vertices; back edges, forward edges and cross edges connect vertices already seen. DFS is the basis for topological sorting of a directed acyclic graph and for finding strongly connected components.

## Cost on adjacency lists

With adjacency lists, BFS and DFS examine every adjacency entry once. For an undirected graph with \(V\) vertices and \(E\) edges the lists hold \(2E\) entries, so the cost is \(\Theta(V+E)\). With an adjacency matrix, checking the neighbours of one vertex costs \(\Theta(V)\), so a full traversal costs \(\Theta(V^2)\) regardless of how few edges there are. The representation is part of the complexity claim, and omitting it makes the claim incomplete.

The learner should be able to run both traversals on a small graph, state the queue or recursion invariant and choose the representation that matches a stated bound.

## Definition

A graph traversal visits every vertex reachable from a source. Breadth-first search uses a queue and visits vertices in order of their distance from the source; depth-first search uses a stack or recursion and follows one path as far as possible before backtracking.

## Worked example

Take vertices 1 to 6 with edges \(1-2\), \(1-3\), \(2-4\), \(3-4\), \(3-5\), \(4-6\), \(5-6\). Breadth-first search from 1 enqueues 2 and 3 at distance 1, then from 2 enqueues 4 at distance 2, from 3 finds 4 already seen and enqueues 5 at distance 2, then from 4 and 5 enqueues 6 at distance 3. The level sets are \(\{1\}\), \(\{2,3\}\), \(\{4,5\}\), \(\{6\}\). Depth-first search from 1 might go \(1 \to 2 \to 4 \to 3 \to 5 \to 6\), which visits the same vertices in a different order.

## Derivation

Breadth-first search discovers every vertex at distance \(d\) before any vertex at distance \(d+1\), because a vertex at distance \(d+1\) has a neighbour at distance \(d\) that must be dequeued first. Induction on \(d\) gives the level sets, and the parent pointers form a shortest-path tree in an unweighted graph.

The cost is \(O(V + E)\) on an adjacency list. Each vertex enters the queue once, so the overhead outside the inner loop is \(O(V)\). The inner loop scans the adjacency list of each dequeued vertex exactly once, and the sum of all list lengths is \(2E\) for an undirected graph, so the scanning is \(O(E)\). An adjacency matrix would make each scan \(O(V)\) and the total \(O(V^2)\), which is why the representation is part of the cost claim.

### Common mistake

Marking a vertex seen when it is dequeued rather than when it is enqueued lets the same vertex enter the queue several times from different neighbours. The visited check belongs at insertion, and the difference is visible on a dense graph where many neighbours share one target.
