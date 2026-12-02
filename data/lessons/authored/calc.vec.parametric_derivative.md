# The derivative of a parametrised curve

A parametrised curve describes a path by giving each coordinate as a function of a third variable, \(t\), which is why it can carry loops and vertical stretches that a graph cannot.

## Dividing the derivatives

For \(x = x(t)\) and \(y = y(t)\), the slope of the path is

\[\frac{dy}{dx} = \frac{dy/dt}{dx/dt},\]

which is the chain rule read backwards. The derivative in \(t\) is a velocity, and the slope is the ratio of the vertical speed to the horizontal speed.

## The slope at a point

For \(x = t^2\) and \(y = t^3\) we have \(dx/dt = 2t\) and \(dy/dt = 3t^2\), so \(dy/dx = 3t/2\). At \(t = 2\) the slope is 3, and at \(t = -2\) it is \(-3\): the two points have the same coordinates, and the path passes through them with opposite slopes.

## Curves a graph cannot carry

A circle parametrised as \(x = \cos t\), \(y = \sin t\) has \(dy/dx = -\cot t\), which is undefined where \(\sin t = 0\) even though the circle is smooth there: at those points the tangent is vertical, so a slope does not exist and the parametrisation is the honest description. That is the practical reason to parametrise: the path keeps its tangent where \(dy/dx\) does not.

## Theorem (Slopes of parametric curves)

Let \(x(t)\) and \(y(t)\) be differentiable on an interval, with \(x'(t) \neq 0\). Then the slope of the curve at the point corresponding to \(t\) is
\[
\frac{dy}{dx} = \frac{y'(t)}{x'(t)} .
\]
If both derivatives are differentiable, the second derivative is
\[
\frac{d^{2}y}{dx^{2}} = \frac{x'(t)\,y''(t) - y'(t)\,x''(t)}{\bigl(x'(t)\bigr)^{3}} .
\]

## Proof

The first formula is the chain rule applied to \(y = y(t)\) and \(t = t(x)\): \(\frac{dy}{dx} = \frac{dy}{dt}\frac{dt}{dx}\), and \(\frac{dt}{dx} = 1/\frac{dx}{dt}\). For the second, differentiate \(\frac{dy}{dx} = y'(t)/x'(t)\) with respect to \(x\), which means dividing its \(t\)-derivative by \(x'(t)\):
\[
\frac{d}{dt}\frac{y'}{x'} = \frac{y''x' - y'x''}{(x')^{2}}, \qquad
\frac{d^{2}y}{dx^{2}} = \frac{1}{x'}\cdot\frac{y''x' - y'x''}{(x')^{2}} .
\]
This simplifies to the stated quotient.

## Worked example

For \(x(t) = t^{2}\) and \(y(t) = t^{3}\), find the slope and the second derivative at \(t = 1\). Here \(x' = 2t\) and \(y' = 3t^{2}\), so
\[
\frac{dy}{dx} = \frac{3t^{2}}{2t} = \frac{3t}{2},
\]
which equals \(3/2\) at \(t = 1\). Also \(x'' = 2\) and \(y'' = 6t\), so
\[
\frac{d^{2}y}{dx^{2}} = \frac{2t \cdot 6t - 3t^{2}\cdot 2}{(2t)^{3}} = \frac{12t^{2} - 6t^{2}}{8t^{3}} = \frac{3}{4t},
\]
which equals \(3/4\) at \(t = 1\).

**Answer.** Slope \(3/2\), second derivative \(3/4\).

**Check.** Eliminating \(t\) gives \(y = x^{3/2}\) for \(x \ge 0\), whose derivatives are \(\frac32 x^{1/2} = 3/2\) and \(\frac34 x^{-1/2} = 3/4\) at \(x = 1\), in agreement.

### Common mistake

The second derivative is not \(y''/x''\). Dividing \(6t\) by \(2\) would give \(3\) at \(t=1\), but the correct value is \(3/4\). The extra division by \(x'\) comes from differentiating with respect to \(x\), not \(t\).
