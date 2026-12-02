# Matrix completion

Matrix completion fills the missing entries of a low-rank matrix from a few observations. The nuclear norm is the convex stand-in for rank.

## Observed entries

Only some positions are known, and the model must reproduce each of them. The remaining positions are free apart from the structural penalty.

## The nuclear-norm proxy

The nuclear norm is the sum of the singular values, which is the tightest convex lower bound on rank. Penalising it pushes the solution towards few nonzero singular values.

## Recovery conditions

Recovery needs the observations to be spread across the matrix and the rank to be small. When both hold, the nuclear-norm solution equals the true low-rank matrix.

To check your understanding, count the known positions, take absolute values of the diagonal and count the nonzero singular values.

The observed entries are equality constraints and the nuclear norm is the objective. The solution is the simplest low-rank matrix that agrees with what was seen.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

A rank-one \(2 \times 2\) matrix has observed entries \(M_{11} = 2\), \(M_{12} = 4\), \(M_{22} = 8\). Recover \(M_{21}\).

**Step 1.** A rank-one matrix has the form \(M = uv^\top\), so every \(2 \times 2\) minor vanishes: \(M_{11}M_{22} - M_{12}M_{21} = 0\).

**Step 2.** Substitute: \(2 \cdot 8 - 4 \cdot M_{21} = 0\), hence \(M_{21} = 4\).

**Step 3.** Check the factorisation: \(u = (1,2)\), \(v = (2,4)\) gives \(uv^\top = \begin{pmatrix} 2 & 4 \\ 4 & 8\end{pmatrix}\).

**Answer.** \(M_{21} = 4\), so \(M = \begin{pmatrix}2&4\\4&8\end{pmatrix}\).

**Check.** Both rows are multiples of each other, \(\det M = 16 - 16 = 0\), and the observed entries are reproduced.

## Derivation

Minimising the rank over the affine set of matrices matching the observations is NP-hard. The nuclear norm \(\|M\|_* = \sum_i \sigma_i(M)\) is the convex envelope of the rank on the unit spectral-norm ball, so the convex surrogate is
\[
\min\ \|M\|_* \quad \text{s.t.}\quad M_{ij} = M^{\text{obs}}_{ij}\ \text{for observed } (i,j).
\]
It is a semidefinite program through the factorisation
\[
\|M\|_* = \min\{\tfrac12(\operatorname{tr}W_1 + \operatorname{tr}W_2) : \begin{pmatrix} W_1 & M \\ M^\top & W_2\end{pmatrix} \succeq 0\}.
\]
For a rank-one truth, exact recovery needs the observations to be spread out: with too few entries per row and column, a whole row or column can be set to zero while still matching the data, and the minimum-nuclear-norm solution is then the zero matrix.

### Common mistake

Filling the gaps by averaging the observed entries. That produces a low-rank-looking matrix but not the minimum-nuclear-norm one, and it can assign values outside the range justified by the observations.
