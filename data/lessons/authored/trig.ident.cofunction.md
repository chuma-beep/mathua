# Cofunction identities

## Complements in a right triangle

A right triangle has one angle of \(90^{\circ}\), so its other two angles must add to \(90^{\circ}\).
Each is the complement of the other, and that pairing is the source of the cofunction identities.

The two acute angles see the same three sides from opposite ends. What is opposite one angle is
adjacent to the other, and the hypotenuse is shared.

## Sine and cosine swap

That exchange of opposite and adjacent is exactly the swap of sine and cosine. For an acute
\(\theta\),

\(\sin\theta = \cos(90^{\circ} - \theta)\) and \(\cos\theta = \sin(90^{\circ} - \theta)\).

The same pattern runs through the other pairs: tangent pairs with cotangent and secant with
cosecant, each with the complementary angle. Given \(\sin(32^{\circ}) = \cos(\varphi)\), the
identity forces \(\varphi = 90^{\circ} - 32^{\circ} = 58^{\circ}\).

## Why the name co-sine

The prefix "co" is short for complement. Cosine was named as the sine of the complementary angle,
which is why the identity is not a coincidence but a restatement of the definition.

Seeing the name that way also explains what the identities are for. They turn a function of an angle
larger than \(45^{\circ}\) into a function of a smaller one, which is how a trigonometric table was
shortened by half.

## Theorem (Cofunction identities)

$\sin(\pi/2 - \theta) = \cos\theta$, $\cos(\pi/2 - \theta) = \sin\theta$, $\tan(\pi/2 - \theta) = \cot\theta$, and the same pattern holds for every pair of cofunctions.

## Proof

The point at angle $\pi/2 - \theta$ is obtained from the point at $\theta$ by reflection in the line $y = x$, which swaps the coordinates. So the sine of the complement equals the cosine of the angle and vice versa. The ratios then give the tangent and cotangent relation, and the reciprocal pairs follow by inversion.

## Worked example

Use a cofunction identity to evaluate $\sin(60^\circ)$.

**Step 1.** $60^\circ = 90^\circ - 30^\circ$.

**Step 2.** $\sin(90^\circ - 30^\circ) = \cos 30^\circ$.

**Step 3.** $\cos 30^\circ = \sqrt3/2$.

**Answer.** $\sin 60^\circ = \sqrt3/2$.

**Check.** The standard $30$-$60$-$90$ triangle has the side opposite $60^\circ$ of length $\sqrt3$ and hypotenuse $2$, confirming $\sqrt3/2$.

### Counterexample

The cofunction identity uses the complement, not the supplement. Writing $\sin(\pi - \theta) = \cos\theta$ is false: at $\theta = \pi/6$ the sine of the supplement is $1/2$, while the cosine is $\sqrt3/2$. The supplement gives $\sin$, and the complement gives the cofunction; exchanging them swaps the sides of the triangle.
