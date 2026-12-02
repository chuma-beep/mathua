# Quantile regression

Quantile regression estimates conditional quantiles rather than the conditional mean.

## Evaluate the quantile loss

The check loss weights positive and negative residuals by the quantile and one minus the quantile. The loss is asymmetric unless the quantile is one half. Minimising it gives the quantile fit.

## Estimate a coefficient

The coefficient describes how the conditional quantile changes with the predictor. It is not the same as a mean slope. Different quantiles can have different slopes.

## Predict a quantile

Evaluate the fitted line at the chosen predictor value. The result is the estimated conditional quantile. The median regression is the special case at one half.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

The check loss at $\tau = 0.9$ is

$$\rho_{0.9}(u) = \begin{cases} 0.9u, & u \ge 0, \\ -0.1u, & u < 0, \end{cases}$$

where $u = y - \hat{y}$. A residual of $+2$, an under-prediction, costs $1.8$; a residual of $-2$, an over-prediction, costs $0.2$. The loss is nine times heavier on the under-prediction side, which is what pushes the fitted line up to the $90$th percentile of the conditional distribution.

A fitted $0.9$ quantile line $\hat{y} = 5 + 2x$ says that at a given $x$ about $90\%$ of the responses are expected below the line. The mean slope for the same data might be $1.2$; the two slopes answer different questions and need not agree.

## Derivation

Minimising $\sum_i \rho_\tau(y_i - x_i^\top\beta)$ is equivalent to maximising an asymmetric Laplace likelihood. The objective is piecewise linear and convex in $\beta$. Its subgradient is

$$\sum_i x_i\left(\tau - \mathbf{1}\{y_i < x_i^\top\beta\}\right),$$

and a minimiser is any $\beta$ for which zero belongs to that subgradient. For an intercept-only model this condition says that the number of observations below the fitted value is approximately $\tau n$, so the solution is the $\tau$ sample quantile.

No closed form exists in general, and the fit is computed by linear programming. The estimator is equivariant under linear transformations of $y$: adding a constant shifts the fitted quantile by that constant, and multiplying by a positive constant multiplies it. Unlike least squares, it is robust to outliers in the response, because the loss grows linearly rather than quadratically. The price is less efficiency under normality, and a fit that depends on the chosen $\tau$ rather than summarising the whole conditional distribution.
