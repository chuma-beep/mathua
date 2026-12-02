# Quicksort

Quicksort partitions an array around a pivot, then sorts the two sides recursively. Its expected running time is linearithmic, and its worst case is quadratic.

## Partitioning

A partition pass moves every element smaller than the pivot to its left and every larger element to its right. The pivot then sits in its final position.

## Expected cost

With random pivots the recurrence is \(T(n)=2T(n/2)+O(n)\), giving \(O(n\log n)\) expected time. Balanced splits are typical, not guaranteed.

## Worst case

An already sorted array with a first-element pivot splits off one element per pass, so the recurrence degenerates to \(T(n)=T(n-1)+O(n)\).

To check your understanding, move smaller elements left, write the recurrence and identify the degenerate split.

Quicksort is fast in expectation because random pivots balance the recursion with high probability. The deterministic worst case is why production implementations randomise or sample three pivots.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (quicksort is Θ(n log n) on average and Θ(n²) in the worst case)

With a uniformly random pivot, the expected number of comparisons made by quicksort on $n$ distinct keys is $2n\ln n+O(n)=\Theta(n\log n)$; with a pivot rule that always chooses the extreme element, a sorted input forces $\Theta(n^2)$ comparisons.

## Proof

Two keys are compared only if one of them is chosen as the pivot before any key between them is. For a uniformly random pivot, that probability is $2/(j-i+1)$ for keys at ranks $i<j$, so the expected number of comparisons is
$$\sum_{i<j}\frac{2}{j-i+1}=2\sum_{d=1}^{n-1}\frac{n-d}{d+1}<2n\sum_{d=1}^{n-1}\frac1d\le 2n(1+\ln n).$$
For the worst case, let the pivot always be the smallest remaining key. Then the first partition compares the pivot with all $n-1$ others, the next with $n-2$, and so on, giving $(n-1)+(n-2)+\cdots+1=n(n-1)/2$ comparisons.

## Worked example

Sort $[3,6,1,8,2]$ by always choosing the last element as pivot.

**Step 1.** Pivot $2$; compare $3,6,1,8$ with $2$ and move those smaller than $2$ to the left: $[1]$ and $[3,6,8]$. Total four comparisons.

**Step 2.** Left part $[1]$ is sorted. Right part $[3,6,8]$ has pivot $8$: compare $3$ and $6$ with $8$, both smaller, giving $[3,6]$ and the empty right part. Two comparisons.

**Step 3.** Pivot $6$ in $[3,6]$: compare $3$ with $6$, smaller, giving $[3]$ and empty. One comparison.

**Answer.** The sorted array is $[1,2,3,6,8]$ using $4+2+1=7$ comparisons.

**Check.** The worst case for this pivot rule would be the already sorted $[1,2,3,6,8]$, costing $4+3+2+1=10=\binom52$ comparisons; the expected count for a random pivot is about $2\cdot5\ln5\approx16$, so this instance is lucky rather than typical.

### Common mistake

Reporting quicksort as $\Theta(n\log n)$ without qualification hides the quadratic worst case that a sorted input triggers under a first- or last-element pivot. The fix is a random or median-of-three pivot, and the honest statement is "quadratic worst case, $n\log n$ expected".
