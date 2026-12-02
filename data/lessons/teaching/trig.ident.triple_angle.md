# Triple-Angle Formulas

**Triple-angle:** identities for the sine, cosine and tangent of three times an angle, obtained by applying the double-angle formulas to the angle plus twice the angle.

## Sine of three times an angle

The sine of three times an angle expands to three times the sine minus four times the cube of the sine. The derivation writes the triple angle as the angle plus twice the angle, applies the sum formula, and then replaces the double-angle terms with their expressions in the single angle. Only the sine appears in the result, which is what makes the formula useful: the sine of the triple is a polynomial in the sine of the single angle.

## Cosine and tangent

The cosine of three times an angle is four times the cube of the cosine minus three times the cosine, the companion polynomial with alternating signs. The tangent of the triple angle is three times the tangent minus the cube of the tangent, all divided by one minus three times the square of the tangent, obtained by dividing the sine formula by the cosine formula. The three formulas together show that the trigonometric functions of a multiple angle are polynomials in the function of the single angle.

## Why the polynomials matter

These formulas are the reason the trigonometric functions of a rational multiple of a turn are algebraic numbers, and they are the historical route to the cubic equation that governs the trisection of an angle. A triple angle set equal to a known value becomes a cubic in the single-angle function, and the three roots are the three angles that share that triple. The same polynomials appear when a signal is passed through a device that cubes it, because the output contains the third harmonic with exactly these coefficients.

## Theorem (Triple-angle formulas)

$\sin 3\theta = 3\sin\theta - 4\sin^3\theta$ and $\cos 3\theta = 4\cos^3\theta - 3\cos\theta$.

## Proof

Write $3\theta = 2\theta + \theta$ and apply the addition formulas together with the double-angle identities. For sine, $\sin(2\theta + \theta) = \sin 2\theta\cos\theta + \cos 2\theta\sin\theta = 2\sin\theta\cos^2\theta + (1 - 2\sin^2\theta)\sin\theta$, and replacing $\cos^2$ by $1 - \sin^2$ gives the stated form. The cosine computation is analogous.

## Worked example

Compute $\sin 3\theta$ for $\sin\theta = 1/2$.

**Step 1.** $\sin^3\theta = 1/8$.

**Step 2.** The formula gives $3/2 - 4/8 = 3/2 - 1/2 = 1$.

**Step 3.** Since $\theta = \pi/6$, $3\theta = \pi/2$ with sine $1$.

**Answer.** $\sin 3\theta = 1$, as expected.

**Check.** The direct value at $\pi/2$ is $1$, matching the formula, which also shows the identity without needing the angle.

### Counterexample

The triple-angle formula is not three times the single-angle value, and the cubic term matters. For $\sin\theta = 1$, the formula gives $3 - 4 = -1$, while $3\sin\theta = 3$; indeed $\sin(3\pi/2) = -1$. The sign flip at this point is exactly the extra cubic term, and ignoring it inverts the answer.
