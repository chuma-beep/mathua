# The least-squares line

## The line through the middle

Fitting a line to data means choosing the slope and intercept that make the vertical distances to the points as small as possible. Squaring those distances and adding them gives a single number to minimise, and the line that minimises it is the least-squares line.

The solution has a closed form, which is why a first course computes it by hand rather than by iterating.

## The formulas

The slope is the covariance of the two variables divided by the variance of the input:

\[
m = \frac{\sum (x_i - \bar{x})(y_i - \bar{y})}{\sum (x_i - \bar{x})^2},
\]

and the line then passes through the point of averages, which fixes the intercept. That the fit passes through the mean point is worth remembering as a check.

## Why squared

Squaring makes every distance positive, so errors in the two directions cannot cancel, and it makes the problem differentiable, so the minimum has a formula rather than needing a search. The cost is that a single outlier pulls the line much harder than it should.

Minimising the absolute distances instead is more robust and has no closed form, which is the trade written into almost every fitting method.

## Theorem (ordinary least squares has a closed form)

For design matrix $X\in\mathbb R^{n\times p}$ of full column rank and targets $y$, the minimiser of $\|Xw-y\|^2$ is $\hat w=(X^{\mathsf T}X)^{-1}X^{\mathsf T}y$, unique because $X^{\mathsf T}X$ is positive definite.

## Proof

The objective is a convex quadratic in $w$ with gradient $2X^{\mathsf T}(Xw-y)$, which vanishes exactly at the normal equations $X^{\mathsf T}Xw=X^{\mathsf T}y$. Full column rank makes $X^{\mathsf T}X$ positive definite, hence invertible, so the stationary point is the unique global minimum.

## Worked example

**Step 1.** Points $(0,1),(1,2),(2,4)$ with the model $a+bx$.
**Step 2.** $X^{\mathsf T}X=\begin{pmatrix}3&3\\3&5\end{pmatrix}$ and $X^{\mathsf T}y=(7,10)$.
**Step 3.** Solving gives $b=1.5$, $a=0.8333$.

**Answer.** $\hat y=0.8333+1.5x$.

**Check.** Residuals $-0.1667,0.3333,-0.1667$ sum to zero and are orthogonal to the $x$ column, the normal equations in geometric form.

### Common mistake

inverting $X^{\mathsf T}X$ numerically instead of solving the system; the inverse squares the condition number and loses digits.
