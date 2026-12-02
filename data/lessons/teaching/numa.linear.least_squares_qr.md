# Least Squares by QR

**Least squares by QR:** factor the design matrix into an orthogonal and an upper-triangular factor, then solve a triangular system, avoiding the squaring of the condition number.

## An orthogonal route to the fit

The normal equations solve least squares but square the condition number of the design matrix, so they lose accuracy on ill-conditioned problems. Factoring the matrix into an orthogonal factor and an upper-triangular factor lets the orthogonal part be dropped, leaving a triangular system of the same size. Orthogonal transformations preserve lengths, so they do not amplify rounding error.

## Worked: the triangular system

After the factorization the least-squares problem reduces to an upper-triangular system in the coefficients. Solving it by back-substitution gives the same fit the normal equations describe, but computed without ever forming the product of the matrix with its transpose. The residual is read from the discarded part of the transformed right-hand side.

## Why it is preferred

QR is the recommended method whenever the design matrix might be ill conditioned, because it avoids the factor-of-two loss in the condition number that the normal equations introduce. Householder reflections do the zeroing stably, and pivoting can be added to handle rank deficiency by dropping the insignificant columns. The extra cost over the normal equations is modest.

## Theorem (the QR route avoids squaring the condition number)

For full-column-rank $A=QR$, the least-squares solution solves $Rc=Q^{\mathsf T}y$, and since $\kappa(R)=\kappa(A)$ the accuracy is governed by $\kappa(A)$ rather than $\kappa(A)^2$.

## Proof

Minimising $\|Ac-y\|=\|QRc-y\|$ and multiplying by the orthogonal $Q^{\mathsf T}$ preserves the norm, giving $\|Rc-Q^{\mathsf T}y\|^2+\|(I-QQ^{\mathsf T})y\|^2$. The second term does not involve $c$, so the minimum is at the triangular solve $Rc=Q^{\mathsf T}y$; the singular values of $R$ equal those of $A$ because $Q$ is orthogonal.

## Worked example

**Step 1.** Data $(0,1),(1,2),(2,4)$ with design matrix $A=\begin{pmatrix}1&0\\1&1\\1&2\end{pmatrix}$.
**Step 2.** $Q$ has columns $(0.5774,0.5774,0.5774)$ and $(-0.7071,0,0.7071)$, and $Q^{\mathsf T}y=(4.0415,\,2.1213)$.
**Step 3.** $R=\begin{pmatrix}1.7321&1.7321\\0&1.4142\end{pmatrix}$, so $c_2=2.1213/1.4142=1.5$ and $c_1=(4.0415-1.7321\cdot1.5)/1.7321=0.8333$.

**Answer.** $y=0.83333+1.5x$, identical to the normal-equation fit.

**Check.** The residuals $-0.16667$, $0.33333$, $-0.16667$ are orthogonal to both columns of $A$, as least squares requires.

### Common mistake

forming $Q$ by classical Gram-Schmidt on nearly dependent columns; the modified version or a Householder reflector is needed for stability.
