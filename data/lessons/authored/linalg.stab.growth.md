# Growth factors

The growth factor of Gaussian elimination is the largest multiplier ratio produced during the factorisation. It controls the size of the backward error.

## Definition

At each elimination step compare the largest entry of the remaining submatrix with the largest entry of the original matrix. The maximum ratio is the growth factor.

## Bound

Without pivoting the growth factor can be as large as two to the n minus one. Partial pivoting keeps multipliers bounded but does not bound growth in theory.

## Practice

Large growth is rare for random matrices but can be constructed. The bound is worst case, not a typical estimate.

To check your understanding, track the submatrix maximum, raise two to n minus one and sample random matrices.

Growth measures how much elimination amplifies the entries, and pivoting is the usual control.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (growth factors in elimination)

Gaussian elimination without pivoting on $A$ produces upper triangular $U$ with multipliers bounded by one only if pivoting is used; the growth factor is $\rho=\max_{i,j,k}|a_{ij}^{(k)}|/\max_{i,j}|a_{ij}|$, and $\|\delta A\|\le c\,\rho\,n\,\varepsilon\,\|A\|$ with a modest constant $c$.

## Proof

Each elimination step subtracts a multiple of a row, and rounding introduces a relative error $\varepsilon$ in each entry; the errors accumulate through the factors $L$ and $U$, and the total is proportional to the largest entry that appears during the process, that is $\rho$. Partial pivoting keeps every multiplier at most one in modulus, which bounds $\rho\le2^{n-1}$ in the worst case.

## Worked example

$A=\begin{pmatrix}10^{-20}&1\\1&1\end{pmatrix}$ without pivoting.

**Step 1.** The multiplier is $10^{20}$, and the second row becomes $(0,\,1-10^{20})$.

**Step 2.** In floating point the $1$ is lost, so the computed second pivot is $-10^{20}$ and the solve returns $x_2=1$, $x_1=0$.

**Answer.** Growth $\rho=10^{20}$; the true solution is $x\approx(-1,1)$.

**Check.** With partial pivoting the multiplier is $10^{-20}$ and the same matrix gives the correct answer to full precision.

### Common mistake

Assuming the bound with $\rho$ is a guarantee of accuracy; a large growth factor only shows the bound is pessimistic or the algorithm unstable, and pivoting is what keeps $\rho$ small.
