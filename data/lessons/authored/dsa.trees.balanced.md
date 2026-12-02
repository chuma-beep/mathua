# Balanced search trees

Objective: enforce a height bound so that search, insertion and deletion stay logarithmic in the worst case, and distinguish the structural invariants that different balanced trees use. This concept repairs the worst case that ordinary binary search trees leave open.

## Balance factors

An AVL tree stores, for each node, the difference between the heights of its left and right subtrees. The AVL invariant is that every balance factor is \(-1\), \(0\) or \(1\). After an insertion, only the nodes on the path to the root can change height, so the repair walks that path and applies a rotation at the first violation. A rotation is a local pointer change that preserves the inorder order of keys.

## Height bounds

Let \(N(h)\) be the minimum number of nodes in an AVL tree of height \(h\). The two subtrees of the root must themselves be AVL trees, and at least one has height \(h-1\) while the other has height at least \(h-2\). Therefore \(N(h) = N(h-1) + N(h-2) + 1\) with \(N(0)=1\) and \(N(1)=2\). This recurrence grows like \(\varphi^h\), so \(h = O(\log n)\). A red-black tree takes a different route: colour nodes red or black, require equal black height on every root-to-leaf path and forbid a red node with a red child. Those rules imply that the longest path is at most twice the shortest, so the height is at most \(2\log_2(n+1)\).

## Rotations and red-black trees

A single rotation fixes an outside imbalance and a double rotation fixes an inside imbalance. Both take constant time and change only a constant number of pointers, so insertion remains \(O(\log n)\) overall. Red-black trees allow more imbalance than AVL trees but need fewer rotations on insertion, which is why many standard libraries prefer them. Both structures give worst-case logarithmic operations; neither gives average-case \(O(\log n)\) as a separate claim, because the worst-case bound already covers every input.

The learner should be able to compute a balance factor, use the minimum-node recurrence and explain why a structural invariant implies a height bound.

## Definition

A height-balanced binary search tree keeps the heights of the two subtrees of every node within a fixed difference. In an AVL tree the balance factor, the height of the right subtree minus the height of the left, is always \(-1\), 0 or 1, and a rotation restores that condition after an insertion or deletion.

## Worked example

Insert 1, 2 and 3 into an empty AVL tree. After 1 and 2 the root 1 has a right child 2 and balance factor \(-1\). Inserting 3 makes 2 the right child of 1 with its own right child 3, so the balance factor of 1 becomes \(-2\). A left rotation at 1 makes 2 the root, with 1 as its left child and 3 as its right child. Every node now has balance factor 0 and the height is 2.

## Derivation

Let \(N(h)\) be the smallest number of nodes in an AVL tree of height \(h\). To reach height \(h\) with as few nodes as possible, one subtree has height \(h-1\) and the other has height \(h-2\), the smallest heights that still differ by at most one. Including the root,

\[
N(h) = N(h-1) + N(h-2) + 1, \qquad N(0) = 1, \; N(1) = 2.
\]

The sequence runs 1, 2, 4, 7, 12, 20. It grows like the Fibonacci numbers: \(N(h) = F_{h+3} - 1\). Since \(F_k\) grows like \(\varphi^k / \sqrt{5}\), a tree with \(n\) nodes has height at most about \(\log_\varphi n\), which is \(1.44 \log_2 n\). A search therefore touches \(O(\log n)\) nodes.

Each insertion performs at most two rotations to restore the balance, and each rotation is constant work, so insertion and deletion are \(O(\log n)\) once the height is found.

### Common mistake

Balancing does not make the tree sorted by insertion order; it preserves the search-tree order and only changes the shape. An in-order traversal of the rotated tree is still 1, 2, 3, which is the check that the rotation did not corrupt the ordering.
