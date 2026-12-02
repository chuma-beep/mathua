# Successive Over-Relaxation

## Relaxation

Successive over-relaxation updates each component using a weighted combination of the old value and the Gauss-Seidel value. The weight is called the relaxation parameter and is usually written omega.

When omega equals one the method is exactly Gauss-Seidel. Values above one extrapolate in the direction of the update, while values below one damp the step.

The point of extrapolation is speed. A well-chosen omega can cut the number of iterations substantially, especially for the large sparse systems that arise from discretized differential equations.

## Choosing Omega

For a tridiagonal matrix there is a classical formula for the optimal parameter. It depends only on the spectral radius of the Jacobi iteration matrix.

The formula gives a value between one and two when the Jacobi radius is below one. As the radius approaches one, the optimal omega approaches two and the gain over Gauss-Seidel grows.

In practice the spectral radius is not known exactly. It is estimated during the iteration, or a small set of candidate values is tried and the fastest is kept.

## Convergence

The method converges for symmetric positive definite matrices whenever omega lies strictly between zero and two. Outside that interval the iteration generally diverges, even for very well-conditioned problems.

The convergence rate is governed by the spectral radius of the iteration matrix. Minimizing that radius is exactly what the optimal parameter does.

Over-relaxation is cheap to add to an existing Gauss-Seidel code. It requires no extra matrix storage and only a few extra multiplications per component.

## Theorem (SOR converges exactly for relaxation in (0,2))

The SOR sweep with parameter $\omega$ has iteration matrix $(D-\omega L)^{-1}\bigl((1-\omega)D+\omega U\bigr)$; for SPD $A$ it converges for every start exactly when $0<\omega<2$, and for consistently ordered matrices the optimal value is $\omega_{\text{opt}}=2/(1+\sqrt{1-\rho_J^2})$.

## Proof

For SPD $A$ the eigenvalues satisfy $|\lambda|^2=1-\omega(2-\omega)\mu$ with $\mu\in(0,2]$ an eigenvalue of $D^{-1}A$. When $0<\omega<2$ the factor $\omega(2-\omega)$ is positive, so $|\lambda|<1$ unless $\mu=2$ and $\omega=1$ exactly; outside that window the factor is negative or zero and some eigenvalue exceeds one. The optimal $\omega$ minimises the maximum of $|\lambda|$, which for consistently ordered matrices reduces to the stated formula.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $\rho_J=0.28868$.
**Step 2.** $\omega_{\text{opt}}=2/(1+\sqrt{1-0.08333})=2/(1+0.95743)=1.02175$.
**Step 3.** At the optimum the spectral radius is $\omega_{\text{opt}}-1=0.02175$, against $0.08333$ for Gauss-Seidel.

**Answer.** $\omega_{\text{opt}}=1.0218$ giving spectral radius $0.0218$.

**Check.** At $\omega=1$ the radius is $0.08333$, and at $\omega=2.1$ the factor $\omega(2-\omega)$ turns negative and an eigenvalue exceeds one, so the iteration diverges.

### Common mistake

choosing $\omega$ above 2 for speed; the iteration then diverges for every matrix.
