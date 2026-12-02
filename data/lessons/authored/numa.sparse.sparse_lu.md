# Sparse LU factorisation

Sparse LU computes \(PAQ=LU\) while keeping the factors as sparse as the ordering allows. The symbolic phase predicts the pattern and the numeric phase fills in the values.

## Two phases

Symbolic factorisation computes the elimination tree and the nonzero pattern. Numeric factorisation then computes values without any further pattern search.

## Pivoting

Threshold partial pivoting keeps the multipliers bounded while limiting the departure from the chosen order. Stability and sparsity pull in opposite directions.

## Cost

The work is proportional to the number of nonzeros in \(L\) and \(U\), not to \(n^{3}\). For a banded matrix it is proportional to \(n\) times the bandwidth squared.

To check your understanding, build the elimination tree, bound the multipliers and count the factor nonzeros.

A sparse factorisation is planned before it is computed.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sparse LU factors a permuted matrix with controlled fill)

Sparse LU computes $P_1AP_2=LU$ with row and column permutations chosen for numerical stability and fill reduction; the cost is $O(\mathrm{nnz}(L+U))$ plus the fill, and the factors are stored in the same compressed formats.

## Proof

Applying the symbolic factorisation first determines the nonzero pattern of $L$ and $U$ from the graph alone, so memory can be allocated exactly; the numeric phase then computes values for that pattern. Row pivoting for stability and column ordering for fill interact, which is why practical codes use a threshold partial pivoting rule that accepts a pivot if it is large enough relative to the column maximum.

## Worked example

**Step 1.** Factor a tridiagonal $1000\times1000$ matrix: $L$ and $U$ are bidiagonal, with $2n$ nonzeros each.
**Step 2.** No fill appears, so the factors hold 4000 numbers against 3000 in $A$.
**Step 3.** A general sparse matrix with average degree 10 and $10^4$ unknowns can produce factors with $10^6$ nonzeros.

**Answer.** tridiagonal: $2n$ nonzeros in each factor, no fill; general sparse: fill can multiply the count by 100.

**Check.** The tridiagonal case matches the banded analysis: $p=q=1$ admits no fill in the envelope.

### Common mistake

allocating storage for $A$ and using it for the factors; the factors need their own symbolic pattern and usually more space.
