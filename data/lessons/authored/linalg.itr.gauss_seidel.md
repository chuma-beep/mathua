# Gauss-Seidel splitting

Gauss-Seidel updates coordinates one at a time and uses each new value immediately. The triangular structure replaces the diagonal splitting of Jacobi.

## Splitting

Write the matrix as a lower triangular part plus an upper remainder. The iteration solves a triangular system at every sweep.

## Ordering

The result depends on the coordinate order, because new values enter later updates. A forward sweep and a backward sweep give different iterates.

## Convergence

Gauss-Seidel converges for symmetric positive definite matrices. Its asymptotic rate is often about twice that of Jacobi for the same problem.

To check your understanding, take the lower triangle, choose a sweep direction and use positive definiteness.

Using new values immediately is free in storage and usually halves the iteration count.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Gauss–Seidel and its rate)

Gauss–Seidel uses each new component immediately: $x_i^{(k+1)}=\frac1{a_{ii}}\bigl(b_i-\sum_{j<i}a_{ij}x_j^{(k+1)}-\sum_{j>i}a_{ij}x_j^{(k)}\bigr)$. For an SPD matrix it converges for every start, and its asymptotic rate is $\rho\bigl((D-L)^{-1}U\bigr)$.

## Proof

In matrix form $x_{k+1}=(D-L)^{-1}(Ux_k+b)$, so the iteration matrix is $T_{GS}=(D-L)^{-1}U$. When $A$ is SPD, $D-L$ is invertible and $T_{GS}$ is similar to the symmetric matrix $(D-L)^{-1/2}U(D-L)^{-1/2}$, whose eigenvalues lie in $(-1,1)$; hence $\rho<1$. For consistently ordered matrices the eigenvalues satisfy $\mu_{GS}=\mu_{J}^2$, so each sweep halves the error in the sense of the Jacobi factor.

## Worked example

Same $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $b=(1,2)$, $x_0=0$.

**Step 1.** $x_1=0.25$ from the first row.

**Step 2.** The second row uses the new $x_1$: $x_2=\tfrac13(2-0.25)=0.5833$.

**Answer.** One sweep gives $(0.25,\,0.5833)$ where Jacobi needed two.

**Check.** $T_{GS}=\begin{pmatrix}0&-0.25\\0&0.0833\end{pmatrix}$ with $\rho=0.0833$, against Jacobi's $0.2887$; the exact solution is $(0.0909,0.6364)$.

### Common mistake

Assuming Gauss–Seidel is always twice as fast. That factor holds only for consistently ordered matrices; $2\times2$ blocks give the same or worse rates.
