# Double series

A double series sums a rectangular array of terms. It can be summed by rows, by columns or over finite grids.

## Finite rectangular sum

For a finite grid, the double sum is the sum of every entry. If the entries are i plus j, the row sums form an arithmetic progression. The total is the sum of those row sums.

## Convergence by rows

For a nonnegative array, summing each row and then summing the row totals gives the same result as summing columns first. This is Tonelli's theorem in the finite case. The order of summation does not matter.

## Absolute convergence

Absolute convergence replaces each term by its absolute value. A finite grid is always absolutely summable. The absolute sum is the ordinary sum when every term is nonnegative.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Fubini for absolutely convergent double series)

Let $(a_{mn})$ be a double sequence with $\sum_{m,n} |a_{mn}| < \infty$. Then $\sum_m \sum_n a_{mn} = \sum_n \sum_m a_{mn}$, both iterated sums converge absolutely, and both equal the sum over any enumeration of $\mathbb{N}^2$.

## Proof

Let $S$ be the supremum of $\sum_{(m,n) \in F} |a_{mn}|$ over finite $F$, which is finite by hypothesis. For each $m$ the row $\sum_n |a_{mn}|$ is at most $S$, so each inner sum converges absolutely, and $\sum_m \sum_n |a_{mn}| \le S$ by monotone convergence over finite sets of rows. The same bound holds with the roles of $m$ and $n$ exchanged. Given $\varepsilon > 0$ choose a finite rectangle $F$ with $\sum_{(m,n)\notin F}|a_{mn}| < \varepsilon$; outside $F$ both iterated sums are within $\varepsilon$ of the total, so the two iterated sums agree.

## Worked example

Evaluate $\sum_{m \ge 0}\sum_{n \ge 0} 2^{-(m+n)}$.

**Step 1.** The double sum is absolutely convergent since all terms are positive and $\sum_{m,n} 2^{-(m+n)} = \left(\sum 2^{-m}\right)^2 = 4$.

**Step 2.** The inner sum is $\sum_n 2^{-(m+n)} = 2^{-m} \cdot 2$.

**Step 3.** The outer sum is $2 \sum_m 2^{-m} = 4$.

**Answer.** Both iterated sums equal $4$.

**Check.** The sum over the triangle $m + n \le 5$ is $\sum_{k=0}^{5}(k+1)2^{-k} = 3.875$, approaching $4$ as more terms are added.

### Counterexample

Without absolute convergence the order matters. Take $a_{mn} = 1$ if $m = n$, $-1$ if $m = n+1$, and $0$ otherwise. Summing by rows, each row sums to zero, so the row-first iterated sum is $0$; summing by columns, the first column is $1$ and every other column is $0$, so the column-first sum is $1$. Neither iterated sum is absolutely convergent, and the two disagree by exactly the mass that escapes along the diagonal boundary.
