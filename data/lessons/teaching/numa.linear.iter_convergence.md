# Convergence of Iterative Methods

## Iteration Matrices

A stationary iteration rewrites the system as x_new = T x_old + c. The matrix T is the iteration matrix, and its powers determine how the error changes from step to step.

The error after k steps is T^k times the initial error. Convergence therefore depends on how quickly powers of T shrink, not on the size of the right-hand side.

Jacobi and Gauss-Seidel both fit this pattern. Their iteration matrices differ, which is why one can converge while the other diverges on the same system.

## Spectral Radius

The spectral radius is the largest absolute eigenvalue of the iteration matrix. The iteration converges for every starting vector exactly when the spectral radius is strictly less than one.

A radius below one gives geometric decay, with the error multiplied by roughly the radius at each step. A radius above one amplifies the error until the computation overflows or loses all accuracy.

The number of iterations needed for a given tolerance grows as the logarithm of the tolerance divided by the logarithm of the radius. Small improvements in the radius can therefore produce large savings.

## Practical Tests

Diagonal dominance is a convenient sufficient condition. If every row has a diagonal entry larger than the sum of the off-diagonal magnitudes, Jacobi and Gauss-Seidel both converge.

For symmetric positive definite matrices, Gauss-Seidel converges even without diagonal dominance. Jacobi may fail, so the structure of the matrix matters.

When no theorem applies, the spectral radius can be estimated numerically or observed during a trial run. A radius close to one warns that convergence will be slow.

## Theorem (the convergence rate is the spectral radius)

For a stationary iteration $x_{k+1}=Tx_k+c$ with $\rho(T)<1$, the number of steps to reduce the error by a factor $\tau$ is approximately $\log\tau/\log\rho$, and the asymptotic rate is $-\log\rho$.

## Proof

The error satisfies $e_k=T^ke_0$, and for any $\varepsilon>0$ there is a norm with $\|T\|\le\rho+\varepsilon$, so $\|e_k\|\le(\rho+\varepsilon)^k\|e_0\|$. Setting that below $\tau\|e_0\|$ and solving gives $k\ge\log\tau/\log(\rho+\varepsilon)$, and letting $\varepsilon\to0$ gives the stated estimate.

## Worked example

**Step 1.** $\rho=0.5$, target reduction $10^{-6}$.
**Step 2.** Need $0.5^k\le10^{-6}$, so $k\ge\log(10^{-6})/\log(0.5)=19.93$.
**Step 3.** With $\rho=0.9$ the same target needs $131$ steps.

**Answer.** 20 steps at $\rho=0.5$, 131 at $\rho=0.9$.

**Check.** $0.5^{20}=9.54\times10^{-7}$ is just below the target, while $0.5^{19}=1.91\times10^{-6}$ is above it.

### Common mistake

using $\rho$ itself as the error after one step; the error after $k$ steps is $\rho^k$, which decays geometrically.
