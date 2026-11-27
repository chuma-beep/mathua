# Quicksort: partitioning and expected time

Objective: prove the partition invariant, derive the quadratic worst case and the \(\Theta(n \log n)\) expected case and explain why randomisation changes the guarantee. Quicksort is the standard example of an algorithm whose worst case and average case are genuinely different.

## Partitioning

Choose a pivot and rearrange the array so that every key at or before the pivot position is at most the pivot and every key after it is at least the pivot. Lomuto's scheme scans left to right with a boundary index \(i\). When the current key is at most the pivot, increment \(i\) and swap. At the end, swap the pivot into position \(i+1\). The invariant is that the region before \(i\) holds keys at most the pivot and the region between \(i\) and the scan pointer holds keys greater than the pivot. Partitioning is \(\Theta(n)\) and in place.

## Worst and average cases

If every partition is as unbalanced as possible, the recurrence is \(T(n) = T(n-1) + \Theta(n)\), whose solution is \(\Theta(n^2)\). A sorted input with a first or last pivot produces exactly that shape. If the pivot rank is uniformly distributed, the expected recurrence is \(T(n) = \Theta(n) + \frac{1}{n}\sum_{k=0}^{n-1}(T(k)+T(n-1-k))\), which solves to \(\Theta(n \log n)\). The expected bound is over the random choices of the algorithm, not over a distribution of inputs.

## Randomised pivots

Choosing the pivot uniformly at random makes the expected running time \(\Theta(n \log n)\) for every fixed input. The probability that a random pivot falls in the middle half of the sorted order is about one half for large \(n\), so unbalanced splits are rare but still possible. Randomisation converts an adversarial worst case into a low-probability event; it does not remove the \(\Theta(n^2)\) worst case. A deterministic median-of-medians pivot selection can guarantee \(\Theta(n \log n)\) but adds implementation cost.

The learner should be able to run a partition by hand, state both bounds and explain the difference between "expected over random pivots" and "average over inputs".
