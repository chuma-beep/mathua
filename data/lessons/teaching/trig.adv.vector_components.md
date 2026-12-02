# Vector Components

## Breaking a Vector Apart

A vector with magnitude r and direction theta has horizontal component r cos(theta) and vertical component r sin(theta).

The components form a right triangle whose hypotenuse is the magnitude. The angle is measured from the positive horizontal axis.

A negative component means the vector points left or down, so keep the sign rather than taking an absolute value.

## From Components to Magnitude

The magnitude is the square root of the sum of the squares of the components. This is the Pythagorean theorem.

The direction is found from the tangent of the angle, with the quadrant adjusted for the signs of the components.

A 3-4-5 component pair has magnitude 5, which makes many textbook examples exact.

## Using Components

Components add separately: add the horizontal parts and add the vertical parts. The resultant is then rebuilt from the sums.

This separation is why vector problems are easier in components than with magnitudes and angles alone.

Check the resultant by estimating its direction from a sketch before computing the exact angle.

## Theorem (Components of a vector)

A vector of length $r$ at angle $\theta$ from the positive $x$-axis has components $(r\cos\theta, r\sin\theta)$, and conversely a vector $(x,y)$ has length $\sqrt{x^2+y^2}$ and direction $\arctan(y/x)$ adjusted by quadrant.

## Proof

The position vector is the hypotenuse of a right triangle with legs the components, so the components are the projections $r\cos\theta$ and $r\sin\theta$. Conversely, the length is the distance from the origin and the direction is the angle measured to the point, with the arctangent giving the reference angle and the signs of $x, y$ selecting the quadrant.

## Worked example

Resolve a force of $50$ N at $120^\circ$ into components.

**Step 1.** $\cos 120^\circ = -1/2$ and $\sin 120^\circ = \sqrt3/2$.

**Step 2.** Components $(-25, 25\sqrt3) \approx (-25, 43.30)$.

**Step 3.** The length is $\sqrt{625 + 1875} = 50$, as required.

**Answer.** The force is $(-25, 43.30)$ N.

**Check.** The negative $x$-component reflects the obtuse angle, and the magnitude returns the original $50$ N.

### Counterexample

Using the reference angle instead of the actual angle loses the signs, and the vector points the wrong way. A force at $120^\circ$ has reference angle $60^\circ$, whose cosine is positive; using it gives $(25, 43.30)$, a different direction. The components require the quadrant, not just the magnitude of the angle.
