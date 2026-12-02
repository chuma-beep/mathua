# Pivoting strategies

Pivoting reorders rows or columns during elimination to keep multipliers small. Partial pivoting is the default compromise between stability and cost.

## Partial

At each column choose the largest available entry in that column as the pivot. This guarantees multipliers no larger than one in magnitude.

## Complete

Complete pivoting searches the whole remaining submatrix. It gives stronger stability at the cost of more comparisons.

## Permutations

Row interchanges are recorded as a permutation matrix. The factorisation becomes P A equals L U, and the permutation is applied when solving.

To check your understanding, scan the column, scan the submatrix and record the swaps.

Pivoting is a search for a small multiplier, and the search scope is the design choice.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (partial pivoting keeps multipliers bounded)

Choosing at step $k$ the row with the largest absolute entry in the current column and swapping it into place guarantees all multipliers satisfy $|l_{ik}|\le1$, which bounds the growth factor by $2^{n-1}$ and makes the elimination backward stable in practice.

## Proof

The multiplier is the ratio of the entry below the pivot to the pivot, and the pivot is the largest modulus in its column at that moment, so each ratio has modulus at most one. Since each new entry is a difference of two entries each at most twice the previous maximum in modulus, the maximum can at most double per step, giving $\rho\le2^{n-1}$.

## Worked example

$A=\begin{pmatrix}10^{-20}&1\\1&1\end{pmatrix}$.

**Step 1.** Column 1 has entries $10^{-20}$ and $1$; the pivot becomes $1$ after the swap.

**Step 2.** The multiplier is $10^{-20}$, and the second row becomes $(0,\,1-10^{-20})$, which rounds to $(0,1)$.

**Answer.** Solution $x=(-1,1)$ to full precision, against $x=(0,1)$ without pivoting.

**Check.** $\rho=1$ here, far below the worst-case $2^{n-1}=2$.

### Common mistake

Using partial pivoting as a cure for conditioning. It controls growth, not $\kappa(A)$; an ill-conditioned system stays ill-conditioned after pivoting.
