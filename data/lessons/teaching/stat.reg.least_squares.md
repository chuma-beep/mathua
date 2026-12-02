# The least-squares regression line

A regression line predicts a response $y$ from an explanatory variable $x$. The least-squares line is the line that makes the sum of squared vertical residuals as small as possible.

## The least-squares line

Write the fitted line as

$$\hat{y} = b_0 + b_1 x.$$

The slope is

$$b_1 = r\frac{s_y}{s_x},$$

and the intercept is

$$b_0 = \bar{y} - b_1\bar{x}.$$

The line always passes through the point $(\bar{x}, \bar{y})$. The slope says how many units $\hat{y}$ changes when $x$ increases by one unit.

## Slope and intercept from data

Suppose a line passes through $(2, 5)$ and $(6, 13)$. The slope is

$$b_1 = \frac{13-5}{6-2} = 2.$$

Using the first point, $5 = 2(2) + b_0$, so $b_0 = 1$. The fitted line is $\hat{y} = 2x + 1$.

With real data the points rarely lie exactly on a line. The least-squares formulas choose the line that balances the vertical distances.

## Prediction and residuals

A residual is

$$e = y - \hat{y}.$$

It is the vertical gap between an observed value and the prediction. A positive residual means the observation lies above the line.

Prediction is safest inside the range of the observed $x$ values. Extrapolating far beyond that range assumes the straight-line pattern continues, which the data may not support.

## Worked example

Four points give $x = 0,1,2,3$ and $y = 1,3,4,6$. The means are $\bar{x} = 1.5$ and $\bar{y} = 3.5$.

$$S_{xx} = 2.25 + 0.25 + 0.25 + 2.25 = 5, \qquad S_{xy} = 3.75 + 0.25 + 0.25 + 3.75 = 8.$$

So $b_1 = 8/5 = 1.6$ and $b_0 = 3.5 - 1.6(1.5) = 1.1$. The fitted line is $\hat{y} = 1.1 + 1.6x$.

The fitted values are $1.1, 2.7, 4.3, 5.9$ and the residuals are $-0.1, 0.3, -0.3, 0.1$, with $SSE = 0.20$. Any other line through these four points has a larger sum of squared vertical gaps.

## Derivation

Minimise

$$Q(b_0,b_1) = \sum_{i=1}^{n}\left(y_i - b_0 - b_1x_i\right)^2.$$

Setting the partial derivatives to zero gives the normal equations

$$n b_0 + b_1\sum x_i = \sum y_i, \qquad b_0\sum x_i + b_1\sum x_i^2 = \sum x_i y_i.$$

Solving the two linear equations yields

$$b_1 = \frac{\sum (x_i-\bar{x})(y_i-\bar{y})}{\sum (x_i-\bar{x})^2} = \frac{S_{xy}}{S_{xx}}, \qquad b_0 = \bar{y} - b_1\bar{x}.$$

The solution is a minimum rather than a maximum because the Hessian

$$\begin{pmatrix} 2n & 2\sum x_i \\ 2\sum x_i & 2\sum x_i^2 \end{pmatrix}$$

has determinant $4nS_{xx} > 0$ and positive diagonal entries, so $Q$ is strictly convex whenever the $x$ values are not all equal.

Dividing the slope formula by the spreads gives $b_1 = r\,s_y/s_x$: the least-squares slope is the correlation rescaled to the units of the two variables. That is why the sign of the slope always matches the sign of the correlation.
