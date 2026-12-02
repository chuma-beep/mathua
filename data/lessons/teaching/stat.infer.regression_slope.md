# Inference for the regression slope

The fitted slope is an estimate from one sample. Inference for the slope asks whether the population slope could be zero, which would mean no straight-line relationship.

## The slope as an estimate

The null hypothesis is usually $H_0: \beta_1 = 0$. The alternative says the population slope is positive, negative or nonzero.

A nonzero sample slope is not enough on its own. Random samples from a population with zero slope can still produce a sloping least-squares line.

## Standard error of the slope

The standard error of the slope measures how much the estimate would vary across samples. It grows with the residual spread and shrinks as the values of the explanatory variable spread out.

More observations and a wider range of $x$ values both make the slope more precise. Extrapolating far beyond the observed range remains risky even when the slope is precise.

## Testing the slope

The test statistic is

$$t = \frac{b_1}{SE(b_1)},$$

with $n - 2$ degrees of freedom for a simple linear regression. For a simple regression, testing a zero slope gives the same p-value as testing a zero correlation.

A confidence interval for the slope combines the estimate with its standard error. If the interval excludes zero, the data are inconsistent with a zero population slope at that confidence level.

## Worked example

A sample of five points gives $x = 1, 2, 3, 4, 5$ and $y = 2.1, 4.0, 5.8, 8.2, 9.9$.

The means are $\bar{x} = 3$ and $\bar{y} = 6.0$. The centred sums are $S_{xx} = 10$ and

$$S_{xy} = (-2)(-3.9) + (-1)(-2.0) + 0 + (1)(2.2) + (2)(3.9) = 19.8.$$

So the fitted slope is $b_1 = 19.8/10 = 1.98$ and the intercept is $0.06$.

The fitted values are $2.04, 4.02, 6.00, 7.98, 9.96$, so the residuals are $0.06, -0.02, -0.20, 0.22, -0.06$. Their squares sum to $0.096$, and

$$s^2 = \frac{0.096}{5 - 2} = 0.032.$$

The standard error of the slope is

$$SE(b_1) = \sqrt{\frac{s^2}{S_{xx}}} = \sqrt{\frac{0.032}{10}} = 0.0566.$$

The test statistic is $t = 1.98/0.0566 = 35.0$ on $3$ degrees of freedom, far beyond the $5\%$ critical value $3.182$. The data are not consistent with a zero slope.

## Derivation

Write the simple linear model as $y_i = \beta_0 + \beta_1 x_i + \varepsilon_i$, with the errors independent and each $N(0, \sigma^2)$. The least-squares slope is

$$b_1 = \frac{\sum (x_i - \bar{x})(y_i - \bar{y})}{\sum (x_i - \bar{x})^2} = \sum_i w_i y_i, \qquad w_i = \frac{x_i - \bar{x}}{S_{xx}}.$$

The weights satisfy $\sum w_i = 0$ and $\sum w_i x_i = 1$. Therefore

$$E[b_1] = \sum_i w_i (\beta_0 + \beta_1 x_i) = \beta_1,$$

so the slope is unbiased. Independence of the errors gives

$$\operatorname{Var}(b_1) = \sigma^2 \sum_i w_i^2 = \frac{\sigma^2}{S_{xx}},$$

because $\sum_i (x_i - \bar{x})^2 = S_{xx}$. Replacing $\sigma^2$ by the unbiased residual variance $s^2 = SSE/(n - 2)$ gives the estimated standard error $\sqrt{s^2/S_{xx}}$. Under normality, $b_1$ and $s^2$ are independent, so the ratio $(b_1 - \beta_1)/SE(b_1)$ has a t distribution with $n - 2$ degrees of freedom. That is the test above. Among linear unbiased estimators the least-squares slope also has the smallest variance, by the Gauss-Markov theorem.

### Common mistake

The divisor in $s^2$ is $n - 2$, not $n - 1$, because two parameters were estimated. Using $n - 1$ understates the residual variance and makes the reported standard error and p-value too small.
