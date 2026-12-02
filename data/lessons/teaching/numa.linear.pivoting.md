# Partial Pivoting

**Partial pivoting:** at each stage of elimination, interchange rows so that the largest available entry in the current column becomes the pivot.

## Why the pivot size matters

Elimination divides by the pivot and multiplies by the multiplier, so a tiny pivot produces a large multiplier and magnifies any rounding error. Choosing the largest available entry in the column as the pivot keeps the multipliers at most one in absolute value, which controls the growth of error. The interchange is recorded and applied to the right-hand side as well.

## Worked: avoiding a small pivot

Suppose the diagonal entry is tiny while a lower entry is large. Without a swap the multiplier is huge and the elimination amplifies rounding error badly. Swapping the rows puts the large entry on the diagonal, the multiplier becomes small, and the same solution comes out with far less error. The swap changes nothing about the answer, only about how it is computed.

## The guarantee and its limits

Partial pivoting keeps the multipliers bounded by one, which in most practical cases keeps the error growth modest, though matrices can be constructed to defeat it. Complete pivoting, which searches the whole remaining submatrix, gives a stronger guarantee at more bookkeeping cost. A zero pivot column signals a singular matrix and needs a different treatment, such as least squares.

## Theorem (partial pivoting bounds the multipliers)

Choosing the largest-magnitude entry in the current column as the pivot guarantees $|l_{ik}|\le1$ and bounds the growth factor by $2^{n-1}$; without it a tiny pivot can produce multipliers of size $10^{20}$ and destroy the answer.

## Proof

The multiplier is the ratio of an entry to the pivot, and the pivot is the maximum modulus in that column, so the ratio is at most one. Bounding each new entry by twice the previous maximum gives the $2^{n-1}$ growth bound by induction. The backward-error bound of elimination is proportional to the growth factor, so keeping it small keeps the computed solution near an exact solution of a nearby problem.

## Worked example

**Step 1.** $A=\begin{pmatrix}10^{-20}&1\\1&1\end{pmatrix}$, no pivoting.
**Step 2.** The multiplier is $10^{20}$ and the updated $(2,2)$ entry is $1-10^{20}$, which rounds to $-10^{20}$, losing the original $1$.
**Step 3.** The computed solution is $x=(0,1)$ instead of $(-1,1)$.

**Answer.** growth factor $10^{20}$ without pivoting against $1$ with it.

**Check.** With partial pivoting the rows are swapped first, the multiplier is $10^{-20}$, and the answer is recovered to full precision.

### Common mistake

pivoting only when an entry is exactly zero; near-zero pivots are the dangerous case and they are not zero.
