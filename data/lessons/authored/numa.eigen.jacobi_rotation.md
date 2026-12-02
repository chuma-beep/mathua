# Jacobi rotations

The Jacobi method drives a symmetric matrix towards diagonal form with plane rotations. Each rotation annihilates one off-diagonal pair and leaves the spectrum unchanged.

## One rotation

The angle is chosen so the chosen off-diagonal entry becomes zero. The rotation acts on rows and columns p and q only, so the rest of the matrix is untouched.

## A sweep

A sweep applies one rotation to every off-diagonal pair, so it performs \(n(n-1)/2\) rotations. Repeated sweeps converge quadratically once the matrix is nearly diagonal.

## Guarantees

Every rotation is orthogonal, so the eigenvalues are preserved exactly in exact arithmetic. The method is slower than QR but remarkably robust.

To check your understanding, choose the rotation angle, count the pairs and preserve the spectrum.

Jacobi buys certainty with arithmetic that is easy to verify.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Jacobi rotation annihilates one off-diagonal entry)

For symmetric $A$ the rotation $J$ with $\tan2\theta=\frac{2a_{ij}}{a_{ii}-a_{jj}}$ in the $(i,j)$ plane gives $J^{\mathsf T}AJ$ with zero in positions $(i,j)$ and $(j,i)$, and repeated sweeps converge quadratically to a diagonal matrix.

## Proof

Under the rotation the $(i,j)$ entry becomes $(a_{ii}-a_{jj})\sin\theta\cos\theta+a_{ij}(\cos^2\theta-\sin^2\theta)$, which vanishes precisely when $\tan2\theta=2a_{ij}/(a_{ii}-a_{jj})$. The Frobenius norm is preserved by orthogonality, and the off-diagonal norm decreases by the square of the annihilated entry, so the process converges and the limit is diagonal with the eigenvalues on the diagonal.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$: $\tan2\theta=2/(4-3)=2$, so $2\theta=63.435^\circ$ and $\theta=31.717^\circ$.
**Step 2.** $c=0.8507$, $s=0.5257$.
**Step 3.** The new diagonal entries are $4c^2+2cs+3s^2=4.618$ and $4s^2-2cs+3c^2=2.382$.

**Answer.** $\mathrm{diag}(4.618,\,2.382)$, the eigenvalues of $A$.

**Check.** Trace $4.618+2.382=7$ and determinant $4.618\cdot2.382=11.000$, matching $A$.

### Common mistake

rotating in the wrong plane or with the wrong sign in $	an2	heta$, which doubles the off-diagonal entry instead of removing it.
