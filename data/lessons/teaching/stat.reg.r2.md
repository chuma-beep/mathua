# The Coefficient of Determination

**R-squared:** $R^2 = 1 - \mathrm{SSE}/\mathrm{SST}$ is the fraction of the total variation in the response explained by the regression. It lies between 0 and 1, with 1 meaning the fitted values reproduce the data exactly.

## The share of variation explained

SST measures the total spread of the response around its mean; SSE measures what the regression leaves unexplained. Their ratio is the unexplained share, so one minus that ratio is the explained share. For a simple linear regression, $R^2$ is also the square of the correlation between the response and the predictor.

## Worked: R-squared from sums of squares

1. A regression has SST = 100 and SSE = 25.
2. The unexplained share is $25/100 = 0.25$.
3. So $R^2 = 1 - 0.25 = 0.75$: the line explains 75 percent of the variation.

## What R-squared misses

A high $R^2$ does not prove the model is correct, and a low one does not prove it is useless: the relationship may be nonlinear, the data may contain outliers, or the response may be genuinely noisy. Adding predictors can only raise $R^2$, which is why adjusted $R^2$ and residual plots are read alongside it. It also says nothing about causation.

## Derivation of the decomposition

With an intercept in the model, the fitted values and residuals satisfy two orthogonality conditions from the normal equations:

$$\sum_i \hat{e}_i = 0, \qquad \sum_i x_i \hat{e}_i = 0,$$

where $\hat{e}_i = y_i - \hat{y}_i$. In particular $\sum_i \hat{y}_i \hat{e}_i = 0$, because $\hat{y}$ is a linear combination of $1$ and the predictors.

Start from the total sum of squares and insert $\hat{y}$:

$$\sum_i (y_i - \bar{y})^2 = \sum_i \left[(\hat{y}_i - \bar{y}) + \hat{e}_i\right]^2.$$

Expanding the square gives three terms. The cross term is

$$2\sum_i (\hat{y}_i - \bar{y})\hat{e}_i = 2\sum_i \hat{y}_i\hat{e}_i - 2\bar{y}\sum_i \hat{e}_i = 0,$$

so the total variation splits exactly:

$$SST = SSR + SSE, \qquad SSR = \sum_i (\hat{y}_i - \bar{y})^2.$$

Therefore

$$R^2 = \frac{SSR}{SST} = 1 - \frac{SSE}{SST}.$$

Because $SSE \ge 0$ and $SSR \le SST$, the ratio lies in $[0,1]$ when an intercept is included and the model is fitted by least squares on the same data. Without an intercept the decomposition fails, and $R^2$ computed from the formula can be negative.

In a simple regression, $SSR = b_1^2S_{xx}$ and $SST = S_{yy}$, so $R^2 = b_1^2S_{xx}/S_{yy} = r^2$. Adding a predictor cannot increase $SSE$, because the larger model contains the smaller one as a special case, so $R^2$ never falls when predictors are added. That monotonicity is why it cannot be used to choose between models of different size without an adjustment.
