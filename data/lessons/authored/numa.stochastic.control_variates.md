# Control variate estimators

A control variate is a correlated quantity whose mean is known. Subtracting its centred value from the estimator removes part of the noise.

## The estimator

\(\hat\theta=X-\beta(Y-\mu_Y)\), where \(\mu_Y\) is known. The correction has mean zero, so the estimator stays unbiased for any beta.

## Optimal coefficient

The variance is minimised at \(\beta^{*}=\mathrm{Cov}(X,Y)/\mathrm{Var}(Y)\). The remaining variance is \(\sigma_X^{2}(1-\rho^{2})\).

## Many controls

Several control variates can be combined by a small least-squares fit. The fit costs little compared with the sampling.

To check your understanding, subtract the centred control, use the covariance ratio and fit several coefficients.

A control variate spends a known mean to buy a smaller variance.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the optimal control coefficient removes a fraction of the variance)

Given a control $g$ with known mean, the estimator $f-\beta(g-Eg)$ with $\beta=\mathrm{Cov}(f,g)/\mathrm{Var}(g)$ has variance $\sigma_f^2(1-\rho^2)$, where $\rho$ is the correlation between $f$ and $g$.

## Proof

The variance of $f-\beta(g-Eg)$ is $\sigma_f^2-2\beta\mathrm{Cov}(f,g)+\beta^2\sigma_g^2$, a quadratic in $\beta$ minimised at $\beta=\mathrm{Cov}(f,g)/\mathrm{Var}(g)$. Substituting gives $\sigma_f^2-\mathrm{Cov}(f,g)^2/\sigma_g^2=\sigma_f^2(1-\rho^2)$, and the estimator remains unbiased because $E[g]=Eg$.

## Worked example

**Step 1.** Estimate $E[e^U]$ for $U\sim\mathrm{Unif}(0,1)$, true value $e-1=1.71828$.
**Step 2.** Use $g=U$ with known mean $0.5$; the correlation between $e^U$ and $U$ is $0.979$.
**Step 3.** The variance falls by the factor $1-0.958=0.042$.

**Answer.** variance reduced by a factor of 24.

**Check.** The residual variance is $4\%$ of the original, so the standard error falls by $\sqrt{0.042}=0.205$, a factor of 4.9.

### Common mistake

using a control variate whose mean is itself estimated; the correction then introduces a bias proportional to that estimation error.
