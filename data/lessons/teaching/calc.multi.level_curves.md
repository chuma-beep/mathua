# Level Curves and Contour Diagrams

A level curve collects the points where a function of two variables has a fixed value. A contour diagram draws several level curves together.

## Level curves of a function

The level curve for value \(k\) is the set of points satisfying \(f(x,y)=k\). For \(f(x,y)=x^2+y^2\), the level curve \(k=25\) is a circle of radius 5. The level curve \(k=0\) is the single point at the origin.

A level curve can be empty. For \(f(x,y)=x^2+y^2\), there is no level curve for \(k=-1\) because the output is never negative. The range determines which levels are possible.

## Circles, lines and hyperbolas

Different functions produce different level-curve families. \(x^2+y^2=k\) gives circles for \(k>0\). \(x+y=k\) gives parallel lines. \(x^2-y^2=k\) gives hyperbolas, and \(x^2-y^2=0\) gives the two lines \(y=\pm x\).

For \(x^2-y^2=16\) and \(x=5\), the equation gives \(25-y^2=16\), so \(y^2=9\). The two points have \(y=3\) and \(y=-3\). Both lie on the same level curve.

## Reading a contour diagram

A contour diagram labels level curves by their values. Moving from one curve to the next changes the output by the contour interval. The gradient is perpendicular to the level curve and points toward increasing values.

If contours are close together, the surface is steep. If they are far apart, it is gentle. A closed contour with no other contours inside it often signals a local maximum or minimum, but the labels must be checked before deciding which.

## Theorem (the gradient is normal to a level curve)

Let $f$ be differentiable on an open set and let $c$ be a regular value, meaning $\nabla f\neq 0$ at every point of $S=\{f=c\}$. Then $S$ is locally a smooth curve and $\nabla f(p)$ is perpendicular to its tangent line at each $p\in S$.

## Proof

Let $\gamma(t)=(x(t),y(t))$ parametrise a smooth curve inside $S$ with $\gamma(0)=p$ and $\gamma'(0)\neq0$. Because $f(\gamma(t))=c$ for all $t$, differentiating gives
$$\frac{d}{dt}f(\gamma(t))=\nabla f(p)\cdot\gamma'(0)=0 .$$
So $\nabla f(p)$ is orthogonal to every tangent vector $\gamma'(0)$, and the tangent line is the orthogonal complement of $\nabla f(p)$. Regularity makes $\nabla f(p)$ a nonzero normal, so the tangent line at $p$ is $\nabla f(p)\cdot\big((x,y)-p\big)=0$.

## Worked example

Take $f(x,y)=x^2+4y^2$ and the level $c=4$, which is the ellipse $x^2/4+y^2=1$.

**Step 1.** $\nabla f=(2x,8y)$.

**Step 2.** At $p=(0,1)$ the gradient is $(0,8)$, so the tangent line satisfies $(0,8)\cdot(x,y-1)=0$, that is $y=1$.

**Step 3.** The ellipse's top point is $(0,1)$ and its tangent there is horizontal, as the normal-direction argument predicts.

**Step 4.** At $p=(\sqrt2,\tfrac{1}{\sqrt2})$ we get $\nabla f=(2\sqrt2,4\sqrt2)$, a normal with slope $2$, so the tangent slope is $-\tfrac12$.

**Answer.** The tangent at $(0,1)$ is $y=1$ and the tangent at $(\sqrt2,\tfrac{1}{\sqrt2})$ has slope $-\tfrac12$.

**Check.** Parametrise the ellipse by $\gamma(t)=(2\cos t,\sin t)$. At $t=\pi/2$ we get $(0,1)$ and $\gamma'=(-2,0)$, horizontal. At $t=\pi/4$ we get $(\sqrt2,\tfrac{1}{\sqrt2})$ and $\gamma'=(-\sqrt2,\tfrac{1}{\sqrt2})$, slope $-\tfrac12$.

### Common mistake

Writing the tangent line as $\nabla f\cdot(x,y)=0$ uses a line through the origin; the line must pass through $p$, so the correct form is $\nabla f(p)\cdot\big((x,y)-p\big)=0$.
