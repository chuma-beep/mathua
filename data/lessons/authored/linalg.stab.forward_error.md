# Forward error

Forward error measures the distance between a computed answer and the exact answer. It is the quantity a user cares about, but it is usually the hardest to bound.

## Absolute

The absolute forward error is the norm of the difference between the computed and exact vectors. It carries the units of the answer.

## Relative

The relative forward error divides by the norm of the exact answer. It is dimensionless and is the natural target when the scale is unknown.

## Bound

The relative error is bounded by the condition number times the relative backward error. This factorisation separates the problem from the algorithm.

To check your understanding, subtract the vectors, divide by the answer and multiply by the condition number.

Forward error is what the user sees, and the condition number explains why it can be large.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (forward error and the condition number)

If $Ax=b$ and $(A+\delta A)(x+\delta x)=b$, then
$$\frac{\|\delta x\|}{\|x\|}\le\frac{\kappa(A)}{1-\kappa(A)\|\delta A\|/\|A\|}\cdot\frac{\|\delta A\|}{\|A\|}.$$
For perturbations of $b$ alone the bound is $\|\delta x\|/\|x\|\le\kappa(A)\|\delta b\|/\|b\|$.

## Proof

Expanding gives $A\delta x=-\delta A\,(x+\delta x)$, so $\delta x=-A^{-1}\delta A(x+\delta x)$ and $\|\delta x\|\le\|A^{-1}\|\|\delta A\|\|x+\delta x\|$. Dividing by $\|x+\delta x\|$ and using $\|b\|\le\|A\|\|x\|$ produces the relative bound; the factor $1/(1-\kappa\|\delta A\|/\|A\|)$ accounts for the change of right-hand side.

## Worked example

$A=\begin{pmatrix}1&0\\0&10^{-3}\end{pmatrix}$, $\kappa=10^{3}$, relative perturbation $10^{-6}$.

**Step 1.** The bound gives $10^{3}\cdot10^{-6}=10^{-3}$, since $\kappa\|\delta A\|/\|A\|=10^{-3}\ll1$.

**Step 2.** A $10^{-2}$ perturbation would predict $10$, that is a complete loss of accuracy.

**Answer.** Relative forward error at most $10^{-3}$ for a $10^{-6}$ relative change.

**Check.** Perturbing the second diagonal by $10^{-6}$ changes $x_2$ by a relative $10^{-3}$, matching the bound exactly.

### Common mistake

Believing a small residual implies a small forward error, or using $\kappa$ computed in a different norm from the perturbation.
