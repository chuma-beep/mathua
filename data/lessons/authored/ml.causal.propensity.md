# Propensity scores

The propensity score is the probability of treatment given covariates. Conditioning on it balances the covariates between treated and control groups.

## The score

A logistic model is the usual estimate. The score is a one-dimensional summary of many covariates.

## Inverse weighting

Treated units are weighted by \(1/e(x)\) and controls by \(1/(1-e(x))\). The weights reconstruct a population in which treatment is independent of the covariates.

## Matching

Nearest-neighbour matching pairs units with close scores. The balance check compares covariate means after matching.

To check your understanding, fit the model, weight the treated and find a neighbour.

The propensity score compresses confounding into one dimension.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the propensity score summarises the confounders)

The propensity score is $e(z)=p(X=1\mid Z=z)$; conditional on $e(Z)$, treatment is independent of the confounders, so matching or weighting on the scalar score balances all measured confounders, and inverse-probability weighting estimates the ATE by $\frac1n\sum_i\bigl[\frac{X_iY_i}{e(Z_i)}-\frac{(1-X_i)Y_i}{1-e(Z_i)}\bigr]$.

## Proof

The balancing property follows because $X\perp Z\mid e(Z)$: within a stratum of constant propensity the distribution of $Z$ is the same for treated and control, by the definition of the score as a function of $Z$ that exhausts the dependence. The weighting estimator is the Horvitz-Thompson estimator, unbiased because each unit is reweighted by the inverse of its probability of receiving the treatment it received.

## Worked example

**Step 1.** A treated unit with $e=0.25$ and $Y=4$; a control with $e=0.8$ and $Y=1$.
**Step 2.** Their contributions are $4/0.25=16$ and $-1/0.2=-5$.
**Step 3.** Averaging over the sample gives the ATE estimate.

**Answer.** the treated unit is weighted four times as heavily as a unit with propensity 1.

**Check.** The weights sum to the sample size in expectation, since $E[X/e]=1$ and $E[(1-X)/(1-e)]=1$.

### Common mistake

using the propensity score for matching without checking overlap; units with $e$ near 0 or 1 get enormous weights and dominate the estimate.
