# The law of tangents

The law of tangents relates the difference of two sides to the tangent of half the difference of the opposite angles.

## The idea

The law of tangents relates the difference of two sides to the tangent of half the difference of the opposite angles. The lesson keeps every quantity exact, so the answer can be checked by recomputing it from the stated values. Read the question for the quantity that is requested before choosing a formula. The same concept appears with different numbers, so the method matters more than a remembered answer.

## The computation

For a right triangle the half-difference tangent is (a-b)/(a+b). Work one small instance first, then repeat the same steps with the given values. Keep the units, signs and order of operations visible in the written work. If the calculation has a natural check, perform it before moving to the next question.

## Reading the result

The sign tells which of the two angles is larger. A useful final step is to compare the answer with the original quantities and with any obvious bound. If the result is a count or a length, it should be nonnegative. If it is a fraction or a sine, it should lie in its usual range. Record the answer in the form the question requests.

The three sections form one chain. The first names the object, the second performs the computation and the third checks the result. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Law of tangents)

In a triangle with sides $a, b$ opposite angles $A, B$, $\frac{a - b}{a + b} = \frac{\tan\frac{A-B}{2}}{\tan\frac{A+B}{2}}$.

## Proof

By the law of sines, $a/b = \sin A/\sin B$. Then $\frac{a-b}{a+b} = \frac{\sin A - \sin B}{\sin A + \sin B}$, and the sum-to-product formulas convert numerator and denominator to products of sines and cosines of half-angles. Dividing gives the ratio of tangents, using $\frac{A+B}{2} = \frac{\pi - C}{2}$ if needed only to identify the angle sum.

## Worked example

Check the law for $A = 60^\circ$, $B = 30^\circ$ in a triangle with $C = 90^\circ$.

**Step 1.** Sides are proportional to $\sin A$ and $\sin B$, so $a/b = \sqrt3$.

**Step 2.** The left side is $\frac{\sqrt3 - 1}{\sqrt3 + 1} = 2 - \sqrt3$ after rationalising.

**Step 3.** The right side is $\frac{\tan 15^\circ}{\tan 45^\circ} = 2 - \sqrt3$.

**Answer.** Both sides equal $2 - \sqrt3 \approx 0.268$.

**Check.** $\tan 15^\circ = 2 - \sqrt3$ is a standard value, confirming the computation.

### Counterexample

The law of tangents is a numerical tool, not a replacement for the law of sines, and using it with the wrong difference changes the sign. If $b > a$ the left side is negative, while the right side must use $B - A$ rather than $A - B$; a fixed formula applied without tracking which side is larger returns the wrong sign. Orientation matters even when the magnitudes are right.
