# Conditional trigonometric identities

A conditional identity is an equation in trigonometric ratios that holds only when its angles satisfy a stated relation.

## Identities that need a condition

Without the condition the equation is simply false. The identity \(\sin^{2}A + \sin^{2}B = 1\)
holds when the two angles add to a right angle and nowhere else. At 30 and 60 degrees the squared
sines are 0.25 and 0.75, which add to 1. At 30 and 30 degrees they add to 0.5, so the identity
fails. The condition is part of the statement, so a proof must use it.

## Complementary angles

Complementarity ties each ratio to its cofunction, which is where the cofunction names come from.
If the two angles add to a right angle then \(\tan A\tan B = 1\). At 35 and 55 degrees the
tangents are 0.7002 and 1.4281, whose product is 1.0000 to four places. The same condition makes
the sine of one angle equal the cosine of the other; at 35 and 55 degrees both are 0.5736. A pair
that misses a right angle by a few degrees breaks both statements.

## Angles of a triangle

A triangle supplies the condition that the three angles add to 180 degrees. From it, the three
tangents satisfy \(\tan A + \tan B + \tan C = \tan A\tan B\tan C\). At 45, 60 and 75 degrees the
sum of the tangents is 6.4641. Their product is 6.4641 as well.

Name the condition before using a conditional identity.

## Theorem (Conditional identities from a constraint)

An identity that holds only under a constraint on the angles is proved by using the constraint, not by expanding blindly. If $A + B + C = \pi$, then $\tan A + \tan B + \tan C = \tan A\tan B\tan C$ provided no angle is a right angle.

## Proof

From $A + B = \pi - C$ we get $\tan(A+B) = -\tan C$. Expanding the tangent addition formula gives $\frac{\tan A + \tan B}{1 - \tan A\tan B} = -\tan C$, and multiplying out yields the identity. The excluded cases are those where a tangent or the denominator fails to exist.

## Worked example

Verify the identity for $A = 45^\circ$, $B = 60^\circ$, $C = 75^\circ$.

**Step 1.** The sum of tangents is $1 + \sqrt3 + (2 + \sqrt3) \approx 6.464$.

**Step 2.** The product is $1\cdot\sqrt3\cdot(2+\sqrt3) = 2\sqrt3 + 3 \approx 6.464$.

**Step 3.** The values agree.

**Answer.** The identity holds for this triple.

**Check.** $45 + 60 + 75 = 180$, so the constraint is satisfied, and the equality is exact since both sides are $3 + 2\sqrt3$.

### Counterexample

The identity fails without the constraint, and applying it to arbitrary angles is a common error. For $A = B = C = 30^\circ$ the sum of tangents is $\sqrt3 \approx 1.732$ while the product is $1/(3\sqrt3) \approx 0.192$. The condition $A + B + C = \pi$ is a hypothesis, not a decoration, and dropping it invalidates the conclusion.
