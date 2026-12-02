# Optimization: closest point

The closest point on a line to a fixed point is found by minimizing the squared distance. The squared distance avoids the square root.

## Distance to a line

The distance from a point to a line is the perpendicular segment. The closest point is the foot of the perpendicular. Its coordinates can be found by projection or by calculus.

## The closest point

For the line y equals x, the closest point to a point on the perpendicular has coordinates equal to the average of the coordinates. The midpoint of the perpendicular segment gives the foot.

## Squared distance

Minimize the square of the distance to avoid the square root. The critical point of the squared distance is the same as the critical point of the distance. The second derivative confirms a minimum.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Closest point on a curve)

Let \(Q\) be a fixed point and let \(P(t)\) trace a differentiable curve. The squared distance
\[
D(t)=|P(t)-Q|^2
\]
is differentiable, and at an interior minimiser
\[
(P(t)-Q)\cdot P'(t)=0.
\]
Geometrically the segment from \(Q\) to the closest point meets the curve at a right angle. Endpoints of the parameter interval must be checked separately.

## Proof

Write \(D(t)=\sum_i (P_i(t)-Q_i)^2\). The chain rule gives
\[
D'(t)=2\sum_i (P_i(t)-Q_i)P_i'(t)=2(P(t)-Q)\cdot P'(t).
\]
At an interior minimum \(D'=0\), which is the stated orthogonality. Since squaring is increasing on \([0,\infty)\), minimising \(D\) and minimising the distance give the same point.

## Worked example

Find the point on the parabola \(y=x^2\) closest to \(Q=(0,1)\). A curve point is \((x,x^2)\), so
\[
D(x)=x^2+(x^2-1)^2=x^4-x^2+1.
\]
Then \(D'(x)=4x^3-2x=2x(2x^2-1)\), whose critical points are \(x=0\) and \(x=\pm 1/\sqrt2\). The values are \(D(0)=1\) and \(D(\pm1/\sqrt2)=3/4\), so the distance is \(\sqrt3/2\approx0.866\).

**Answer.** The closest points are \((\pm 1/\sqrt2,\,1/2)\), at distance \(\sqrt3/2\approx0.866\).

**Check.** At \(x=1/\sqrt2\) the vector from the point to \(Q\) is \((-1/\sqrt2,\,1/2)\) and the tangent is \((1,2x)=(1,\sqrt2)\). Their dot product is \(-1/\sqrt2+1/\sqrt2=0\), so the segment is perpendicular to the curve.

### Common mistake

Minimising the distance and minimising the squared distance are equivalent, but dropping the square root inside the derivative is not the same as ignoring it. A second error is to stop at the first critical point: \(x=0\) is a local maximum of \(D\) here, and the two symmetric minima must both be compared with the endpoints.
