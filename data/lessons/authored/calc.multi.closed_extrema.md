# Extrema on a closed region

## Interior and boundary

A maximum on a closed region can happen in two places: at an interior critical point, or somewhere on the boundary. Both have to be checked, and the boundary is where the work usually is.

For a function that decreases away from the origin over a disc, the interior point at the centre wins and the boundary can be dismissed by the shape of the function rather than computed.

## The closed-region theorem

A continuous function on a closed and bounded region always attains a maximum and a minimum. That is the extreme value theorem, and it is what guarantees the search will succeed: for an open region the same function might approach a maximum without reaching it.

The theorem says a maximum exists, not where it is, so it is a licence to look rather than a method.

## Checking both

The method is to find the interior critical points, then restrict the function to the boundary and find its extrema there, and finally compare the values. On a circular boundary the restriction usually becomes a one-variable problem.

For a bowl whose only critical point is at the centre and whose values fall as the variables grow, the boundary step can be skipped, but the reason should be stated rather than assumed.

## Theorem (extreme value theorem on a compact set)

A continuous function on a nonempty compact subset $K\subset\mathbb{R}^n$ attains a maximum and a minimum on $K$. If $K$ is the closure of a bounded open set with smooth boundary, the extrema occur either at interior critical points or on the boundary.

## Proof

Continuity sends compact sets to compact sets, and a compact subset of $\mathbb{R}$ contains its infimum and supremum, which are therefore attained. For the location statement: an interior extremum of a differentiable function has zero gradient by the one-variable argument applied along each coordinate line, so the only interior candidates are critical points; everything else lies on the boundary.

## Worked example

Maximise and minimise $f(x,y)=x+y$ on the closed unit disc $x^2+y^2\le1$.

**Step 1.** Interior critical points: $\nabla f=(1,1)$ is never zero, so none exist.

**Step 2.** On the boundary use $x=\cos t$, $y=\sin t$, giving $f=\cos t+\sin t=\sqrt2\cos(t-\pi/4)$.

**Step 3.** This ranges over $[-\sqrt2,\sqrt2]$, attained at $t=\pi/4$ and $t=5\pi/4$.

**Answer.** Maximum $\sqrt2$ at $(1/\sqrt2,1/\sqrt2)$, minimum $-\sqrt2$ at $(-1/\sqrt2,-1/\sqrt2)$.

**Check.** Cauchy–Schwarz gives $x+y\le\sqrt2\sqrt{x^2+y^2}\le\sqrt2$ with equality exactly when $(x,y)$ is parallel to $(1,1)$ and on the circle.

### Common mistake

Forgetting the boundary. On the open disc $f=x+y$ has no maximum at all: the supremum $\sqrt2$ is approached but never reached, which is exactly what compactness supplies.
