# Ridge regression

Ridge regression fits a linear model with a penalty on the size of the coefficients, trading a little bias for a large reduction in variance.

## The ridge penalty

Ordinary least squares minimises the residual sum of squares. Ridge minimises that sum plus \(\lambda \sum \beta_j^2\), so large coefficients cost something and the fit prefers modest ones. The intercept is normally left unpenalised. With \(\lambda = 0\) the fit is least squares, while a large \(\lambda\) drives every slope toward zero and the model approaches the mean of the response.

## The closed form

The solution is \(\hat{\beta} = (X^\top X + \lambda I)^{-1} X^\top y\), with I the identity on the penalised coefficients. The added diagonal makes the matrix invertible even when the predictors outnumber the observations, which is what made ridge useful for wide data. If the ordinary estimate is 2.5 and the penalty shrinks it to 1.9, the bias added is 0.6 while the variance saved is often far larger.

## Choosing lambda

The penalty is chosen by cross-validation, usually over a grid such as 0.01, 0.1, 1 and 10; the value with the lowest held-out error wins. The predictors are normally standardised first, because the penalty treats a coefficient of 0.2 on a variable measured in thousands and a coefficient of 2 on a variable measured in units as unequal purely because of scale.

Ridge never sets a coefficient exactly to zero, so it is a smoother rather than a selector. That distinction decides when it is the right tool.

## Worked example

Suppose the centred predictors give

$$X^\top X = \begin{pmatrix} 4 & 2 \\ 2 & 3 \end{pmatrix}, \qquad X^\top y = \begin{pmatrix} 3 \\ 2 \end{pmatrix}.$$

Ordinary least squares solves $X^\top X\beta = X^\top y$. The determinant is $12 - 4 = 8$, so

$$\hat{\beta}_{OLS} = \frac{1}{8}\begin{pmatrix} 3 & -2 \\ -2 & 4 \end{pmatrix}\begin{pmatrix} 3 \\ 2 \end{pmatrix} = \begin{pmatrix} 0.625 \\ 0.25 \end{pmatrix}.$$

Ridge with $\lambda = 2$ solves $(X^\top X + 2I)\beta = X^\top y$. The new matrix has determinant $6 \cdot 5 - 4 = 26$, so

$$\hat{\beta}_{ridge} = \frac{1}{26}\begin{pmatrix} 5 & -2 \\ -2 & 6 \end{pmatrix}\begin{pmatrix} 3 \\ 2 \end{pmatrix} = \begin{pmatrix} 0.423 \\ 0.231 \end{pmatrix}.$$

Both coefficients shrank toward zero, the larger one by more. The penalty buys a reduction in variance at the cost of a bias of about $0.2$ on the first coefficient.

## Derivation

Ridge minimises

$$SSE(\beta) + \lambda\sum_{j=1}^{p}\beta_j^2 = (y - X\beta)^\top(y - X\beta) + \lambda\beta^\top\beta,$$

with the intercept excluded from the penalty. Differentiating gives

$$-2X^\top(y - X\beta) + 2\lambda\beta = 0, \qquad (X^\top X + \lambda I)\hat{\beta} = X^\top y.$$

The matrix $X^\top X + \lambda I$ is positive definite for $\lambda > 0$ even when $X^\top X$ is singular, because $v^\top(X^\top X + \lambda I)v = \|Xv\|^2 + \lambda\|v\|^2 > 0$ for $v \ne 0$. That is why ridge can fit data with more predictors than observations.

In the singular value decomposition $X = UDV^\top$, the ordinary estimate has components $u_j^\top y/d_j$ along each right singular vector, and ridge multiplies each by

$$\frac{d_j^2}{d_j^2 + \lambda}.$$

Directions with small $d_j$, which are the poorly determined ones, are shrunk hardest; directions with large $d_j$ are barely touched. The bias is $-\lambda(X^\top X + \lambda I)^{-1}\beta$ and the variance falls by the same factors squared. Choosing $\lambda$ by cross-validation balances the two, and standardising the predictors first is essential because the penalty treats coefficients on different scales as comparable when they are not.
