# The Jacobi Method

**Jacobi method:** solve each equation of a linear system for its own unknown using values from the previous sweep, and repeat until the values settle down.

## Iterating instead of eliminating

Instead of eliminating unknowns directly, the Jacobi method solves the first equation for the first unknown, the second for the second, and so on, using only values from the previous sweep. Each sweep produces a new vector from the old one. When the values stop changing the system is solved.

## Worked: one sweep step

For the equation four x plus y equals nine, with the previous value of y equal to one, the new x is nine minus one, all over four, which is two. The other equations are treated the same way to complete the sweep. The new values are not used until the next sweep begins, which is what distinguishes Jacobi from Gauss-Seidel.

## Convergence and its condition

The Jacobi iteration converges when the matrix is strictly diagonally dominant, meaning each diagonal entry is larger in absolute value than the sum of the others in its row. A diagonally dominant matrix also has a unique solution, so the method is safe in that case. For general matrices the iteration can diverge, which is why diagonal dominance is the usual test.

## Theorem (Jacobi iteration converges when the spectral radius is below one)

With $A=D-L-U$, the Jacobi iteration $x_{k+1}=D^{-1}(b+(L+U)x_k)$ converges for every start exactly when $\rho(D^{-1}(L+U))<1$, and then the error contracts by that factor per step.

## Proof

The iteration is $x_{k+1}=Tx_k+c$ with $T=D^{-1}(L+U)$, so the error satisfies $e_{k+1}=Te_k$ and $e_k=T^ke_0$. Gelfand's formula gives $\|T^k\|^{1/k}\to\rho(T)$, so $T^k\to0$ exactly when $\rho<1$. Strict diagonal dominance makes every row sum of $|T|$ less than one, which forces $\rho<1$.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, $x_0=0$.
**Step 2.** $x_1=(0.25,\,0.66667)$; $x_2=(0.08333,\,0.58333)$.
**Step 3.** The fixed point is $(0.09091,\,0.63636)$, approached with ratio about $0.2887$.

**Answer.** $x_2=(0.08333,\,0.58333)$ against the exact $(0.09091,\,0.63636)$.

**Check.** $\rho=\sqrt{1/12}=0.28868$, so the error falls by a factor of $3.46$ per step, matching the observed decrease.

### Common mistake

running Jacobi on a matrix that is not diagonally dominant; $A=\begin{pmatrix}1&2\\2&1\end{pmatrix}$ has $\rho=2$ and diverges.
