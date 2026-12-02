# Power-Reduction Formulas

**Power reduction:** identities that replace a squared sine or cosine by a first-power expression in the double angle, lowering the degree at the cost of doubling the angle.

## The two squares

The square of the sine of an angle is half of one minus the cosine of twice the angle, and the square of the cosine is half of one plus the cosine of twice the angle. Both come from the double-angle formula for the cosine, which expresses the cosine of twice the angle as one minus twice the square of the sine, and the two versions are solved for the squares. The tangent squared follows by dividing the sine square by the cosine square.

## Higher powers

Repeated application lowers any even power. A fourth power is the square of a square, so applying the reduction twice leaves a constant, a cosine of twice the angle, and a cosine of four times the angle. The odd powers keep one factor of the function and reduce the remaining even power. This is the standard way to prepare a power of a trigonometric function for integration, because first powers and cosines of multiple angles have elementary antiderivatives.

## Worked reading

Given the cosine of twice an angle as an exact fraction, the square of the sine is one minus that fraction, divided by two. A cosine of seven twenty-fifths therefore gives a sine square of nine twenty-fifths, so the sine itself is three fifths, with the sign decided by the quadrant of the original angle. The computation never needs a calculator, because the reduction keeps the values exact.

## Theorem (Power-reduction formulas)

$\sin^2\theta = \frac{1 - \cos 2\theta}{2}$, $\cos^2\theta = \frac{1 + \cos 2\theta}{2}$, and $\sin^2\theta\cos^2\theta = \frac{1 - \cos 4\theta}{8}$. These lower the degree without changing the value.

## Proof

Each is a rearrangement of a double-angle identity: $\cos 2\theta = 1 - 2\sin^2\theta$ gives the sine form and $\cos 2\theta = 2\cos^2\theta - 1$ the cosine form. The product form follows by multiplying the two and applying the double-angle formula again to $\sin^2 2\theta$.

## Worked example

Rewrite $\sin^4\theta$ as a sum of cosines.

**Step 1.** $\sin^4\theta = (\sin^2\theta)^2 = \left(\frac{1 - \cos 2\theta}{2}\right)^2$.

**Step 2.** Expand: $\frac14 - \frac12\cos 2\theta + \frac14\cos^2 2\theta$.

**Step 3.** Replace $\cos^2 2\theta$ by $\frac{1 + \cos 4\theta}{2}$, giving $\frac38 - \frac12\cos2\theta + \frac18\cos4\theta$.

**Answer.** $\sin^4\theta = \frac38 - \frac12\cos 2\theta + \frac18\cos 4\theta$.

**Check.** At $\theta = 0$ both sides are $0$, and at $\theta = \pi/2$ the right side is $\frac38 + \frac12 + \frac18 = 1$, matching $\sin^4(\pi/2) = 1$.

### Counterexample

Reduction is not the same as replacing the function by its average, and a wrong constant shifts every integral. The average of $\sin^2$ is $1/2$, which the formula gives as the constant term, but $\sin^2\theta$ itself oscillates between $0$ and $1$; using $1/2$ as an identity is false at $\theta = \pi/2$, where the sine squared is $1$.
