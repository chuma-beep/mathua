# Logistic regression for binary outcomes

Logistic regression for binary outcomes is part of the statistics curriculum. This lesson develops the idea in three sections, from the defining picture through the main computation to the interpretation.

## From Probability to Log-Odds

A binary outcome takes one of two values, so a straight regression line is not suitable: it can predict probabilities below zero or above one. Logistic regression instead models the log-odds of success as a linear function of the predictors. If p is the probability of success, the odds are p/(1-p) and the log-odds are ln(p/(1-p)). The model sets this log-odds equal to a linear combination of the predictors, with one coefficient per predictor.

The inverse transformation turns a linear score z into a probability through the sigmoid function 1/(1+e^(-z)). A score of zero gives probability one half, large positive scores approach one and large negative scores approach zero. This keeps every fitted probability inside the valid interval while preserving a linear structure on the log-odds scale.

The odds ratio is the exponential of a coefficient. If b1 equals 0.7, then increasing x1 by one unit multiplies the odds by about two, holding the other predictors fixed. That interpretation is the main reason logistic regression remains widely used: the coefficients describe changes in odds rather than changes in the probability itself, and the latter depend on the starting probability.

## Fitting the Model

Logistic regression is usually fitted by maximum likelihood rather than least squares. The likelihood of the observed outcomes is the product of the predicted probabilities for successes and one minus those probabilities for failures. Maximising the log-likelihood gives a concave problem with a unique solution when the data are not separated, and numerical methods such as Newton or gradient descent find the coefficients.

The fitted model produces a probability for every case, and a threshold converts that probability into a predicted class. The default threshold of one half is convenient but not mandatory. In a medical screening problem the cost of a missed case may justify a lower threshold, while a spam filter may prefer a higher one. The threshold is a decision rule, not a parameter estimated by the regression.

Model assessment uses the same ideas as other classifiers: confusion matrices, sensitivity, specificity and the area under the ROC curve. Calibration is also important, because a model can rank cases well while its probabilities are systematically too high or too low. A reliability plot compares predicted probabilities with observed frequencies and reveals that kind of error.

## Interpreting Coefficients

Each coefficient describes the change in log-odds for a one-unit increase in its predictor, holding the others constant. Exponentiation converts that change into an odds ratio. A coefficient of zero means no association on the log-odds scale, a positive coefficient means higher odds of success and a negative coefficient means lower odds. The sign is usually more robust to interpret than the exact size.

Because the model is nonlinear in the probability, a one-unit change does not produce a constant change in probability. The effect is largest near a probability of one half and smaller near the extremes. Reporting an average marginal effect, or the effect at a representative value, is often clearer than quoting a single probability change for all cases.

Correlated predictors complicate interpretation in the same way they do in ordinary regression. Coefficients can change substantially when another predictor is added or removed, and a large standard error may signal collinearity rather than a weak relationship. Standardising predictors or examining the correlation structure before fitting helps avoid misleading conclusions about which variables matter.

## Worked example

A fitted model has $\hat{b}_1 = 0.7$ for a one-unit increase in $x$. The odds ratio is $e^{0.7} = 2.014$: the odds of success roughly double.

The change in probability is not constant. At $x = 0$ suppose the fitted probability is $0.3$, with log-odds $\ln(0.3/0.7) = -0.847$. After a one-unit increase the log-odds become $-0.147$, so

$$p = \frac{1}{1+e^{0.147}} = 0.463.$$

The probability rises by $0.163$, not by $0.7$. Starting instead from $p = 0.7$ would give a much smaller rise, because the sigmoid flattens near the extremes. The coefficient lives on the log-odds scale; the probability effect depends on where on the curve the change happens.

## Derivation

For binary outcomes $y_i \in \{0,1\}$ with $p_i = P(Y_i = 1 \mid x_i)$ and log-odds $z_i = x_i^\top\beta$,

$$p_i = \frac{e^{z_i}}{1+e^{z_i}}, \qquad 1-p_i = \frac{1}{1+e^{z_i}}.$$

The likelihood is $\prod_i p_i^{y_i}(1-p_i)^{1-y_i}$, so the log-likelihood is

$$\ell(\beta) = \sum_i \left[y_i z_i - \log\left(1+e^{z_i}\right)\right].$$

Differentiating with respect to $\beta$ gives the score

$$\nabla \ell = \sum_i (y_i - p_i)x_i.$$

The maximum likelihood estimate solves $\sum_i (y_i - \hat{p}_i)x_i = 0$: the residuals are orthogonal to the predictors on the probability scale. The Hessian is $-\sum_i p_i(1-p_i)x_ix_i^\top$, which is negative semidefinite, so the log-likelihood is concave and the solution is unique when the predictors are linearly independent and the data are not separated.

A coefficient is a difference in log-odds per unit of its predictor, holding the others fixed. Exponentiating gives the odds ratio, which is why $e^{\hat{b}_j}$ is the reported effect. Separation, where a predictor perfectly splits the outcomes, drives the estimate to infinity and is a data problem rather than a numerical one.
