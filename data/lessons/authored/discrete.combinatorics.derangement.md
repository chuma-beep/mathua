# Derangements

## Definition

A **derangement** of \(n\) objects is a rearrangement in which no object stays where it started. Written \(!n\), it counts arrangements with no fixed point at all.

For three objects the six permutations contain two derangements, so \(!3 = 2\). For four, \(!4 = 9\), and the sequence continues \(2, 9, 44, 265, 1854\).

## The recurrence

Derangements satisfy

\[!n = (n-1)\left(!(n-1) + !(n-2)\right)\]

with \(!0 = 1\) and \(!1 = 0\). The reasoning is to follow one object, say the first: it moves to one of the other \(n-1\) positions, and then either the object it displaced takes the first position, leaving \(!(n-2)\) derangements of the rest, or it does not, leaving \(!(n-1)\).

The recurrence computes \(!n\) with integers alone, which is why it is the safe way to evaluate the count for a large \(n\).

## Inclusion and exclusion

The same number comes from counting what to exclude. From \(n!\) permutations, subtract those fixing at least one object, add back those fixing at least two, and continue: the alternating sum over subsets of fixed objects gives

\[!n = n!\sum_{k=0}^{n} \frac{(-1)^k}{k!}.\]

The two descriptions agree, and the sum shows something the recurrence hides: for \(n \ge 1\) the value of \(!n\) is the nearest whole number to \(n!/e\). That is why the ratio \(!n/n!\) tends to \(1/e \approx 0.3679\) as \(n\) grows.

## Theorem (derangement formula)

The number of permutations of $n$ objects with no fixed point is
$$D_n=n!\sum_{k=0}^{n}\frac{(-1)^k}{k!}.$$

## Proof

Let $A_i$ be the set of permutations fixing $i$. By inclusion–exclusion over the $n$ sets $A_i$,
$$D_n=\sum_{j=0}^{n}(-1)^j\binom{n}{j}(n-j)!=n!\sum_{j=0}^{n}\frac{(-1)^j}{j!},$$
because choosing $j$ indices to fix leaves $(n-j)!$ permutations of the rest, and there are $\binom{n}{j}$ ways to choose them.

## Worked example

Count the derangements of four objects.

**Step 1.** Write the alternating sum $\frac{1}{0!}-\frac{1}{1!}+\frac{1}{2!}-\frac{1}{3!}+\frac{1}{4!}$.

**Step 2.** Evaluate: $1-1+\frac12-\frac16+\frac{1}{24}=\frac{9}{24}$.

**Step 3.** Multiply by $4!=24$: $24\cdot\frac{9}{24}=9$.

**Answer.** $D_4=9$ derangements.

**Check.** Of the 24 permutations of four objects, 9 have no fixed point, 8 fix exactly one, 6 fix exactly two, 0 fix exactly three, and 1 fixes all four: $9+8+6+0+1=24$.

### Common mistake

Rounding $n!/e$ down instead of taking the nearest integer. For $n=4$, $24/e\approx8.83$; the true count is 9, and $D_4=9$ is the nearest integer, whereas truncation gives 8.
