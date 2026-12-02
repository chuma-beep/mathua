# Parametric equations of conics

A conic can be described by a parameter instead of a single implicit equation. The parameter traces the curve as it varies.

## Parametric coordinates

A circle uses cosine and sine. An ellipse scales those coordinates by its semi-axes. A hyperbola uses hyperbolic functions or a rational parameterization.

## Eliminating the parameter

Solve one coordinate for the parameter and substitute into the other. The result is the implicit equation of the conic. The parameter range determines which arc is traced.

## Identifying the conic

The squared terms and their signs identify the conic type. Equal positive coefficients give a circle. Different positive coefficients give an ellipse and opposite signs give a hyperbola.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (parametric form of an ellipse)

Every point of $\frac{x^2}{a^2}+\frac{y^2}{b^2}=1$ is $(a\cos t,b\sin t)$ for a unique $t\in[0,2\pi)$, and the parametrisation is one-to-one on that interval.

## Proof

Substituting gives $\cos^2t+\sin^2t=1$, so every $t$ yields a point of the ellipse. Conversely, given $(x,y)$ on the ellipse, set $\cos t=x/a$ and $\sin t=y/b$; the ellipse equation makes these consistent with $\cos^2+\sin^2=1$, so such a $t$ exists, and it is unique modulo $2\pi$.

## Worked example

$\frac{x^2}{9}+\frac{y^2}{4}=1$ with $a=3$, $b=2$.

**Step 1.** At $t=\pi/3$, $x=3\cdot\frac12=1.5$ and $y=2\cdot\frac{\sqrt3}{2}=\sqrt3\approx1.732$.

**Step 2.** Check the equation: $2.25/9+3/4=0.25+0.75=1$.

**Step 3.** At $t=\pi$, the point is $(-3,0)$; at $t=3\pi/2$ it is $(0,-2)$.

**Answer.** The point at $t=\pi/3$ is $(1.5,\sqrt3)$, on the ellipse.

**Check.** $t$ and $t+2\pi$ give the same point, and $t$ and $-t$ give mirrored points, as the symmetry of the ellipse requires.

### Common mistake

Using $(a\sin t,b\cos t)$ interchangeably with $(a\cos t,b\sin t)$ without tracking where $t=0$ lands; the two trace the same curve in opposite directions from different starting points.
