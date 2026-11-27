# Disjoint-set union

Objective: maintain a partition of a set under union and find, then prove the near-constant amortized cost of the two standard optimisations. Disjoint-set union is the data structure behind Kruskal's algorithm and connectivity queries.

## Parent pointers and forests

Represent each set as a rooted tree. Every element stores a parent pointer, and the root is the representative of its set. find follows parent pointers to the root. union links one root under the other. The partition invariant is that two elements are in the same set exactly when find returns the same root. The structure is a forest, not a single tree, and the parent array is enough to represent it.

## Union by rank

If union always attaches the second root under the first, a sequence of unions can build a chain of height \(n-1\), so a single find costs \(\Theta(n)\). Union by rank or by size attaches the shorter tree under the taller one. A tree of height \(h\) then contains at least \(2^h\) nodes, so the height is at most \(\lfloor \log_2 n \rfloor\). That bound is worst-case per operation and does not need path compression.

## Path compression and amortized time

Path compression makes every node on a find path point directly at the root. A long chain is flattened by one expensive find, and later finds on those nodes are cheap. With both union by rank and path compression, a sequence of \(m\) operations on \(n\) elements costs \(O(m \alpha(n))\), where \(\alpha\) is the inverse Ackermann function and grows so slowly that it is at most 4 for any input that fits in the observable universe. This is an amortized bound over the sequence, not a worst-case bound on one find: a single find can still touch a long path before it compresses it.

The learner should be able to trace the parent array, explain the height bound under union by rank and say why path compression changes the amortized but not the worst-case claim.
