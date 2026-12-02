# Least-squares regression line

A least-squares line summarizes a set of points by minimizing the sum of squared vertical distances from the points to the line.

## The least-squares line

The line has the form \(\hat y=mx+b\). The slope measures the predicted change in \(y\) for a one-unit increase in \(x\).

The least-squares slope is not simply the slope between the first and last points. Every point contributes through the residuals.

## The intercept and the mean point

The least-squares line always passes through the mean point \((\bar x,\bar y)\). Once the slope is known, the intercept follows from \(b=\bar y-m\bar x\).

With symmetric \(x\)-values and residuals that cancel, the slope and intercept are the underlying values used to build the data.

## Using the line

Substitute an \(x\)-value into \(\hat y=mx+b\) to predict \(y\). Extrapolation far outside the data is less reliable than interpolation.

A prediction is a summary of the pattern, not a guarantee. Check whether the point lies inside the range of the observed data.

## Theorem (the least-squares line)

For data $(x_i,y_i)$, $i=1,\dots,n$, the line $y=a+bx$ minimising $\sum(y_i-a-bx_i)^2$ has
$$b=\frac{n\sum x_iy_i-\sum x_i\sum y_i}{n\sum x_i^2-(\sum x_i)^2},\qquad a=\bar y-b\bar x.$$

## Proof

The sum of squares is a convex quadratic in $(a,b)$; setting its partial derivatives to zero gives the normal equations $na+b\sum x_i=\sum y_i$ and $a\sum x_i+b\sum x_i^2=\sum x_iy_i$. Solving the $2\times2$ system by elimination produces the stated formulas, and convexity makes the stationary point the unique minimum.

## Worked example

Fit $(1,2)$, $(2,3)$, $(3,5)$.

**Step 1.** $n=3$, $\sum x=6$, $\sum y=10$, $\sum xy=2+6+15=23$, $\sum x^2=14$.

**Step 2.** $b=(69-60)/(42-36)=9/6=1.5$.

**Step 3.** $a=10/3-1.5(2)=3.3333-3=0.3333$.

**Answer.** $y=0.3333+1.5x$, predicting $1.8333$, $3.3333$, $4.8333$.

**Check.** Residuals $0.1667$, $-0.3333$, $0.1667$ sum to zero and their dot product with $(1,2,3)$ is $0.1667-0.6667+0.5=0$, the orthogonality condition.

### Common mistake

Averaging the pairwise slopes of consecutive points; that fits a different line unless the data are exactly linear.
