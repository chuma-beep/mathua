# Quicksort: partitioning and expected time

Objective: prove the partition invariant, derive the quadratic worst case and the \(\Theta(n \log n)\) expected case and explain why randomisation changes the guarantee. Quicksort is the standard example of an algorithm whose worst case and average case are genuinely different.

## Partitioning

Choose a pivot and rearrange the array so that every key at or before the pivot position is at most the pivot and every key after it is at least the pivot. Lomuto's scheme scans left to right with a boundary index \(i\). When the current key is at most the pivot, increment \(i\) and swap. At the end, swap the pivot into position \(i+1\). The invariant is that the region before \(i\) holds keys at most the pivot and the region between \(i\) and the scan pointer holds keys greater than the pivot. Partitioning is \(\Theta(n)\) and in place.

## Worst and average cases

If every partition is as unbalanced as possible, the recurrence is \(T(n) = T(n-1) + \Theta(n)\), whose solution is \(\Theta(n^2)\). A sorted input with a first or last pivot produces exactly that shape. If the pivot rank is uniformly distributed, the expected recurrence is \(T(n) = \Theta(n) + \frac{1}{n}\sum_{k=0}^{n-1}(T(k)+T(n-1-k))\), which solves to \(\Theta(n \log n)\). The expected bound is over the random choices of the algorithm, not over a distribution of inputs.

## Randomised pivots

Choosing the pivot uniformly at random makes the expected running time \(\Theta(n \log n)\) for every fixed input. The probability that a random pivot falls in the middle half of the sorted order is about one half for large \(n\), so unbalanced splits are rare but still possible. Randomisation converts an adversarial worst case into a low-probability event; it does not remove the \(\Theta(n^2)\) worst case. A deterministic median-of-medians pivot selection can guarantee \(\Theta(n \log n)\) but adds implementation cost.

The learner should be able to run a partition by hand, state both bounds and explain the difference between "expected over random pivots" and "average over inputs".

## Definition

Quicksort chooses a pivot, partitions the array so that smaller elements precede the pivot and larger ones follow it, then sorts the two sides recursively. Lomuto partitioning scans with one index and keeps a boundary of elements known to be smaller than the pivot.

## Worked example

Partition \([3, 8, 1, 9, 2, 5]\) around the last entry, 5. The scan index starts at 0 and the boundary at 0. The entry 3 is smaller, so it swaps with itself and the boundary becomes 1. The entry 8 is larger and is skipped. The entry 1 is smaller, so it swaps with the entry at the boundary, giving \([3, 1, 8, 9, 2, 5]\), and the boundary becomes 2. The entry 9 is skipped. The entry 2 is smaller, so it swaps with the entry at the boundary, giving \([3, 1, 2, 9, 8, 5]\), and the boundary becomes 3. Finally the pivot swaps with the entry at the boundary, giving \([3, 1, 2, 5, 8, 9]\). The left side holds the three smaller entries and the right side the two larger ones.

## Derivation

Partitioning costs \(n-1\) comparisons and is the only work outside the recursive calls. If the pivot splits the array into parts of size \(k\) and \(n-1-k\), the cost satisfies \(T(n) = T(k) + T(n-1-k) + (n-1)\).

When the split is balanced, \(T(n) = 2T(n/2) + n\), which is \(\Theta(n \log n)\). When the pivot is always the smallest or largest, the recursion is \(T(n) = T(n-1) + n\), which solves to \(n(n-1)/2\), so sorted input with a first-element pivot is the worst case.

For a random pivot, two elements are compared exactly when the first pivot chosen among them is one of the two, which happens with probability \(2/(j-i+1)\) for ranks \(i < j\). Summing over all pairs gives an expected comparison count of about \(2n \ln n\), hence expected \(O(n \log n)\) on every fixed input.

### Common mistake

The average-case claim is over the algorithm's own randomness, not over "typical" inputs. A deterministic pivot on already sorted data is quadratic even though the input looks easy, and a random pivot repairs that without any assumption about the data.
