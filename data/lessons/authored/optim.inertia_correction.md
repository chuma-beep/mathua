# Inertia correction

A trust-region step needs the reduced Hessian to be positive definite. Inertia correction shifts the Hessian until the KKT factorisation reports the right number of negative eigenvalues.

## The inertia test

A symmetric factorisation yields the number of positive, negative and zero eigenvalues of the shifted matrix. The step is a descent step only when the reduced Hessian has the expected inertia.

## The shift

If the inertia is wrong the primal block is shifted by a positive multiple of the identity and the factorisation is repeated. The shift is increased until the inertia matches, so the step approaches a gradient direction in the worst case.

## The trade

A large shift produces a short, safe step and slow progress. An adaptive update that increases the shift on failure and decreases it on success keeps the method close to a pure Newton step when the problem allows it.

To check your understanding, factor the KKT matrix, add a multiple of identity and shorten the step.

Inertia correction is the mechanism that keeps a constrained Newton method moving when the local model is not convex.

## Worked example

The equality-constrained QP with \(H = \begin{pmatrix}1&0\\0&-1\end{pmatrix}\) and \(A = (1,1)\) has an indefinite Hessian, so the KKT matrix is not the right one for a minimisation.

**Step 1.** The KKT matrix is
\[
K = \begin{pmatrix} 1 & 0 & 1 \\ 0 & -1 & 1 \\ 1 & 1 & 0\end{pmatrix}.
\]
Its inertia is not \((2,1,0)\): the negative direction in \(H\) is not removed by the constraint.

**Step 2.** Add a regularisation \(\delta I\) to the Hessian block with \(\delta = 2\), giving \(H + 2I = \operatorname{diag}(3,1)\).

**Step 3.** The new KKT matrix has inertia \((2,1,0)\): two positive and one negative eigenvalue, matching the required signature for \(n = 2\), \(m = 1\).

**Step 4.** The regularised system is solved, yielding a descent direction for the modified problem.

**Answer.** With \(\delta = 2\) the inertia is correct and the system can be used inside an interior-point iteration.

**Check.** An LDL factorisation of the regularised matrix produces two positive and one negative pivot, which is the inertia test a solver performs in practice.

## Derivation

A symmetric indefinite factorisation exists for every nonsingular symmetric matrix, but the multipliers of an interior-point method require the KKT matrix to have inertia \((n, m, 0)\): \(n\) positive and \(m\) negative eigenvalues. If the reduced Hessian is not positive definite on the constraint null space, the direction is not a descent direction. Adding \(\delta I\) to the Hessian shifts the eigenvalues up by \(\delta\), and \(\delta\) is increased until the factorisation reports the required inertia. The correction changes the subproblem, so the step is a regularised Newton step, not the exact one; the outer algorithm compensates by reducing \(\delta\) as it approaches the solution.

### Common mistake

Using a fixed small \(\delta\) and trusting the factorisation. If \(\delta\) is too small the inertia test fails and the direction may not be a descent direction; the correction must be driven by the observed inertia, not chosen once.
