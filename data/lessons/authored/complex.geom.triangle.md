# The triangle inequality for moduli

The triangle inequality |z+w| <= |z|+|w| follows from the geometry of vector addition.

## The inequality

The length of a sum is at most the sum of the lengths, with strict inequality unless the vectors point the same way.

## Squared form

Squaring gives \(|z+w|^{2}=|z|^{2}+|w|^{2}+2\operatorname{Re}(z\bar w)\), and the cross term is bounded by twice the product of the moduli.

## Equality case

Equality holds exactly when one vector is a nonnegative real multiple of the other.

To check your understanding, add the moduli, expand the square and test the direction.

The triangle inequality is the statement that a straight segment is the shortest route.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (equilateral criterion)

The triangle with vertices $z_1,z_2,z_3$ is equilateral exactly when
<!-- verify: equilateral triangle criterion characterizes equilateral triples, not an identity over arbitrary triples -->
$$z_1^{2}+z_2^{2}+z_3^{2}=z_1z_2+z_2z_3+z_3z_1 .$$

## Proof

After translating and scaling, put $z_1=0$ and $z_2=1$. The third vertex of an equilateral triangle on the segment from 0 to 1 is $\omega=e^{i\pi/3}=\tfrac12+\tfrac{\sqrt3}{2}i$ or $\omega^{2}$. Substituting $0,1,\omega$: the left side is $1+\omega^{2}$ and the right side is $\omega$, and $\omega$ satisfies $\omega^{2}-\omega+1=0$, so the identity holds; the other orientation satisfies the same identity with $\omega^{2}$. Conversely the identity rearranges to $(z_1-z_2)^{2}+(z_2-z_3)^{2}+(z_3-z_1)^{2}=0$, which forces the three squared side vectors to be the three cube roots of one common value and thus the three side lengths to be equal.

## Worked example

Test $z_1=0$, $z_2=1$, $z_3=\tfrac12+\tfrac{\sqrt3}{2}i$.

**Step 1.** Squares: 0, 1, and $\omega^{2}=-\tfrac12+\tfrac{\sqrt3}{2}i$; the sum is $\tfrac12+\tfrac{\sqrt3}{2}i=\omega$.

**Step 2.** Products: 0, $\omega$, 0; the sum is $\omega$.

**Answer.** The identity holds, so the triangle is equilateral.

**Check.** All three sides are 1 in modulus. Agreement.

### Common mistake

Using the identity with the side vectors instead of the vertices. The side-vector form is $\sum (z_{k+1}-z_k)^{2}=0$; applied to the vertices of a right isosceles triangle it is nonzero, which is the expected refusal.
