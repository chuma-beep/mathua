# Jacobi splitting

Jacobi splitting solves a linear system by updating every coordinate from the previous iterate. The diagonal part is inverted while the off-diagonal part is applied explicitly.

## Splitting

Write the matrix as a diagonal part plus a remainder. The iteration applies the inverse diagonal to the right-hand side minus the remainder times the current vector.

## Updates

Every coordinate is updated simultaneously, so one sweep costs one matrix-vector product plus a diagonal solve. Old values are never overwritten during a sweep.

## Convergence

The iteration converges when the spectral radius of the iteration matrix is below one. Strict diagonal dominance is a sufficient condition.

To check your understanding, separate the diagonal, sweep the coordinates and compute the spectral radius.

Jacobi is the simplest splitting, and its convergence is governed entirely by a spectral radius.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Jacobi convergence)

Write $A=D-L-U$ with $D$ the diagonal part. The Jacobi iteration $x_{k+1}=D^{-1}\bigl(b+(L+U)x_k\bigr)$ converges for every start exactly when $\rho(D^{-1}(L+U))<1$, and then the error contracts by that factor per step.

## Proof

The iteration is $x_{k+1}=T x_k + c$ with $T=D^{-1}(L+U)$. Subtracting the fixed point $x^*$ gives $e_{k+1}=Te_k$, so $e_k=T^ke_0$. By the spectral radius formula $\|T^k\|^{1/k}\to\rho(T)$, hence $T^k\to0$ if and only if $\rho(T)<1$. Also $T$ is strictly diagonally dominant when $A$ is, since $|T_{ij}|$ sums to less than one in each row, which gives $\rho<1$.

## Worked example

For $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, start $x_0=0$.

**Step 1.** $x_1=\bigl(\tfrac14(1-0),\tfrac13(2-0)\bigr)=(0.25,\,0.6667)$.

**Step 2.** $x_2=\bigl(\tfrac14(1-0.6667),\tfrac13(2-0.25)\bigr)=(0.0833,\,0.5833)$.

**Answer.** The iterates approach $(0.0909,\,0.6364)$.

**Check.** $\rho(D^{-1}(L+U))=\sqrt{1/12}=0.2887$, so the error shrinks about $3.5$ times per step.

### Common mistake

Applying the method to a matrix that is not diagonally dominant and assuming convergence; $A=\begin{pmatrix}1&2\\2&1\end{pmatrix}$ has $\rho=2$ and diverges.
