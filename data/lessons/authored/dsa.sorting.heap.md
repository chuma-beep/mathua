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
