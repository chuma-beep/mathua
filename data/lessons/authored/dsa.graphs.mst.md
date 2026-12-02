# Minimum spanning trees

Objective: prove the cut and cycle properties, run Kruskal's and Prim's algorithms and use an exchange argument to show that a locally safe edge belongs to some minimum spanning tree. This concept closes the sequence by combining greedy choice, disjoint-set union and graph traversal.

## Cuts and the greedy choice

A cut partitions the vertices into two non-empty sets. An edge crosses the cut when its endpoints lie on different sides. The cut property says that a minimum-weight edge crossing a cut is safe: there is a minimum spanning tree that contains it. The proof is an exchange argument. Take a minimum spanning tree that does not contain the edge, add the edge to form a cycle and remove another edge of that cycle that crosses the same cut. The result is still a spanning tree and its total weight does not increase, so a minimum spanning tree containing the chosen edge exists.

## Kruskal and Prim

Kruskal sorts all edges by weight and adds an edge when its endpoints are in different components, using disjoint-set union to test that condition. It examines edges in increasing order and stops when the tree has \(V-1\) edges. Prim grows one tree from a start vertex and repeatedly adds the lightest edge leaving the tree, using a priority queue. Both are greedy; they differ in whether the frontier is a set of edges or a set of vertices. On a connected graph every spanning tree has exactly \(V-1\) edges.

## The exchange argument

The cycle property is the dual statement: the heaviest edge on a cycle is not needed by any minimum spanning tree, provided the weights are distinct. Together the two properties justify every greedy choice and explain why the algorithms can commit to an edge without looking ahead. If weights tie, several minimum spanning trees may exist and "the" tree is not unique, but the total weight is. The correctness argument is about the weight, not about a particular tree.

The learner should be able to identify a safe edge, trace Kruskal's edge order, compute a total weight and present the exchange argument that justifies the greedy choice.

## Definition

A minimum spanning tree of a connected weighted graph is a spanning tree whose total edge weight is as small as possible. For a cut, the set of edges with one endpoint on each side, the cut property states that a minimum-weight edge crossing the cut belongs to some minimum spanning tree.

## Worked example

Take four vertices \(A, B, C, D\) with edges \(AB = 1\), \(BC = 2\), \(CD = 3\), \(AC = 4\) and \(BD = 5\). Kruskal sorts the edges and adds each one that does not close a cycle: \(AB\) joins \(A\) and \(B\), \(BC\) joins \(C\) to that component, \(CD\) joins \(D\). The next edge \(AC\) would close the cycle \(A-B-C-A\) and is rejected, and \(BD\) would close \(B-C-D-B\) and is rejected. The tree has weight \(1 + 2 + 3 = 6\) and three edges, which is correct for four vertices.

## Derivation

The cut property is proved by an exchange argument. Let \(e = \{u, v\}\) be a minimum-weight edge across a cut \((S, V \setminus S)\), and let \(T\) be a minimum spanning tree that does not contain \(e\). Adding \(e\) to \(T\) creates exactly one cycle, and that cycle crosses the cut an even number of times, so it contains another crossing edge \(e'\). The tree \(T' = T - e' + e\) is spanning, and its weight is at most that of \(T\) because \(e\) is minimum across the cut. Since \(T\) was minimum, \(T'\) is minimum too and contains \(e\).

Kruskal applies the property to the cut between the vertices already joined and the rest. Prim applies it to the cut between the growing tree and the untouched vertices. Both are correct for the same reason, and neither needs to compare trees directly.

### Common mistake

The exchange argument needs \(e'\) to exist on the cycle and to cross the same cut. If the cut is chosen after the tree, or if \(e\) is merely a light edge somewhere in the graph, the swap can increase the weight, and the greedy choice is no longer justified.
