# Breadth-first and depth-first traversal

Objective: traverse a graph without missing or repeating vertices, use the traversal order as evidence about connectivity and state the cost on each graph representation. Traversal is the base operation for shortest paths and spanning trees.

## Breadth-first search

BFS starts at a source, marks it discovered and uses a queue. It visits every neighbour of the current vertex before any vertex at the next level. The invariant is that when a vertex is dequeued, its distance from the source is the shortest distance in an unweighted graph. BFS therefore computes distances and a shortest-path tree, not just a visit order. The order depends on the order in which neighbours are listed, so a question that asks for an order must state that order.

## Depth-first search

DFS follows one neighbour as far as possible before backtracking. It records a discovery time when a vertex is first reached and a finish time when its last edge is explored. The interval between those times contains the intervals of all descendants in the DFS forest. Tree edges discover new vertices; back edges, forward edges and cross edges connect vertices already seen. DFS is the basis for topological sorting of a directed acyclic graph and for finding strongly connected components.

## Cost on adjacency lists

With adjacency lists, BFS and DFS examine every adjacency entry once. For an undirected graph with \(V\) vertices and \(E\) edges the lists hold \(2E\) entries, so the cost is \(\Theta(V+E)\). With an adjacency matrix, checking the neighbours of one vertex costs \(\Theta(V)\), so a full traversal costs \(\Theta(V^2)\) regardless of how few edges there are. The representation is part of the complexity claim, and omitting it makes the claim incomplete.

The learner should be able to run both traversals on a small graph, state the queue or recursion invariant and choose the representation that matches a stated bound.
