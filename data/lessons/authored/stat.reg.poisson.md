# Poisson regression

Poisson regression models a count with a log link. The mean count is the exponential of the linear predictor.

## Apply the log link

The model says the log of the mean count is a linear function of the predictors. The mean is therefore the exponential of that linear function. The link keeps the mean positive.

## Compute a rate

Exponentiate the linear predictor at the chosen covariate values. The result is the predicted rate. For an intercept-only model it is the exponential of the intercept.

## Interpret a coefficient

A one-unit increase in a predictor multiplies the mean by the exponential of its coefficient. A coefficient of zero means no multiplicative effect. The interpretation is multiplicative, not additive.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

A Poisson regression with a log link gives $\log \hat{\mu} = 1.2 + 0.3x$. At $x = 2$ the predicted mean count is

$$\hat{\mu} = e^{1.2 + 0.6} = e^{1.8} = 6.05.$$

A one-unit increase in $x$ multiplies the mean by $e^{0.3} = 1.350$, a $35\%$ increase, and the multiplicative effect is the same at every level of $x$. The additive change in the mean is not constant: from $x = 2$ to $x = 3$ the mean rises by $6.05(0.350) = 2.12$, while from $x = 8$ to $x = 9$ it rises by $e^{3.6}(0.350) = 12.85$.

If the counts are observed over an exposure $t$, the model uses $\log \mu = \log t + x^\top\beta$; the term $\log t$ is an offset with a fixed coefficient of one, and $e^{x^\top\beta}$ is the rate per unit of exposure.

## Derivation

The Poisson pmf is $P(Y = y) = e^{-\mu}\mu^y/y!$, so the log-likelihood for independent counts is

$$\ell(\beta) = \sum_i \left(y_i \log \mu_i - \mu_i - \log y_i!\right), \qquad \mu_i = e^{x_i^\top\beta}.$$

Differentiating with respect to $\beta$ gives the score

$$\nabla \ell = \sum_i \left(y_i - \mu_i\right)x_i,$$

so the fitted mean satisfies $\sum_i (y_i - \hat{\mu}_i)x_i = 0$. The Hessian is $-\sum_i \mu_i x_ix_i^\top$, negative definite for positive means, so the log-likelihood is concave and Newton or Fisher scoring converges to the unique maximum.

The log link is used because the mean of a count must be positive. Modelling $\log \mu$ as linear keeps $\mu = e^{x^\top\beta}$ positive for every real value of the linear predictor, and it turns a unit change in $x_j$ into a multiplicative change $e^{b_j}$ in the mean.

The Poisson model forces the variance to equal the mean. When the observed variance is larger, the standard errors from the Poisson fit are too small and quasi-Poisson or negative binomial models are used instead. The coefficient estimates stay consistent under the mean model; only the inference changes.
