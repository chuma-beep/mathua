# Instrumental variables

An instrument affects the treatment but reaches the outcome only through it. Under that exclusion restriction the instrument identifies a causal effect despite unmeasured confounding.

## The three conditions

Relevance, exclusion and independence must all hold. Relevance is testable, and the other two are assumptions.

## Two-stage least squares

The first stage predicts the treatment from the instrument. The second stage regresses the outcome on the predicted treatment.

## Weak instruments

A weak first stage inflates the variance of the estimate. The first-stage F statistic is the usual diagnostic.

To check your understanding, test relevance, predict the treatment and read the F statistic.

An instrument is a source of variation that is as good as random.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (an instrument identifies the effect through its first stage)

A variable $Z$ is a valid instrument for the effect of $X$ on $Y$ if it affects $X$ (relevance) and affects $Y$ only through $X$ (exclusion); then the Wald estimand is $\tau=\frac{\mathrm{Cov}(Z,Y)}{\mathrm{Cov}(Z,X)}$, identified by two-stage least squares.

## Proof

Under exclusion, the only route from $Z$ to $Y$ is through $X$, so $\mathrm{Cov}(Z,Y)=\tau\,\mathrm{Cov}(Z,X)$ plus terms that vanish because $Z$ is independent of the confounders. Dividing gives the estimand. 2SLS implements it by regressing $X$ on $Z$, then $Y$ on the fitted values, which is the sample analogue of the same ratio.

## Worked example

**Step 1.** Reduced-form effect of $Z$ on $Y$ is $0.3$; first-stage effect of $Z$ on $X$ is $0.6$.
**Step 2.** The ratio is $0.3/0.6=0.5$.
**Step 3.** The standard error of the ratio is dominated by the first-stage precision.

**Answer.** instrumental-variable estimate $0.5$.

**Check.** The estimate is the ratio of two covariances, and if the first stage were zero the ratio would be undefined, which is the relevance condition.

### Common mistake

using a weak instrument; the first stage near zero makes the ratio explode and the estimate is biased toward the observational one.
