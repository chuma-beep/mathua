# Minimum spanning trees

Objective: prove the cut and cycle properties, run Kruskal's and Prim's algorithms and use an exchange argument to show that a locally safe edge belongs to some minimum spanning tree. This concept closes the sequence by combining greedy choice, disjoint-set union and graph traversal.

## Cuts and the greedy choice

A cut partitions the vertices into two non-empty sets. An edge crosses the cut when its endpoints lie on different sides. The cut property says that a minimum-weight edge crossing a cut is safe: there is a minimum spanning tree that contains it. The proof is an exchange argument. Take a minimum spanning tree that does not contain the edge, add the edge to form a cycle and remove another edge of that cycle that crosses the same cut. The result is still a spanning tree and its total weight does not increase, so a minimum spanning tree containing the chosen edge exists.

## Kruskal and Prim

Kruskal sorts all edges by weight and adds an edge when its endpoints are in different components, using disjoint-set union to test that condition. It examines edges in increasing order and stops when the tree has \(V-1\) edges. Prim grows one tree from a start vertex and repeatedly adds the lightest edge leaving the tree, using a priority queue. Both are greedy; they differ in whether the frontier is a set of edges or a set of vertices. On a connected graph every spanning tree has exactly \(V-1\) edges.

## The exchange argument

The cycle property is the dual statement: the heaviest edge on a cycle is not needed by any minimum spanning tree, provided the weights are distinct. Together the two properties justify every greedy choice and explain why the algorithms can commit to an edge without looking ahead. If weights tie, several minimum spanning trees may exist and "the" tree is not unique, but the total weight is. The correctness argument is about the weight, not about a particular tree.

The learner should be able to identify a safe edge, trace Kruskal's edge order, compute a total weight and present the exchange argument that justifies the greedy choice.
