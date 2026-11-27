# Binary search trees

Objective: maintain the binary-search-tree ordering invariant under search, insertion and deletion, and relate the tree's height to the cost of each operation. A binary search tree is the pointer-based counterpart of binary search.

## The BST invariant

For every node, all keys in its left subtree are less than its key and all keys in its right subtree are greater. The invariant is global, not local: comparing a node only with its immediate children is not enough, because a deep descendant can violate the range set by an ancestor. A correct insertion walks from the root and places the new key at the first empty child, which preserves the invariant by construction.

## Search and insertion

Search follows one path from the root, going left or right according to the comparison. The number of comparisons is one plus the number of edges on the path, so the cost is proportional to the height. Insertion does the same walk and attaches a leaf. An inorder traversal visits keys in sorted order, which is a useful check that the invariant holds.

## Deletion and height

Deleting a leaf is immediate. Deleting a node with one child replaces it by that child. Deleting a node with two children replaces its key by its inorder successor, the smallest key in the right subtree, then deletes the successor from that subtree. The successor has no left child, so the second deletion is one of the easy cases. The ordering invariant is preserved, but the shape is not controlled: inserting keys in sorted order produces a chain of height \(n-1\), and every operation becomes \(\Theta(n)\) in the worst case. The average height under random insertion is \(\Theta(\log n)\), which is an average-case statement and not a guarantee.

The learner should be able to test the global ordering invariant, trace a deletion and explain why height rather than node count determines the cost.
