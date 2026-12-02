# Areas of Circular Segments

## Sector and Triangle

A circular segment is the region between a chord and its arc. It is the sector minus the triangle formed by the two radii and the chord.

The sector area is the fraction of the circle given by the central angle, and the triangle area uses half the product of the radii and the sine of the angle.

For a right central angle, the triangle is right isosceles and its area is half the square of the radius.

## Computing a Segment

Subtract the triangle area from the sector area, keeping the same units throughout.

For a 90 degree angle, the sector is a quarter of the circle and the triangle is half the square of the radius.

An exact answer may contain pi. A decimal answer should state the number of places used.

## Recovering a Radius

If the segment area and angle are known, work backward through the sector and triangle formulas.

For a quarter circle, the sector area coefficient is pi times the radius squared divided by four, which makes the radius easy to isolate.

Check that the recovered radius is positive and that the segment area is smaller than the sector area.

## Theorem (Area of a circular segment)

The segment cut off by a chord subtending angle $\theta$ at the centre has area $\frac12 r^2(\theta - \sin\theta)$.

## Proof

The segment is the sector minus the isosceles triangle formed by the two radii and the chord. The sector has area $\frac12 r^2\theta$, and the triangle has area $\frac12 r^2\sin\theta$ by the included-angle formula. Subtracting gives the stated expression.

## Worked example

Find the area of the segment for $r = 4$ and $\theta = \pi/2$.

**Step 1.** Sector: $\frac12\cdot16\cdot\pi/2 = 4\pi$.

**Step 2.** Triangle: $\frac12\cdot16\cdot\sin(\pi/2) = 8$.

**Step 3.** Segment: $4\pi - 8 \approx 4.566$.

**Answer.** The segment area is $4\pi - 8$ square units.

**Check.** The value is positive since $\pi > 2$, and it is less than the sector area $4\pi$, as a difference of positive parts must be.

### Counterexample

The formula is only valid for $\theta \le 2\pi$ and for the minor segment unless interpreted carefully. For $\theta$ close to $2\pi$ the expression is positive and large, giving the area of the region outside the chord rather than the small sliver; taking the wrong side of the chord returns the complement. The geometry, not just the algebra, determines which segment is meant.
