# Series and Partial Sums

**Series:** the formal sum of the terms of a sequence; it converges when its sequence of partial sums converges, and its sum is the limit of those partial sums.

## Partial sums

A series is not added all at once; it is studied through its partial sums. The N-th partial sum adds the first N terms, and the series is said to converge when the sequence of partial sums converges. The sum of the series is that limit, and it can differ from any finite partial sum. A series with nonnegative terms always has an increasing sequence of partial sums, so it converges exactly when those partial sums are bounded above, by the monotone convergence theorem.

## Worked: the geometric series

For the geometric series with first term one and ratio r, the partial sum differs from one over one minus r by a remainder that is r to the N over one minus r. When the size of r is less than one, that remainder tends to zero, so the series converges to one over one minus r. When the size of r is at least one the remainder does not tend to zero and the series diverges. The single condition on the size of the ratio decides the whole family.

## The divergence test

If a series converges, its terms must tend to zero, because the term is the difference of two consecutive partial sums and both partial sums approach the same limit. The contrapositive is the divergence test: if the terms do not tend to zero, the series diverges. The test is one-way, and the harmonic series shows why: its terms tend to zero yet the series diverges, since its partial sums can be grouped to exceed any fixed bound. A passed divergence test therefore proves nothing.

## Theorem (The terms of a convergent series tend to zero)

If $\sum_{n=1}^{\infty} a_n$ converges then $a_n \to 0$.

## Proof

Let $S_n = a_1 + \cdots + a_n$ and $S = \lim S_n$. Then $a_n = S_n - S_{n-1}$ for $n \ge 2$, and both $S_n$ and $S_{n-1}$ tend to $S$, so $a_n \to S - S = 0$.

## Worked example

Sum the geometric series $\sum_{n=0}^{\infty} 2^{-n}$.

**Step 1.** The partial sum is $S_n = \sum_{k=0}^{n} 2^{-k} = 2 - 2^{-n}$.

**Step 2.** Since $2^{-n} \to 0$, $S_n \to 2$.

**Step 3.** The terms $2^{-n} \to 0$, so the necessary condition is satisfied.

**Answer.** $\sum_{n=0}^{\infty} 2^{-n} = 2$.

**Check.** $S_{10} = 1.999023\ldots$, and the remainder after $n$ terms is exactly $2^{-n}$.

### Counterexample

The converse is false, and the harmonic series is the standard witness: $1/n \to 0$ but $\sum 1/n$ diverges. Grouping terms in blocks of length $2^k$ gives partial sums exceeding $1 + k/2$, which is unbounded. So the vanishing of the terms is necessary and not sufficient, and no convergence test can rest on it alone.
