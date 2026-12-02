# Over-relaxation parameters

Successive over-relaxation extrapolates the Gauss-Seidel correction by a parameter omega. A good omega can cut the iteration count substantially.

## Parameter

The update is a convex combination of the old value and the Gauss-Seidel value when omega lies between zero and one. Values above one extrapolate beyond the correction.

## Optimal value

For consistently ordered matrices the optimal omega is two divided by one plus the square root of one minus the Jacobi spectral radius squared.

## Range

Convergence requires omega strictly between zero and two. Outside that interval the iteration diverges even for well-conditioned systems.

To check your understanding, form the combination, use the spectral radius and bound omega.

SOR is Gauss-Seidel with a tunable extrapolation, and the tuning is a one-dimensional optimisation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (SOR and the relaxation window)

The successive over-relaxation sweep $x_i^{(k+1)}=(1-\omega)x_i^{(k)}+\frac{\omega}{a_{ii}}\bigl(b_i-\sum_{j<i}a_{ij}x_j^{(k+1)}-\sum_{j>i}a_{ij}x_j^{(k)}\bigr)$ converges for all starts when $0<\omega<2$ and $A$ is SPD; for $\omega=1$ it is Gauss–Seidel, and the optimal $\omega$ lies in $(1,2)$ for the model problems.

## Proof

With $A=D-L-U$, the sweep is $x_{k+1}=T_\omega x_k+c$ where $T_\omega=(D-\omega L)^{-1}\bigl((1-\omega)D+\omega U\bigr)$. For SPD $A$ the matrix $T_\omega$ is similar to a symmetric matrix when written in the $A$-inner product, and its eigenvalues $\lambda$ satisfy $|\lambda|^2=1-\omega(2-\omega)\mu$ with $\mu\in(0,2]$ the eigenvalues of $D^{-1}A$. Hence $|\lambda|<1$ exactly when $0<\omega<2$.

## Worked example

$A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, $x_0=0$, $\omega=1.2$.

**Step 1.** $x_1=1.2\cdot\tfrac14(1)=0.3$.

**Step 2.** $x_2=1.2\cdot\tfrac13(2-0.3)+(-0.2)(0)=0.68$.

**Answer.** One sweep gives $(0.3,\,0.68)$, closer to $(0.0909,0.6364)$ than Gauss–Seidel in the second component and further in the first.

**Check.** $\omega=1.2$ is inside $(0,2)$ so convergence holds; the optimal value for this matrix is $\omega\approx1.07$, and $\omega=2.1$ diverges.

### Common mistake

Choosing $\omega\ge2$ for speed. Beyond 2 the spectral radius exceeds one and the iteration diverges regardless of the matrix.
