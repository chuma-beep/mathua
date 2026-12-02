# Inverse power iteration

Inverse power iteration applies the power method to the inverse of a shifted matrix. It converges to the eigenvalue closest to the shift.

## The shift

The method computes with \((A-\sigma I)^{-1}\). Its dominant eigenvalue corresponds to the eigenvalue of \(A\) closest to \(\sigma\).

With shift zero, it finds the eigenvalue of smallest magnitude. A good shift can target a chosen eigenvalue.

If the shift equals an eigenvalue exactly, the shifted matrix is singular and the iteration needs a modified step.

## Convergence

The convergence rate depends on how much closer the target eigenvalue is to the shift than the next nearest one.

If two eigenvalues are equally close to the shift, convergence can be slow. The shift must avoid that tie.

A shift very close to the target makes the first factor large and the convergence fast.

## The power method connection

The power method on \(A\) converges to the eigenvalue of largest magnitude. Inverse power reverses the ordering through the inverse.

The two methods are the same iteration applied to different matrices. Both need a starting vector with a component in the target direction.

In practice each inverse-power step solves a linear system rather than forming an inverse.

## Theorem (inverse iteration finds the eigenvalue nearest a shift)

For a shift $\sigma$ close to an eigenvalue, inverse iteration $v_{k+1}=(A-\sigma I)^{-1}v_k$ converges to the eigenvector of the eigenvalue nearest $\sigma$, at the rate $|\lambda_{\text{near}}-\sigma|/|\lambda_{\text{next}}-\sigma|$.

## Proof

The matrix $(A-\sigma I)^{-1}$ has eigenvalues $1/(\lambda_i-\sigma)$. The dominant one is the reciprocal of the smallest $|\lambda_i-\sigma|$, so the power method applied to this matrix picks out the eigenvalue nearest the shift, and the convergence ratio is the ratio of the two smallest reciprocals, that is the stated ratio. When $\sigma=\lambda$ exactly the shifted matrix is singular and the iteration is one exact solve.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&1\\1&2\end{pmatrix}$ with shift $\sigma=0.9$, targeting $\lambda=1$.
**Step 2.** $(A-0.9I)^{-1}=1/(1.1^2-1)\begin{pmatrix}1.1&1\\1&1.1\end{pmatrix}=1/0.21\begin{pmatrix}1.1&1\\1&1.1\end{pmatrix}$.
**Step 3.** The dominant eigenvalue is $1/(1-0.9)=10$, so one step from $(1,0)$ gives $(5.238,\,4.762)$, close to $(1,1)$.

**Answer.** converges to $(1,1)/\sqrt2$ with eigenvalue $1$.

**Check.** The convergence ratio is $0.1/1.1=0.0909$, so each step gains a decimal digit.

### Common mistake

using the shift exactly at an eigenvalue without a tolerance; $(A-\sigma I)$ is then singular and the solve fails.
