# Binary search and ordered-search invariants

Objective: use the sorted-order invariant to halve a search interval, prove the loop correct and extend the method to the first occurrence of a duplicated key. Binary search is the smallest example of an algorithm whose correctness is an invariant rather than an obvious loop.

## The halving argument

Compare the target with the middle element. If the target is smaller, it can only lie in the left half. If it is larger, only in the right half. If it is equal, the search succeeds. Each comparison discards roughly half of the remaining candidates, so after \(k\) comparisons at most \(\lceil n/2^k \rceil\) candidates remain. The loop runs at most \(\lfloor \log_2 n \rfloor + 1\) times, which is \(\Theta(\log n)\) and is optimal for comparison search by the same decision-tree argument as sorting.

## The bound invariant

State the invariant precisely: if the target occurs in the array, it occurs at an index in the closed interval \([lo, hi]\). Initially \(lo=0\) and \(hi=n-1\). Each iteration either finds the target, or moves one bound past the middle while preserving the invariant. The loop ends when \(lo > hi\), and the invariant then implies the target is absent. Off-by-one errors usually break the invariant at the boundary, not the halving itself.

## Lower bound and duplicates

To find the first occurrence of a key, do not stop on a match. Record the match and continue searching the left half. The invariant becomes "the first occurrence is at an index in \([lo, hi]\)" and the answer is the last recorded match. The same scheme finds an insertion point when the key is absent. Duplicates make the problem a boundary search rather than a membership test, and the invariant must name which boundary is sought.

The learner should be able to state the interval invariant, trace the bounds on a small array and adapt the loop to first occurrence without changing the halving argument.

## Definition

Binary search finds a target in a sorted array by comparing it with the middle entry and discarding the half that cannot contain it. It maintains an interval \([lo, hi]\) that is known to contain the target if the target is present at all.

## Worked example

Search for 23 in the 16-entry sorted array \(2, 5, 7, 11, 14, 18, 23, 29, 31, 35, 40, 44, 50, 55, 61, 70\). With indices 1 to 16, the first midpoint is 8, holding 29. Since \(29 > 23\), the interval becomes 1 to 7. The midpoint is 4, holding 11, which is less than 23, so the interval becomes 5 to 7. The midpoint is 6, holding 18, so the interval becomes 7 to 7. The midpoint is 7, holding 23, and the search succeeds after four comparisons.

## Derivation

Each comparison either finds the target or leaves an interval of at most half the previous size, because the midpoint is discarded along with one side. After \(k\) comparisons the interval has at most \(n/2^k\) entries. The search must stop by the time that quantity falls below 1, so \(k > \log_2 n\), which gives at most \(\lfloor \log_2 n \rfloor + 1\) comparisons. For \(n = 16\) this is 5, and the trace used 4.

The same count is a lower bound for any comparison-based search on a sorted array. A decision tree with \(n+1\) outcomes, one per position plus "absent", has height at least \(\lceil \log_2(n+1) \rceil\), so binary search is optimal up to one comparison.

### Common mistake

Writing the midpoint as \((lo + hi)/2\) in a fixed-width integer overflows when both bounds are large. The safe form is \(lo + (hi - lo)/2\). The other common slip is a loop condition that never shrinks the interval, for example keeping \(lo\) when the midpoint already equals it.
