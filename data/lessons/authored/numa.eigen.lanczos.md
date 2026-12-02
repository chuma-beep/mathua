# The Lanczos iteration

The Lanczos iteration builds a tridiagonal matrix from a symmetric operator with a three-term recurrence. Each step needs one matrix-vector product and keeps only the last two basis vectors.

## The recurrence

\(\beta_j q_{j+1}=Aq_j-\alpha_j q_j-\beta_{j-1}q_{j-1}\). Orthogonality is inherited from symmetry rather than enforced by reorthogonalisation.

## The projected problem

After \(k\) steps the eigenvalues of the \(k\times k\) tridiagonal matrix estimate the extreme eigenvalues of \(A\). The estimates improve as \(k\) grows.

## Cost

The method costs \(k\) matrix-vector products and stores three vectors. That is why it suits very large sparse problems where a factorisation is impossible.

To check your understanding, write the three-term recurrence, form the tridiagonal matrix and count matrix-vector products.

Lanczos trades a full factorisation for a sequence of cheap projections.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Lanczos tridiagonalises with a three-term recurrence)

For symmetric $A$ and starting vector $q_1$, the Lanczos recurrence $Aq_j=\beta_{j-1}q_{j-1}+\alpha_jq_j+\beta_jq_{j+1}$ produces orthonormal $q_j$ and a symmetric tridiagonal $T_k$ with $AQ_k=Q_kT_k+\beta_kq_{k+1}e_k^{\mathsf T}$; in exact arithmetic it terminates at the degree of the minimal polynomial.

## Proof

Orthogonalising $Aq_j$ against all previous vectors would cost $O(kn)$ per step, but symmetry makes $q_i^{\mathsf T}Aq_j=q_j^{\mathsf T}Aq_i=0$ for $i<j-1$, so only the two neighbours survive. Hence the three-term recurrence, and the projected matrix is tridiagonal. Termination occurs when a remainder vanishes, which means the Krylov space is invariant.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&1\\1&3\end{pmatrix}$, $q_1=(1,0)$.
**Step 2.** $Aq_1=(4,1)$, so $\alpha_1=4$ and $\beta_1=1$, with $q_2=(0,1)$.
**Step 3.** $Aq_2=(1,3)$ gives $\alpha_2=3$ and $\beta_2=0$: termination after two steps.

**Answer.** $T_2=\begin{pmatrix}4&1\\1&3\end{pmatrix}$.

**Check.** Its eigenvalues $4.618$ and $2.382$ match those of $A$, as the exact-termination case requires.

### Common mistake

ignoring the loss of orthogonality in finite precision; duplicate Ritz values then appear and the tridiagonal spectrum is polluted.
