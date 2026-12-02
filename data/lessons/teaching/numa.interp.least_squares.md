# Least Squares

**Least squares:** the line or curve that minimises the sum of the squared vertical distances from the data, used when the points cannot all be fitted exactly.

## Fitting without matching

When there are more data points than degrees of freedom, no curve passes through all of them, so the goal changes from exact matching to the best compromise. Least squares measures badness by the sum of the squared vertical gaps and chooses the curve that makes it smallest. Squaring treats positive and negative gaps alike and makes the algebra tractable.

## Worked: the slope of a line

For the line y equals a plus b x the sum of squared gaps is a quadratic in the two unknowns, so it can be minimised directly. Subtracting the means of the data removes the intercept from the slope equation, leaving the centred sum of x times y divided by the centred sum of x squared. With points at values one, three and four over x values nought, one and two, the slope is three halves, which is 1.5.

## Why least squares is popular

The least-squares estimate is unique, easy to compute and has a clean statistical interpretation when the gaps are independent errors of equal variance. It is the maximum-likelihood fit under a Gaussian error model, which is why it is the default in science. Its weakness is sensitivity to outliers, because a single large gap is squared and can dominate the sum.

## Theorem (discrete least squares minimises the residual sum)

For data $(x_i,y_i)$ and a model linear in its parameters, the least-squares fit minimises $\sum_i(y_i-p(x_i))^2$; with the design matrix $A$ having rows $(1,x_i)$ the normal equations $A^{\mathsf T}Ac=A^{\mathsf T}y$ give the coefficients.

## Proof

The objective is $\|Ac-y\|^2=c^{\mathsf T}A^{\mathsf T}Ac-2c^{\mathsf T}A^{\mathsf T}y+y^{\mathsf T}y$, a convex quadratic whose gradient $2A^{\mathsf T}Ac-2A^{\mathsf T}y$ vanishes exactly at the normal equations. Convexity makes the stationary point the global minimiser, and uniqueness holds when $A$ has full column rank.

## Worked example

**Step 1.** Data $(0,1),(1,2),(2,4)$ fitted by $a+bx$.
**Step 2.** $A^{\mathsf T}A=\begin{pmatrix}3&3\\3&5\end{pmatrix}$, $A^{\mathsf T}y=(7,10)$.
**Step 3.** $3a+3b=7$, $3a+5b=10$, so $b=1.5$, $a=0.8333$.

**Answer.** $y=0.8333+1.5x$, residuals $-0.1667$, $0.3333$, $-0.1667$.

**Check.** Residuals sum to zero and their dot product with the $x$ column is $0+0.3333-0.3333=0$, the orthogonality condition.

### Common mistake

fitting a straight line through the origin without the intercept column, which forces a worse residual sum and is not what the normal equations describe.
