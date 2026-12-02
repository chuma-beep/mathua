# Prediction intervals

A prediction interval estimates where a single new observation will fall, while a confidence interval estimates where the mean response lies. The prediction interval is always wider, because a new observation carries its own random error on top of the uncertainty in the fitted mean. Confusing the two is one of the most common mistakes in applied regression.

## A new observation is harder to predict

The fitted line gives an estimate of the mean response at a chosen predictor value. A new observation at that value differs from the fitted mean for two reasons: the mean itself is estimated and the observation has its own noise around the mean. The variance of the prediction error therefore has two parts:

\[
\operatorname{Var}(y_{\text{new}} - \hat{y}) = \sigma^2 + \operatorname{Var}(\hat{y}).
\]

The first term is the noise of the new observation. The second is the uncertainty of the fitted mean. A confidence interval for the mean uses only the second term, so it is narrower.

The extra term does not shrink to zero as the sample grows. Even with a perfect estimate of the mean, a new observation still varies around that mean. That is why a prediction interval has a floor, while a confidence interval can become arbitrarily narrow with enough data.

## The half-width

The prediction interval has the form

\[
\hat{y} \pm t^* s_{\text{pred}},
\]

where \(s_{\text{pred}}\) is the standard error of prediction and \(t^*\) is the critical value with the regression degrees of freedom. The half-width is the product of the two, and it is the quantity to report when the interval is described.

For a prediction with \(t^* = 2.306\) and \(s_{\text{pred}} = 3.4\), the half-width is \(2.306 \times 3.4 \approx 7.84\). If the fitted value is 50, the interval runs from about 42.16 to 57.84. The upper and lower endpoints are symmetric around the fitted value.

The critical value is larger for small samples and for higher confidence levels. A 95 percent interval uses a smaller multiplier than a 99 percent interval, and a regression with few degrees of freedom uses a larger t value than one with many.

## Combining the two standard errors

The standard error of prediction is

\[
s_{\text{pred}} = \sqrt{s_e^2 + s_{\text{mean}}^2},
\]

where \(s_e\) is the residual standard error and \(s_{\text{mean}}\) is the standard error of the fitted mean at the chosen predictor value. The two contributions add in quadrature, not directly, because they are independent sources of variation.

If the residual standard error is 3 and the standard error of the mean is 4, the prediction standard error is \(\sqrt{9+16} = 5\). The Pythagorean numbers make the combination exact and show that the prediction error is always at least as large as either component.

The standard error of the mean is smallest near the centre of the predictor data and grows toward the edges. A prediction interval is therefore narrowest near the mean of the predictors, and it flares at the extremes. That flare is a warning that predictions far outside the observed range are less trustworthy.

## Worked example

A regression with $8$ degrees of freedom has residual standard error $s_e = 2$ and standard error of the fitted mean $s_{\text{mean}} = 1.5$ at a chosen $x$. The standard error of prediction is

$$s_{\text{pred}} = \sqrt{2^2 + 1.5^2} = \sqrt{6.25} = 2.5.$$

With $t^* = 2.306$ for $95\%$ confidence, the half-width is $2.306 \times 2.5 = 5.765$. If the fitted value is $40$, the prediction interval is

$$40 \pm 5.765 = (34.24,\ 45.77).$$

A confidence interval for the mean at the same point would use only $s_{\text{mean}} = 1.5$, giving a half-width of $3.46$ and the much narrower interval $(36.54,\ 43.46)$. The difference is the new observation's own noise, which no amount of data can remove.

## Derivation

Let $y_{\text{new}} = x_0^\top\beta + \varepsilon_{\text{new}}$ be an independent future observation and $\hat{y} = x_0^\top\hat{\beta}$ the fitted mean. The prediction error decomposes as

$$y_{\text{new}} - \hat{y} = \varepsilon_{\text{new}} + x_0^\top(\beta - \hat{\beta}).$$

The two terms are independent, because the future error is independent of the data used to fit the model. Their variances add:

$$\operatorname{Var}(y_{\text{new}} - \hat{y}) = \sigma^2 + \sigma^2 x_0^\top(X^\top X)^{-1}x_0.$$

Estimating $\sigma^2$ by $s_e^2$ and taking the square root gives $s_{\text{pred}} = \sqrt{s_e^2 + s_{\text{mean}}^2}$. The ratio of the prediction error to $s_{\text{pred}}$ has a t distribution with $n - p$ degrees of freedom, which produces the interval $\hat{y} \pm t^* s_{\text{pred}}$.

For simple regression the mean term is $\sigma^2\left(1/n + (x_0 - \bar{x})^2/S_{xx}\right)$, smallest at the mean of the predictors and growing toward the edges. A confidence interval for the mean drops the $\sigma^2$ term and uses only that expression, which is why it can shrink to zero as $n$ grows while the prediction interval cannot.
