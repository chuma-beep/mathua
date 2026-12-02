# Merge sort

Merge sort splits the array in half, sorts each half, and merges the two sorted runs. Every case costs linearithmic time and the merge is stable.

## Divide and merge

The array is halved until runs have length one. A linear merge then combines two sorted runs by repeatedly taking the smaller front element.

## The recurrence

Splitting into equal halves gives \(T(n)=2T(n/2)+O(n)\), which the master theorem resolves to \(O(n\log n)\).

## Stability

Taking the left element on ties preserves the original order of equal keys, so merge sort is stable without extra comparisons.

To check your understanding, halve the array, write the halving recurrence and break ties to the left.

Merge sort trades the extra array of a merge for a guaranteed bound. That guarantee is why it is the fallback when quicksort's worst case is unacceptable.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (merge sort runs in Θ(n log n))

Splitting an array of $n$ entries into two halves, sorting each recursively and merging the two sorted halves in linear time costs $T(n)=2T(n/2)+\Theta(n)$, hence $T(n)=\Theta(n\log n)$.

## Proof

The recursion tree has $\log_2 n$ full levels. At depth $d$ there are $2^d$ subproblems, each of size $n/2^d$, and merging at that level touches every entry exactly once, so the work at depth $d$ is $cn$ for a constant $c$. Summing over the $\log_2 n$ levels gives $cn\log_2 n$. The recursion bottoms out when subarrays have size one, which takes linear time in total, and the base cases contribute $\Theta(n)$, which is dominated. Hence $T(n)=\Theta(n\log n)$.

## Worked example

Sort $[5,2,8,1,9,3]$ and count comparisons.

**Step 1.** Split into $[5,2,8]$ and $[1,9,3]$.

**Step 2.** Split each again: $[5],[2,8]$ and $[1],[9,3]$.

**Step 3.** Sort the pairs: $[2,8]$ costs one comparison, $[9,3]$ becomes $[3,9]$ with one comparison.

**Step 4.** Merge $[5]$ with $[2,8]$: compare $5$ with $2$ (take $2$), then $5$ with $8$ (take $5$), then copy $8$. Two comparisons, result $[2,5,8]$.

**Step 5.** Merge $[1]$ with $[3,9]$: compare $1$ with $3$ (take $1$), then copy $[3,9]$. One comparison, result $[1,3,9]$.

**Step 6.** Merge $[2,5,8]$ with $[1,3,9]$: take $1$ (compare with $2$), take $2$ (compare with $3$), take $3$ (compare with $5$), take $5$ (compare with $9$), take $8$ (compare with $9$), copy $9$. Five comparisons.

**Answer.** The sorted array is $[1,2,3,5,8,9]$ using $1+1+2+1+5=10$ comparisons.

**Check.** The bound $n\log_2 n=6\cdot2.585\approx15.5$ is an upper bound for this instance, and $10\le 15.5$. A comparison sort of six items needs at least $\lceil\log_2 6!\rceil=\lceil 9.49\rceil=10$ comparisons, so this instance is optimal for comparison-based sorting.

### Common mistake

Merging without copying the remainder of the longer half drops elements whenever one side is exhausted. The merge loop must terminate with two drain loops, one per half.
