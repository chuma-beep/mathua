# Binary search trees

Objective: maintain the binary-search-tree ordering invariant under search, insertion and deletion, and relate the tree's height to the cost of each operation. A binary search tree is the pointer-based counterpart of binary search.

## The BST invariant

For every node, all keys in its left subtree are less than its key and all keys in its right subtree are greater. The invariant is global, not local: comparing a node only with its immediate children is not enough, because a deep descendant can violate the range set by an ancestor. A correct insertion walks from the root and places the new key at the first empty child, which preserves the invariant by construction.

## Search and insertion

Search follows one path from the root, going left or right according to the comparison. The number of comparisons is one plus the number of edges on the path, so the cost is proportional to the height. Insertion does the same walk and attaches a leaf. An inorder traversal visits keys in sorted order, which is a useful check that the invariant holds.

## Deletion and height

Deleting a leaf is immediate. Deleting a node with one child replaces it by that child. Deleting a node with two children replaces its key by its inorder successor, the smallest key in the right subtree, then deletes the successor from that subtree. The successor has no left child, so the second deletion is one of the easy cases. The ordering invariant is preserved, but the shape is not controlled: inserting keys in sorted order produces a chain of height \(n-1\), and every operation becomes \(\Theta(n)\) in the worst case. The average height under random insertion is \(\Theta(\log n)\), which is an average-case statement and not a guarantee.

The learner should be able to test the global ordering invariant, trace a deletion and explain why height rather than node count determines the cost.

## Definition

A binary search tree stores keys so that every key in the left subtree of a node is smaller than the node's key and every key in the right subtree is larger. Search, insertion and deletion follow one root-to-leaf path, so their cost is proportional to the height.

## Worked example

Insert 50, 30, 70, 20, 40, 60 and 80 in that order. The first key is the root. Each later key compares with the root and turns left or right: 30 goes left, 70 right, 20 and 40 fill the left subtree of 30, 60 and 80 fill the right subtree of 70. The height is 2 and an in-order traversal gives 20, 30, 40, 50, 60, 70, 80. Delete 30, which has two children: its in-order successor is 40, so 40 replaces 30 and 20 becomes the left child of 40. The traversal is unchanged apart from the removed key.

## Derivation

The in-order traversal is sorted by induction. For a node with key \(k\), every key in the left subtree is smaller than \(k\) by the invariant and every key in the right subtree is larger; the recursive traversals are sorted by the induction hypothesis, so the concatenation left, \(k\), right is sorted.

The cost of a search is the depth of the target plus one. If keys arrive in random order, the tree has the same distribution as a random binary search tree, whose expected height is about \(4.311 \ln n\), so operations are \(O(\log n)\) on average. If keys arrive in sorted order, every insertion turns the same way and the tree becomes a chain of height \(n-1\), so a search is \(O(n)\). Deletion of a node with two children uses the in-order successor, which is the smallest key in the right subtree, because that key is the only one that can replace the node and keep both subtrees ordered.

### Common mistake

The average-case bound assumes random insertion order, not random search keys. A tree built from sorted input and then queried randomly is still a chain, and the balancing rotations of an AVL or red-black tree are what remove the dependence on insertion order.
