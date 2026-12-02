# Zeckendorf representation

Zeckendorf's theorem writes every positive integer uniquely as a sum of non-consecutive Fibonacci numbers. The greedy choice of the largest Fibonacci number produces the representation.

## The theorem

Use \(F_2=1,F_3=2,\ldots\) and forbid consecutive indices. Every positive integer has exactly one such sum.

## The greedy algorithm

Take the largest Fibonacci number not exceeding the remainder, subtract it, and repeat. The gap left is always smaller than the previous Fibonacci number, so indices cannot be consecutive.

## Uniqueness

Two representations would differ at the largest index used by one and not the other. The remaining sum is then too small to reach that Fibonacci number, which is a contradiction.

To check your understanding, list the Fibonacci numbers, take the largest term and compare largest terms.

Zeckendorf representation is a numeral system with Fibonacci place values and a no-consecutive-digits rule. Its greedy algorithm is optimal because Fibonacci numbers grow fast enough.

## Theorem (Zeckendorf representation)

Every positive integer has a unique representation as a sum of Fibonacci numbers $F_2 = 1, F_3 = 2, F_4 = 3, \dots$ with no two consecutive Fibonacci numbers used.

## Proof

Existence is by the greedy algorithm: choose the largest Fibonacci number $F_k \le n$. The remainder $n - F_k$ is less than $F_{k-1}$, because $F_k + F_{k-1} = F_{k+1} > n$; repeating never selects $F_{k-1}$, so no two chosen indices are consecutive, and the remainder strictly decreases to zero. Uniqueness is by counting: the number of subsets of $\{F_2, \dots, F_k\}$ with no two consecutive indices is $F_{k+1}$, and the sums they produce are distinct and all at most $F_{k+2} - 1$. Since there are exactly $F_{k+1}$ integers in $[1, F_{k+2} - 1]$ and at most one representation each, the map is a bijection.

## Worked example

Represent $100$.

**Step 1.** Fibonacci numbers up to 100: $1, 2, 3, 5, 8, 13, 21, 34, 55, 89$.

**Step 2.** Largest is $89$; the remainder is $11$.

**Step 3.** Largest Fibonacci at most $11$ is $8$ (skipping $13$); the remainder is $3$.

**Step 4.** Largest at most $3$ is $3$; the remainder is $0$.

**Answer.** $100 = 89 + 8 + 3$.

**Check.** The indices are those of $F_{11}, F_6, F_4$, with gaps of at least two, so the representation is legal; summing gives $100$.

### Common mistake

Using $F_1 = 1$ as well as $F_2 = 1$. The two ones are the same value, and allowing both breaks uniqueness; the representation uses $F_2 = 1$ only.
