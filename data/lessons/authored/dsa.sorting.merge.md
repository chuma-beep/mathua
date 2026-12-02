# Merge sort: merging, stability and recurrence

Objective: prove that merge sort sorts, derive its \(\Theta(n \log n)\) worst-case bound and explain what stability adds. Merge sort is the cleanest divide-and-conquer sorting algorithm, so it makes the recurrence from the previous concept concrete.

## The merge step

Given two sorted runs, compare their front elements repeatedly and append the smaller one to the output. When one run is exhausted, append the rest of the other. The merge invariant is that the output produced so far is sorted and is a permutation of the elements removed from the two runs. Each comparison removes exactly one element, so merging runs of total length \(n\) uses at most \(n-1\) comparisons and \(\Theta(n)\) writes.

## The recurrence

Merge sort splits an array of size \(n\) into two halves, sorts each recursively and merges. With \(T(1) = 0\), the recurrence is \(T(n) = 2T(n/2) + \Theta(n)\). The master theorem has \(a=2\), \(b=2\) and \(d=1\), so \(\log_b a = d\) and \(T(n) = \Theta(n \log n)\). The bound is worst-case and also average-case, because the split is by position rather than by value. The extra array used by the merge gives \(\Theta(n)\) auxiliary space, which is the price of the predictable bound.

## Stability and inversions

A sort is stable when equal keys keep their original relative order. During a merge, take from the left run when the front keys are equal. That tie rule is what makes merge sort stable. Stability matters when records are sorted by one field after being sorted by another, as in a spreadsheet sorted by name within department.

Merge sort also counts inversions: every time an element from the right run is taken before a remaining element of the left run, that pair is out of order. The count of such pairs over the whole recursion is the inversion count of the array. This is a correctness argument and a measurement at once, since the merge invariant says exactly which pairs are being counted.

The learner should be able to trace a merge, write and solve the recurrence and explain why the tie rule preserves stability.

## Definition

Merge sort splits the array into two halves, sorts each half recursively and merges the two sorted halves into one. The merge repeatedly takes the smaller front element of the two runs, which preserves order and is stable when ties take from the left run.

## Worked example

Sort \([5, 2, 8, 1]\). Split into \([5,2]\) and \([8,1]\). Each pair is sorted with one comparison: \([2,5]\) and \([1,8]\). The final merge compares 2 with 1 and takes 1, then 2 with 8 and takes 2, then 5 with 8 and takes 5, then appends 8. That is 3 comparisons, so the whole sort used \(1 + 1 + 3 = 5\) comparisons, matching \(n \log_2 n - n + 1\) at \(n = 4\).

## Derivation

Merging two runs of total length \(n\) takes at most \(n-1\) comparisons, because each comparison consumes one element and the last element needs no comparison. With equal halves the recurrence is

\[
T(n) = 2T(n/2) + (n - 1), \qquad T(1) = 0.
\]

Unrolling, level \(j\) has \(2^j\) subproblems of size \(n/2^j\) and costs \(2^j(n/2^j - 1) = n - 2^j\). Summing over the \(\log_2 n\) levels gives \(n \log_2 n - (n - 1)\), which is \(\Theta(n \log n)\).

The algorithm is also the standard way to count inversions. Every time the merge takes an element from the right run before an element from the left, every remaining element of the left run forms an inversion with it, so the count can be accumulated in the same pass at no extra asymptotic cost.

### Common mistake

Merging in place without a temporary buffer is possible but turns the merge into a quadratic shifting step, which destroys the \(n \log n\) bound. The usual implementation allocates one auxiliary array and alternates the roles of source and destination between levels.
