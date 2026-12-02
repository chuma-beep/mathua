# Rotation by multiplication

Multiplication by i rotates the plane by ninety degrees about the origin. Repeated multiplication cycles through four positions.

## Quarter turns

Multiplying \(z=a+bi\) by \(i\) gives \(-b+ai\), which swaps the coordinates and changes one sign.

## Coordinates

The four products \(z,iz,-z,-iz\) form a square centred at the origin.

## Cycles

Four quarter turns return every point to itself, so the rotation has order four.

To check your understanding, apply one quarter turn, list the four positions and count the applications.

The imaginary unit is the quarter-turn operator of the plane.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (rotation about a point)

Rotation by angle $\theta$ about the point $c$ is $z\mapsto c+e^{i\theta}(z-c)$.

## Proof

Translate $c$ to the origin, rotate there by multiplying by $e^{i\theta}$, and translate back. The composite $z\mapsto z-c\mapsto e^{i\theta}(z-c)\mapsto c+e^{i\theta}(z-c)$ preserves distances and angles and fixes $c$, so it is the stated rotation.

## Worked example

Rotate $z=2+i$ by $90^{\circ}$ about $c=i$.

**Step 1.** $z-c=2$.

**Step 2.** $e^{i\pi/2}\cdot2=2i$.

**Step 3.** Add $c$: $2i+i=3i$.

**Answer.** The image is $3i$.

**Check.** The vector from $i$ to $2+i$ is $(2,0)$; rotating by $90^{\circ}$ gives $(0,2)$, whose endpoint is $i+2i=3i$. Agreement.

### Common mistake

Rotating the point rather than the vector from the centre, which gives $i(2+i)=-1+2i$. That is rotation about the origin, a different motion.
