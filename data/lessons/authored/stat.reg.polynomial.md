# Polynomial regression models

A polynomial regression fits a response as a polynomial in one predictor, adding powers of that predictor as separate terms so the fitted curve can bend.

## Curvature in the model

A straight line assumes the change in the response per unit of the predictor is constant. A squared term lets that change itself change. Fitting \(y = \beta_0 + \beta_1 x + \beta_2 x^2\) to points whose rise slows with x gives a negative \(\beta_2\), so the curve flattens. The model remains linear in the coefficients, so least squares applies unchanged.

## Coefficients and predictors

The powers \(x\) and \(x^2\) are separate predictors whose coefficient standard errors are correlated. A t test on \(\beta_2\) therefore answers whether curvature is needed rather than whether x matters. A quadratic fitted to 20 points with \(\beta_2 = -0.5\) and standard error 0.15 gives a t statistic of about minus 3.33. Centring x by subtracting its mean usually reduces that correlation.

## Interactions

A polynomial in one variable and an interaction between two variables are different devices that are often confused. The term \(x_1 x_2\) says the effect of one predictor depends on the level of another, while \(x^2\) says the effect of one predictor depends on its own level. A model with 3 predictors and all pairwise interactions has 3 interaction terms, whereas a cubic in one predictor has 2 power terms.

The choice between the two is a claim about mechanism, so it should be made from the subject matter before the fit is inspected.

## Worked example

A quadratic fit to $20$ points gives $\hat{b}_2 = -0.8$ with standard error $0.25$. The test of $H_0: \beta_2 = 0$ has

$$t = \frac{-0.8}{0.25} = -3.2$$

on $17$ degrees of freedom, with a two-sided p-value of about $0.005$. There is evidence that the curve bends, so the squared term earns its place.

At $x = 4$ the fitted curve is $\hat{y} = 3 + 2(4) - 0.8(16) = 3 + 8 - 12.8 = -1.8$. The negative quadratic eventually turns the fitted values down, which may be sensible inside the data range and nonsense outside it. A quadratic always has a turning point, whether or not the data support one.

## Derivation

The model $y = \beta_0 + \beta_1x + \beta_2x^2 + \varepsilon$ is linear in the coefficients, so the design matrix has columns $1, x, x^2$ and the ordinary least-squares formulas apply unchanged. The normal equations are the same three-by-three system, and the fitted values are the projection of $y$ onto the column space.

The powers are almost collinear: $x$ and $x^2$ are strongly correlated over a narrow range of positive $x$. That inflates the standard errors and makes the t test on $\beta_2$ unstable. Centring the predictor, replacing $x$ by $x - \bar{x}$, removes the linear term from the correlation between $x$ and $x^2$ and usually stabilises the fit without changing the fitted curve.

The coefficient $\beta_2$ measures curvature, not the effect of $x$. A t test on $\beta_2$ asks whether the curvature is needed; a test of the whole model asks whether any of the terms matter. Higher degrees add more turning points and more collinearity, so a polynomial is usually chosen by starting small and testing the highest term, or by an information criterion, rather than by raising the degree until the fit looks smooth.
