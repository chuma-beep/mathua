# Banded storage

A banded matrix has all nonzeros within a fixed distance of the diagonal. Storing only that band turns an n-by-n array into a rectangle of width p+q+1.

## The band

Lower bandwidth p and upper bandwidth q bound the offsets that can be nonzero. The band holds at most (p+q+1)n entries.

## Elimination

LU without pivoting preserves the band, so the factors fit in the same rectangle. Pivoting inside the band keeps it; pivoting outside destroys it.

## Cost

Banded elimination costs O(n p squared) when p and q are comparable. That is linear in n for a fixed band.

To check your understanding, read the bandwidths, preserve the band and count the elimination work.

The band is a promise that the matrix makes and pivoting can break.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (banded storage costs n times the bandwidth)

A matrix with lower bandwidth $p$ and upper bandwidth $q$ has at most $n(p+q+1)$ nonzeros; stored diagonally it uses exactly that many slots, and LU without pivoting preserves the bands, so the factorisation costs $O(npq)$ instead of $O(n^3)$.

## Proof

Every nonzero satisfies $|i-j|\le\max(p,q)$, so only $p+q+1$ diagonals can be nonzero and the bound follows. Elimination adds a multiple of row $i$ to later rows, which shifts entries down and right within the same band, so no fill appears outside the envelope; each of the $n$ steps then touches $O(pq)$ entries.

## Worked example

**Step 1.** $n=1000$, tridiagonal so $p=q=1$.
**Step 2.** Banded storage is $1000\cdot3=3000$ numbers against $10^6$ dense.
**Step 3.** The factorisation costs about $1000$ operations instead of $6.7\times10^8$.

**Answer.** $3000$ stored numbers and $O(n)$ work.

**Check.** The count matches: three diagonals, each of length at most $n$, and no fill since $p=q=1$.

### Common mistake

storing a banded matrix densely and then complaining about memory; the sparsity is structural and known before the numbers are read.
