# Deflation

Deflation removes an eigenpair that has already been found so the iteration can target the next one. Each deflation lowers the effective dimension by one.

## Symmetric deflation

For symmetric \(A\), replacing \(A\) by \(A-\lambda vv^{T}\) leaves every other eigenpair untouched when \(v\) is a unit eigenvector. The found eigenvalue becomes zero.

## Nonsymmetric deflation

A nonsymmetric matrix can be deflated by a rank-one modification that keeps the remaining spectrum. The construction needs both left and right eigenvectors.

## Use in practice

Subspace iteration deflates a whole block at once. The cost of each deflation is one rank-one update, which is cheap compared with another full solve.

To check your understanding, subtract the rank-one term, use left and right vectors and deflate a block.

Deflation lets one solve produce a sequence of eigenpairs instead of a single one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (deflation removes a known eigenpair)

Given an eigenpair $(\lambda_1,v_1)$ of $A$, Wielandt deflation forms $A_1=A-\lambda_1v_1w^{\mathsf T}/(w^{\mathsf T}v_1)$ with $w$ chosen so that $w^{\mathsf T}v_1\neq0$; then $A_1$ has the same eigenvalues except that $\lambda_1$ becomes 0, and the remaining eigenvectors are preserved.

## Proof

Apply $A_1$ to $v_1$: $Av_1-\lambda_1v_1(w^{\mathsf T}v_1)/(w^{\mathsf T}v_1)=\lambda_1v_1-\lambda_1v_1=0$, so $v_1$ is now an eigenvector with eigenvalue 0. On any other eigenvector $v_j$ orthogonal to $w$, the rank-one term vanishes and $A_1v_j=\lambda_jv_j$. The spectrum is therefore the original with $\lambda_1$ replaced by 0, and further iterations can find $\lambda_2$ without rediscovering $\lambda_1$.

## Worked example

**Step 1.** $A=\begin{pmatrix}2&1\\1&2\end{pmatrix}$, $\lambda_1=3$, $v_1=(1,1)$, choose $w=(2,0)$.
**Step 2.** $w^{\mathsf T}v_1=2$, so the rank-one term is $\frac32\begin{pmatrix}1\\1\end{pmatrix}(2,0)=\begin{pmatrix}3&0\\3&0\end{pmatrix}$.
**Step 3.** $A_1=A-\begin{pmatrix}3&0\\3&0\end{pmatrix}=\begin{pmatrix}-1&1\\-2&2\end{pmatrix}$, with eigenvalues 0 and 1.

**Answer.** $A_1=\begin{pmatrix}-1&1\\-2&2\end{pmatrix}$ with eigenvalues 0 and 1.

**Check.** $A_1(1,1)=(0,0)$ and $A_1(1,2)=(1,2)$, so $v_1$ is killed and the second eigenvector survives untouched.

### Common mistake

using $w=v_1$ without checking orthogonality to the other eigenvectors, which perturbs the eigenvalues that should have been preserved.
