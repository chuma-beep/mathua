# A line through two points

Two points determine a line, and the slope-intercept form needs two numbers: the slope and the intercept. Both come from the coordinates, and the subtraction order must match on top and bottom.

## Slope first

The slope is the change in \(y\) divided by the change in \(x\):

\[
m=\frac{y_2-y_1}{x_2-x_1}.
\]

Subtract the coordinates in the same order in the numerator and the denominator. Reversing one subtraction and not the other changes the sign, which is the commonest error in this topic.

## Point into the equation

Write \(y=mx+b\) and substitute one known point. With \(m\) already known, the only unknown is \(b\), so

\[
b=y_1-mx_1.
\]

Either point gives the same \(b\). A useful check is to substitute the second point as well; if the equation fails there, the slope or the intercept is wrong.

## Checking the line

A finished answer should pass both points and show the slope read from the equation. Substitute both coordinates: the two sides must be equal. If the question asks only for the right-hand side, enter the expression and not the whole equation.

The intercept is where the line crosses the \(y\)-axis, so it is the value of \(y\) at \(x=0\). That is exactly what \(b\) measures, and it is why the point \((0,b)\) is always on the line.

## Theorem (the line through two points)

The line through distinct $(x_1,y_1)$ and $(x_2,y_2)$ with $x_1\neq x_2$ has slope $m=(y_2-y_1)/(x_2-x_1)$ and equation $y-y_1=m(x-x_1)$. If $x_1=x_2$ the line is $x=x_1$.

## Proof

Every point on the line must have the same slope to $(x_1,y_1)$ as the second given point, which is the equation $m=(y-y_1)/(x-x_1)$ rewritten. Conversely any point satisfying it lies on the unique line through the two data, so the equation describes exactly that line.

## Worked example

Find the line through $(2,1)$ and $(5,7)$.

**Step 1.** $m=(7-1)/(5-2)=6/3=2$.

**Step 2.** Point-slope: $y-1=2(x-2)$.

**Step 3.** Simplify: $y=2x-3$.

**Answer.** $y=2x-3$.

**Check.** At $x=5$: $10-3=7$, matching the second point.

### Common mistake

Computing the slope correctly but substituting the wrong point into the point-slope form, which shifts the line.
