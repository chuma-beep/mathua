# Componentwise stability

Componentwise analysis bounds each entry of the error separately. It is sharper than a norm bound when the data have widely different scales.

## Perturbation

Componentwise backward error perturbs each data entry by a relative amount. The bound is expressed with absolute values entry by entry.

## Condition

The componentwise condition number divides the solution sensitivity by the data perturbation, again entry by entry. It can differ greatly from the norm condition number.

## Scaling

Row and column scaling change the componentwise condition number. Choosing a good scaling is part of formulating a stable problem.

To check your understanding, perturb entries, divide sensitivities and scale rows.

Componentwise analysis respects the units of each entry, which a single norm discards.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (componentwise perturbation bound)

If $Ax=b$ and $A(x+\delta x)=b+\delta b$ with $A$ nonsingular, then $|\delta x|\le|A^{-1}|\,|\delta b|$ componentwise, where the absolute value and inequality are entrywise.

## Proof

$\delta x=A^{-1}\delta b$, and for each component $|(A^{-1}\delta b)_i|=|\sum_j(A^{-1})_{ij}\delta b_j|\le\sum_j|(A^{-1})_{ij}|\,|\delta b_j|=(|A^{-1}||\delta b|)_i$ by the triangle inequality. This bound is attainable componentwise, so no smaller coefficient matrix works in general.

## Worked example

$A=\begin{pmatrix}2&1\\1&1\end{pmatrix}$, so $A^{-1}=\begin{pmatrix}1&-1\\-1&2\end{pmatrix}$, and $\delta b=(0.01,0)$.

**Step 1.** $|A^{-1}||\delta b|=(0.01,0.01)$.

**Step 2.** Exact $\delta x=A^{-1}\delta b=(0.01,-0.01)$, so the components have magnitudes $0.01$ each.

**Answer.** $|\delta x|\le(0.01,0.01)$, attained.

**Check.** $\kappa_\infty(A)=3\cdot1.5=4.5$, and the normwise bound is consistent though looser.

### Common mistake

Using the normwise bound when only some entries of $b$ are perturbed; the componentwise bound is then much sharper and should be used.
