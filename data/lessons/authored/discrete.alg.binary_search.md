# Binary search

Binary search halves a sorted interval after each comparison. It finds a key in logarithmic time, provided the invariant that the key can only lie inside the interval is maintained.

## The halving

Compare the key with the middle element. One comparison discards half of the remaining interval, so the interval length follows a geometric sequence.

## The invariant

At every step the key, if present, lies between the low and high bounds inclusive. The loop stops when the bounds cross, which is the not-found case.

## Logarithmic steps

After \(k\) comparisons at most \(n/2^k\) candidates remain, so the loop runs at most \(\lceil\log_2 n\rceil\) times.

To check your understanding, compare with the middle, state the bound invariant and halve the candidate count.

Binary search is the canonical example of an algorithm whose correctness rests on an invariant rather than on the code alone. Off-by-one errors in the bounds are the usual failure.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (binary search is correct and logarithmic)

If the array $a_0\le a_1\le\cdots\le a_{n-1}$ is sorted, then the loop that keeps an interval $[lo,hi]$ containing every possible position of the target, and halves it by comparing $a_m$ with the target at the midpoint $m=\lfloor (lo+hi)/2\rfloor$, returns the target's index when it is present and reports absence otherwise, using at most $\lceil\log_2(n+1)\rceil$ comparisons.

## Proof

The invariant is that if the target occurs at all, it occurs inside $[lo,hi]$. Initially this holds because every position is inside. If $a_m<x$ then, by sortedness, every index $\le m$ holds a value $\le a_m<x$, so the target cannot lie in $[lo,m]$ and the new interval $[m+1,hi]$ still contains it. The case $a_m>x$ is symmetric. Each step replaces an interval of length $L$ by one of length at most $\lceil L/2\rceil$, so after $k$ steps the length is at most $\lceil n/2^k\rceil$; the loop stops when the interval is empty, which happens once $2^k>n$, that is after $\lceil\log_2(n+1)\rceil$ steps.

## Worked example

Search for $x=23$ in the sorted array of fifteen entries $[2,5,7,11,14,17,19,23,26,29,31,34,38,41,45]$, indexing from 1.

**Step 1.** $lo=1$, $hi=15$, $m=8$, $a_8=23=x$. Found at index 8, after one comparison.

**Step 2 (contrast).** Search for $x=30$ instead. $m=8$ gives $23<30$, so $lo=9$. Now $lo=9$, $hi=15$, $m=12$, $a_{12}=34>30$, so $hi=11$. Then $lo=9$, $hi=11$, $m=10$, $a_{10}=29<30$, so $lo=11$. Finally $lo=11$, $hi=11$, $m=11$, $a_{11}=31>30$, so $hi=10<lo$ and the search reports absence after four comparisons, within the bound $\lceil\log_2 16\rceil=4$.

**Answer.** The target $23$ is found at index 8 in one comparison; a missing value costs at most four.

**Check.** A linear scan for $23$ would have made eight comparisons, and for $30$ it would have made fifteen; halving is what produces the logarithm.

### Common mistake

Writing the midpoint as $(lo+hi)/2$ in a fixed-width integer type overflows once the array exceeds $2^{31}$ entries. Use $lo+(hi-lo)/2$. A second common slip is updating $lo=m$ instead of $lo=m+1$, which leaves the interval unchanged when $hi=lo+1$ and loops forever.
