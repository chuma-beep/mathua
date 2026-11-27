# Binary search and ordered-search invariants

Objective: use the sorted-order invariant to halve a search interval, prove the loop correct and extend the method to the first occurrence of a duplicated key. Binary search is the smallest example of an algorithm whose correctness is an invariant rather than an obvious loop.

## The halving argument

Compare the target with the middle element. If the target is smaller, it can only lie in the left half. If it is larger, only in the right half. If it is equal, the search succeeds. Each comparison discards roughly half of the remaining candidates, so after \(k\) comparisons at most \(\lceil n/2^k \rceil\) candidates remain. The loop runs at most \(\lfloor \log_2 n \rfloor + 1\) times, which is \(\Theta(\log n)\) and is optimal for comparison search by the same decision-tree argument as sorting.

## The bound invariant

State the invariant precisely: if the target occurs in the array, it occurs at an index in the closed interval \([lo, hi]\). Initially \(lo=0\) and \(hi=n-1\). Each iteration either finds the target, or moves one bound past the middle while preserving the invariant. The loop ends when \(lo > hi\), and the invariant then implies the target is absent. Off-by-one errors usually break the invariant at the boundary, not the halving itself.

## Lower bound and duplicates

To find the first occurrence of a key, do not stop on a match. Record the match and continue searching the left half. The invariant becomes "the first occurrence is at an index in \([lo, hi]\)" and the answer is the last recorded match. The same scheme finds an insertion point when the key is absent. Duplicates make the problem a boundary search rather than a membership test, and the invariant must name which boundary is sought.

The learner should be able to state the interval invariant, trace the bounds on a small array and adapt the loop to first occurrence without changing the halving argument.
