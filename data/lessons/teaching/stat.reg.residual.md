# Residuals and prediction error

A residual measures how far an observed value lies from the value predicted by a fitted model. Residuals show what the line missed.

## Observed and predicted values

For an observed response $y_i$ and a fitted value $\hat{y}_i$, the residual is

$$e_i = y_i - \hat{y}_i.$$

A positive residual means the observation lies above the line. A negative residual means it lies below. The fitted value comes from substituting the explanatory value into the regression equation.

## The residual sum of squares

Squaring removes the sign and penalises large misses. The residual sum of squares is

$$SSE = \sum_{i=1}^{n} e_i^2.$$

The least-squares line is the line with the smallest possible SSE for the given data. A smaller SSE means the line passes closer to the observations.

## Reading a residual plot

Plot the residuals against the explanatory variable. A random cloud around zero supports a straight-line fit. A curved pattern suggests a nonlinear relationship.

A funnel shape means the spread changes with the explanatory variable. A single point far from the others may be influential and worth checking.

## Worked example

Five points lie exactly on the parabola $y = x^2$ at $x = -2,-1,0,1,2$, giving $y = 4,1,0,1,4$. The least-squares line through them is horizontal at $\hat{y} = 2$, because the mean response is $2$ and the symmetry makes the slope zero.

The residuals are

$$2,\ -1,\ -2,\ -1,\ 2,$$

which sum to zero, as residuals from a model with an intercept always do. Yet the pattern is a clear U-shape: two positive, two negative, two positive. The zero sum checks the arithmetic but says nothing about fit. The U-shape says the straight line is the wrong shape, and no amount of residual-sum checking would reveal that. A residual plot against $x$ would show it immediately.

## Derivation

For a model with design matrix $X$ and fitted coefficients $\hat{\beta} = (X^\top X)^{-1}X^\top y$, the residual vector is

$$\hat{e} = y - X\hat{\beta} = (I - H)y, \qquad H = X(X^\top X)^{-1}X^\top.$$

The hat matrix is symmetric and idempotent, $H^2 = H$, so $I - H$ is also symmetric and idempotent. Applying it to $X$ gives

$$(I - H)X = X - X = 0,$$

which is the matrix form of the normal equations: every residual is orthogonal to every column of $X$. With an intercept column this implies $\sum_i \hat{e}_i = 0$, and with a predictor column it implies $\sum_i x_i\hat{e}_i = 0$.

The residuals have covariance $\sigma^2(I - H)$, not $\sigma^2 I$. They are therefore correlated and have smaller variance than the errors, with $\operatorname{Var}(\hat{e}_i) = \sigma^2(1 - h_{ii})$ where $h_{ii}$ is the leverage of observation $i$. Dividing by $\sqrt{1 - h_{ii}}$ gives a standardised residual whose scale is comparable across observations. The residual sum of squares divided by $n - p$ is unbiased for $\sigma^2$, which is why the residual standard error uses $n - p$ rather than $n$.
