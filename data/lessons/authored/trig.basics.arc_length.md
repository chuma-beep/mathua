# Arc length

## Radians measure the arc

A radian is defined by the circle itself: one radian is the angle that cuts an arc as long as the
radius. That definition is what makes radians the natural unit for arc length, because the angle in
radians and the arc it cuts on a unit circle are literally the same number.

So an angle of 2 radians on a circle of radius 1 cuts an arc of length 2. Scaling the
circle scales the arc, and nothing else changes.

## The arc length formula

Arc length is the radius times the angle in radians: \(s = r\theta\). The radius sets the size of
the circle and the angle sets the fraction of it that the arc covers, so their product is the
length. A radius of 6 with an angle of \(\pi/3\) gives \(s = 6 \cdot \pi/3 = 2\pi\).

The angle has to be in radians for this to work without a correction term. Mixing a degree measure
into the formula gives an arc far too long, because a degree is a smaller unit than the formula
expects.

## Why degrees would need a factor

The radian formula is the clean one, and the degree version shows why. In degrees the same relation
is \(s = \pi r \theta / 180\), where the fraction \(\pi/180\) is exactly the conversion from degrees
to radians.

So the formula does not change; the unit does. Working in radians keeps the conversion factor at 1 and leaves \(s = r\theta\) free to be read off directly.

## Theorem (Arc length in radians and degrees)

For a circle of radius $r$ and central angle $\theta$ in radians, the arc length is $s = r\theta$. In degrees the formula is $s = \frac{\pi r\theta}{180}$.

## Proof

The full circumference $2\pi r$ corresponds to angle $2\pi$, so proportionality gives $s = 2\pi r\cdot\frac{\theta}{2\pi} = r\theta$. The degree form follows by substituting $\theta_{\mathrm{rad}} = \pi\theta_{\mathrm{deg}}/180$.

## Worked example

Find the arc length on a circle of radius $7$ cm subtended by $72^\circ$.

**Step 1.** Convert: $72^\circ = 72\pi/180 = 2\pi/5$ radians.

**Step 2.** $s = 7\cdot2\pi/5 = 14\pi/5$ cm.

**Step 3.** Numerically about $8.80$ cm.

**Answer.** The arc length is $14\pi/5 \approx 8.80$ cm.

**Check.** The arc is one fifth of the circle, and $2\pi\cdot7/5 = 14\pi/5$, matching the proportion.

### Counterexample

Using the chord length formula instead of the arc formula understates the distance. For a central angle of $\pi/2$ on a unit circle the arc is $\pi/2 \approx 1.571$ while the chord is $\sqrt2 \approx 1.414$. The two agree only in the limit of small angles, and confusing them corrupts any measurement along a curve.
