# Signed angles and clockwise rotation

A signed angle records direction as well as size, with counterclockwise rotation positive and clockwise rotation negative.

## Positive and negative rotation

The sign attaches to the direction of the turn, so the same terminal side can be reached two ways.
An angle of -60 degrees is a clockwise turn of 60 degrees; its terminal side is the same as that
of 300 degrees. The sine follows the sign of the rotation: \(\sin(-60) = -0.8660\) and
\(\sin 300 = -0.8660\), both equal to \(-\sqrt{3}/2\).

## Coterminal angles

Angles that differ by whole turns are coterminal and share every trigonometric value. The family
for 45 degrees is \(45 + 360k\): 45, 405 and 765 going up; -315 and -675 going down. The family
for 300 degrees is 300, 660 and -60. Each member has the same sine, cosine and tangent, which is
why a solution set is usually written as a family rather than a list.

## Reducing a large negative angle

Add whole turns until the angle lands in a convenient range. For -1000 degrees, three turns add
1080, giving 80 degrees, so -1000 and 80 are coterminal and
\(\cos(-1000) = \cos 80 \approx 0.1736\). For -750 degrees, two turns add 720 and leave -30, which
is coterminal with 330. The cosine of that angle is 0.8660.

Reduce first, then evaluate. Keep the sign of the reduced angle throughout.

## Theorem (Signed angles and orientation)

A counterclockwise angle is positive and a clockwise angle is negative. For any angle, $\sin(-\theta) = -\sin\theta$ and $\cos(-\theta) = \cos\theta$, so the sign of an angle affects the sine and tangent but not the cosine.

## Proof

Negating the angle reflects the unit-circle point across the $x$-axis, which preserves the $x$-coordinate and negates the $y$-coordinate. The definitions of sine and cosine read off those coordinates, giving the two relations; tangent is the ratio, so its sign flips as well.

## Worked example

Compute $\sin(-30^\circ)$, $\cos(-30^\circ)$ and $\tan(-30^\circ)$.

**Step 1.** $\sin(30^\circ) = 1/2$, so $\sin(-30^\circ) = -1/2$.

**Step 2.** $\cos(30^\circ) = \sqrt3/2 = \cos(-30^\circ)$.

**Step 3.** The tangent is $-1/\sqrt3 = -\sqrt3/3$.

**Answer.** The values are $-1/2$, $\sqrt3/2$ and $-\sqrt3/3$.

**Check.** The point at $-30^\circ$ is $(\sqrt3/2, -1/2)$, on the unit circle, matching the computed coordinates.

### Counterexample

Orientation matters in the rotation formulas, and ignoring a sign reverses a rotation. Rotating a point by $-\pi/2$ and by $+\pi/2$ send $(1,0)$ to $(0,-1)$ and $(0,1)$ respectively; treating the two as equal would place every image on the wrong side. The sign of an angle is a real degree of freedom, not a convention to be discarded.
