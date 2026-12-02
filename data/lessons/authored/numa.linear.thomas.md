# The Thomas algorithm

The Thomas algorithm solves a tridiagonal system in linear time by eliminating the lower diagonal and then substituting backward.

## Tridiagonal structure

Each equation involves only its own variable and its immediate neighbours. The matrix has one main diagonal and two off-diagonals.

Storing only these three diagonals avoids the cost of a full matrix.

The first and last equations have only one neighbour, so their off-diagonal entries are zero.

## Forward elimination

Eliminate the lower diagonal from top to bottom. Each step updates the main diagonal and the right-hand side.

The updated coefficients are sometimes called the modified pivots. They must remain nonzero for the algorithm to continue.

The work per row is constant, so the sweep is linear in the number of unknowns.

## Back substitution

After the forward sweep, the system is upper bidiagonal. Solve from the last equation upward.

The total work is linear in the number of unknowns, which is why the algorithm is preferred over general elimination for tridiagonal systems.

A diagonal pivot can be small even when the matrix is nonsingular, so pivoting may still be needed for stability.

## Theorem (the Thomas algorithm solves tridiagonal systems in linear time)

For a tridiagonal system with sub-, main and super-diagonals $a_i,b_i,c_i$, forward elimination computes $c_i'=c_i/(b_i-a_ic'_{i-1})$ and $d_i'=(d_i-a_id'_{i-1})/(b_i-a_ic'_{i-1})$, then back substitution gives $x_i=d_i'-c_i'x_{i+1}$, all in $O(n)$ work.

## Proof

The recurrence is exactly one step of Gaussian elimination specialised to three diagonals: eliminating $x_{i-1}$ from row $i$ touches only entries $i$ and $i+1$, so the fill-in stays inside the band and each row costs a constant number of operations. The divisor $b_i-a_ic'_{i-1}$ is the $i$-th pivot, nonzero when the matrix is strictly diagonally dominant.

## Worked example

**Step 1.** Solve $2x_1-x_2=1$, $-x_1+2x_2-x_3=0$, $-x_2+2x_3=1$.
**Step 2.** Eliminate: row 2 becomes $1.5x_2-x_3=0.5$, row 3 becomes $1.3333x_3=1.3333$.
**Step 3.** Back substitute: $x_3=1$, $x_2=(0.5+1)/1.5=1$, $x_1=(1+1)/2=1$.

**Answer.** $x=(1,1,1)$.

**Check.** $2-1=1$, $-1+2-1=0$, $-1+2=1$, all satisfied.

### Common mistake

applying the recurrence when the matrix is not diagonally dominant, where a zero pivot can appear and the algorithm divides by zero.
