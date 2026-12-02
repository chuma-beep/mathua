# Quadratic regression

Quadratic regression fits a parabola \(y = ax^2 + bx + c\) to a set of points. The three coefficients are chosen so that the squared vertical distances from the points to the curve are as small as possible.

## The leading coefficient

The coefficient \(a\) controls the curvature and the direction of opening. A positive \(a\) opens upward, a negative \(a\) opens downward, and a larger magnitude makes the parabola narrower.

In a least-squares fit the coefficient is found by solving the normal equations. The equations come from setting the partial derivatives of the squared error to zero, which produces one linear equation for each coefficient.

When the data lie exactly on a parabola, the fit recovers the coefficients without error. Substituting any three points that are not collinear determines a unique parabola, and the remaining points must agree with it.

## The constant term

The constant term is the fitted value at \(x = 0\). If the data include the point \((0, y_0)\), the constant term is \(y_0\) in an exact fit.

The constant term does not describe the vertex or the curvature. It only fixes the height where the parabola crosses the y-axis, and shifting every y-value by a constant shifts \(c\) by the same amount.

For the points \((-1, 0)\), \((0, -3)\) and \((1, -4)\), the exact fit has \(c = -3\). The other coefficients then follow from the two remaining equations.

## A predicted value

Prediction substitutes a new input into the fitted equation. For a quadratic, the arithmetic is one square, one product and one addition.

With \(y = 2x^2 - 3x + 1\), the prediction at \(x = 4\) is \(2 \times 16 - 3 \times 4 + 1 = 21\). The same equation gives 1 at \(x = 0\) and 0 at \(x = 1\).

A prediction is only as good as the model. A parabola can fit a curved pattern well inside the data range and still mislead outside it, so extrapolation needs a reason beyond the coefficient values.

## Theorem (fitting a quadratic exactly through three points)

Three data points with distinct $x$-coordinates determine a unique quadratic $y=ax^2+bx+c$, found by solving the three linear equations obtained by substitution.

## Proof

Substituting each point gives a linear system in $(a,b,c)$ whose matrix is the Vandermonde matrix on the three $x$-values. Its determinant is $\prod_{i<j}(x_j-x_i)$, nonzero when the $x$-coordinates are distinct, so the system has a unique solution.

## Worked example

Fit $(-1,2)$, $(0,1)$, $(1,4)$.

**Step 1.** Substituting: $a-b+c=2$, $c=1$, $a+b+c=4$.

**Step 2.** With $c=1$: $a-b=1$ and $a+b=3$.

**Step 3.** Adding gives $2a=4$, so $a=2$ and $b=1$.

**Answer.** $y=2x^2+x+1$.

**Check.** At $x=-1$: $2-1+1=2$; at $0$: $1$; at $1$: $2+1+1=4$.

### Common mistake

Using the least-squares formulas for a line on three points, which reports a best fit rather than the exact interpolant.
