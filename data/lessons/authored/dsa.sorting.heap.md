# Heaps, heapsort and priority queues

Objective: maintain the heap property under insertion and removal, derive the linear-time build-heap bound and use a heap as a priority queue. A heap is the first data structure in this sequence whose correctness is stated as an invariant on an array.

## The heap property

A max-heap is a complete binary tree stored in an array. For every index \(i\) other than the root, the key at \(i\) is at most the key at its parent \(\lfloor i/2 \rfloor\). The children of \(i\) are at \(2i\) and \(2i+1\). The shape is complete, so the height is \(\lfloor \log_2 n \rfloor\) and the array representation wastes no space.

## Sift-down and heapsort

Sift-down repairs the heap after the root is replaced. Compare the new key with its larger child, swap if the child is larger and continue down the tree. The invariant is that every subtree except possibly the one on the path to the root is already a heap. Sift-down costs \(O(\log n)\). Heapsort builds a heap, then repeatedly swaps the root with the last element, shrinks the heap and sifts down. Each of the \(n-1\) removals costs \(O(\log n)\), so heapsort is \(\Theta(n \log n)\) in the worst case and in place.

## Build-heap and priority queues

Building a heap bottom-up sifts down every internal node from the last parent to the root. Although one sift-down can cost \(\log n\), most nodes are near the bottom and have little height. Summing \(n/2^{h+1}\) nodes at height \(h\) gives a total of \(O(n)\), so build-heap is linear. This is an amortized-style summation over a fixed structure, not a claim that every insertion is constant.

A priority queue exposes insert, find-maximum and extract-maximum. A heap implements all three in \(O(\log n)\) except find-maximum, which is \(O(1)\). The heap property alone does not keep the array sorted, and that is the point: a heap pays only for the order it needs.

The learner should be able to repair a heap by hand, distinguish build-heap from heapsort and state which operation each bound describes.

## Definition

A binary max-heap is an array that satisfies the heap property: the value at index \(i\) is at least the values at indices \(2i+1\) and \(2i+2\). The root is therefore the maximum, and the array shape is a complete binary tree with no gaps.

## Worked example

Build a heap from \([4, 10, 3, 5, 1]\). The last parent is at index 1. Its children are 5 and 1, and 10 already exceeds both, so nothing moves. At index 0 the value is 4, its children are 10 and 3, so 10 moves up and 4 moves down: \([10, 4, 3, 5, 1]\). Continue sift-down at index 1, where 4 has children 5 and 1: swap with 5, giving \([10, 5, 3, 4, 1]\). The array is now a heap.

Heapsort then swaps the root with the last entry, shrinks the heap and sifts down. The swaps produce \([1,5,3,4,10]\), then \([5,4,3,1,10]\), then \([1,4,3,5,10]\), then \([4,1,3,5,10]\), then \([3,1,4,5,10]\) and finally \([1,3,4,5,10]\), which is sorted.

## Derivation

Sift-down on a heap of height \(h\) costs at most \(h\) swaps, and a node at height \(h\) sits in a subtree of at most \(2^{h+1}-1\) nodes. Build-heap calls sift-down on every internal node from the bottom up, and the number of nodes of height \(h\) is at most \(n/2^{h+1}\). The total work is bounded by

\[
\sum_{h \ge 0} \frac{n}{2^{h+1}} \, h = \frac{n}{2} \sum_{h \ge 0} \frac{h}{2^h} = n.
\]

So building the heap is \(O(n)\), not \(O(n \log n)\); the sum converges because the geometric decay beats the linear factor. Heapsort then performs \(n-1\) extractions, each \(O(\log n)\), for \(O(n \log n)\) total. The bound is tight in the worst case, and the sort is in place apart from a constant amount of state.

### Common mistake

Building the heap by inserting entries one at a time costs \(O(n \log n)\), because each insertion sifts up from the bottom. That is a correct heap but a slower build, and the difference between the two build procedures is exactly the sum above.
