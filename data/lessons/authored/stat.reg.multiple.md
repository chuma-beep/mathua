# Multiple regression

Multiple regression predicts one response from several explanatory variables at once. Each predictor has its own coefficient, and the coefficient describes the change in the predicted response when that predictor rises by one unit while the others are held fixed. The model is still linear in the coefficients, even though it can use several variables.

## The fitted value

The fitted model is

\[
\hat{y} = b_0 + b_1 x_1 + b_2 x_2 + \cdots + b_k x_k.
\]

The intercept \(b_0\) is the predicted response when every predictor is zero. That value is sometimes meaningful and sometimes outside the data range, so it should be read with care. Each slope \(b_j\) is the partial effect of \(x_j\), holding the other predictors constant.

Substitution is the basic operation. For a model \(\hat{y} = 12 + 3x_1 - 2x_2\), the prediction at \(x_1 = 4\) and \(x_2 = 5\) is \(12 + 12 - 10 = 14\). The arithmetic is ordinary, but the interpretation depends on the predictors being measured on their own scales.

The sign of a coefficient is not the same as the sign of a simple correlation. A predictor can have a positive slope in the multiple model and a negative raw correlation, because the other predictors absorb part of its variation. That reversal is one reason multiple regression is not just a stack of separate simple regressions.

## Residuals

The residual for an observation is

\[
e = y - \hat{y}.
\]

It is the part of the response the model did not explain. A positive residual means the observed value is above the prediction, and a negative residual means it is below. The residuals are the raw material for every regression diagnostic, from the residual plot to the standard error of the estimate.

Residuals should be plotted against the fitted values and against each predictor. A pattern in the plot suggests that the linear form is missing something, such as curvature or an interaction. A fan shape suggests that the variance changes with the fitted value, which violates the usual constant-variance assumption.

The sum of the residuals is zero when the model includes an intercept and is fitted by least squares. That identity is a consequence of the normal equations, not an extra assumption. It also means the residuals are not independent, because one is determined by the others.

## Adjusted R-squared

Adding predictors to a regression can only increase \(R^2\), even when the new predictors are noise. The adjusted version penalizes the addition:

\[
R^2_{\text{adj}} = 1 - (1-R^2)\frac{n-1}{n-k-1},
\]

where \(n\) is the number of observations and \(k\) is the number of predictors. The fraction is larger than one when \(k > 0\), so the adjusted value is lower than the ordinary \(R^2\).

The penalty grows as \(k\) approaches \(n-1\), and the formula is undefined when \(n-k-1 = 0\). A model with as many predictors as observations can fit the data perfectly and says nothing about a new observation, which is why the adjusted measure refuses that case.

Adjusted \(R^2\) is useful for comparing models with different numbers of predictors on the same data. It is not a measure of causal importance, and it does not replace a residual analysis. A high adjusted value with a patterned residual plot is still a model that is missing structure.

## Worked example

A fitted model is $\hat{y} = 12 + 3x_1 - 2x_2$. At $x_1 = 4$ and $x_2 = 5$ the prediction is

$$\hat{y} = 12 + 12 - 10 = 14.$$

An observed response of $17$ at that point has residual $e = 17 - 14 = 3$: the model under-predicts by three units.

Suppose the same model has $R^2 = 0.80$ on $n = 50$ observations with $k = 2$ predictors. Then

$$R^2_{\text{adj}} = 1 - (1 - 0.80)\frac{49}{47} = 0.791.$$

The adjustment is small here because the sample is large relative to the number of predictors. With $n = 12$ and $k = 2$ the same $R^2$ would fall to $1 - 0.2(11/9) = 0.756$.

## Derivation

Stack the rows into a design matrix $X$ with one row per observation and one column per parameter, including a column of ones for the intercept. The residual sum of squares is

$$SSE(\beta) = (y - X\beta)^\top(y - X\beta).$$

Differentiating with respect to the vector $\beta$ and setting the result to zero gives the normal equations

$$X^\top X\beta = X^\top y, \qquad \hat{\beta} = (X^\top X)^{-1}X^\top y,$$

provided $X$ has full column rank. The fitted values are $\hat{y} = X\hat{\beta} = Hy$ with the hat matrix $H = X(X^\top X)^{-1}X^\top$, which is symmetric and idempotent.

Each coefficient is a partial effect because the other columns are held fixed in the normal equations. The Frisch-Waugh-Lovell theorem makes this precise: regress $y$ and $x_j$ separately on all the other predictors, then regress the residuals of $y$ on the residuals of $x_j$. The resulting simple slope equals $\hat{b}_j$. That is why a coefficient can have the opposite sign to the raw correlation: the other predictors absorb part of the variation.

The adjusted $R^2$ compares unbiased variance estimates rather than raw sums of squares:

$$R^2_{\text{adj}} = 1 - \frac{SSE/(n-k-1)}{SST/(n-1)} = 1 - (1-R^2)\frac{n-1}{n-k-1}.$$
