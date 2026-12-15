package dsa

import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func lowerBoundProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(3, 8)
		f := factorial(n)
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("A comparison sort on %d distinct keys must distinguish every input permutation. How many leaves must its decision tree have at least?", n),
				num(f),
				fmt.Sprintf("There are %d! = %d permutations, and two permutations cannot share a leaf, so the tree needs at least %d leaves.", n, f, f))
		}
		h := ceilLog2(f)
		return problem(
			fmt.Sprintf("A comparison sort on %d distinct keys needs a decision tree with at least %d leaves. What is the minimum possible height of that tree?", n, f),
			num(h),
			fmt.Sprintf("A binary tree of height h has at most 2^h leaves. Since 2^%d = %d < %d <= %d = 2^%d, the smallest height is %d.", h-1, 1<<(h-1), f, 1<<h, h, h))

	case 2:
		h := pick(3, 9)
		leaves := 1 << h
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("A comparison decision tree has height %d. What is the largest number of leaves it can have?", h),
				num(leaves),
				fmt.Sprintf("A binary tree of height %d has at most 2^%d = %d leaves, which is the most input permutations it can distinguish.", h, h, leaves))
		}
		n := pick(3, 8)
		f := factorial(n)
		answer := ceilLog2(f)
		return problem(
			fmt.Sprintf("For n = %d distinct keys, the decision tree needs at least n! = %d leaves. Give the smallest height h with 2^h >= %d.", n, f, f),
			num(answer),
			fmt.Sprintf("Doubling from 1 reaches 2^%d = %d, which is the first power of two at least %d. Hence h = %d.", answer, 1<<answer, f, answer))

	default:
		if rand.Intn(5) < 3 {
			return lowerBoundProofProblem()
		}
		switch rand.Intn(3) {
		case 0:
			n := pick(3, 8)
			return problem(
				fmt.Sprintf("How many input permutations does a comparison sort on %d distinct keys have to distinguish?", n),
				num(factorial(n)),
				fmt.Sprintf("There are %d! = %d orders of %d distinct keys, so the decision tree needs that many leaves. This is the counting step behind the Omega(n log n) bound.", n, factorial(n), n))
		case 1:
			h := pick(4, 10)
			return problem(
				fmt.Sprintf("What is the largest number of leaves a binary decision tree of height %d can have?", h),
				num(1<<h),
				fmt.Sprintf("Each of the %d levels can branch two ways, so at most 2^%d = %d leaves are possible.", h, h, 1<<h))
		default:
			n := pick(3, 8)
			f := factorial(n)
			return problem(
				fmt.Sprintf("For n = %d distinct keys, give the smallest height h of a binary tree with at least n! = %d leaves.", n, f),
				num(ceilLog2(f)),
				fmt.Sprintf("The height must satisfy 2^h >= %d. The first such power of two is 2^%d = %d, so h = %d, which is the comparison lower bound for this n.", f, ceilLog2(f), 1<<ceilLog2(f), ceilLog2(f)))
		}
	}
}

func mergeSortProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		left := sortedRun(pick(2, 4))
		right := sortedRun(pick(2, 4))
		merged, comparisons := mergeCount(left, right)
		if rand.Intn(2) == 0 {
			return problem(
				fmt.Sprintf("A merge of the sorted runs L = [%s] and R = [%s] compares the two front elements until one run is empty. How many comparisons does it perform?", nums(left), nums(right)),
				num(comparisons),
				fmt.Sprintf("The merge takes the smaller front each time and performs %d comparisons before one run is exhausted. It then appends the rest without comparing, so the result is [%s] in Theta(n) writes.", comparisons, nums(merged)))
		}
		return tupleProblem(
			fmt.Sprintf("Merge the sorted runs L = [%s] and R = [%s], taking the left run's element when the fronts are equal. Give the merged array separated by commas.", nums(left), nums(right)),
			nums(merged),
			fmt.Sprintf("The merge invariant keeps the output sorted and holds a permutation of the two runs. The stable result is [%s].", nums(merged)))

	case 2:
		switch rand.Intn(3) {
		case 0:
			k := pick(2, 5)
			n := 1 << k
			return problem(
				fmt.Sprintf("Merge sort satisfies T(1) = 0 and T(n) = 2T(n/2) + n. For n = %d, give the total number of comparisons T(n).", n),
				num(n*k),
				fmt.Sprintf("There are %d levels and each level merges a total of %d elements, so T(%d) = %d*%d = %d. The master theorem gives Theta(n log n).", k, n, n, n, k, n*k))
		case 1:
			k := pick(2, 5)
			return problem(
				fmt.Sprintf("A merge sort recursion has %d levels of splitting above the single-element arrays. Counting the leaf level as one level, how many levels of work are there in total?", k),
				num(k+1),
				fmt.Sprintf("The splits form levels 0 through %d, and the leaves are level %d. Including both ends gives %d levels, which is why the solution carries a log n factor.", k, k, k+1))
		default:
			k := pick(2, 5)
			n := 1 << k
			c := pick(2, 5)
			return problem(
				fmt.Sprintf("Merge sort satisfies T(1) = 0 and T(n) = 2T(n/2) + %d n. For n = %d, give T(n).", c, n),
				num(c*n*k),
				fmt.Sprintf("Each of the %d levels costs %d*%d = %d, so T(%d) = %d. The constant factor changes but the Theta(n log n) class does not.", k, c, n, c*n, n, c*n*k))
		}

	default:
		switch rand.Intn(3) {
		case 0:
			arr := rand.Perm(pick(5, 7))
			answer := inversionCount(arr)
			return problem(
				fmt.Sprintf("How many inversions does the array [%s] have? An inversion is a pair i < j with A[i] > A[j].", nums(arr)),
				num(answer),
				fmt.Sprintf("Merge sort counts an inversion whenever it takes an element from the right run before a remaining element of the left run. A direct count gives %d inversions for this array.", answer))
		case 1:
			n := pick(4, 7)
			arr := rand.Perm(n)
			keyIndex := pick(1, n-1)
			key := arr[keyIndex]
			answer := 0
			for _, v := range arr {
				if v < key {
					answer++
				}
			}
			return problem(
				fmt.Sprintf("A stable merge sorts the array [%s]. The key %d is at position %d in the input. How many elements precede it in the sorted output?", nums(arr), key, keyIndex+1),
				num(answer),
				fmt.Sprintf("A stable sort places the %d smaller keys before %d and keeps equal keys in input order. There are %d smaller keys, so %d elements precede it.", answer, key, answer, answer))
		default:
			left := sortedRun(pick(2, 4))
			right := sortedRun(pick(2, 4))
			merged, inversions := mergeCount(left, right)
			_ = inversions
			return tupleProblem(
				fmt.Sprintf("Merge L = [%s] and R = [%s] stably, taking the left front when the keys are equal. Give the result separated by commas.", nums(left), nums(right)),
				nums(merged),
				fmt.Sprintf("Stability requires the left front on a tie. The merge invariant then gives [%s], and equal keys keep their left-before-right order.", nums(merged)))
		}
	}
}

func sortedRun(n int) []int {
	start := pick(1, 20)
	out := make([]int, n)
	for i := range out {
		out[i] = start + i
	}
	return out
}

func mergeCount(left, right []int) ([]int, int) {
	merged := make([]int, 0, len(left)+len(right))
	i, j, comparisons := 0, 0, 0
	for i < len(left) && j < len(right) {
		comparisons++
		if left[i] <= right[j] {
			merged = append(merged, left[i])
			i++
		} else {
			merged = append(merged, right[j])
			j++
		}
	}
	merged = append(merged, left[i:]...)
	merged = append(merged, right[j:]...)
	return merged, comparisons
}

func inversionCount(arr []int) int {
	count := 0
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[i] > arr[j] {
				count++
			}
		}
	}
	return count
}

func quickSortProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		n := pick(5, 8)
		arr := rand.Perm(n)
		for i := range arr {
			arr[i]++
		}
		after, pivotIndex := lomuto(arr)
		if rand.Intn(2) == 0 {
			return tupleProblem(
				fmt.Sprintf("Partition [%s] with Lomuto's scheme using the last element as pivot. Give the array after the partition, separated by commas.", nums(arr)),
				nums(after),
				fmt.Sprintf("Every key at most the pivot moves before the boundary and every greater key stays after it. The pivot %d ends at 1-based position %d, and the partitioned array is [%s].", arr[len(arr)-1], pivotIndex+1, nums(after)))
		}
		return problem(
			fmt.Sprintf("Partition [%s] with Lomuto's scheme using the last element as pivot. At what 1-based position does the pivot end?", nums(arr)),
			num(pivotIndex+1),
			fmt.Sprintf("After the scan the boundary holds every key at most the pivot. The final swap puts pivot %d at position %d, with smaller or equal keys to its left and larger keys to its right.", arr[len(arr)-1], pivotIndex+1))

	case 2:
		switch rand.Intn(2) {
		case 0:
			n := pick(5, 12)
			answer := n * (n - 1) / 2
			return problem(
				fmt.Sprintf("Quicksort always chooses the last element as pivot and receives an already sorted array of %d distinct keys. How many comparisons does the worst-case partition sequence perform?", n),
				num(answer),
				fmt.Sprintf("The first partition compares the pivot with %d keys and leaves a subarray of size %d. The total is (n-1) + (n-2) + ... + 1 = %d*%d/2 = %d, which is Theta(n^2).", n-1, n-1, n, n-1, answer))
		default:
			n := pick(5, 12)
			answer := n * (n - 1) / 2
			return problem(
				fmt.Sprintf("Quicksort satisfies T(1) = 0 and T(n) = T(n-1) + (n-1) in its most unbalanced case. Give T(%d).", n),
				num(answer),
				fmt.Sprintf("The recurrence sums the partition costs 1 + 2 + ... + %d = %d. This is the quadratic worst case, reached by a sorted input with an end pivot.", n-1, answer))
		}

	default:
		switch rand.Intn(3) {
		case 0:
			cases := map[int]string{3: "8/3", 4: "29/6", 5: "37/5", 6: "103/10"}
			n := choose(3, 4, 5, 6)
			return problem(
				fmt.Sprintf("Randomised quicksort uses a uniformly random pivot. The expected number of comparisons on %d distinct keys is C(%d) = 2(n+1)H_n - 4n. Give C(%d) as a fraction.", n, n, n),
				cases[n],
				fmt.Sprintf("With H_%d = 1 + 1/2 + ... + 1/%d, the formula evaluates to %s. The expected bound is Theta(n log n); the quadratic worst case still exists but has low probability.", n, n, cases[n]))
		case 1:
			return problem(
				"Randomised quicksort chooses a pivot uniformly from the current subarray. What is the probability that the pivot lies in the middle half of the sorted order, so that both sides have at most three quarters of the keys?",
				"1/2",
				"The middle half is half of the positions, so a uniform pivot lands there with probability 1/2. A pivot there splits the array into two parts each of size at most 3n/4, which is why the expected recursion depth is logarithmic.")
		default:
			n := pick(3, 6)
			return problem(
				fmt.Sprintf("The expected number of comparisons in randomised quicksort is asymptotically c n ln n for a constant c. For n = %d, what is c?", n),
				"2",
				"The coefficient of n ln n is 2, which is about 1.39 n log2 n. The coefficient is a constant, so the class is Theta(n log n) even though the exact comparison count depends on n.")
		}
	}
}

func lomuto(arr []int) ([]int, int) {
	a := append([]int(nil), arr...)
	pivot := a[len(a)-1]
	i := -1
	for j := 0; j < len(a)-1; j++ {
		if a[j] <= pivot {
			i++
			a[i], a[j] = a[j], a[i]
		}
	}
	a[i+1], a[len(a)-1] = a[len(a)-1], a[i+1]
	return a, i + 1
}

