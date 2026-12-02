# Compositions with Inverse Functions

## Function Followed by Its Inverse

For a value in the domain of the inverse, sin(arcsin x) equals x, and the same pattern holds for cosine and tangent.

The order matters. arcsin(sin x) returns a principal value, which may differ from x when x lies outside the principal range.

Always check that the inner value lies in the domain of the inverse before cancelling the functions.

## Different Functions

A composition such as sin(arccos x) does not cancel. Draw a right triangle with angle whose cosine is x and read the sine from the triangle.

If cos(theta) = x, then the adjacent side is x and the hypotenuse is one, so the opposite side is the square root of one minus x squared.

The sign of the result depends on the quadrant of the inverse value, so the principal range matters.

## Checking a Composition

Evaluate numerically when the exact form is uncertain. A composition that should equal x but does not is a sign of a range error.

Compositions of inverse functions are common in calculus substitutions, where the range choice determines the sign.

Write the domain restriction beside every answer; it is part of the result, not an afterthought.

## Theorem (Composing a trigonometric function with an inverse)

$\sin(\arcsin x) = x$ for $x \in [-1,1]$, but $\arcsin(\sin\theta) = \theta$ only when $\theta \in [-\pi/2,\pi/2]$. In general $\arcsin(\sin\theta)$ is the representative of $\theta$ in that interval under reflection.

## Proof

The first identity is the definition of the inverse on its domain. For the second, $\sin\theta$ determines $\theta$ only up to the reflection $\pi - \theta$ and multiples of $2\pi$; among those, exactly one lies in $[-\pi/2,\pi/2]$, and the inverse returns it. Reduction formulas compute that representative.

## Worked example

Evaluate $\arcsin(\sin(5\pi/6))$ and $\cos(\arccos(-3))$.

**Step 1.** $\sin(5\pi/6) = 1/2$.

**Step 2.** $\arcsin(1/2) = \pi/6$, not $5\pi/6$.

**Step 3.** $\arccos(-3)$ is undefined, so the second expression has no value.

**Answer.** The first is $\pi/6$, and the second is undefined.

**Check.** $\pi/6$ lies in $[-\pi/2,\pi/2]$ and has sine $1/2$, so it is the returned representative.

### Counterexample

The cancellation $\arcsin(\sin\theta) = \theta$ fails outside the branch, and pretending otherwise reverses a sign. For $\theta = 2\pi/3$ the value $\sin\theta = \sqrt3/2$ returns $\pi/3$, not $2\pi/3$, because the inverse cannot see the second quadrant. The composition is the identity only on the restricted domain, and the error is systematic for obtuse angles.
