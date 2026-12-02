# Disjoint-set union

Objective: maintain a partition of a set under union and find, then prove the near-constant amortized cost of the two standard optimisations. Disjoint-set union is the data structure behind Kruskal's algorithm and connectivity queries.

## Parent pointers and forests

Represent each set as a rooted tree. Every element stores a parent pointer, and the root is the representative of its set. find follows parent pointers to the root. union links one root under the other. The partition invariant is that two elements are in the same set exactly when find returns the same root. The structure is a forest, not a single tree, and the parent array is enough to represent it.

## Union by rank

If union always attaches the second root under the first, a sequence of unions can build a chain of height \(n-1\), so a single find costs \(\Theta(n)\). Union by rank or by size attaches the shorter tree under the taller one. A tree of height \(h\) then contains at least \(2^h\) nodes, so the height is at most \(\lfloor \log_2 n \rfloor\). That bound is worst-case per operation and does not need path compression.

## Path compression and amortized time

Path compression makes every node on a find path point directly at the root. A long chain is flattened by one expensive find, and later finds on those nodes are cheap. With both union by rank and path compression, a sequence of \(m\) operations on \(n\) elements costs \(O(m \alpha(n))\), where \(\alpha\) is the inverse Ackermann function and grows so slowly that it is at most 4 for any input that fits in the observable universe. This is an amortized bound over the sequence, not a worst-case bound on one find: a single find can still touch a long path before it compresses it.

The learner should be able to trace the parent array, explain the height bound under union by rank and say why path compression changes the amortized but not the worst-case claim.

## Definition

A disjoint-set forest maintains a partition of \(n\) elements under two operations: `find(x)` returns a representative of the set containing \(x\), and `union(x, y)` merges the sets containing \(x\) and \(y\). Each set is a tree of parent pointers, and the representative is the root.

## Worked example

Start with elements 1 to 8, each its own root. Apply `union(1,2)`, `union(3,4)`, `union(1,3)`, `union(5,6)`, `union(7,8)`, `union(5,7)` and `union(1,5)` with union by rank. The first two unions give roots 1 and 3, each of rank 1. The third has equal ranks, so 3 is attached under 1 and the rank of 1 becomes 2. The fifth and sixth unions build a second tree rooted at 5 with rank 2. The last union attaches 5 under 1 and raises the rank of 1 to 3. The tree now has 1 at the root, with 2 and 3 as children and 4 under 3; the other branch holds 5 under 1, with 6 and 7 under 5 and 8 under 7. A `find(4)` follows 4 to 3 to 1 and then points 4 directly at 1.

## Derivation

Union by rank bounds the height. A root of rank \(r\) has at least \(2^r\) nodes: rank increases only when two trees of equal rank merge, and merging two trees of rank \(r-1\) gives at least \(2^{r-1} + 2^{r-1} = 2^r\) nodes. Since there are only \(n\) nodes, \(2^r \le n\), so \(r \le \log_2 n\) and every tree has height at most \(\log_2 n\). A `find` without compression is therefore \(O(\log n)\).

Path compression makes each `find` reset the parent pointers along the path to the root. The amortized cost of a sequence of \(m\) operations is \(O(m \alpha(n))\), where \(\alpha\) is the inverse Ackermann function, which is at most 4 for any \(n\) that fits in the physical universe. The proof charges each pointer change to a rank class and shows that a node's rank increases only \(O(\log n)\) times, so the total work is nearly linear.

### Common mistake

Path compression alone, without union by rank, does not give the inverse-Ackermann bound; a bad union order can build a chain first. The two optimisations are usually stated together because each one alone leaves a worse bound or a worse constant.
