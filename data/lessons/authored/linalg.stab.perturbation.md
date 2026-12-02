# Perturbation theory

Perturbation theory describes how eigenvalues and eigenvectors move when a matrix is perturbed. Eigenvalues are stable for normal matrices and can be far more sensitive otherwise.

## Eigenvalues

A perturbation of norm delta moves each eigenvalue by at most delta when the matrix is normal. For non-normal matrices the bound involves the condition of the eigenvector basis.

## Eigenvectors

Eigenvector sensitivity is governed by the gap between eigenvalues. A small gap makes the direction turn quickly.

## Pseudospectra

For non-normal matrices the pseudospectrum can be much larger than the union of epsilon discs around eigenvalues. It is the right tool for transient behaviour.

To check your understanding, bound by delta, measure the spectral gap and compare with discs.

Eigenvalue perturbation is bounded by the perturbation for normal matrices and by eigenvector conditioning otherwise.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (perturbation of eigenvalues)

For any eigenvalue $\lambda$ of $A$ and any matrix norm, $\mathrm{dist}\bigl(\lambda,\sigma(A+\delta A)\bigr)\le\kappa(V)\|\delta A\|$ when $A=V\Lambda V^{-1}$ is diagonalisable; for symmetric $A$ the sharper Weyl bound holds: $|\lambda_i(A+\delta A)-\lambda_i(A)|\le\|\delta A\|_2$.

## Proof

Write $A+\delta A=V(\Lambda+V^{-1}\delta A\,V)V^{-1}$, so the perturbed matrix is similar to $\Lambda+E$ with $\|E\|\le\kappa(V)\|\delta A\|$. By Gershgorin, every eigenvalue of $\Lambda+E$ lies within $\|E\|$ of some diagonal entry, which is an eigenvalue of $A$. For symmetric matrices $V$ is orthogonal, $\kappa=1$, and Weyl's inequality gives the stated order-preserving bound.

## Worked example

$A=\begin{pmatrix}1&0\\0&2\end{pmatrix}$ and $\delta A=\begin{pmatrix}0&\varepsilon\\0&0\end{pmatrix}$.

**Step 1.** The eigenvalues of $A+\delta A$ solve $(\lambda-1)(\lambda-2)=0$, so they remain $1$ and $2$ for this triangular perturbation.

**Step 2.** With $\delta A=\begin{pmatrix}0&\varepsilon\\ \varepsilon&0\end{pmatrix}$ instead, the eigenvalues move to $1.5\pm\sqrt{0.25+\varepsilon^2}$, a shift of about $2\varepsilon^2$ for small $\varepsilon$.

**Answer.** Symmetric perturbations move eigenvalues by at most $\|\delta A\|_2=\varepsilon$.

**Check.** At $\varepsilon=0.1$, the symmetric perturbed eigenvalues are $1.4000$ and $1.6000$, within $0.1$ of $1$ and $2$.

### Common mistake

Applying the $\kappa(V)$ bound to a defective matrix where $V$ is ill-conditioned and the true shift is like $\varepsilon^{1/m}$ for a Jordan block of size $m$.
