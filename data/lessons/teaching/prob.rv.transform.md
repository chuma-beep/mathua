# Transformations of Random Variables

**Transformation:** If $Y = g(X)$ for a strictly monotone differentiable $g$, then the density of $Y$ is $f_Y(y) = f_X(g^{-1}(y))\,|\tfrac{d}{dy}g^{-1}(y)|$.

## Changing variables

A transformation moves probability mass from the scale of $X$ to the scale of $Y$. The inverse function relocates the density, and the derivative of the inverse corrects for how much the transformation stretches or compresses the axis. The absolute value keeps the density positive regardless of whether $g$ increases or decreases, and the correction is the smooth change-of-variables factor from calculus.

## Worked: a linear map

If $X$ is uniform on the unit interval then $Y = aX + b$ is uniform on the interval from $b$ to $a + b$. The inverse is $y \mapsto (y - b)/a$, whose derivative is constant, so the density stays constant and the interval simply moves and stretches. The probability that $Y$ is at most a value is then the same linear proportion as before the transformation.

## Variance under scaling

For a linear transformation the effect on the first two moments is exact: $E[aX + b] = aE[X] + b$ and $\operatorname{Var}(aX + b) = a^2\operatorname{Var}(X)$. The additive constant shifts the location and drops out of the variance, while the multiplier scales the spread by its square. This is the linear transformation rule in its most used form.

## Theorem (change of variables for monotone maps)

If $X$ has density $f_X$ and $g$ is strictly monotone with differentiable inverse, then $Y=g(X)$ has density $f_Y(y)=f_X\bigl(g^{-1}(y)\bigr)\bigl|\frac{d}{dy}g^{-1}(y)\bigr|$.

## Proof

For increasing $g$, $F_Y(y)=P(g(X)\le y)=P(X\le g^{-1}(y))=F_X(g^{-1}(y))$, and differentiating by the chain rule gives the formula with the positive derivative. For decreasing $g$, $P(g(X)\le y)=P(X\ge g^{-1}(y))=1-F_X(g^{-1}(y))$, and differentiating produces a minus sign, which is absorbed by the absolute value.

## Worked example

Let $X$ be uniform on $(0,1)$ and $Y=X^2$. Find the density of $Y$.

**Step 1.** $g(x)=x^2$ is increasing on $(0,1)$ with inverse $x=\sqrt y$ and derivative $1/(2\sqrt y)$.

**Step 2.** $f_Y(y)=1\cdot\frac{1}{2\sqrt y}$ for $0<y<1$.

**Step 3.** Check normalisation: $\int_0^1\frac{1}{2\sqrt y}dy=\bigl[\sqrt y\bigr]_0^1=1$.

**Answer.** $f_Y(y)=1/(2\sqrt y)$ on $(0,1)$ and 0 elsewhere.

**Check.** $E[Y]=\int_0^1\frac{\sqrt y}{2}dy=1/3$, matching $E[X^2]=1/3$ computed from the uniform distribution directly.

### Common mistake

forgetting the Jacobian factor, which would give $f_Y(y)=1$ on $(0,1)$ and the wrong expectation $1/2$.
