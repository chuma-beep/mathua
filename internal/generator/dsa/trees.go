package dsa

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

type bstNode struct {
	key         int
	left, right *bstNode
}

func insertBST(root *bstNode, key int) *bstNode {
	if root == nil {
		return &bstNode{key: key}
	}
	if key < root.key {
		root.left = insertBST(root.left, key)
	} else {
		root.right = insertBST(root.right, key)
	}
	return root
}

func buildBST(values []int) *bstNode {
	var root *bstNode
	for _, v := range values {
		root = insertBST(root, v)
	}
	return root
}

func bstHeight(n *bstNode) int {
	if n == nil {
		return -1
	}
	l, r := bstHeight(n.left), bstHeight(n.right)
	if l > r {
		return l + 1
	}
	return r + 1
}

func bstComparisons(root *bstNode, key int) int {
	count := 0
	for root != nil {
		count++
		if key == root.key {
			return count
		}
		if key < root.key {
			root = root.left
		} else {
			root = root.right
		}
	}
	return count
}

func inorder(root *bstNode, out *[]int) {
	if root == nil {
		return
	}
	inorder(root.left, out)
	*out = append(*out, root.key)
	inorder(root.right, out)
}

func bstProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(5, 8)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		root := buildBST(values)
		return problem(
			fmt.Sprintf("Insert the keys [%s] into an empty binary search tree in the order given. Give the height of the resulting tree, counting edges from the root.", nums(values)),
			num(bstHeight(root)),
			fmt.Sprintf("Each key is placed by following the ordering invariant from the root. The longest root-to-leaf path in this tree has %d edges, so search and insertion cost at most %d comparisons.", bstHeight(root), bstHeight(root)+1))

	case 2:
		n := pick(5, 8)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		root := buildBST(values)
		key := pick(1, n)
		answer := bstComparisons(root, key)
		return problem(
			fmt.Sprintf("The keys [%s] are inserted into an empty binary search tree in order. How many key comparisons does a search for %d perform?", nums(values), key),
			num(answer),
			fmt.Sprintf("Search follows one root-to-leaf path, comparing at each node. The key %d is met after %d comparisons, which is its depth plus one. The worst case is the height plus one, not the number of nodes.", key, answer))

	default:
		n := pick(5, 9)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		root := buildBST(values)
		keys := make([]int, 0, n)
		inorder(root, &keys)
		twoChild := make([]int, 0)
		walkBST(root, func(nd *bstNode) {
			if nd.left != nil && nd.right != nil {
				twoChild = append(twoChild, nd.key)
			}
		})
		if len(twoChild) == 0 {
			return problem(
				fmt.Sprintf("The keys [%s] are inserted into an empty binary search tree in order. How many nodes have both a left and a right child?", nums(values)),
				"0",
				"The tree is a path, so no node has two children. Deletion therefore only uses the leaf and single-child cases, and the height is the number of nodes minus one.")
		}
		key := twoChild[rand.Intn(len(twoChild))]
		successor := 0
		for i, v := range keys {
			if v == key && i+1 < len(keys) {
				successor = keys[i+1]
				break
			}
		}
		return problem(
			fmt.Sprintf("A binary search tree contains the keys [%s]. To delete the node with key %d, its key is replaced by its inorder successor and the successor is then deleted. Give the replacement value.", nums(keys), key),
			num(successor),
			fmt.Sprintf("The inorder successor of %d is the smallest key greater than it, which is the leftmost node of its right subtree. In the sorted inorder list [%s] that value is %d. The successor has no left child, so its own deletion is the easy one-child case.", key, nums(keys), successor))
	}
}

func walkBST(n *bstNode, fn func(*bstNode)) {
	if n == nil {
		return
	}
	fn(n)
	walkBST(n.left, fn)
	walkBST(n.right, fn)
}

type avlNode struct {
	key         int
	height      int
	left, right *avlNode
}

func avlHeight(n *avlNode) int {
	if n == nil {
		return -1
	}
	return n.height
}

func avlUpdate(n *avlNode) {
	l, r := avlHeight(n.left), avlHeight(n.right)
	if l > r {
		n.height = l + 1
	} else {
		n.height = r + 1
	}
}

func rotateRight(y *avlNode) *avlNode {
	x := y.left
	y.left = x.right
	x.right = y
	avlUpdate(y)
	avlUpdate(x)
	return x
}

func rotateLeft(x *avlNode) *avlNode {
	y := x.right
	x.right = y.left
	y.left = x
	avlUpdate(x)
	avlUpdate(y)
	return y
}

func avlInsert(n *avlNode, key int) *avlNode {
	if n == nil {
		return &avlNode{key: key, height: 0}
	}
	if key < n.key {
		n.left = avlInsert(n.left, key)
	} else {
		n.right = avlInsert(n.right, key)
	}
	avlUpdate(n)
	balance := avlHeight(n.left) - avlHeight(n.right)
	if balance > 1 && key < n.left.key {
		return rotateRight(n)
	}
	if balance < -1 && key > n.right.key {
		return rotateLeft(n)
	}
	if balance > 1 && key > n.left.key {
		n.left = rotateLeft(n.left)
		return rotateRight(n)
	}
	if balance < -1 && key < n.right.key {
		n.right = rotateRight(n.right)
		return rotateLeft(n)
	}
	return n
}

func balancedProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(7, 14)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		var root *avlNode
		for _, v := range values {
			root = avlInsert(root, v)
		}
		bf := avlHeight(root.left) - avlHeight(root.right)
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("Insert the keys [%s] into an empty AVL tree in the order given. Give the balance factor of the root, defined as height(left) - height(right).", nums(values)),
				num(bf),
				fmt.Sprintf("The AVL repair keeps every balance factor in {-1, 0, 1}. After the last insertion the root has balance factor %d, so no rotation is needed at the root.", bf))
		}
		return problem(
			fmt.Sprintf("Insert the keys [%s] into an empty AVL tree in the order given. Give the final height of the tree, counting edges from the root.", nums(values)),
			num(root.height),
			fmt.Sprintf("AVL rotations keep the height at %d for %d keys. The structural invariant bounds every root-to-leaf path, so the worst-case search is logarithmic.", root.height, n))

	case 2:
		// N(h) = N(h-1) + N(h-2) + 1, N(0)=1, N(1)=2.
		nodes := []int{1, 2}
		for h := 2; h <= 10; h++ {
			nodes = append(nodes, nodes[h-1]+nodes[h-2]+1)
		}
		h := pick(2, 9)
		return problem(
			fmt.Sprintf("Let N(h) be the minimum number of nodes in an AVL tree of height h, with N(0) = 1 and N(1) = 2. Give N(%d).", h),
			num(nodes[h]),
			fmt.Sprintf("The root's subtrees must be AVL trees of heights at least h-1 and h-2, so N(h) = N(h-1) + N(h-2) + 1. Starting from 1 and 2 gives N(%d) = %d. The recurrence grows like phi^h, which is why the height is O(log n).", h, nodes[h]))

	default:
		n := pick(7, 200)
		if rand.Intn(2) == 0 {
			answer := int(math.Floor(2 * math.Log2(float64(n+1))))
			return problem(
				fmt.Sprintf("A red-black tree holds n = %d keys. Its height is at most 2 log2(n+1). Give the largest integer height that this bound allows.", n),
				num(answer),
				fmt.Sprintf("The bound is 2*log2(n+1) = 2*log2(%d) and the largest integer at most that value is %d. Red-black trees trade AVL's stricter balance for fewer rotations while keeping the height logarithmic.", n+1, answer))
		}
		b := pick(2, 6)
		return problem(
			fmt.Sprintf("A red-black tree has b = %d black nodes on every root-to-leaf path. Between two consecutive black nodes on such a path, at most how many red nodes can occur?", b),
			"1",
			fmt.Sprintf("At most one. Two consecutive red nodes would put a red node directly below a red node, which the red-black invariant forbids. The black height b = %d controls the number of black levels, not the number of red nodes between any two of them.", b))
	}
}

func unionFindProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(5, 8)
		parent := make([]int, n+1)
		for i := range parent {
			parent[i] = i
		}
		unions := pick(3, 6)
		pairs := make([][2]int, unions)
		for i := range pairs {
			x, y := pick(1, n), pick(1, n)
			if x == y {
				y = x%n + 1
			}
			pairs[i] = [2]int{x, y}
			// Naive union: attach the root of y under the root of x.
			rx, ry := ufFind(parent, x), ufFind(parent, y)
			if rx != ry {
				parent[ry] = rx
			}
		}
		answer := append([]int(nil), parent[1:]...)
		ops := make([]string, len(pairs))
		for i, p := range pairs {
			ops[i] = fmt.Sprintf("union(%d,%d)", p[0], p[1])
		}
		return tupleProblem(
			fmt.Sprintf("A disjoint-set structure has elements 1 through %d, initially each its own parent. Apply %s, where union(x,y) attaches the root of y under the root of x. Give the final parent array for elements 1 through %d, separated by commas.", n, joinStrings(ops, ", "), n),
			nums(answer),
			fmt.Sprintf("Following parent pointers gives the final forest %s. Two elements are in the same set exactly when find returns the same root, which is the partition invariant.", nums(answer)))

	case 2:
		n := pick(8, 200)
		return numericProblem(
			fmt.Sprintf("A disjoint-set structure uses union by size on n = %d elements. What is the maximum possible height of any tree in the forest?", n),
			num(floorLog2(n)),
			fmt.Sprintf("A tree of height h under union by size has at least 2^h nodes, because each link attaches a tree no larger than the receiver. With n = %d the largest h is floor(log2 n) = %d. This is a worst-case height, before path compression.", n, floorLog2(n)))

	default:
		k := pick(6, 12)
		if rand.Intn(2) == 0 {
			return numericProblem(
				fmt.Sprintf("A disjoint-set forest is a single chain 1 -> 2 -> ... -> %d, with %d as the root. One find(1) is performed with path compression. How many parent pointers change?", k, k),
				num(k-2),
				fmt.Sprintf("The find walks from 1 to %d and then makes every node on the path except the root and its child point directly at %d. That changes the parents of nodes 1 through %d, so %d pointers change. This one find is linear, but the amortized cost over a sequence is near constant.", k, k, k-2, k-2))
		}
		return numericProblem(
			fmt.Sprintf("A disjoint-set forest is a single chain 1 -> 2 -> ... -> %d, with %d as the root. Without path compression, how many parent pointers does find(1) follow before reaching the root?", k, k),
			num(k-1),
			fmt.Sprintf("The walk visits %d nodes and follows %d edges to reach the root. Without compression this worst case can repeat on every find, which is why union by rank and path compression are both needed for the inverse-Ackermann amortized bound.", k, k-1))
	}
}

func ufFind(parent []int, x int) int {
	for parent[x] != x {
		x = parent[x]
	}
	return x
}
