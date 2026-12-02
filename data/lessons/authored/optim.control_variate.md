# Control variates

A control variate is a random quantity with a known mean that is correlated with the estimator. Subtracting it and adding its mean reduces variance without changing the expectation.

## The estimator

For a sample gradient G and a control variate H with known mean, the corrected estimator is G - H + mean(H). The correction is unbiased for any H, and it is effective when H tracks the part of G that fluctuates.

## Choosing the coefficient

A scalar coefficient scales the control variate. The variance-minimising coefficient is the covariance of G and H divided by the variance of H. In practice the coefficient is estimated or fixed from a pilot run.

## The variance reduction

The remaining variance is the original variance times one minus the squared correlation. A control variate that correlates strongly with the gradient can remove most of the noise at almost no cost.

To check your understanding, subtract the variate, use the covariance ratio and square the correlation.

Control variates explain why snapshot gradients work. The snapshot is the control variate, its mean is the full gradient, and the correlation comes from evaluating the same sample at two nearby points.

## Worked example

Estimate \(\mathbb E[X]\) with \(X\) noisy and a control variate \(Y\) of known mean \(1\).

**Step 1. Sample.** One draw gives \(X=3.2\) and \(Y=1.4\).

**Step 2. Correct with the known mean.** The estimate is \(X-c(Y-\mathbb E[Y])\approx3.2-c(0.4)\).

**Step 3. Choose \(c\).** The variance-minimising coefficient is \(\mathrm{Cov}(X,Y)/\mathrm{Var}(Y)\). If the correlation is \(0.8\) and the variances are equal, \(c=0.8\) and the variance falls by \(1-0.8^2=0.36\), a \(36\) percent reduction.

**Answer.** The corrected estimate keeps the mean and loses variance in proportion to the squared correlation.

**Check.** With zero correlation the optimal \(c\) is zero and nothing is gained, which matches the formula.

## Theorem

A control variate with known mean leaves the estimator unbiased for any coefficient and reduces variance by the squared correlation at the optimal coefficient. Several variates combine through a regression, and the estimator is then the residual of that regression.

### Common mistake

Using a large coefficient that does not match the covariance. An arbitrary \(c\) can increase variance without bound, so the coefficient must be estimated or known.
