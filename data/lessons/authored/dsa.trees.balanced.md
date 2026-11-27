# Balanced search trees

Objective: enforce a height bound so that search, insertion and deletion stay logarithmic in the worst case, and distinguish the structural invariants that different balanced trees use. This concept repairs the worst case that ordinary binary search trees leave open.

## Balance factors

An AVL tree stores, for each node, the difference between the heights of its left and right subtrees. The AVL invariant is that every balance factor is \(-1\), \(0\) or \(1\). After an insertion, only the nodes on the path to the root can change height, so the repair walks that path and applies a rotation at the first violation. A rotation is a local pointer change that preserves the inorder order of keys.

## Height bounds

Let \(N(h)\) be the minimum number of nodes in an AVL tree of height \(h\). The two subtrees of the root must themselves be AVL trees, and at least one has height \(h-1\) while the other has height at least \(h-2\). Therefore \(N(h) = N(h-1) + N(h-2) + 1\) with \(N(0)=1\) and \(N(1)=2\). This recurrence grows like \(\varphi^h\), so \(h = O(\log n)\). A red-black tree takes a different route: colour nodes red or black, require equal black height on every root-to-leaf path and forbid a red node with a red child. Those rules imply that the longest path is at most twice the shortest, so the height is at most \(2\log_2(n+1)\).

## Rotations and red-black trees

A single rotation fixes an outside imbalance and a double rotation fixes an inside imbalance. Both take constant time and change only a constant number of pointers, so insertion remains \(O(\log n)\) overall. Red-black trees allow more imbalance than AVL trees but need fewer rotations on insertion, which is why many standard libraries prefer them. Both structures give worst-case logarithmic operations; neither gives average-case \(O(\log n)\) as a separate claim, because the worst-case bound already covers every input.

The learner should be able to compute a balance factor, use the minimum-node recurrence and explain why a structural invariant implies a height bound.
