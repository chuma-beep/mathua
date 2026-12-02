# The ambiguous case

## Why side-side-angle is not enough

Two sides and an angle determine a triangle when the angle is between the sides. When it is not, the
same three numbers can describe two different triangles, and that is not a failure of arithmetic:
the sine of an angle and the sine of its supplement are equal, so an angle recovered from a sine has
two candidates.

A side-side-angle triple is therefore genuinely open.

## The height decides

The pair of the non-included angle \(A\) and the side \(b\) opposite the other angle fixes a height.
Dropping a perpendicular from the far end of \(b\) gives \(h = b\sin A\), and the remaining side
\(a\), which is opposite \(A\), has to reach from the third vertex to that perpendicular's line.

Comparing \(a\) with \(h\) and with \(b\) is the whole test. A side shorter than the height never
reaches the opposite ray. A side between the height and \(b\) reaches it twice, once on each side of
the perpendicular, and those are the two triangles. A side at least as long as \(b\) reaches it
once, because the only candidate angle left is the acute one.

## Counting the triangles

A side exactly equal to the height is the boundary: it meets the ray once, at a right angle, so it
gives one triangle. That case is easy to miss, because it is the one value where the two
possibilities collapse rather than disappear.

The test is worth running before any angle is computed, since the answer to a side-side-angle
question is sometimes just this count.

## Theorem (The ambiguous case of the sine rule)

Given two sides $a, b$ and a non-included angle $A$, the number of triangles is determined by the height $h = b\sin A$: none if $a < h$, one if $a = h$ or $a \ge b$, and two if $h < a < b$.

## Proof

The side $b$ and angle $A$ fix a ray from one endpoint; the third vertex lies on the other side of $A$ at distance $a$ from the far endpoint, which is a circle of radius $a$. The circle meets the ray in zero, one or two points according to whether $a$ is below the distance to the ray, equal to it, or above it but less than $b$. The right-triangle threshold is exactly $h = b\sin A$.

## Worked example

Take $A = 30^\circ$, $b = 10$ and $a = 4$.

**Step 1.** $h = 10\sin 30^\circ = 5$.

**Step 2.** Since $a = 4 < 5$, the circle does not reach the ray.

**Step 3.** No triangle satisfies the data.

**Answer.** There are no solutions.

**Check.** The law of sines would require $\sin B = b\sin A/a = 5/4 > 1$, which is impossible, confirming the geometric count.

### Counterexample

Applying the law of sines and taking the principal arcsine silently selects one of two possible triangles. With $A = 30^\circ$, $b = 10$, $a = 6$ we get $\sin B = 5/6$, giving $B \approx 56.4^\circ$ or $B \approx 123.6^\circ$; both satisfy the data and produce different third sides. Reporting only the acute value is a genuine loss of a solution.
