# Reflection in the axes

Conjugation reflects across the real axis, and negation of the conjugate reflects across the imaginary axis.

## Real axis

\(\bar z=a-bi\) has the same real part and the opposite imaginary part, so it is the mirror image in the real axis.

## Imaginary axis

\(-\bar z=-a+bi\) reflects \(z\) in the imaginary axis.

## Two reflections

Applying the same reflection twice returns the original point, and composing the two axis reflections gives a half turn.

To check your understanding, conjugate a point, negate the conjugate and apply twice.

Conjugation is reflection, and units generate the symmetries of the square.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (reflection in a line through the origin)

Reflection in the line through the origin making angle $\theta$ with the real axis is $z\mapsto e^{2i\theta}\overline z$.

## Proof

Write $z=re^{i\varphi}$. Reflection fixes the direction $\theta$ and negates the angle offset, sending $\varphi$ to $2\theta-\varphi$. Then $e^{2i\theta}\overline z=e^{2i\theta}re^{-i\varphi}=re^{i(2\theta-\varphi)}$, matching the reflected argument. Two points on the line, $0$ and $e^{i\theta}$, are fixed, and angles are preserved, so the map is the reflection.

## Worked example

Reflect $z=3+i$ in the line $y=x$.

**Step 1.** The line has $\theta=\tfrac{\pi}{4}$, so $e^{2i\theta}=e^{i\pi/2}=i$.

**Step 2.** $\overline z=3-i$.

**Step 3.** $i(3-i)=3i-i^{2}=1+3i$.

**Answer.** The image is $1+3i$.

**Check.** Swapping coordinates is the reflection in $y=x$, and $(3,1)$ becomes $(1,3)$. Agreement.

### Common mistake

Using $e^{i\theta}\overline z$ instead of $e^{2i\theta}\overline z$. The half angle reflects the line, not the point, and sends $3+i$ to $i(3-i)/\sqrt2$-scaled nonsense rather than a point with integer coordinates.