func heapProblem(kp int) generator.Problem {
	switch kp {
	case 1:
		switch rand.Intn(3) {
		case 0:
			i := pick(2, 15)
			return problem(
				fmt.Sprintf("A binary heap is stored in a 1-indexed array. What is the index of the parent of the node at index %d?", i),
				num(i/2),
				fmt.Sprintf("The parent of index i is floor(i/2), so the parent of %d is %d.", i, i/2))
		case 1:
			i := pick(1, 7)
			return tupleProblem(
				fmt.Sprintf("A binary heap is stored in a 1-indexed array. Give the two child indices of the node at index %d, separated by a comma.", i),
				fmt.Sprintf("%d,%d", 2*i, 2*i+1),
				fmt.Sprintf("The children of index i are 2i and 2i+1, so the children of %d are %d and %d.", i, 2*i, 2*i+1))
		default:
			n := pick(8, 63)
			return problem(
				fmt.Sprintf("A complete binary heap holds n = %d nodes. What is the height of the heap, counting edges from the root?", n),
				num(floorLog2(n)),
				fmt.Sprintf("A complete binary tree of height h holds between 2^h and 2^(h+1)-1 nodes, so n = %d gives h = floor(log2 n) = %d.", n, floorLog2(n)))
		}

	case 2:
		n := pick(6, 10)
		values := rand.Perm(n)
		for i := range values {
			values[i]++
		}
		heap := make([]int, 0, n)
		for _, v := range values {
			heap = heapInsert(heap, v)
		}
		oldRoot := heap[0]
		heap[0] = 0
		siftDown(heap, 0)
		return tupleProblem(
			fmt.Sprintf("The array [%s] is a valid max-heap. Its root %d is replaced by 0, then sift-down repairs the heap. Give the resulting array separated by commas.", nums(heapBefore(values)), oldRoot),
			nums(heap),
			fmt.Sprintf("The new 0 is smaller than both children, so it swaps with the larger child at each level until it reaches a leaf. The heap property is restored along that one path, giving [%s].", nums(heap)))

	default:
		switch rand.Intn(4) {
		case 0:
			n := pick(8, 31)
			answer := n - n/2
			return problem(
				fmt.Sprintf("A complete binary heap holds n = %d nodes. How many leaves does it have?", n),
				num(answer),
				fmt.Sprintf("The nodes with children are indices 1 through floor(n/2), so the leaves are n - floor(n/2) = %d.", answer))
		case 1:
			n := pick(8, 31)
			return problem(
				fmt.Sprintf("A bottom-up build-heap sifts down every internal node of an n-node heap. For n = %d, how many sift-down operations does it perform?", n),
				num(n/2),
				fmt.Sprintf("Exactly floor(n/2) = %d nodes have at least one child, and only those can sift down. Most are near the bottom, which is why the total work is O(n) rather than O(n log n).", n/2))
		case 2:
			n := pick(8, 63)
			return problem(
				fmt.Sprintf("In the worst case a sift-down performs two comparisons per level. For an n = %d node heap, what is the maximum number of comparisons in one sift-down?", n),
				num(2*floorLog2(n)),
				fmt.Sprintf("The path has at most floor(log2 %d) = %d edges. Each level compares the two children and then compares the larger child with the key, so the bound is 2*%d = %d.", n, floorLog2(n), floorLog2(n), 2*floorLog2(n)))
		default:
			n := pick(8, 31)
			return problem(
				fmt.Sprintf("Heapsort removes the maximum from an n = %d node heap until one element remains. How many extract-maximum operations does it perform?", n),
				num(n-1),
				fmt.Sprintf("Every removal shrinks the heap by one and the sort stops at the single remaining element, so there are %d removals. Each costs O(log n), which gives the O(n log n) heapsort bound.", n-1))
		}
	}
}

func heapBefore(values []int) []int {
	heap := make([]int, 0, len(values))
	for _, v := range values {
		heap = heapInsert(heap, v)
	}
	return heap
}

func heapInsert(heap []int, v int) []int {
	heap = append(heap, v)
	i := len(heap) - 1
	for i > 0 && heap[(i-1)/2] < heap[i] {
		heap[(i-1)/2], heap[i] = heap[i], heap[(i-1)/2]
		i = (i - 1) / 2
	}
	return heap
}

func siftDown(heap []int, i int) {
	for {
		largest := i
		left := 2*i + 1
		right := 2*i + 2
		if left < len(heap) && heap[left] > heap[largest] {
			largest = left
		}
		if right < len(heap) && heap[right] > heap[largest] {
			largest = right
		}
		if largest == i {
			return
		}
		heap[i], heap[largest] = heap[largest], heap[i]
		i = largest
	}
}
