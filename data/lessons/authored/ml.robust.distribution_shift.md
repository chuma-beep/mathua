# Distribution shift

Distribution shift is a change between the training distribution and the deployment distribution. A model that fits the training law can fail when that law moves.

## Covariate shift

The conditional distribution of the label given the input stays fixed while the input distribution changes. Reweighting by the density ratio corrects for it.

## Label shift

The class prior changes while the class-conditional input distribution stays fixed. The correction adjusts the predicted priors.

## The measurement

Total variation distance bounds how much any event's probability can change. A distance of zero means the distributions agree.

To check your understanding, fix the conditional, fix the class conditionals and compute the distance.

Shift names which part of the joint distribution moved.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (covariate shift is corrected by importance weights)

If the conditional $p(y\mid x)$ is unchanged but the input distribution shifts from $p$ to $q$, then $E_q[\ell(f(x),y)]=E_p\bigl[\frac{q(x)}{p(x)}\ell(f(x),y)\bigr]$, so reweighting the source samples by the density ratio gives an unbiased estimate of the target risk.

## Proof

The identity is a change of measure: integrating the loss against $q(x)p(y\mid x)$ equals integrating it against $p(x)p(y\mid x)$ times the ratio $q(x)/p(x)$. The assumption that $p(y\mid x)$ is unchanged is what allows the ratio to depend only on $x$. When the ratio is large the estimator has high variance, which is why clipping is used in practice.

## Worked example

**Step 1.** Source has 20\% of a rare group, target has 50\%.
**Step 2.** The density ratio for that group is $0.5/0.2=2.5$.
**Step 3.** Reweighting multiplies that group's contribution by $2.5$ and the other by $0.5/0.8=0.625$.

**Answer.** weights $2.5$ and $0.625$, normalised to sum to one over the sample.

**Check.** The weighted proportions become $0.5$ and $0.5$, which is the target distribution by construction.

### Common mistake

reweighting when the label distribution also shifts; the conditional $p(y\mid x)$ then changes and the ratio of inputs alone does not correct the risk.
